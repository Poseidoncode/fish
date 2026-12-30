// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"debug/elf"
	_ "embed"
	"fmt"
	"image"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

// linuxIconSizes are the hicolor icon sizes installed with the program.
var linuxIconSizes = []int{16, 24, 32, 48, 64, 128, 256, 512}

// gioDebDepends are the Debian packages of the libraries a Gio program
// links or loads on Linux.
var gioDebDepends = []string{
	"libc6", "libegl1", "libgles2", "libwayland-client0", "libwayland-cursor0", "libwayland-egl1",
	"libx11-6", "libx11-xcb1", "libxkbcommon0", "libxkbcommon-x11-0", "libxcursor1", "libxfixes3",
}

// debLibPackages are the Debian packages of libraries a Fish program may
// link beyond Gio's usual ones, by soname: Loaves links libXi for
// pens on X11.
var debLibPackages = map[string]string{
	"libXi.so.6":      "libxi6",
	"libvulkan.so.1":  "libvulkan1",
	"libGLESv2.so.2":  "libgles2",
	"libXrandr.so.2":  "libxrandr2",
	"libdbus-1.so.3":  "libdbus-1-3",
	"libasound.so.2":  "libasound2",
	"libpulse.so.0":   "libpulse0",
	"libcups.so.2":    "libcups2",
	"libgtk-3.so.0":   "libgtk-3-0",
	"libXext.so.6":    "libxext6",
	"libXrender.so.1": "libxrender1",
}

// debDepends returns gioDebDepends and the packages of the other
// libraries the executable links, so that a program built with the fork
// (or with cgo libraries of its own) installs what it needs.
func debDepends(exe []byte) []string {
	deps := slices.Clone(gioDebDepends)
	f, err := elf.NewFile(bytes.NewReader(exe))
	if err != nil {
		return deps
	}
	defer f.Close()
	libs, _ := f.ImportedLibraries()
	for _, l := range libs {
		if p, ok := debLibPackages[l]; ok && !slices.Contains(deps, p) {
			deps = append(deps, p)
		}
	}
	return deps
}

// oneLine turns line breaks into spaces, for fields that must stay on
// one line, such as a Debian control field or a desktop entry's key.
func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " ")), " ")
}

// debArch maps GOARCH to Debian's architecture names.
var debArch = map[string]string{"amd64": "amd64", "arm64": "arm64", "386": "i386", "arm": "armhf", "riscv64": "riscv64"}

// appImageArch maps GOARCH to AppImage's names.
var appImageArch = map[string]string{"amd64": "x86_64", "arm64": "aarch64", "386": "i686", "arm": "armhf"}

// treeFile is one file of a package's file tree.
type treeFile struct {
	path string // slash-separated, relative to the root
	data []byte
	mode int64
	link string // for symbolic links
}

// desktopEntry returns the freedesktop.org launcher of the program.
func desktopEntry(c config, bin string) []byte {
	cats := c.Categories
	if len(cats) == 0 {
		cats = []string{"Utility"}
	}
	var b strings.Builder
	b.WriteString("[Desktop Entry]\nType=Application\n")
	fmt.Fprintf(&b, "Name=%s\n", oneLine(c.Name))
	if c.Description != "" {
		fmt.Fprintf(&b, "Comment=%s\n", oneLine(c.Description))
	}
	fmt.Fprintf(&b, "Exec=%s %%F\nIcon=%s\nTerminal=false\nCategories=%s;\n", bin, c.ID, strings.Join(cats, ";"))
	if mimes := c.mimeTypes(); len(mimes) > 0 {
		fmt.Fprintf(&b, "MimeType=%s;\n", strings.Join(mimes, ";"))
	}
	return []byte(b.String())
}

// metainfo returns AppStream metadata, which software centers show.
func metainfo(c config) []byte {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<component type=\"desktop-application\">\n")
	fmt.Fprintf(&b, "  <id>%s</id>\n  <name>%s</name>\n", xmlEscape(c.ID), xmlEscape(c.Name))
	summary := strings.TrimSuffix(cmpOr(c.Description, c.Name), ".")
	fmt.Fprintf(&b, "  <summary>%s</summary>\n", xmlEscape(summary))
	fmt.Fprintf(&b, "  <description>\n    <p>%s</p>\n  </description>\n", xmlEscape(cmpOr(c.Description, c.Name)))
	b.WriteString("  <metadata_license>CC0-1.0</metadata_license>\n  <content_rating type=\"oars-1.1\"/>\n")
	fmt.Fprintf(&b, "  <launchable type=\"desktop-id\">%s.desktop</launchable>\n", xmlEscape(c.ID))
	if c.Homepage != "" {
		fmt.Fprintf(&b, "  <url type=\"homepage\">%s</url>\n", xmlEscape(c.Homepage))
	}
	if c.Publisher != "" {
		fmt.Fprintf(&b, "  <developer id=\"%s\"><name>%s</name></developer>\n", xmlEscape(c.ID), xmlEscape(c.Publisher))
	}
	fmt.Fprintf(&b, "  <releases>\n    <release version=\"%s\" date=\"%s\"/>\n  </releases>\n", xmlEscape(c.Version), time.Now().UTC().Format("2006-01-02"))
	b.WriteString("</component>\n")
	return []byte(b.String())
}

// linuxTree returns the files a Linux package installs under prefix
// (such as "usr"): the program, its launcher, icons and metadata.
func linuxTree(c config, bin string, exe []byte, icon image.Image, prefix string) []treeFile {
	files := []treeFile{
		{path: path.Join(prefix, "bin", bin), data: exe, mode: 0o755},
		{path: path.Join(prefix, "share/applications", c.ID+".desktop"), data: desktopEntry(c, bin), mode: 0o644},
		{path: path.Join(prefix, "share/metainfo", c.ID+".metainfo.xml"), data: metainfo(c), mode: 0o644},
	}
	for _, s := range linuxIconSizes {
		files = append(files, treeFile{
			path: path.Join(prefix, fmt.Sprintf("share/icons/hicolor/%dx%d/apps", s, s), c.ID+".png"),
			data: encodePNG(scaleIcon(icon, s)),
			mode: 0o644,
		})
	}
	if mime := c.mimeInfo(); mime != nil {
		files = append(files, treeFile{path: path.Join(prefix, "share/mime/packages", c.ID+".xml"), data: mime, mode: 0o644})
	}
	return files
}

// writeTar writes files as a gzipped tar with folders and fixed owners
// and times, so the same input makes the same archive.
func writeTar(w io.Writer, files []treeFile, dotSlash bool, mtime time.Time) error {
	gz, _ := gzip.NewWriterLevel(w, gzip.BestCompression)
	tw := tar.NewWriter(gz)
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	dirs := map[string]bool{}
	name := func(p string) string {
		if dotSlash {
			return "./" + p
		}
		return p
	}
	var addDir func(d string) error
	addDir = func(d string) error {
		if d == "." || d == "" || dirs[d] {
			return nil
		}
		if err := addDir(path.Dir(d)); err != nil {
			return err
		}
		dirs[d] = true
		return tw.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: name(d) + "/", Mode: 0o755, ModTime: mtime, Uname: "root", Gname: "root", Format: tar.FormatGNU})
	}
	if dotSlash {
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: "./", Mode: 0o755, ModTime: mtime, Uname: "root", Gname: "root", Format: tar.FormatGNU}); err != nil {
			return err
		}
	}
	for _, f := range files {
		if err := addDir(path.Dir(f.path)); err != nil {
			return err
		}
		h := &tar.Header{Name: name(f.path), Mode: f.mode, ModTime: mtime, Uname: "root", Gname: "root", Format: tar.FormatGNU}
		if f.link != "" {
			h.Typeflag, h.Linkname = tar.TypeSymlink, f.link
		} else {
			h.Typeflag, h.Size = tar.TypeReg, int64(len(f.data))
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if f.link == "" {
			if _, err := tw.Write(f.data); err != nil {
				return err
			}
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

// debName makes a Debian package name: lowercase letters, digits, '+',
// '-' and '.'.
func debName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '+' || r == '-' || r == '.' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// makeDeb builds a Debian package: an ar archive of debian-binary,
// control.tar.gz and data.tar.gz.
func makeDeb(c config, bin, goarch string, exe []byte, icon image.Image) ([]byte, error) {
	arch, ok := debArch[goarch]
	if !ok {
		return nil, fmt.Errorf("no Debian architecture for %s", goarch)
	}
	mtime := time.Unix(0, 0)
	if v := os.Getenv("SOURCE_DATE_EPOCH"); v != "" {
		var sec int64
		fmt.Sscan(v, &sec)
		mtime = time.Unix(sec, 0)
	}
	tree := linuxTree(c, bin, exe, icon, "usr")
	var data bytes.Buffer
	if err := writeTar(&data, tree, true, mtime); err != nil {
		return nil, err
	}
	var size int64
	var sums strings.Builder
	for _, f := range tree {
		size += int64(len(f.data))
		fmt.Fprintf(&sums, "%x  %s\n", md5.Sum(f.data), f.path)
	}
	deps := c.DebDepends
	if len(deps) == 0 {
		deps = debDepends(exe)
	}
	desc := cmpOr(c.Description, c.Name)
	control := fmt.Sprintf("Package: %s\nVersion: %s\nArchitecture: %s\nMaintainer: %s\nInstalled-Size: %d\nDepends: %s\nSection: misc\nPriority: optional\n",
		debName(bin), debVersion(c.Version), arch, oneLine(c.maintainer()), (size+1023)/1024, strings.Join(deps, ", "))
	if c.Homepage != "" {
		control += "Homepage: " + c.Homepage + "\n"
	}
	control += "Description: " + oneLine(c.Name+" - "+desc) + "\n"
	var ctl bytes.Buffer
	if err := writeTar(&ctl, []treeFile{
		{path: "control", data: []byte(control), mode: 0o644},
		{path: "md5sums", data: []byte(sums.String()), mode: 0o644},
	}, true, mtime); err != nil {
		return nil, err
	}
	var deb bytes.Buffer
	deb.WriteString("!<arch>\n")
	for _, m := range []struct {
		name string
		data []byte
	}{{"debian-binary", []byte("2.0\n")}, {"control.tar.gz", ctl.Bytes()}, {"data.tar.gz", data.Bytes()}} {
		fmt.Fprintf(&deb, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", m.name, mtime.Unix(), 0, 0, "100644", len(m.data))
		deb.Write(m.data)
		if len(m.data)%2 == 1 {
			deb.WriteByte('\n')
		}
	}
	return deb.Bytes(), nil
}

// debVersion turns "1.2.0-rc.1" into "1.2.0~rc.1", which sorts before
// "1.2.0" as in semantic versioning.
func debVersion(v string) string {
	v = strings.TrimPrefix(v, "v")
	return strings.Replace(v, "-", "~", 1)
}

func (c config) maintainer() string {
	if c.Maintainer != "" {
		return c.Maintainer
	}
	return cmpOr(c.Publisher, c.Name) + " <noreply@invalid>"
}

// appImageRuntimeURL is where the AppImage runtime comes from when
// $FISH_APPIMAGE_RUNTIME doesn't name one.
const appImageRuntimeURL = "https://github.com/AppImage/type2-runtime/releases/download/continuous/runtime-"

// appImageRuntime returns the AppImage runtime for goarch: the file
// named by $FISH_APPIMAGE_RUNTIME, a cached download, or a new download.
func appImageRuntime(goarch string, log io.Writer) ([]byte, error) {
	if p := os.Getenv("FISH_APPIMAGE_RUNTIME"); p != "" {
		return os.ReadFile(p)
	}
	arch, ok := appImageArch[goarch]
	if !ok {
		return nil, fmt.Errorf("no AppImage runtime for %s", goarch)
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	cached := filepath.Join(dir, "fish", "appimage-runtime-"+arch)
	if b, err := os.ReadFile(cached); err == nil {
		return b, nil
	}
	fmt.Fprintf(log, "fish: downloading the AppImage runtime from %s%s\n", appImageRuntimeURL, arch)
	resp, err := http.Get(appImageRuntimeURL + arch)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("AppImage runtime: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(b, []byte("\x7fELF")) {
		return nil, fmt.Errorf("AppImage runtime: the download is not an ELF program")
	}
	os.MkdirAll(filepath.Dir(cached), 0o755)
	os.WriteFile(cached, b, 0o755)
	return b, nil
}

// appImageLicencePath is where an AppImage keeps the runtime's
// licences.
func appImageLicencePath(bin string) string {
	return "usr/share/doc/" + bin + "/appimage-runtime-licences.txt"
}

// appImageLicences are the licences of the software in the AppImage
// runtime, which an AppImage carries in its documentation folder.
//
//go:embed licenses/appimage-runtime.txt
var appImageLicences []byte

// appImageTree returns the files of an AppImage's AppDir.
func appImageTree(c config, bin string, exe []byte, icon image.Image) []treeFile {
	return append(linuxTree(c, bin, exe, icon, "usr"),
		treeFile{path: "AppRun", link: "usr/bin/" + bin},
		treeFile{path: c.ID + ".desktop", data: desktopEntry(c, bin), mode: 0o644},
		treeFile{path: c.ID + ".png", data: encodePNG(scaleIcon(icon, 256)), mode: 0o644},
		treeFile{path: ".DirIcon", link: c.ID + ".png"},
		treeFile{path: appImageLicencePath(bin), data: appImageLicences, mode: 0o644},
	)
}

// makeAppImage builds an AppImage: the runtime followed by a SquashFS
// image of the AppDir. It needs mksquashfs (package squashfs-tools).
func makeAppImage(c config, bin, goarch string, exe []byte, icon image.Image, out string, log io.Writer) error {
	if _, err := exec.LookPath("mksquashfs"); err != nil {
		return fmt.Errorf("mksquashfs is not installed (package squashfs-tools)")
	}
	runtime, err := appImageRuntime(goarch, log)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "fish-appdir-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	for _, f := range appImageTree(c, bin, exe, icon) {
		p := filepath.Join(dir, filepath.FromSlash(f.path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if f.link != "" {
			err = os.Symlink(f.link, p)
		} else {
			err = os.WriteFile(p, f.data, os.FileMode(f.mode))
		}
		if err != nil {
			return err
		}
	}
	// Folders readable by everyone, as an installed program's are.
	filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && fi.IsDir() {
			os.Chmod(p, 0o755)
		}
		return nil
	})
	sq := out + ".squashfs"
	defer os.Remove(sq)
	cmd := exec.Command("mksquashfs", dir, sq, "-root-owned", "-noappend", "-quiet", "-comp", "zstd", "-mkfs-time", "0", "-all-time", "0")
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mksquashfs: %w", err)
	}
	img, err := os.ReadFile(sq)
	if err != nil {
		return err
	}
	return os.WriteFile(out, append(append([]byte{}, runtime...), img...), 0o755)
}
