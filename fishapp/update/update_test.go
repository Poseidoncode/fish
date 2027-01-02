// SPDX-License-Identifier: Apache-2.0

package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func key(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	seed := sha256.Sum256([]byte("fish update tests"))
	priv := ed25519.NewKeyFromSeed(seed[:])
	return priv.Public().(ed25519.PublicKey), priv
}

// server serves a signed manifest at /update.json and files under /f/.
func server(t *testing.T, m Manifest, priv ed25519.PrivateKey, files map[string][]byte) *httptest.Server {
	t.Helper()
	signed, err := Sign(m, priv)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/update.json", func(w http.ResponseWriter, r *http.Request) { w.Write(signed) })
	for name, b := range files {
		mux.HandleFunc("/f/"+name, func(w http.ResponseWriter, r *http.Request) { w.Write(b) })
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func fileFor(name string, b []byte, k Kind) File {
	h := sha256.Sum256(b)
	return File{URL: "f/" + name, SHA256: hex.EncodeToString(h[:]), Size: int64(len(b)), Kind: k}
}

func TestSignVerify(t *testing.T) {
	pub, priv := key(t)
	m := Manifest{Name: "Plant Monitor", ID: "com.example.plant", Version: "1.2.0", Released: time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)}
	b, err := Sign(m, priv)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Verify(b, pub)
	if err != nil || got.Version != "1.2.0" || got.ID != m.ID {
		t.Fatalf("Verify = %+v, %v", got, err)
	}
	// Change one byte of the payload.
	var s Signed
	json.Unmarshal(b, &s)
	p, _ := base64.StdEncoding.DecodeString(s.Payload)
	p = bytes.Replace(p, []byte("1.2.0"), []byte("9.2.0"), 1)
	s.Payload = base64.StdEncoding.EncodeToString(p)
	tampered, _ := json.Marshal(s)
	if _, err := Verify(tampered, pub); !errors.Is(err, ErrSignature) {
		t.Errorf("tampered manifest: %v", err)
	}
	other := ed25519.NewKeyFromSeed(make([]byte, 32)).Public().(ed25519.PublicKey)
	if _, err := Verify(b, other); !errors.Is(err, ErrSignature) {
		t.Errorf("another key: %v", err)
	}
	if _, err := Verify([]byte("{"), pub); err == nil {
		t.Error("broken JSON was accepted")
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"1.2.0", "1.1.9", true},
		{"v1.10.0", "1.9.3", true},
		{"1.2.0", "1.2.0", false},
		{"1.2.0", "1.2.0-rc.1", true},
		{"1.2.0-rc.2", "1.2.0-rc.1", true},
		{"1.2.0-rc.10", "1.2.0-rc.9", true},
		{"1.2.0-beta", "1.2.0-alpha", true},
		{"1.2.0-rc.1", "1.2.0", false},
		{"2.0.0", "10.0.0", false},
		{"1.0.1", "dev", true},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestUpdateExecutable(t *testing.T) {
	pub, priv := key(t)
	plat := runtime.GOOS + "/" + runtime.GOARCH
	newBin := []byte("#!/bin/sh\necho new\n")
	m := Manifest{ID: "com.example.plant", Version: "1.3.0", Files: map[string]File{plat: fileFor("app", newBin, Executable)}}
	srv := server(t, m, priv, map[string][]byte{"app": newBin})
	dir := t.TempDir()
	exe := filepath.Join(dir, "app")
	os.WriteFile(exe, []byte("old"), 0o755)
	u := &Updater{URL: srv.URL + "/update.json", PublicKey: pub, ID: "com.example.plant", Current: "1.2.0", Executable: exe}

	r, err := u.Check(context.Background())
	if err != nil || r == nil || r.Manifest.Version != "1.3.0" {
		t.Fatalf("Check = %+v, %v", r, err)
	}
	var seen int64
	p, err := u.Download(context.Background(), r, func(done, total int64) { seen = done })
	if err != nil {
		t.Fatal(err)
	}
	if seen != int64(len(newBin)) {
		t.Errorf("progress reached %d of %d", seen, len(newBin))
	}
	if b, _ := os.ReadFile(exe); string(b) != "old" {
		t.Fatal("Download changed the program before Apply")
	}
	if err := p.Apply(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(exe)
	if !bytes.Equal(b, newBin) {
		t.Fatalf("after Apply the program is %q", b)
	}
	if fi, _ := os.Stat(exe); runtime.GOOS != "windows" && fi.Mode()&0o111 == 0 {
		t.Error("the new program is not executable")
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, ".app.download-*"))
	if len(leftovers) > 0 {
		t.Errorf("left behind: %v", leftovers)
	}

	// The same version again is no update.
	u.Current = "1.3.0"
	if r, err := u.Check(context.Background()); err != nil || r != nil {
		t.Errorf("Check at the newest version = %+v, %v", r, err)
	}
}

func TestRefusals(t *testing.T) {
	pub, priv := key(t)
	plat := runtime.GOOS + "/" + runtime.GOARCH
	good := []byte("new program")
	bad := []byte("something else")
	ctx := context.Background()
	dir := t.TempDir()
	exe := filepath.Join(dir, "app")
	os.WriteFile(exe, []byte("old"), 0o755)

	// A file that doesn't match its hash.
	m := Manifest{ID: "x", Version: "2.0.0", Files: map[string]File{plat: fileFor("app", good, Executable)}}
	srv := server(t, m, priv, map[string][]byte{"app": bad[:len(good)]})
	u := &Updater{URL: srv.URL + "/update.json", PublicKey: pub, ID: "x", Current: "1.0.0", Executable: exe}
	r, err := u.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := u.Download(ctx, r, nil); !errors.Is(err, ErrChecksum) {
		t.Errorf("wrong file: %v", err)
	}
	// A file longer than the manifest says.
	srv = server(t, m, priv, map[string][]byte{"app": append(append([]byte{}, good...), "more"...)})
	u.URL = srv.URL + "/update.json"
	r, _ = u.Check(ctx)
	if _, err := u.Download(ctx, r, nil); !errors.Is(err, ErrChecksum) {
		t.Errorf("long file: %v", err)
	}
	// Another program's manifest.
	u.ID = "y"
	if _, err := u.Check(ctx); !errors.Is(err, ErrOtherApp) {
		t.Errorf("another program: %v", err)
	}
	// No file for this platform.
	u.ID, u.Platform = "x", "plan9/mips"
	if _, err := u.Check(ctx); !errors.Is(err, ErrPlatform) {
		t.Errorf("other platform: %v", err)
	}
	// A manifest signed with another key.
	u.Platform = ""
	_, otherPriv, _ := ed25519.GenerateKey(nil)
	srv = server(t, m, otherPriv, nil)
	u.URL = srv.URL + "/update.json"
	if _, err := u.Check(ctx); !errors.Is(err, ErrSignature) {
		t.Errorf("other key: %v", err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "old" {
		t.Errorf("a refused update changed the program: %q", b)
	}
}

// makeZip builds a zip; entries ending in "/" are folders, and a value
// starting with "->" is a symbolic link.
func makeZip(t *testing.T, entries [][2]string) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e[0], Method: zip.Deflate}
		switch {
		case len(e[1]) > 2 && e[1][:2] == "->":
			h.SetMode(os.ModeSymlink | 0o777)
		case e[0][len(e[0])-1] == '/':
			h.SetMode(os.ModeDir | 0o755)
		default:
			h.SetMode(0o755)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if len(e[1]) > 2 && e[1][:2] == "->" {
			w.Write([]byte(e[1][2:]))
		} else {
			w.Write([]byte(e[1]))
		}
	}
	zw.Close()
	return b.Bytes()
}

func TestUpdateAppBundle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bundles are for macOS; the logic is the same on Unix")
	}
	pub, priv := key(t)
	z := makeZip(t, [][2]string{
		{"Plant.app/", ""},
		{"Plant.app/Contents/", ""},
		{"Plant.app/Contents/Info.plist", "<plist>new</plist>"},
		{"Plant.app/Contents/MacOS/", ""},
		{"Plant.app/Contents/MacOS/plant", "new binary"},
		{"Plant.app/Contents/Resources/", ""},
		{"Plant.app/Contents/Resources/current", "->../Info.plist"},
	})
	m := Manifest{ID: "x", Version: "2.0.0", Files: map[string]File{"darwin/universal": fileFor("p.zip", z, AppZip)}}
	srv := server(t, m, priv, map[string][]byte{"p.zip": z})
	dir := t.TempDir()
	app := filepath.Join(dir, "Plant.app")
	os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0o755)
	exe := filepath.Join(app, "Contents", "MacOS", "plant")
	os.WriteFile(exe, []byte("old binary"), 0o755)
	os.WriteFile(filepath.Join(app, "Contents", "stale"), nil, 0o644)
	u := &Updater{URL: srv.URL + "/update.json", PublicKey: pub, ID: "x", Current: "1.0.0", Executable: exe, Platform: "darwin/arm64"}
	r, err := u.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	p, err := u.Download(context.Background(), r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Apply(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "new binary" {
		t.Errorf("binary = %q", b)
	}
	if fi, err := os.Stat(exe); err != nil || fi.Mode()&0o111 == 0 {
		t.Errorf("binary not executable: %v", err)
	}
	if _, err := os.Stat(filepath.Join(app, "Contents", "stale")); err == nil {
		t.Error("a file of the old bundle is still there")
	}
	if l, err := os.Readlink(filepath.Join(app, "Contents", "Resources", "current")); err != nil || l != "../Info.plist" {
		t.Errorf("link = %q, %v", l, err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestUnzipRefusesEscapes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	for name, entries := range map[string][][2]string{
		"dot-dot":  {{"../evil", "x"}},
		"absolute": {{"/tmp/evil", "x"}},
		"link out": {{"A.app/", ""}, {"A.app/l", "->../../outside"}},
		"abs link": {{"A.app/", ""}, {"A.app/l", "->/etc/passwd"}},
		// Each link stays inside on paper, but the second goes through
		// the first: d is the folder itself, so d/.. is its parent.
		"link chain":        {{"d", "->."}, {"e", "->d/.."}, {"e/evil", "x"}},
		"file through link": {{"d", "->."}, {"e", "->d/.."}},
		"link through link": {{"d/", ""}, {"d/L", "->.."}, {"d/m", "->L/.."}},
		"under a link":      {{"d", "->."}, {"d/d/e", "->../x"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			zp := filepath.Join(dir, "z.zip")
			os.WriteFile(zp, makeZip(t, entries), 0o644)
			out := filepath.Join(dir, "out")
			os.Mkdir(out, 0o755)
			err := unzip(zp, out)
			if _, serr := os.Lstat(filepath.Join(dir, "evil")); serr == nil {
				t.Fatal("a file was written outside the folder")
			}
			if err == nil {
				t.Error("accepted")
			}
		})
	}
}

// A Mac's file system takes "l" for the link "L", so the links below lead
// out of the folder there. Where case matters they only lead nowhere.
func TestUnzipLinkNamesInOtherCase(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	dir := t.TempDir()
	zp := filepath.Join(dir, "z.zip")
	os.WriteFile(zp, makeZip(t, [][2]string{{"d/", ""}, {"d/L", "->.."}, {"d/m", "->l/.."}}), 0o644)
	out := filepath.Join(dir, "out")
	os.Mkdir(out, 0o755)
	if err := unzip(zp, out); err != nil {
		return // refused
	}
	real, err := filepath.EvalSymlinks(out)
	if err != nil {
		t.Fatal(err)
	}
	if to, err := filepath.EvalSymlinks(filepath.Join(out, "d", "m")); err == nil && !strings.HasPrefix(to+string(filepath.Separator), real+string(filepath.Separator)) {
		t.Errorf("accepted a link to %s, outside %s", to, real)
	}
}

// The links of a macOS framework lead through one another.
func TestUnzipFramework(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	dir := t.TempDir()
	zp := filepath.Join(dir, "z.zip")
	os.WriteFile(zp, makeZip(t, [][2]string{
		{"F.framework/F", "->Versions/Current/F"},
		{"F.framework/Versions/A/F", "binary"},
		{"F.framework/Versions/Current", "->A"},
	}), 0o644)
	out := filepath.Join(dir, "out")
	os.Mkdir(out, 0o755)
	if err := unzip(zp, out); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(out, "F.framework", "F")); string(b) != "binary" {
		t.Errorf("read %q through the links: %v", b, err)
	}
}

// TestGolden signs the manifest that the fish command's tests sign too
// and compares both with the same file (testdata/golden.json here,
// cmd/fish/testdata/update-golden.json there), so the command and this
// package can't drift apart.
func TestGolden(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i)
	}
	key := ed25519.NewKeyFromSeed(seed)
	m := Manifest{
		Name: "Plant Monitor", ID: "com.example.plant", Version: "1.2.0",
		Released: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC), Notes: "Faster charts.",
		Files: map[string]File{
			"windows/amd64":    {URL: "plant-1.2.0-windows-amd64.exe", SHA256: "ab", Size: 1, Kind: Executable},
			"linux/amd64":      {URL: "plant-1.2.0-x86_64.AppImage", SHA256: "cd", Size: 2, Kind: AppImage},
			"darwin/universal": {URL: "plant-1.2.0-macos-universal.zip", SHA256: "ef", Size: 3, Kind: AppZip},
		},
	}
	got, err := Sign(m, key)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("signed manifest differs from testdata/golden.json:\n%s", got)
	}
	back, err := Verify(want, key.Public().(ed25519.PublicKey))
	if err != nil || back.Files["darwin/universal"].Kind != AppZip {
		t.Fatalf("Verify = %+v, %v", back, err)
	}
}

// TestNotAppImage checks that a program not started from an AppImage
// isn't replaced by one: a .deb or .tar.gz copy run with write access
// used to become an AppImage.
func TestNotAppImage(t *testing.T) {
	t.Setenv("APPIMAGE", "")
	var u Updater
	if _, err := u.target(AppImage); err != ErrNotAppImage {
		t.Fatalf("target without APPIMAGE: %v, want ErrNotAppImage", err)
	}
	t.Setenv("APPIMAGE", "/home/someone/Plant.AppImage")
	if p, err := u.target(AppImage); err != nil || p != "/home/someone/Plant.AppImage" {
		t.Fatalf("target with APPIMAGE = %q, %v", p, err)
	}
	if p, err := u.target(Executable); err != nil || p == "/home/someone/Plant.AppImage" {
		t.Fatalf("Executable target = %q, %v", p, err)
	}
}
