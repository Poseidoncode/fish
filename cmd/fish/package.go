// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

func init() {
	register(command{name: "package", args: "[flags] [directory]", short: "build installers: Windows setup and zip, macOS app, zip and dmg, Linux deb, tar.gz and AppImage; sign them and the update manifest", run: runPackage})
	register(command{name: "keygen", args: "[-o file]", short: "make the key pair that signs update manifests", run: runKeygen})
}

// allFormats are the formats fish package makes, per operating system.
var allFormats = map[string][]string{
	"windows": {"setup", "zip"},
	"darwin":  {"app", "dmg"},
	"linux":   {"deb", "tar", "appimage"},
}

// artifact is one file fish package made.
type artifact struct {
	path     string
	platform string     // such as "windows/amd64"
	kind     updateKind // how the updater installs it, if it can
}

func runPackage(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("package", "[flags] [directory]", "Build the program and its installers into dist/. Names, version and icon come\nfrom fish.json. Signing happens when its settings are in the environment\n(see docs/packaging.md); without them everything is made unsigned.", stderr)
	targets := fs.String("targets", runtime.GOOS+"/"+runtime.GOARCH, "comma-separated GOOS/GOARCH pairs, or \"all\"")
	formats := fs.String("formats", "", "comma-separated formats; default: all that fit each target (setup, zip, app, dmg, deb, tar, appimage)")
	out := fs.String("o", "dist", "output directory, relative to the project unless absolute")
	ver := fs.String("version", "", "the version; default: fish.json's")
	tags := fs.String("tags", "", "build tags")
	updateURL := fs.String("update-url", "", "write dist/update.json for this manifest URL, signed with -update-key; default: fish.json's updateURL")
	updateKey := fs.String("update-key", os.Getenv("FISH_UPDATE_KEY"), "the private key from fish keygen (default $FISH_UPDATE_KEY)")
	notes := fs.String("notes", "", "a Markdown file with release notes for the update manifest")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir := "."
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}
	cfg, err := loadConfig(dir)
	if err != nil {
		return fmt.Errorf("%w (fish package reads fish.json; fish new makes one)", err)
	}
	if *ver != "" {
		cfg.Version = strings.TrimPrefix(*ver, "v")
	}
	if err := cfg.check(); err != nil {
		return err
	}
	icon, err := projectIcon(dir, cfg, stderr)
	if err != nil {
		return err
	}
	bin := cfg.binaryName(dir)
	list := strings.Split(*targets, ",")
	if *targets == "all" {
		list = allTargets
	}
	want := map[string]bool{}
	for _, f := range strings.Split(*formats, ",") {
		if f = strings.TrimSpace(f); f != "" {
			want[f] = true
		}
	}
	use := func(goos, f string) bool {
		if len(want) > 0 {
			return want[f]
		}
		for _, x := range allFormats[goos] {
			if x == f {
				return true
			}
		}
		return false
	}
	dist := *out
	if !filepath.IsAbs(dist) {
		dist = filepath.Join(dir, dist)
	}
	if err := os.MkdirAll(dist, 0o755); err != nil {
		return err
	}
	p := &packager{cfg: cfg, dir: dir, dist: dist, bin: bin, icon: icon, tags: *tags, log: stderr, stdout: stdout}
	var darwin [][]byte
	var darwinArch []string
	for _, t := range list {
		goos, goarch, ok := strings.Cut(strings.TrimSpace(t), "/")
		if !ok {
			return fmt.Errorf("target %q is not GOOS/GOARCH", t)
		}
		env, why := buildEnv(goos, goarch)
		if why != "" {
			fmt.Fprintf(stdout, "skip  %s/%s: %s\n", goos, goarch, why)
			continue
		}
		exe, err := p.build(goos, goarch, env)
		if err != nil {
			return err
		}
		switch goos {
		case "windows":
			if err := p.windows(goarch, exe, use); err != nil {
				return err
			}
		case "linux":
			if err := p.linux(goarch, exe, use); err != nil {
				return err
			}
		case "darwin":
			darwin = append(darwin, exe)
			darwinArch = append(darwinArch, goarch)
		default:
			name := fmt.Sprintf("%s-%s-%s-%s", bin, cfg.Version, goos, goarch)
			if err := p.write(name, exe, 0o755, goos+"/"+goarch, ""); err != nil {
				return err
			}
		}
	}
	if len(darwin) > 0 {
		if err := p.mac(darwin, darwinArch, use); err != nil {
			return err
		}
	}
	if len(p.made) == 0 {
		return errors.New("nothing was made")
	}
	if err := p.sums(); err != nil {
		return err
	}
	manifestURL := cmpOr(*updateURL, cfg.UpdateURL)
	if manifestURL != "" {
		if *updateKey == "" {
			fmt.Fprintln(stdout, "skip  update.json: no -update-key or $FISH_UPDATE_KEY")
		} else if err := p.manifest(*updateKey, *notes); err != nil {
			return err
		}
	}
	for _, s := range p.unsigned {
		fmt.Fprintf(stdout, "note  %s is not signed: %s\n", s[0], s[1])
	}
	return nil
}

type packager struct {
	cfg      config
	dir      string
	dist     string
	bin      string
	icon     image.Image
	tags     string
	log      io.Writer
	stdout   io.Writer
	made     []artifact
	unsigned [][2]string
	icons    []iconImage // Windows icon sizes, made once
}

func projectIcon(dir string, c config, log io.Writer) (image.Image, error) {
	p := filepath.Join(dir, cmpOr(c.Icon, "icon.png"))
	img, err := loadIcon(p)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(log, "fish: no %s; using the default icon\n", p)
		return png.Decode(bytes.NewReader(defaultIcon()))
	}
	return img, err
}

// build compiles the program for one target into memory. Windows
// builds get the icon, version and manifest through a .syso file that
// exists only during the build.
func (p *packager) build(goos, goarch string, env []string) ([]byte, error) {
	if goos == "windows" {
		if p.icons == nil {
			p.icons = iconSet(p.icon, icoSizes)
		}
		syso, err := newWinResources(p.cfg, p.icons).syso(goarch)
		if err != nil {
			return nil, err
		}
		sp := filepath.Join(p.dir, "zz_fishpackage_windows_"+goarch+".syso")
		if err := os.WriteFile(sp, syso, 0o644); err != nil {
			return nil, err
		}
		defer os.Remove(sp)
	}
	tmp, err := os.CreateTemp("", "fish-bin-")
	if err != nil {
		return nil, err
	}
	tmp.Close()
	defer os.Remove(tmp.Name())
	ldflags := "-s -w -X main.version=" + p.cfg.Version
	if goos == "windows" {
		ldflags += " -H windowsgui"
	}
	a := []string{"build", "-trimpath", "-ldflags", ldflags, "-o", tmp.Name()}
	if p.tags != "" {
		a = append(a, "-tags", p.tags)
	}
	cmd := exec.Command("go", append(a, ".")...)
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = p.log, p.log
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("building for %s/%s failed", goos, goarch)
	}
	fmt.Fprintf(p.stdout, "built %s/%s\n", goos, goarch)
	return os.ReadFile(tmp.Name())
}

// write saves an artifact in dist.
func (p *packager) write(name string, data []byte, mode os.FileMode, platform string, kind updateKind) error {
	path := filepath.Join(p.dist, name)
	if err := os.WriteFile(path, data, mode); err != nil {
		return err
	}
	p.made = append(p.made, artifact{path: path, platform: platform, kind: kind})
	fmt.Fprintf(p.stdout, "made  %s\n", path)
	return nil
}

func (p *packager) windows(goarch string, exe []byte, use func(string, string) bool) error {
	base := fmt.Sprintf("%s-%s-windows-%s", p.bin, p.cfg.Version, goarch)
	plat := "windows/" + goarch
	// The program itself, signed: the updater installs this file.
	if err := p.write(base+".exe", exe, 0o755, plat, kindExecutable); err != nil {
		return err
	}
	exePath := filepath.Join(p.dist, base+".exe")
	signed, err := signWindows(p.cfg, exePath, p.log)
	if err != nil {
		return err
	}
	if !signed {
		p.unsigned = append(p.unsigned, [2]string{base + ".exe", "set FISH_WINDOWS_PFX to sign"})
	}
	exe, err = os.ReadFile(exePath)
	if err != nil {
		return err
	}
	files := []treeFile{{path: p.bin + ".exe", data: exe, mode: 0o755}}
	if use("windows", "zip") {
		var b bytes.Buffer
		if err := writeZip(&b, files, time.Now()); err != nil {
			return err
		}
		if err := p.write(base+".zip", b.Bytes(), 0o644, plat, ""); err != nil {
			return err
		}
	}
	if use("windows", "setup") {
		out := filepath.Join(p.dist, base+"-setup.exe")
		if err := makeSetup(p.cfg, p.bin, goarch, files, p.icons, out, p.log); err != nil {
			return err
		}
		p.made = append(p.made, artifact{path: out, platform: plat})
		fmt.Fprintf(p.stdout, "made  %s\n", out)
		if signed, err := signWindows(p.cfg, out, p.log); err != nil {
			return err
		} else if !signed {
			p.unsigned = append(p.unsigned, [2]string{base + "-setup.exe", "set FISH_WINDOWS_PFX to sign"})
		}
	}
	return nil
}

func (p *packager) linux(goarch string, exe []byte, use func(string, string) bool) error {
	plat := "linux/" + goarch
	if use("linux", "deb") {
		deb, err := makeDeb(p.cfg, p.bin, goarch, exe, p.icon)
		if err != nil {
			return err
		}
		if err := p.write(fmt.Sprintf("%s_%s_%s.deb", debName(p.bin), debVersion(p.cfg.Version), debArch[goarch]), deb, 0o644, plat, ""); err != nil {
			return err
		}
	}
	if use("linux", "tar") {
		var b bytes.Buffer
		root := fmt.Sprintf("%s-%s", p.bin, p.cfg.Version)
		tree := linuxTree(p.cfg, p.bin, exe, p.icon, root)
		if err := writeTar(&b, tree, false, time.Now()); err != nil {
			return err
		}
		if err := p.write(fmt.Sprintf("%s-%s-linux-%s.tar.gz", p.bin, p.cfg.Version, goarch), b.Bytes(), 0o644, plat, ""); err != nil {
			return err
		}
	}
	if use("linux", "appimage") {
		name := fmt.Sprintf("%s-%s-%s.AppImage", p.bin, p.cfg.Version, appImageArch[goarch])
		out := filepath.Join(p.dist, name)
		if err := makeAppImage(p.cfg, p.bin, goarch, exe, p.icon, out, p.log); err != nil {
			fmt.Fprintf(p.stdout, "skip  %s: %v\n", name, err)
		} else {
			p.made = append(p.made, artifact{path: out, platform: plat, kind: kindAppImage})
			fmt.Fprintf(p.stdout, "made  %s\n", out)
		}
	}
	return nil
}

func (p *packager) mac(exes [][]byte, arches []string, use func(string, string) bool) error {
	exe, label := exes[0], arches[0]
	if len(exes) > 1 {
		fat, err := fatMacho(exes...)
		if err != nil {
			return err
		}
		exe, label = fat, "universal"
	}
	plat := "darwin/" + label
	base := fmt.Sprintf("%s-%s-macos-%s", p.bin, p.cfg.Version, label)
	stage, err := os.MkdirTemp("", "fish-app-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	tree := appTree(p.cfg, p.bin, exe, p.icon)
	if err := writeTreeDir(stage, tree); err != nil {
		return err
	}
	app := filepath.Join(stage, p.cfg.Name+".app")
	signed, err := signMac(app, p.log)
	if err != nil {
		return err
	}
	if !signed {
		p.unsigned = append(p.unsigned, [2]string{p.cfg.Name + ".app", "set FISH_MACOS_IDENTITY (on a Mac) or FISH_MACOS_P12 (rcodesign) to sign"})
	}
	if use("darwin", "app") {
		// The zip of the bundle as signed: the updater installs it.
		files, err := readTree(stage)
		if err != nil {
			return err
		}
		var b bytes.Buffer
		if err := writeZip(&b, files, time.Now()); err != nil {
			return err
		}
		if err := p.write(base+".zip", b.Bytes(), 0o644, plat, kindAppZip); err != nil {
			return err
		}
	}
	if use("darwin", "dmg") {
		out := filepath.Join(p.dist, base+".dmg")
		if err := makeDMG(p.cfg.Name, app, out, p.log); err != nil {
			fmt.Fprintf(p.stdout, "skip  %s: %v\n", filepath.Base(out), err)
		} else {
			p.made = append(p.made, artifact{path: out, platform: plat})
			fmt.Fprintf(p.stdout, "made  %s\n", out)
		}
	}
	return nil
}

// readTree reads a folder back into files, keeping modes and links.
func readTree(root string) ([]treeFile, error) {
	var out []treeFile
	err := filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
		if err != nil || path == root || fi.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		f := treeFile{path: filepath.ToSlash(rel), mode: int64(fi.Mode().Perm())}
		if fi.Mode()&os.ModeSymlink != 0 {
			f.link, err = os.Readlink(path)
		} else {
			f.data, err = os.ReadFile(path)
		}
		out = append(out, f)
		return err
	})
	return out, err
}

// sums writes SHA256SUMS for everything made, in the format sha256sum
// -c reads.
func (p *packager) sums() error {
	var b strings.Builder
	sort.Slice(p.made, func(i, j int) bool { return p.made[i].path < p.made[j].path })
	for _, a := range p.made {
		h, _, err := hashFile(a.path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s  %s\n", h, filepath.Base(a.path))
	}
	path := filepath.Join(p.dist, "SHA256SUMS")
	fmt.Fprintf(p.stdout, "made  %s\n", path)
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), n, err
}

// manifest writes dist/update.json, signed with the key in keyPath.
func (p *packager) manifest(keyPath, notesPath string) error {
	key, err := readPrivateKey(keyPath)
	if err != nil {
		return err
	}
	m := updateManifest{Name: p.cfg.Name, ID: p.cfg.ID, Version: p.cfg.Version, Released: time.Now().UTC().Truncate(time.Second), Files: map[string]updateFile{}}
	if notesPath != "" {
		b, err := os.ReadFile(notesPath)
		if err != nil {
			return err
		}
		m.Notes = string(b)
	}
	for _, a := range p.made {
		if a.kind == "" {
			continue
		}
		h, n, err := hashFile(a.path)
		if err != nil {
			return err
		}
		m.Files[a.platform] = updateFile{URL: filepath.Base(a.path), SHA256: h, Size: n, Kind: a.kind}
	}
	if len(m.Files) == 0 {
		fmt.Fprintln(p.stdout, "skip  update.json: no file the updater can install (Windows .exe, AppImage or macOS .zip)")
		return nil
	}
	b, err := signManifest(m, key)
	if err != nil {
		return err
	}
	path := filepath.Join(p.dist, "update.json")
	fmt.Fprintf(p.stdout, "made  %s (key %s); upload it next to the files it names\n", path, keyID(key.Public().(ed25519.PublicKey)))
	return os.WriteFile(path, b, 0o644)
}

// The private key file holds the key's seed in base64 after a comment.
const keyHeader = "# fish update signing key. Keep it secret; anyone with it can sign updates.\n"

func readPrivateKey(path string) (ed25519.PrivateKey, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var line string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			line = l
			break
		}
	}
	seed, err := base64.StdEncoding.DecodeString(line)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("%s is not a key from fish keygen", path)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func runKeygen(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("keygen", "[-o file]", "Make an Ed25519 key pair for signing update manifests. The private key goes\nin a file that only you can read; build the public key into the program.", stderr)
	out := fs.String("o", "fish-update.key", "where to write the private key")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if _, err := os.Stat(*out); err == nil {
		return fmt.Errorf("%s exists; fish keygen does not overwrite keys", *out)
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return err
	}
	data := keyHeader + base64.StdEncoding.EncodeToString(priv.Seed()) + "\n"
	if err := os.WriteFile(*out, []byte(data), 0o600); err != nil {
		return err
	}
	pk := base64.StdEncoding.EncodeToString(pub)
	fmt.Fprintf(stdout, "Wrote the private key to %s. Keep it out of version control and back it up:\nwithout it, installed copies can't be updated.\n\nPublic key (key %s), for the program:\n\n\tconst updateKey = %q\n\n", *out, keyID(pub), pk)
	return nil
}
