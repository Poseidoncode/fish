// SPDX-License-Identifier: Apache-2.0

package depcheck

import (
	"bufio"
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

const module = "github.com/Poseidoncode/fish"

// rule says what a library package may import besides the standard
// library.
type rule struct {
	// external lists import path prefixes of other modules.
	external []string
	// local lists Fish packages, relative to the module root.
	local []string
}

var (
	loaves     = []string{"github.com/Poseidoncode/loaves"}
	loavesAndX = []string{"github.com/Poseidoncode/loaves", "golang.org/x"}
)

// rules covers every library package. A new package needs a rule here;
// the test fails until it has one, so the rules are decided, not drifted
// into.
var rules = map[string]rule{
	// internal/touchsel draws the handles of a finger's selection.
	"internal/touchsel": {external: loaves},
	"fish":              {external: append(loavesAndX, "github.com/yuin/goldmark"), local: []string{"fish/fonts", "internal/touchsel"}},
	"fish/files":        {external: loaves},
	"fish/fonts":        {external: loavesAndX},
	"charts":            {external: loavesAndX, local: []string{"fish", "fish/fonts"}},
	// controls stays in the root module (ADR-003, amended in v1.3), so it
	// must not need the charts module; charts is allowed for later.
	"controls": {external: loaves, local: []string{"fish", "charts"}},
	// canvas is Experimental (docs/rfc/creative-tools.md) and needs only
	// the theme.
	"canvas":  {external: loaves, local: []string{"fish"}},
	"dock":    {external: loaves, local: []string{"fish"}},
	"gallery": {external: loavesAndX, local: []string{"fish", "fish/files", "fish/fonts", "charts", "i18n"}},
	// i18n is Experimental (docs/rfc/i18n.md): PO files and plural rules
	// need only the standard library, and fish.Strings comes from fish.
	"i18n": {local: []string{"fish"}},
	// data is Experimental (M9): data grids, background sorting and
	// filtering, live series for charts, export.
	"data": {external: loaves, local: []string{"fish", "charts", "internal/pdf"}},
	// printing is Experimental (M11): pages drawn with Fish, previewed in
	// a window, written as PDF and sent to the system's printers.
	"printing": {external: loaves, local: []string{"fish", "internal/pdf"}},
	// richedit is Experimental (M11): a rich text editor.
	// richedit moves over grapheme clusters with the segmenter Loaves
	// itself uses, so it adds no module.
	"richedit":     {external: append(loavesAndX, "github.com/Poseidoncode/typesetting/segmenter"), local: []string{"fish", "fish/fonts", "internal/touchsel"}},
	"internal/pdf": {},
	// fishtest is Experimental (M8): it drives windows in tests through
	// Gio's input router and draws screenshots with Gio's headless GPU.
	"fishtest":          {external: loaves, local: []string{"fish"}},
	"internal/depcheck": {},
	"internal/doccheck": {},
	// edgecheck holds only a test: the Experimental widgets laid out
	// with odd data at odd sizes.
	"internal/edgecheck": {external: loaves, local: []string{"fish", "canvas", "charts", "controls", "data", "dock", "printing", "richedit"}},
}

// leaves are trees of programs, examples and benchmarks. They may import
// any Fish package, and no package outside their own program may import
// them: examples/dashboard may import examples/dashboard/dash.
var leaves = []string{"cmd", "examples", "bench"}

// forbiddenStd are standard packages that tie a library to one operating
// system. Platform differences belong to Gio; fish/files is the one
// documented exception and goes through github.com/Poseidoncode/loaves/x/explorer.
var forbiddenStd = []string{"syscall", "unsafe", "C", "golang.org/x/sys"}

func isLeaf(rel string) bool {
	for _, l := range leaves {
		if rel == l || strings.HasPrefix(rel, l+"/") {
			return true
		}
	}
	return false
}

// program returns the program a leaf package belongs to: the first two
// elements of its path, such as examples/dashboard.
func program(rel string) string {
	parts := strings.SplitN(rel, "/", 3)
	return strings.Join(parts[:min(2, len(parts))], "/")
}

func hasPrefix(path string, prefixes []string) bool {
	for _, p := range prefixes {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

func isStd(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

func TestImportRules(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go command")
	}
	// Every OS and architecture shows the same imports for build tags
	// that differ, so list the union over the platforms Fish supports.
	imports := map[string]map[string]bool{}
	for _, target := range [][2]string{
		{"linux", "amd64"}, {"windows", "amd64"}, {"darwin", "arm64"},
		{"js", "wasm"}, {"android", "arm64"}, {"ios", "arm64"},
	} {
		// Only this module's packages and the charts module's (ADR-003):
		// in a workspace (go.work), the pattern also matches other modules
		// nested in this one, such as raster, which keep their own rules
		// (ADR-007).
		cmd := exec.Command("go", "list", "-e", "-f", "{{if .Module}}{{if or (eq .Module.Path \""+module+"\") (eq .Module.Path \""+module+"/charts\")}}{{.ImportPath}} {{join .Imports \" \"}}{{end}}{{end}}", module+"/...")
		cmd.Env = append(cmd.Environ(), "GOOS="+target[0], "GOARCH="+target[1], "CGO_ENABLED=1")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list for %s/%s: %v\n%s", target[0], target[1], err, stderr.Bytes())
		}
		sc := bufio.NewScanner(bytes.NewReader(out))
		for sc.Scan() {
			f := strings.Fields(sc.Text())
			if len(f) == 0 {
				continue
			}
			pkg := f[0]
			if imports[pkg] == nil {
				imports[pkg] = map[string]bool{}
			}
			for _, imp := range f[1:] {
				imports[pkg][imp] = true
			}
		}
	}
	if len(imports) == 0 {
		t.Fatal("go list found no packages")
	}
	for pkg, imps := range imports {
		rel := strings.TrimPrefix(strings.TrimPrefix(pkg, module), "/")
		if rel == "" {
			rel = "."
		}
		leaf := isLeaf(rel)
		r, ok := rules[rel]
		if !leaf && !ok {
			t.Errorf("%s has no import rule; add one to rules in this file and to ADR-001", rel)
			continue
		}
		for imp := range imps {
			if strings.HasPrefix(imp, module+"/") || imp == module {
				irel := strings.TrimPrefix(strings.TrimPrefix(imp, module), "/")
				if isLeaf(irel) && !(leaf && program(rel) == program(irel)) {
					t.Errorf("%s imports %s; programs, examples and benchmarks must not be imported", rel, irel)
					continue
				}
				if leaf {
					continue
				}
				if !hasPrefix(irel, r.local) {
					t.Errorf("%s must not import %s", rel, irel)
				}
				continue
			}
			if leaf {
				continue
			}
			if hasPrefix(imp, forbiddenStd) {
				t.Errorf("%s imports %s, which is tied to one operating system", rel, imp)
				continue
			}
			if isStd(imp) {
				continue
			}
			if !hasPrefix(imp, r.external) {
				t.Errorf("%s must not import %s", rel, imp)
			}
		}
	}
}
