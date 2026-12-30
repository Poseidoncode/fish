// SPDX-License-Identifier: Apache-2.0

package update

import (
	"archive/zip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrNotWritable is returned when the program is installed where it
// can't replace itself, such as an AppImage in a folder only root can
// write.
var ErrNotWritable = errors.New("update: the program's folder is not writable")

// ErrNotAppImage is returned on Linux when the release's file is an
// AppImage but the running program is not one, such as a copy installed
// from a .deb package or unpacked from a .tar.gz; Download does not
// replace such a program with an AppImage.
var ErrNotAppImage = errors.New("update: the release is an AppImage but the running program is not; update it the way it was installed")

// maxManifest is the largest manifest Check reads.
const maxManifest = 1 << 20

// Updater checks for and installs updates of the running program.
type Updater struct {
	// URL of the signed manifest, such as
	// "https://example.com/plant-monitor/update.json".
	URL string
	// PublicKey checks the manifest's signature; build it into the
	// program (fish keygen prints it).
	PublicKey ed25519.PublicKey
	// ID is the program's identifier, as in fish.json.
	ID string
	// Current is the running version.
	Current string
	// Client makes the requests; nil means http.DefaultClient.
	Client *http.Client

	// Platform overrides runtime.GOOS/GOARCH, for tests.
	Platform string
	// Executable overrides the running program's path, for tests.
	Executable string
}

// Release is a newer release that Check found.
type Release struct {
	Manifest Manifest
	File     File
	url      *url.URL // of the file
}

// Check fetches the manifest and returns the release to install, or
// nil if the running version is the newest.
func (u *Updater) Check(ctx context.Context) (*Release, error) {
	base, err := url.Parse(u.URL)
	if err != nil {
		return nil, err
	}
	body, err := u.get(ctx, base.String(), maxManifest)
	if err != nil {
		return nil, err
	}
	m, err := Verify(body, u.PublicKey)
	if err != nil {
		return nil, err
	}
	if u.ID != "" && m.ID != u.ID {
		return nil, ErrOtherApp
	}
	if !Newer(m.Version, u.Current) {
		return nil, nil
	}
	f, ok := m.Files[u.platform()]
	if !ok && strings.HasPrefix(u.platform(), "darwin/") {
		f, ok = m.Files["darwin/universal"]
	}
	if !ok {
		return nil, ErrPlatform
	}
	fu, err := base.Parse(f.URL)
	if err != nil {
		return nil, fmt.Errorf("update: file URL: %w", err)
	}
	if fu.Scheme != base.Scheme && base.Scheme == "https" {
		return nil, fmt.Errorf("update: the manifest is on https but the file is not: %s", fu)
	}
	return &Release{Manifest: m, File: f, url: fu}, nil
}

func (u *Updater) platform() string {
	if u.Platform != "" {
		return u.Platform
	}
	return runtime.GOOS + "/" + runtime.GOARCH
}

func (u *Updater) client() *http.Client {
	if u.Client != nil {
		return u.Client
	}
	return http.DefaultClient
}

func (u *Updater) get(ctx context.Context, addr string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return nil, err
	}
	resp, err := u.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: %s: %s", addr, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("update: %s is larger than %d bytes", addr, limit)
	}
	return b, nil
}

// target returns the path that the update replaces: the executable, the
// AppImage, or the macOS application bundle.
func (u *Updater) target(k Kind) (string, error) {
	exe := u.Executable
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			return "", err
		}
		if exe, err = filepath.EvalSymlinks(exe); err != nil {
			return "", err
		}
	}
	switch k {
	case Executable:
		return exe, nil
	case AppImage:
		if u.Executable != "" {
			return exe, nil
		}
		// The AppImage runtime sets APPIMAGE to the file it runs from.
		// Without it, the program came from a .deb, a .tar.gz or a
		// build, and swapping it for an AppImage would leave a file that
		// needs FUSE and that the package manager doesn't know about.
		p := os.Getenv("APPIMAGE")
		if p == "" {
			return "", ErrNotAppImage
		}
		return p, nil
	case AppZip:
		// .../Name.app/Contents/MacOS/name
		app := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
		if filepath.Ext(app) != ".app" || filepath.Base(filepath.Dir(exe)) != "MacOS" {
			return "", fmt.Errorf("update: %s is not inside an application bundle", exe)
		}
		return app, nil
	}
	return "", fmt.Errorf("update: unknown kind %q", k)
}

// Download fetches the release's file next to the program, so the
// final rename stays on one disk, and checks its size and SHA-256.
// progress, if not nil, is called as bytes arrive. Install it with
// Apply.
func (u *Updater) Download(ctx context.Context, r *Release, progress func(done, total int64)) (*Pending, error) {
	target, err := u.target(r.File.Kind)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(target)
	f, err := os.CreateTemp(dir, "."+filepath.Base(target)+".download-")
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return nil, ErrNotWritable
		}
		return nil, err
	}
	keep := false
	defer func() {
		if !keep {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url.String(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := u.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: %s: %s", r.url, resp.Status)
	}
	h := sha256.New()
	var done int64
	buf := make([]byte, 64<<10)
	src := io.LimitReader(resp.Body, r.File.Size+1)
	for {
		n, rerr := src.Read(buf)
		if n > 0 {
			done += int64(n)
			if done > r.File.Size {
				return nil, ErrChecksum
			}
			h.Write(buf[:n])
			if _, err := f.Write(buf[:n]); err != nil {
				return nil, err
			}
			if progress != nil {
				progress(done, r.File.Size)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return nil, rerr
		}
	}
	if done != r.File.Size || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), r.File.SHA256) {
		return nil, ErrChecksum
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	keep = true
	return &Pending{file: f.Name(), target: target, kind: r.File.Kind, version: r.Manifest.Version}, nil
}

// Pending is a downloaded, checked update waiting to be installed.
type Pending struct {
	file, target string
	kind         Kind
	version      string
}

// Version is the version the update installs.
func (p *Pending) Version() string { return p.version }

// Discard deletes the download.
func (p *Pending) Discard() error { return os.Remove(p.file) }

// Apply installs the update in place of the running program. The
// program keeps running the old version until it restarts; Relaunch
// starts the new one. On Windows, the running executable is renamed
// to name.old and removed by Cleanup at the next start.
func (p *Pending) Apply() error {
	switch p.kind {
	case Executable, AppImage:
		if err := os.Chmod(p.file, 0o755); err != nil {
			return err
		}
		return replaceFile(p.file, p.target)
	case AppZip:
		return p.applyApp()
	}
	return fmt.Errorf("update: unknown kind %q", p.kind)
}

// replaceFile moves src over dst. Windows refuses to overwrite a running
// executable but lets it be renamed, so dst moves aside first.
func replaceFile(src, dst string) error {
	if runtime.GOOS == "windows" {
		old := dst + ".old"
		os.Remove(old)
		if err := os.Rename(dst, old); err != nil {
			return err
		}
		if err := os.Rename(src, dst); err != nil {
			os.Rename(old, dst) // put it back
			return err
		}
		return nil
	}
	return os.Rename(src, dst)
}

// applyApp unpacks the zip next to the bundle and swaps the folders.
func (p *Pending) applyApp() error {
	defer os.Remove(p.file)
	parent := filepath.Dir(p.target)
	tmp, err := os.MkdirTemp(parent, "."+filepath.Base(p.target)+".new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := unzip(p.file, tmp); err != nil {
		return err
	}
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return err
	}
	if len(entries) != 1 || filepath.Ext(entries[0].Name()) != ".app" || !entries[0].IsDir() {
		return errors.New("update: the zip must hold one application bundle and nothing else")
	}
	fresh := filepath.Join(tmp, entries[0].Name())
	old := p.target + ".old"
	os.RemoveAll(old)
	if err := os.Rename(p.target, old); err != nil {
		return err
	}
	if err := os.Rename(fresh, p.target); err != nil {
		os.Rename(old, p.target)
		return err
	}
	return os.RemoveAll(old)
}

// unzip extracts src into dir, refusing names and links that lead
// outside dir.
func unzip(src, dir string) error {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer zr.Close()
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	inside := func(p string) bool {
		rel, err := filepath.Rel(root, p)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
	}
	// links are the zip's symbolic links, by cleaned slash path. A link
	// may not lead through another one, since only then does checking
	// its target on paper tell where it really leads; and links are
	// made after every file, so no file is written through one.
	links := map[string]bool{}
	for _, f := range zr.File {
		if f.Mode()&os.ModeSymlink != 0 {
			links[path.Clean(f.Name)] = true
		}
	}
	throughLink := func(name string) bool {
		for d := path.Dir(path.Clean(name)); d != "." && d != "/"; d = path.Dir(d) {
			if links[d] {
				return true
			}
		}
		return false
	}
	var later []*zip.File
	for _, f := range zr.File {
		name := filepath.FromSlash(f.Name)
		if filepath.IsAbs(name) || strings.Contains(f.Name, `\`) {
			return fmt.Errorf("update: unsafe name in zip: %q", f.Name)
		}
		dst := filepath.Join(root, name)
		if !inside(dst) || throughLink(f.Name) {
			return fmt.Errorf("update: unsafe name in zip: %q", f.Name)
		}
		mode := f.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return err
			}
			continue
		case mode&os.ModeSymlink != 0:
			later = append(later, f)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		perm := os.FileMode(0o644)
		if mode&0o111 != 0 {
			perm = 0o755
		}
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	for _, f := range later {
		dst := filepath.Join(root, filepath.FromSlash(f.Name))
		rc, err := f.Open()
		if err != nil {
			return err
		}
		link, err := io.ReadAll(io.LimitReader(rc, 4096))
		rc.Close()
		if err != nil {
			return err
		}
		l := string(link)
		if filepath.IsAbs(l) || strings.Contains(l, `\`) || !inside(filepath.Join(filepath.Dir(dst), l)) || linkHops(path.Dir(path.Clean(f.Name)), l, links) {
			return fmt.Errorf("update: link in zip leads outside: %q -> %q", f.Name, l)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.Symlink(l, dst); err != nil {
			return err
		}
	}
	return nil
}

// linkHops reports whether a link in folder dir with target l goes
// through another link of the zip on its way, other than as its last
// step.
func linkHops(dir, l string, links map[string]bool) bool {
	cur := dir
	parts := strings.Split(l, "/")
	for i, c := range parts {
		switch c {
		case "", ".":
			continue
		case "..":
			if links[cur] {
				return true
			}
			cur = path.Dir(cur)
		default:
			cur = path.Join(cur, c)
			if links[cur] && i < len(parts)-1 {
				return true
			}
		}
	}
	return false
}

// Relaunch starts the program again with the same arguments. Call it
// after Apply, then let the program exit.
func (p *Pending) Relaunch() error {
	exe := p.target
	if p.kind == AppZip {
		exe = filepath.Join(p.target, "Contents", "MacOS", filepath.Base(os.Args[0]))
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Start()
}

// Cleanup removes what an earlier update left behind: on Windows, the
// old executable. Call it when the program starts.
func Cleanup() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	os.Remove(exe + ".old")
}
