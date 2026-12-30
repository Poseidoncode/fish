// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"debug/macho"
	"debug/pe"
	"encoding/binary"
	"encoding/xml"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var testTime = time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)

func testConfig() config {
	return config{
		Name: "Plant Monitor", ID: "com.example.plant", Version: "1.2.3-rc.1",
		Description: "Watches the plant.", Publisher: "Example Ltd", Binary: "plant",
		Categories: []string{"Utility"},
		FileTypes:  []FileType{{Extensions: []string{".plant"}, Name: "Plant layout"}},
	}
}

func TestICOAndICNS(t *testing.T) {
	img := drawIcon(256)
	ico := makeICO(iconSet(img, icoSizes))
	if n := binary.LittleEndian.Uint16(ico[4:]); int(n) != len(icoSizes) || ico[2] != 1 {
		t.Fatalf("ico header: %v", ico[:6])
	}
	// The 256 px entry writes its size as 0.
	last := 6 + 16*(len(icoSizes)-1)
	if ico[last] != 0 || ico[last+1] != 0 {
		t.Errorf("256 px entry size bytes = %d, %d", ico[last], ico[last+1])
	}
	icns := makeICNS(img)
	if string(icns[:4]) != "icns" || int(binary.BigEndian.Uint32(icns[4:])) != len(icns) {
		t.Fatalf("icns header: %q", icns[:8])
	}
	if !bytes.Contains(icns, []byte("ic10")) || !bytes.Contains(icns, []byte("icp4")) {
		t.Error("icns lacks the 1024 or the 16 px image")
	}
	if s := scaleIcon(img, 16); s.Bounds().Dx() != 16 {
		t.Errorf("scaled to %v", s.Bounds())
	}
}

func TestParseVersion4(t *testing.T) {
	if v := parseVersion4("v1.2.3-rc.1"); v != [4]uint16{1, 2, 3, 0} {
		t.Errorf("parseVersion4 = %v", v)
	}
	if debVersion("1.2.3-rc.1") != "1.2.3~rc.1" || debName("Plant_Monitor 2") != "plantmonitor2" {
		t.Errorf("debVersion/debName: %s %s", debVersion("1.2.3-rc.1"), debName("Plant_Monitor 2"))
	}
}

// TestWindowsResources links the .syso into a small Windows program
// and finds the version strings in its resource section.
func TestWindowsResources(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	c := testConfig()
	r := newWinResources(c, iconSet(drawIcon(64), []int{16, 32}))
	for _, arch := range []string{"amd64", "arm64"} {
		dir := t.TempDir()
		syso, err := r.syso(arch)
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, "rsrc_windows_"+arch+".syso"), syso, 0o644)
		os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.25.0\n"), 0o644)
		cmd := exec.Command("go", "build", "-o", "x.exe", ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH="+arch, "GOWORK=off", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", arch, err, out)
		}
		f, err := pe.Open(filepath.Join(dir, "x.exe"))
		if err != nil {
			t.Fatal(err)
		}
		sec := f.Section(".rsrc")
		if sec == nil {
			t.Fatalf("%s: no .rsrc section", arch)
		}
		data, _ := sec.Data()
		f.Close()
		for _, s := range []string{"Plant Monitor", "1.2.3.0", "VS_VERSION_INFO"} {
			if !bytes.Contains(data, utf16z(s)[:2*len(s)]) {
				t.Errorf("%s: %q not in the resources", arch, s)
			}
		}
		if !bytes.Contains(data, []byte("PerMonitorV2")) {
			t.Errorf("%s: no manifest", arch)
		}
	}
}

func TestInfoPlist(t *testing.T) {
	b := infoPlist(testConfig(), "plant")
	d := xml.NewDecoder(bytes.NewReader(b))
	for {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("Info.plist is not XML: %v\n%s", err, b)
		}
	}
	for _, want := range []string{"<string>com.example.plant</string>", "<string>1.2.3</string>", "<key>CFBundleDocumentTypes</key>", "<string>plant</string>", "public.app-category.utilities"} {
		if !bytes.Contains(b, []byte(want)) {
			t.Errorf("Info.plist lacks %s", want)
		}
	}
}

// TestFatMacho joins two macOS builds of a small program, which builds
// on any machine without cgo, into a universal binary.
func TestFatMacho(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.25.0\n"), 0o644)
	var thin [][]byte
	for _, arch := range []string{"arm64", "amd64"} {
		cmd := exec.Command("go", "build", "-o", arch, ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOOS=darwin", "GOARCH="+arch, "GOWORK=off", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		b, _ := os.ReadFile(filepath.Join(dir, arch))
		thin = append(thin, b)
	}
	fat, err := fatMacho(thin...)
	if err != nil {
		t.Fatal(err)
	}
	ff, err := macho.NewFatFile(bytes.NewReader(fat))
	if err != nil {
		t.Fatal(err)
	}
	cpus := map[macho.Cpu]bool{}
	for _, a := range ff.Arches {
		cpus[a.Cpu] = true
	}
	if !cpus[macho.CpuArm64] || !cpus[macho.CpuAmd64] {
		t.Errorf("universal binary has %v", cpus)
	}
}

func TestAppZipKeepsModes(t *testing.T) {
	files := appTree(testConfig(), "plant", []byte("binary"), drawIcon(64))
	files = append(files, treeFile{path: "Plant Monitor.app/Contents/Resources/link", link: "../Info.plist"})
	var b bytes.Buffer
	if err := writeZip(&b, files, testTime); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		t.Fatal(err)
	}
	modes := map[string]os.FileMode{}
	for _, f := range zr.File {
		modes[f.Name] = f.Mode()
	}
	if m := modes["Plant Monitor.app/Contents/MacOS/plant"]; m&0o111 == 0 {
		t.Errorf("executable mode = %v", m)
	}
	if m := modes["Plant Monitor.app/Contents/Resources/link"]; m&os.ModeSymlink == 0 {
		t.Errorf("link mode = %v", m)
	}
	if m := modes["Plant Monitor.app/Contents/"]; !m.IsDir() {
		t.Errorf("folder mode = %v", m)
	}
}

// readAr splits a Debian package into its members.
func readAr(t *testing.T, b []byte) map[string][]byte {
	t.Helper()
	if !bytes.HasPrefix(b, []byte("!<arch>\n")) {
		t.Fatal("not an ar archive")
	}
	out := map[string][]byte{}
	b = b[8:]
	for len(b) >= 60 {
		name := strings.TrimSpace(string(b[:16]))
		var size int
		for _, c := range strings.TrimSpace(string(b[48:58])) {
			size = size*10 + int(c-'0')
		}
		out[name] = b[60 : 60+size]
		b = b[60+size+size%2:]
	}
	return out
}

func tarFiles(t *testing.T, gz []byte) map[string]*tar.Header {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(zr)
	out := map[string]*tar.Header{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		out[h.Name] = h
	}
}

func TestDeb(t *testing.T) {
	c := testConfig()
	deb, err := makeDeb(c, "plant", "arm64", []byte("ELF"), drawIcon(64))
	if err != nil {
		t.Fatal(err)
	}
	m := readAr(t, deb)
	if string(m["debian-binary"]) != "2.0\n" {
		t.Errorf("debian-binary = %q", m["debian-binary"])
	}
	ctl := tarFiles(t, m["control.tar.gz"])
	if ctl["./control"] == nil || ctl["./md5sums"] == nil {
		t.Fatalf("control.tar.gz has %v", ctl)
	}
	data := tarFiles(t, m["data.tar.gz"])
	for _, p := range []string{"./usr/bin/plant", "./usr/share/applications/com.example.plant.desktop", "./usr/share/icons/hicolor/512x512/apps/com.example.plant.png", "./usr/share/metainfo/com.example.plant.metainfo.xml", "./usr/share/mime/packages/com.example.plant.xml"} {
		if data[p] == nil {
			t.Errorf("data.tar.gz lacks %s", p)
		}
	}
	if h := data["./usr/bin/plant"]; h != nil && h.Mode&0o111 == 0 {
		t.Error("the program is not executable")
	}
	zr, _ := gzip.NewReader(bytes.NewReader(m["control.tar.gz"]))
	tr := tar.NewReader(zr)
	var control string
	for {
		h, err := tr.Next()
		if err != nil {
			break
		}
		if h.Name == "./control" {
			b, _ := io.ReadAll(tr)
			control = string(b)
		}
	}
	for _, want := range []string{"Package: plant\n", "Version: 1.2.3~rc.1\n", "Architecture: arm64\n", "Depends: libc6, libegl1"} {
		if !strings.Contains(control, want) {
			t.Errorf("control lacks %q:\n%s", want, control)
		}
	}
	d := string(desktopEntry(c, "plant"))
	if !strings.Contains(d, "MimeType=application/x-comexampleplant-plant;") || !strings.Contains(d, "Icon=com.example.plant") {
		t.Errorf("desktop entry:\n%s", d)
	}
}

// TestPackage makes a project and packages it for Linux and Windows,
// with a signed update manifest.
func TestPackage(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a project")
	}
	dir := filepath.Join(t.TempDir(), "gauges")
	var out, errb bytes.Buffer
	if err := runMain([]string{"new", "-template", "settings", "-fish", repoRoot(t), dir}, &out, &errb); err != nil {
		t.Fatalf("fish new: %v\n%s", err, errb.Bytes())
	}
	t.Setenv("GOWORK", "off")
	keyFile := filepath.Join(t.TempDir(), "k")
	if err := runMain([]string{"keygen", "-o", keyFile}, &out, &errb); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(keyFile); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Errorf("key file mode %v", fi.Mode())
	}
	if err := runMain([]string{"keygen", "-o", keyFile}, &out, &errb); err == nil {
		t.Error("keygen overwrote a key")
	}
	priv, err := readPrivateKey(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	targets := "windows/amd64"
	if runtime.GOOS == "linux" {
		targets += "," + runtime.GOOS + "/" + runtime.GOARCH
	}
	out.Reset()
	args := []string{"package", "-targets", targets, "-formats", "zip,setup,deb,tar", "-update-url", "https://example.com/gauges/update.json", "-update-key", keyFile, dir}
	if err := runMain(args, &out, &errb); err != nil {
		t.Fatalf("fish package: %v\n%s\n%s", err, out.Bytes(), errb.Bytes())
	}
	dist := filepath.Join(dir, "dist")
	for _, f := range []string{"gauges-0.1.0-windows-amd64.exe", "gauges-0.1.0-windows-amd64.zip", "gauges-0.1.0-windows-amd64-setup.exe", "SHA256SUMS", "update.json"} {
		if _, err := os.Stat(filepath.Join(dist, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	if runtime.GOOS == "linux" {
		if _, err := os.Stat(filepath.Join(dist, "gauges_0.1.0_"+debArch[runtime.GOARCH]+".deb")); err != nil {
			t.Error("missing the .deb")
		}
	}
	setup, _ := os.ReadFile(filepath.Join(dist, "gauges-0.1.0-windows-amd64-setup.exe"))
	if !bytes.HasPrefix(setup, []byte("MZ")) {
		t.Error("the installer is not a Windows program")
	}
	// The sums match the files.
	sums, _ := os.ReadFile(filepath.Join(dist, "SHA256SUMS"))
	sc := bufio.NewScanner(bytes.NewReader(sums))
	n := 0
	for sc.Scan() {
		h, name, _ := strings.Cut(sc.Text(), "  ")
		got, _, err := hashFile(filepath.Join(dist, name))
		if err != nil || got != h {
			t.Errorf("SHA256SUMS: %s: %v", name, err)
		}
		n++
	}
	if n < 3 {
		t.Errorf("SHA256SUMS has %d lines", n)
	}
	// The manifest is signed with the key and names the .exe.
	b, _ := os.ReadFile(filepath.Join(dist, "update.json"))
	m, err := verifyManifest(b, priv.Public().(ed25519.PublicKey))
	if err != nil {
		t.Fatal(err)
	}
	f, ok := m.Files["windows/amd64"]
	if !ok || f.URL != "gauges-0.1.0-windows-amd64.exe" || f.Kind != kindExecutable || m.Version != "0.1.0" {
		t.Errorf("manifest = %+v", m)
	}
	// The .syso was removed after the build.
	if left, _ := filepath.Glob(filepath.Join(dir, "*.syso")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestManifestFromFolder(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"app-1.0.0-windows-amd64.exe", "app-1.0.0-windows-amd64-setup.exe", "app-1.0.0-windows-arm64.exe", "app-1.0.0-macos-universal.zip", "app-1.0.0-x86_64.AppImage", "app_1.0.0_amd64.deb", "app-0.9.0-windows-amd64.exe"} {
		os.WriteFile(filepath.Join(dir, f), []byte(f), 0o644)
	}
	got, err := artifactsIn(dir, "app", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	plats := map[string]updateKind{}
	for _, a := range got {
		plats[a.platform] = a.kind
	}
	want := map[string]updateKind{"windows/amd64": kindExecutable, "windows/arm64": kindExecutable, "darwin/universal": kindAppZip, "linux/amd64": kindAppImage}
	if len(plats) != len(want) {
		t.Errorf("found %v", plats)
	}
	for p, k := range want {
		if plats[p] != k {
			t.Errorf("%s: %q, want %q", p, plats[p], k)
		}
	}
}

// goldenManifest is the manifest both this command and fishapp/update
// sign in their tests; the signed bytes must be the same.
func goldenManifest() (updateManifest, ed25519.PrivateKey) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i)
	}
	return updateManifest{
		Name: "Plant Monitor", ID: "com.example.plant", Version: "1.2.0",
		Released: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC), Notes: "Faster charts.",
		Files: map[string]updateFile{
			"windows/amd64":    {URL: "plant-1.2.0-windows-amd64.exe", SHA256: "ab", Size: 1, Kind: kindExecutable},
			"linux/amd64":      {URL: "plant-1.2.0-x86_64.AppImage", SHA256: "cd", Size: 2, Kind: kindAppImage},
			"darwin/universal": {URL: "plant-1.2.0-macos-universal.zip", SHA256: "ef", Size: 3, Kind: kindAppZip},
		},
	}, ed25519.NewKeyFromSeed(seed)
}

// TestManifestFormat checks that the command signs manifests exactly as
// fishapp/update does, through a file both tests compare with.
func TestManifestFormat(t *testing.T) {
	m, key := goldenManifest()
	got, err := signManifest(m, key)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("testdata", "update-golden.json")
	if *updateGolden {
		os.WriteFile(path, got, 0o644)
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("the signed manifest differs from %s:\n%s", path, got)
	}
	// fishapp/update keeps the same file.
	other, err := os.ReadFile(filepath.Join("..", "..", "fishapp", "update", "testdata", "golden.json"))
	if err == nil && !bytes.Equal(other, want) {
		t.Error("fishapp/update/testdata/golden.json differs from this command's copy")
	}
}

// TestDebDependsFollowsLinkedLibraries checks that a program linking a
// library beyond Gio's usual ones, as programs built with Loaves
// link libXi, depends on its package.
func TestDebDependsFollowsLinkedLibraries(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs a Linux C compiler")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "x.c")
	os.WriteFile(src, []byte("#include <X11/extensions/XInput2.h>\nint main(void){ return XIQueryVersion(0, 0, 0); }\n"), 0o644)
	exe := filepath.Join(dir, "x")
	if out, err := exec.Command("cc", "-o", exe, src, "-lXi", "-lX11").CombinedOutput(); err != nil {
		t.Skipf("no C compiler with libXi: %v\n%s", err, out)
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	deps := debDepends(b)
	if !slices.Contains(deps, "libxi6") || !slices.Contains(deps, "libegl1") {
		t.Errorf("Depends: %v", deps)
	}
	if got := debDepends([]byte("not an executable")); !slices.Equal(got, gioDebDepends) {
		t.Errorf("Depends of a non-ELF file: %v", got)
	}
}

// TestAppImageCarriesRuntimeLicences checks that an AppImage's files
// include the licences of the runtime in front of it, with the full text
// of the LGPL for libfuse and where its source is.
func TestAppImageCarriesRuntimeLicences(t *testing.T) {
	var lic []byte
	for _, f := range appImageTree(testConfig(), "plant", []byte("exe"), drawIcon(256)) {
		if f.path == "usr/share/doc/plant/appimage-runtime-licences.txt" {
			lic = f.data
		}
	}
	if lic == nil {
		t.Fatal("the AppImage has no licences of its runtime")
	}
	for _, want := range []string{
		"GNU LESSER GENERAL PUBLIC LICENSE",
		"Version 2.1, February 1999",
		"https://github.com/libfuse/libfuse/releases/tag/fuse-3.15.0",
		"Copyright (c) 2004-23 probonopd",
		"squashfuse 0.5.2",
	} {
		if !bytes.Contains(lic, []byte(want)) {
			t.Errorf("the runtime's licences lack %q", want)
		}
	}
}
