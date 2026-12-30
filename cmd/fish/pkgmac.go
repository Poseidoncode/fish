// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/zip"
	"bytes"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// macCategory maps freedesktop.org categories to macOS ones.
var macCategory = map[string]string{
	"Utility": "public.app-category.utilities", "Development": "public.app-category.developer-tools",
	"Office": "public.app-category.productivity", "Graphics": "public.app-category.graphics-design",
	"Education": "public.app-category.education", "Finance": "public.app-category.finance",
	"Science": "public.app-category.education", "Game": "public.app-category.games",
	"AudioVideo": "public.app-category.video", "Network": "public.app-category.utilities",
	"System": "public.app-category.utilities",
}

// infoPlist returns the bundle's Info.plist.
func infoPlist(c config, bin string) []byte {
	cat := "public.app-category.utilities"
	if len(c.Categories) > 0 {
		if m, ok := macCategory[c.Categories[0]]; ok {
			cat = m
		}
	}
	short := strings.TrimPrefix(c.Version, "v")
	short, _, _ = strings.Cut(short, "-")
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
`)
	kv := func(k, v string) { fmt.Fprintf(&b, "\t<key>%s</key>\n\t<string>%s</string>\n", k, xmlEscape(v)) }
	kv("CFBundleDevelopmentRegion", "en")
	kv("CFBundleExecutable", bin)
	kv("CFBundleIconFile", bin+".icns")
	kv("CFBundleIdentifier", c.ID)
	kv("CFBundleInfoDictionaryVersion", "6.0")
	kv("CFBundleName", c.Name)
	kv("CFBundleDisplayName", c.Name)
	kv("CFBundlePackageType", "APPL")
	kv("CFBundleShortVersionString", short)
	kv("CFBundleVersion", short)
	kv("LSApplicationCategoryType", cat)
	// Go 1.25 runs on macOS 12 and later.
	kv("LSMinimumSystemVersion", "12.0")
	if cr := c.copyright(); cr != "" {
		kv("NSHumanReadableCopyright", cr)
	}
	kv("NSPrincipalClass", "NSApplication")
	b.WriteString("\t<key>NSHighResolutionCapable</key>\n\t<true/>\n")
	b.WriteString("\t<key>NSSupportsAutomaticGraphicsSwitching</key>\n\t<true/>\n")
	if types := c.fileTypes(); len(types) > 0 {
		b.WriteString("\t<key>CFBundleDocumentTypes</key>\n\t<array>\n")
		for _, t := range types {
			b.WriteString("\t\t<dict>\n")
			fmt.Fprintf(&b, "\t\t\t<key>CFBundleTypeName</key>\n\t\t\t<string>%s</string>\n", xmlEscape(t.Name))
			fmt.Fprintf(&b, "\t\t\t<key>CFBundleTypeRole</key>\n\t\t\t<string>%s</string>\n", xmlEscape(t.Role))
			b.WriteString("\t\t\t<key>CFBundleTypeExtensions</key>\n\t\t\t<array>\n")
			for _, e := range t.Extensions {
				fmt.Fprintf(&b, "\t\t\t\t<string>%s</string>\n", xmlEscape(strings.TrimPrefix(e, ".")))
			}
			b.WriteString("\t\t\t</array>\n")
			fmt.Fprintf(&b, "\t\t\t<key>CFBundleTypeMIMETypes</key>\n\t\t\t<array>\n\t\t\t\t<string>%s</string>\n\t\t\t</array>\n", xmlEscape(t.MIME))
			b.WriteString("\t\t</dict>\n")
		}
		b.WriteString("\t</array>\n")
	}
	b.WriteString("</dict>\n</plist>\n")
	return []byte(b.String())
}

// appTree returns the files of Name.app.
func appTree(c config, bin string, exe []byte, icon image.Image) []treeFile {
	root := c.Name + ".app/Contents"
	return []treeFile{
		{path: root + "/Info.plist", data: infoPlist(c, bin), mode: 0o644},
		{path: root + "/PkgInfo", data: []byte("APPL????"), mode: 0o644},
		{path: root + "/MacOS/" + bin, data: exe, mode: 0o755},
		{path: root + "/Resources/" + bin + ".icns", data: makeICNS(icon), mode: 0o644},
	}
}

// fatMacho joins thin Mach-O executables into one universal binary,
// as lipo does.
func fatMacho(thin ...[]byte) ([]byte, error) {
	type slice struct {
		cpu, sub uint32
		data     []byte
	}
	var ss []slice
	for _, t := range thin {
		f, err := macho.NewFile(bytes.NewReader(t))
		if err != nil {
			return nil, fmt.Errorf("not a thin Mach-O executable: %w", err)
		}
		ss = append(ss, slice{uint32(f.Cpu), f.SubCpu, t})
	}
	sort.Slice(ss, func(i, j int) bool { return ss[i].cpu < ss[j].cpu })
	const align = 14 // 16 KiB, as lipo does for arm64
	var b bytes.Buffer
	be := binary.BigEndian
	binary.Write(&b, be, uint32(0xcafebabe))
	binary.Write(&b, be, uint32(len(ss)))
	off := uint32(8 + 20*len(ss))
	offs := make([]uint32, len(ss))
	for i, s := range ss {
		off = (off + 1<<align - 1) &^ (1<<align - 1)
		offs[i] = off
		binary.Write(&b, be, [5]uint32{s.cpu, s.sub, off, uint32(len(s.data)), align})
		off += uint32(len(s.data))
	}
	for i, s := range ss {
		for uint32(b.Len()) < offs[i] {
			b.WriteByte(0)
		}
		b.Write(s.data)
	}
	return b.Bytes(), nil
}

// writeZip writes files as a zip that keeps the executable bits and
// symbolic links, as macOS's ditto does.
func writeZip(w io.Writer, files []treeFile, mtime time.Time) error {
	zw := zip.NewWriter(w)
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	dirs := map[string]bool{}
	var addDir func(d string) error
	addDir = func(d string) error {
		if d == "." || d == "" || dirs[d] {
			return nil
		}
		if err := addDir(path.Dir(d)); err != nil {
			return err
		}
		dirs[d] = true
		h := &zip.FileHeader{Name: d + "/", Modified: mtime}
		h.SetMode(os.ModeDir | 0o755)
		_, err := zw.CreateHeader(h)
		return err
	}
	for _, f := range files {
		if err := addDir(path.Dir(f.path)); err != nil {
			return err
		}
		h := &zip.FileHeader{Name: f.path, Modified: mtime, Method: zip.Deflate}
		data := f.data
		if f.link != "" {
			h.SetMode(os.ModeSymlink | 0o777)
			h.Method = zip.Store
			data = []byte(f.link)
		} else {
			h.SetMode(os.FileMode(f.mode))
		}
		fw, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err := fw.Write(data); err != nil {
			return err
		}
	}
	return zw.Close()
}

// writeTreeDir writes files under dir.
func writeTreeDir(dir string, files []treeFile) error {
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f.path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		var err error
		if f.link != "" {
			err = os.Symlink(f.link, p)
		} else {
			err = os.WriteFile(p, f.data, os.FileMode(f.mode))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// signMac signs and, if set up, notarizes the bundle at app. On a Mac
// it uses codesign and notarytool; elsewhere rcodesign
// (github.com/indygreg/apple-platform-rs). Settings come from the
// environment:
//
//	FISH_MACOS_IDENTITY     codesign identity, such as "Developer ID Application: Name (TEAMID)"
//	FISH_NOTARY_PROFILE     notarytool keychain profile (xcrun notarytool store-credentials)
//	FISH_MACOS_P12          rcodesign: the Developer ID certificate as .p12
//	FISH_MACOS_P12_PASSWORD rcodesign: its password
//	FISH_NOTARY_API_KEY     rcodesign: App Store Connect API key JSON (rcodesign encode-app-store-connect-api-key)
//
// With none set it does nothing and returns false.
func signMac(app string, log io.Writer) (signed bool, err error) {
	run := func(name string, args ...string) error {
		fmt.Fprintf(log, "fish: %s %s\n", name, strings.Join(args, " "))
		cmd := exec.Command(name, args...)
		cmd.Stdout, cmd.Stderr = log, log
		return cmd.Run()
	}
	if runtime.GOOS == "darwin" {
		id := os.Getenv("FISH_MACOS_IDENTITY")
		if id == "" {
			return false, nil
		}
		if err := run("codesign", "--force", "--options", "runtime", "--timestamp", "--sign", id, app); err != nil {
			return false, err
		}
		if prof := os.Getenv("FISH_NOTARY_PROFILE"); prof != "" {
			zipPath := app + ".notarize.zip"
			defer os.Remove(zipPath)
			if err := run("ditto", "-c", "-k", "--keepParent", app, zipPath); err != nil {
				return true, err
			}
			if err := run("xcrun", "notarytool", "submit", zipPath, "--keychain-profile", prof, "--wait"); err != nil {
				return true, err
			}
			if err := run("xcrun", "stapler", "staple", app); err != nil {
				return true, err
			}
		}
		return true, nil
	}
	p12 := os.Getenv("FISH_MACOS_P12")
	if p12 == "" {
		return false, nil
	}
	if _, err := exec.LookPath("rcodesign"); err != nil {
		return false, fmt.Errorf("FISH_MACOS_P12 is set but rcodesign is not installed")
	}
	pw, err := os.CreateTemp("", "fish-p12pw-")
	if err != nil {
		return false, err
	}
	defer os.Remove(pw.Name())
	pw.WriteString(os.Getenv("FISH_MACOS_P12_PASSWORD"))
	pw.Close()
	if err := run("rcodesign", "sign", "--p12-file", p12, "--p12-password-file", pw.Name(), "--code-signature-flags", "runtime", app); err != nil {
		return false, err
	}
	if key := os.Getenv("FISH_NOTARY_API_KEY"); key != "" {
		if err := run("rcodesign", "notary-submit", "--api-key-file", key, "--staple", app); err != nil {
			return true, err
		}
	}
	return true, nil
}

// makeDMG makes a disk image with the bundle and a link to
// /Applications. It needs hdiutil, so a Mac.
func makeDMG(name, appDir, out string, log io.Writer) error {
	if runtime.GOOS != "darwin" {
		return fmt.Errorf("a .dmg needs hdiutil, which only macOS has")
	}
	stage, err := os.MkdirTemp("", "fish-dmg-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := exec.Command("cp", "-R", appDir, stage).Run(); err != nil {
		return err
	}
	if err := os.Symlink("/Applications", filepath.Join(stage, "Applications")); err != nil {
		return err
	}
	cmd := exec.Command("hdiutil", "create", "-volname", name, "-srcfolder", stage, "-ov", "-format", "UDZO", out)
	cmd.Stdout, cmd.Stderr = log, log
	return cmd.Run()
}
