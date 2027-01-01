// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"flag"
	"go/parser"
	"go/token"
	"image/png"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var updateGolden = flag.Bool("update", false, "copy the templates' new screenshots into testdata/golden")

// repoRoot is the Fish checkout this command lives in.
func repoRoot(t *testing.T) string {
	abs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// TestTemplates makes a project from each template with "fish new",
// using this checkout of Fish, then vets, builds and tests it. The
// projects' screenshot tests compare against testdata/golden, so a
// template that changes its look fails here; after an intended change,
// run with -update.
//
// With $FISH_LOAVES set, the projects use that Loaves.
func TestTemplates(t *testing.T) {
	if testing.Short() {
		t.Skip("builds three projects")
	}
	root := repoRoot(t)
	for name := range templates {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), name+"-app")
			var out, errb bytes.Buffer
			if err := runMain([]string{"new", "-template", name, "-fish", root, dir}, &out, &errb); err != nil {
				t.Fatalf("fish new: %v\n%s", err, errb.Bytes())
			}
			for _, f := range []string{"main.go", "go.mod", "go.sum", "fish.json", "icon.png", "README.md", ".gitignore", ".github/workflows/ci.yml", ".github/workflows/release.yml", "internal/ui/ui.go", "internal/ui/screens_test.go", "internal/ui/i18n.go", "locales/locales.go", "locales/ja.po", "locales/ar.po", "locales/messages.pot"} {
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					t.Errorf("missing %s", f)
				}
			}
			// ar is the window in Arabic, right to left. It is drawn with a
			// font of the system, so its screenshot is kept per operating
			// system; where none is recorded the project records its own.
			arRecorded := true
			for _, shade := range []string{"light", "dark", "ar"} {
				src := goldenPath(name, shade)
				if *updateGolden {
					continue
				}
				b, err := os.ReadFile(src)
				if err != nil && shade == "ar" && os.IsNotExist(err) {
					arRecorded = false
					continue
				}
				if err != nil {
					t.Fatalf("golden screenshot: %v (run with -update)", err)
				}
				dst := filepath.Join(dir, "internal", "ui", "testdata", "screen-"+shade+".png")
				os.MkdirAll(filepath.Dir(dst), 0o755)
				if err := os.WriteFile(dst, b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if out, err := exec.Command("gofmt", "-l", dir).CombinedOutput(); err != nil || len(out) > 0 {
				t.Errorf("generated files are not gofmt'ed: %s %v", out, err)
			}
			goCmd(t, dir, "vet", "./...")
			goCmd(t, dir, "build", "-o", filepath.Join(t.TempDir(), "app"+exe()), ".")
			test := goCmd(t, dir, "test", "-count=1", "-v", "./...")
			if strings.Contains(test, "--- SKIP: TestScreens") {
				t.Log("the screenshot test was skipped: no headless GPU")
			}
			recorded := test
			if !arRecorded {
				// Expected: no Arabic screenshot is kept for this system.
				recorded = strings.ReplaceAll(recorded, filepath.FromSlash("recorded testdata/screen-ar.png"), "")
			}
			if strings.Contains(recorded, "recorded testdata") && !*updateGolden {
				t.Errorf("the project recorded new screenshots instead of comparing")
			}
			if *updateGolden {
				for _, shade := range []string{"light", "dark", "ar"} {
					b, err := os.ReadFile(filepath.Join(dir, "internal", "ui", "testdata", "screen-"+shade+".png"))
					if err != nil {
						t.Fatal(err)
					}
					dst := goldenPath(name, shade)
					os.MkdirAll(filepath.Dir(dst), 0o755)
					if err := os.WriteFile(dst, b, 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
}

// goldenPath is where a template's screenshot is kept. The Arabic one uses
// a font of the system, which differs from one system to the next.
func goldenPath(template, shade string) string {
	if shade == "ar" {
		return filepath.Join("testdata", "golden", runtime.GOOS, template+"-ar.png")
	}
	return filepath.Join("testdata", "golden", template+"-"+shade+".png")
}

// goCmd runs the go command in dir outside any workspace, with Mesa's
// software renderer allowed to draw without a display.
func goCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "EGL_PLATFORM=surfaceless")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

func exe() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func TestNewRefusesBadInput(t *testing.T) {
	var out, errb bytes.Buffer
	dir := t.TempDir()
	if err := runMain([]string{"new", "-tidy=false", "-template", "nope", filepath.Join(dir, "a")}, &out, &errb); err == nil {
		t.Error("an unknown template was accepted")
	}
	if err := runMain([]string{"new", "-tidy=false", filepath.Join(dir, "9lives")}, &out, &errb); err == nil {
		t.Error("a name starting with a digit was accepted")
	}
	if err := runMain([]string{"new", "-tidy=false", filepath.Join(dir, "tool")}, &out, &errb); err == nil {
		t.Error("a name the go command reserves was accepted")
	}
	full := filepath.Join(dir, "full")
	os.MkdirAll(full, 0o755)
	os.WriteFile(filepath.Join(full, "x"), nil, 0o644)
	if err := runMain([]string{"new", "-tidy=false", full}, &out, &errb); err == nil {
		t.Error("a directory with files in it was accepted")
	}
}

func TestNewWithoutCheckoutRequiresRelease(t *testing.T) {
	var out, errb bytes.Buffer
	dir := filepath.Join(t.TempDir(), "plant-monitor")
	if err := runMain([]string{"new", "-tidy=false", "-loaves", "github.com/Poseidoncode/loaves@v0.1.0", dir}, &out, &errb); err != nil {
		t.Fatal(err)
	}
	mod, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	for _, want := range []string{"module plant-monitor\n", "\tgithub.com/Poseidoncode/fish " + fishVersion + "\n", "\tgithub.com/Poseidoncode/fish/fishapp " + fishappVersion + "\n", "replace github.com/Poseidoncode/loaves => github.com/Poseidoncode/loaves v0.1.0"} {
		if !strings.Contains(string(mod), want) {
			t.Errorf("go.mod lacks %q:\n%s", want, mod)
		}
	}
	cfg, err := loadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "Plant Monitor" || cfg.ID != "com.example.plantmonitor" || cfg.Version != "0.1.0" {
		t.Errorf("fish.json = %+v", cfg)
	}
	main, _ := os.ReadFile(filepath.Join(dir, "main.go"))
	if !strings.Contains(string(main), `"plant-monitor/internal/ui"`) || !strings.Contains(string(main), `appName = "Plant Monitor"`) {
		t.Errorf("main.go was not filled in:\n%s", main)
	}
}

func TestOutName(t *testing.T) {
	for in, want := range map[string]string{
		"main.go.tmpl":                "main.go",
		"dot-gitignore.tmpl":          ".gitignore",
		"dot-github/workflows/ci.yml": ".github/workflows/ci.yml",
		"internal/ui/dot-keep":        "internal/ui/.keep",
		"internal/ui/ui.go.tmpl":      "internal/ui/ui.go",
	} {
		if got := outName(in); got != want {
			t.Errorf("outName(%q) = %q, want %q", in, got, want)
		}
	}
	if titleOf("plant-monitor_v2") != "Plant Monitor V2" {
		t.Errorf("titleOf = %q", titleOf("plant-monitor_v2"))
	}
}

func TestDefaultIcon(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(defaultIcon()))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 1024 || b.Dy() != 1024 {
		t.Fatalf("size %v", b)
	}
	if _, _, _, a := img.At(2, 2).RGBA(); a != 0 {
		t.Error("the corner is not transparent")
	}
	if r, g, b, _ := img.At(450, 512).RGBA(); r>>8 < 240 || g>>8 < 240 || b>>8 < 240 {
		t.Error("the fish's body is not white")
	}
	if r, _, b, _ := img.At(200, 200).RGBA(); b>>8 < 200 || r>>8 > 100 {
		t.Error("the background is not blue")
	}
}

func TestBuildEnv(t *testing.T) {
	if env, why := buildEnv("windows", "arm64"); why != "" || !contains(env, "CGO_ENABLED=0") {
		t.Errorf("windows: %v %q", env, why)
	}
	if runtime.GOOS != "darwin" {
		if _, why := buildEnv("darwin", "arm64"); why == "" {
			t.Error("darwin was allowed without a Mac")
		}
	}
	other := "arm64"
	if runtime.GOARCH == "arm64" {
		other = "amd64"
	}
	t.Setenv("CC_linux_"+other, "")
	if runtime.GOOS == "linux" && crossCC("linux", other) == "" {
		if env, why := buildEnv("linux", other); why != "" || !contains(env, "CGO_ENABLED=0") {
			t.Errorf("Loaves should cross-build Linux without cgo: %v %q", env, why)
		}
	}
}

func TestBuildWindows(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a project")
	}
	dir := filepath.Join(t.TempDir(), "toolbox")
	var out, errb bytes.Buffer
	if err := runMain([]string{"new", "-template", "settings", "-fish", repoRoot(t), dir}, &out, &errb); err != nil {
		t.Fatalf("fish new: %v\n%s", err, errb.Bytes())
	}
	t.Setenv("GOWORK", "off")
	out.Reset()
	if err := runMain([]string{"build", "-targets", "windows/amd64", "-version", "1.2.3", dir}, &out, &errb); err != nil {
		t.Fatalf("fish build: %v\n%s\n%s", err, out.Bytes(), errb.Bytes())
	}
	bin := filepath.Join(dir, "dist", "toolbox-windows-amd64.exe")
	b, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("MZ")) {
		t.Error("not a Windows executable")
	}
	if !bytes.Contains(b, []byte("1.2.3")) {
		t.Error("the version was not set")
	}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if err := runMain([]string{"help"}, &out, &errb); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"new", "run", "build", "doctor", "version"} {
		if !strings.Contains(out.String(), "fish "+c) {
			t.Errorf("usage lacks %s:\n%s", c, out.String())
		}
	}
	if err := runMain([]string{"frobnicate"}, &out, &errb); err == nil {
		t.Error("an unknown command was accepted")
	}
}

// TestNewQuotesTitle checks that a title with quotes, backslashes and
// other characters makes Go files that parse and a fish.json that reads
// back, and that a refused identifier leaves nothing behind.
func TestNewQuotesTitle(t *testing.T) {
	title := `He said "hi" ` + "`x`" + ` \ 中文 <b>&`
	for _, tmpl := range []string{"monitor", "table", "settings"} {
		dir := filepath.Join(t.TempDir(), "demo")
		if err := runNew([]string{"-tidy=false", "-template", tmpl, "-title", title, dir}, io.Discard, io.Discard); err != nil {
			t.Fatalf("%s: %v", tmpl, err)
		}
		c, err := loadConfig(dir)
		if err != nil || c.Name != title {
			t.Errorf("%s: fish.json name %q, %v", tmpl, c.Name, err)
		}
		filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && strings.HasSuffix(p, ".go") {
				if _, err := parser.ParseFile(token.NewFileSet(), p, nil, 0); err != nil {
					t.Errorf("%s: %v", tmpl, err)
				}
			}
			return nil
		})
	}
	dir := filepath.Join(t.TempDir(), "demo")
	if err := runNew([]string{"-tidy=false", "-id", "com.example.My App", dir}, io.Discard, io.Discard); err == nil {
		t.Error("an identifier with a space was taken")
	}
	if err := runNew([]string{"-tidy=false", "-title", "two\nlines", dir}, io.Discard, io.Discard); err == nil {
		t.Error("a title with a line break was taken")
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("a refused project left its directory behind")
	}
}
