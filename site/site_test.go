// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	by := pageBySource()
	for _, c := range []struct{ src, dest, addr, asset string }{
		{"docs/quickstart.md", "i18n.md", "i18n.html", ""},
		{"docs/quickstart.md", "cookbook/README.md#recipes", "cookbook.html#recipes", ""},
		{"README.md", "docs/screenshots/forms-light.png", "../assets/img/docs-screenshots-forms-light.png", "docs/screenshots/forms-light.png"},
		{"docs/i18n.md", "../i18n/bundle.go", repoURL + "/blob/main/i18n/bundle.go", ""},
		{"docs/tutorial.md", "../examples/docs/tutorial", repoURL + "/tree/main/examples/docs/tutorial", ""},
		{"README.md", "https://gioui.org", "https://gioui.org", ""},
		{"README.md", "#install", "#install", ""},
	} {
		addr, asset := resolve(c.src, c.dest, by)
		if addr != c.addr || asset != c.asset {
			t.Errorf("resolve(%q, %q) = %q, %q; want %q, %q", c.src, c.dest, addr, asset, c.addr, c.asset)
		}
	}
}

func TestTrimmed(t *testing.T) {
	got := trimmed("x := 1   // one\n\n\treturn f(\"a // b\") /* c */\n/* block\nstill */\ny := `//`\n")
	want := []string{"x := 1", "f(\"a // b\")", "y := `//`"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("trimmed = %q, want %q", got, want)
	}
	if m, _ := excerptOf([]string{"a", "c"}, []string{"a", "b", "c"}); m != "" {
		t.Errorf("a, c is an excerpt of a, b, c; missing %q", m)
	}
	if m, _ := excerptOf([]string{"c", "a"}, []string{"a", "b", "c"}); m != "a" {
		t.Errorf("c, a is not in order; missing %q, want a", m)
	}
}

func TestSamples(t *testing.T) {
	md := "Text\n\n```go\nx := 1\n```\n\n```sh\ngo run .\n```\n\n   ```go\n   package main\n   ```\n"
	s := samples("a.md", []byte(md))
	if len(s) != 2 || s[0].Code != "x := 1\n" || s[0].Line != 3 || !isProgram(s[1].Code) {
		t.Fatalf("samples = %+v", s)
	}
}

func TestParseBench(t *testing.T) {
	data := `# Fish v1.0, Gio stock
pkg: github.com/Poseidoncode/fish/bench
cpu: Some CPU
BenchmarkA-4   	 100	  2000000 ns/op	  10 B/op	 1 allocs/op
BenchmarkA-4   	 100	  1000000 ns/op	  10 B/op	 1 allocs/op
BenchmarkA-4   	 100	  3000000 ns/op	  10 B/op	 1 allocs/op
BenchmarkB/n=1-4 	 50	  1500 ns/op	  2.5 ms/frame
`
	f := parseBench("v1.0-stock", []byte(data))
	if len(f.Results) != 2 || f.Results[0].Name != "BenchmarkA" || f.Results[0].Metrics["ns/op"] != 2e6 {
		t.Fatalf("results = %+v", f.Results)
	}
	if f.Results[1].Name != "BenchmarkB/n=1" || f.Results[1].Metrics["ms/frame"] != 2.5 {
		t.Errorf("second = %+v", f.Results[1])
	}
	if got := formatMetric(2e6, "ns/op"); got != "2.00 ms" {
		t.Errorf("formatMetric = %q", got)
	}
	if !newer("v1.12-x", "v1.10-y") || !newer("v1.10-y", "v1.7-z") || newer("v0.4-a", "v1.0-b") {
		t.Error("version order is wrong")
	}
	gpu := parseBench("v2.0-canvas", []byte("# gpu: NVIDIA GeForce RTX 3060\nBenchmarkX-8 10 100 ns/op\n"))
	soft := parseBench("v2.0-canvas", []byte("# llvmpipe\n# gpu: llvmpipe (LLVM 15)\nBenchmarkX-8 10 100 ns/op\n"))
	if !gpu.Real || soft.Real {
		t.Errorf("real GPU: %v for a GeForce, %v for llvmpipe", gpu.Real, soft.Real)
	}
}

// TestBuild builds the site, without the gallery, and follows every
// link inside it.
func TestBuild(t *testing.T) {
	out := t.TempDir()
	if err := buildSite("..", out, false, nil); err != nil {
		t.Fatal(err)
	}
	ref := regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	id := regexp.MustCompile(`id="([^"]+)"`)
	ids := map[string]map[string]bool{}
	var files []string
	filepath.Walk(out, func(p string, info os.FileInfo, err error) error {
		if err == nil && strings.HasSuffix(p, ".html") {
			files = append(files, p)
			b, _ := os.ReadFile(p)
			ids[p] = map[string]bool{}
			for _, m := range id.FindAllStringSubmatch(string(b), -1) {
				ids[p][m[1]] = true
			}
		}
		return nil
	})
	if len(files) < 2*len(pages) {
		t.Fatalf("%d pages written, want at least %d", len(files), 2*len(pages))
	}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		for _, m := range ref.FindAllStringSubmatch(string(b), -1) {
			l := strings.ReplaceAll(m[1], "&amp;", "&")
			if strings.Contains(l, "://") || strings.HasPrefix(l, "mailto:") {
				continue
			}
			p, frag, _ := strings.Cut(l, "#")
			target := f
			if p != "" {
				target = filepath.Join(filepath.Dir(f), filepath.FromSlash(p))
			}
			if strings.HasPrefix(p, "../gallery/") {
				continue // built only with -gallery
			}
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s links to %s, which was not written", f[len(out):], l)
				continue
			}
			if frag != "" && strings.HasSuffix(target, ".html") && !ids[target][frag] {
				t.Errorf("%s links to %s, which has no id %q", f[len(out):], target[len(out):], frag)
			}
		}
	}
	zh, _ := os.ReadFile(filepath.Join(out, "zh-TW", "cookbook-alarms.html"))
	if !strings.Contains(string(zh), frame["zh-TW"]["untranslated"]) {
		t.Error("a page without Chinese text has no note on the Chinese side")
	}
}

// TestCatalog checks the repository's catalog and its pages, and that
// bad entries are refused.
func TestCatalog(t *testing.T) {
	if err := checkCatalog(".."); err != nil {
		t.Fatal(err)
	}
	bad := map[string]string{
		"unsorted":    `{"components":[{"name":"B","module":"example.com/b","summary":"s","category":"Tools","license":"MIT","maintainer":"m","repo":"https://example.com/b","platforms":["linux"],"status":"stable","checks":{"tests":true}},{"name":"A","module":"example.com/a","summary":"s","category":"Tools","license":"MIT","maintainer":"m","repo":"https://example.com/a","platforms":["linux"],"status":"stable","checks":{"tests":true}}]}`,
		"licence":     `{"components":[{"name":"A","module":"example.com/a","summary":"s","category":"Tools","license":"GPL-3.0","maintainer":"m","repo":"https://example.com/a","platforms":["linux"],"status":"stable","checks":{"tests":true}}]}`,
		"no tests":    `{"components":[{"name":"A","module":"example.com/a","summary":"s","category":"Tools","license":"MIT","maintainer":"m","repo":"https://example.com/a","platforms":["linux"],"status":"stable","checks":{"tests":false}}]}`,
		"http":        `{"components":[{"name":"A","module":"example.com/a","summary":"s","category":"Tools","license":"MIT","maintainer":"m","repo":"http://example.com/a","platforms":["linux"],"status":"stable","checks":{"tests":true}}]}`,
		"platform":    `{"components":[{"name":"A","module":"example.com/a","summary":"s","category":"Tools","license":"MIT","maintainer":"m","repo":"https://example.com/a","platforms":["amiga"],"status":"stable","checks":{"tests":true}}]}`,
		"module path": `{"components":[{"name":"A","module":"not a path","summary":"s","category":"Tools","license":"MIT","maintainer":"m","repo":"https://example.com/a","platforms":["linux"],"status":"stable","checks":{"tests":true}}]}`,
		"unknown key": `{"components":[{"name":"A","module":"example.com/a","summary":"s","category":"Tools","license":"MIT","maintainer":"m","repo":"https://example.com/a","platforms":["linux"],"status":"stable","checks":{"tests":true},"stars":5}]}`,
	}
	for name, js := range bad {
		dir := t.TempDir()
		os.MkdirAll(filepath.Join(dir, "catalog"), 0o755)
		os.WriteFile(filepath.Join(dir, "catalog", "components.json"), []byte(js), 0o644)
		if _, err := loadCatalog(dir); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
