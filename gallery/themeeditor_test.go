// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Poseidoncode/fish/fish"
)

// fingerprint describes everything the theme editor can change.
func fingerprint(th *fish.Theme) string {
	var sizes []string
	for _, t := range th.Type {
		sizes = append(sizes, fmt.Sprintf("%.3f", float32(t.Size)))
	}
	return fmt.Sprintf("%v|%v|%v|%v|%s", th.Dark(), th.Scheme, th.Radius, th.Density, strings.Join(sizes, ","))
}

var editorCases = []ThemeSettings{
	DefaultThemeSettings,
	{Dark: true, HighContrast: true, Accent: "Emerald", Radius: 14, Scale: 1.1, Compact: true},
	{Accent: "", Custom: fish.RGB(0x0ea5e9), Radius: 0, Scale: 0.9},
}

// TestThemeCodeCompiles builds the code the theme editor exports into a
// small program and checks that it makes the same theme as the editor.
func TestThemeCodeCompiles(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	// testdata is left out of ./... but can be built by path, and
	// inside the module the program can import fish.
	dir := filepath.Join("testdata", "themecode")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	var src strings.Builder
	src.WriteString("package main\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n\n\t\"github.com/Poseidoncode/fish/fish\"\n)\n\n")
	src.WriteString("func fingerprint(th *fish.Theme) string {\n\tvar sizes []string\n\tfor _, t := range th.Type {\n\t\tsizes = append(sizes, fmt.Sprintf(\"%.3f\", float32(t.Size)))\n\t}\n\treturn fmt.Sprintf(\"%v|%v|%v|%v|%s\", th.Dark(), th.Scheme, th.Radius, th.Density, strings.Join(sizes, \",\"))\n}\n\n")
	src.WriteString("func main() {\n")
	for i := range editorCases {
		fmt.Fprintf(&src, "\tfmt.Println(fingerprint(newTheme%d()))\n", i)
	}
	src.WriteString("}\n")
	for i, s := range editorCases {
		code := strings.Replace(s.Code(), "func newTheme()", fmt.Sprintf("func newTheme%d()", i), 1)
		src.WriteString("\n" + code)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(gobin, "run", "./"+filepath.ToSlash(dir)).CombinedOutput()
	if err != nil {
		t.Fatalf("exported code doesn't build: %v\n%s\n%s", err, out, src.String())
	}
	got := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(got) != len(editorCases) {
		t.Fatalf("got %d lines, want %d:\n%s", len(got), len(editorCases), out)
	}
	for i, s := range editorCases {
		if want := fingerprint(s.Theme()); got[i] != want {
			t.Errorf("case %d: exported theme differs\n got %s\nwant %s\ncode:\n%s", i, got[i], want, s.Code())
		}
	}
	// gofmt keeps the code ready to paste.
	if gofmt, err := exec.LookPath("gofmt"); err == nil {
		if out, err := exec.Command(gofmt, "-l", dir).CombinedOutput(); err != nil || len(out) > 0 {
			t.Errorf("exported code is not gofmt'ed: %s %v", out, err)
		}
	}
}

func TestThemeDefaultsMatchNewTheme(t *testing.T) {
	if got, want := fingerprint(DefaultThemeSettings.Theme()), fingerprint(fish.NewTheme()); got != want {
		t.Errorf("default settings differ from fish.NewTheme:\n got %s\nwant %s", got, want)
	}
}
