// SPDX-License-Identifier: Apache-2.0

package doccheck

import (
	"go/ast"
	"go/build"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// libraries are the folders of Fish's library packages, in every module,
// relative to the repository root.
var libraries = []string{
	"fish", "fish/files", "fish/fonts", "charts", "controls", "canvas", "dock", "i18n",
	"fishapp", "fishapp/update", "raster",
}

// examples are the names people use most; each needs an example
// function in its package's tests, such as ExampleButton or
// ExampleTheme_Override.
var examples = map[string][]string{
	"fish": {
		"Button", "TextField", "Switch", "SelectField", "DataTable", "TabBar",
		"Dialog", "Toaster", "Scaffold", "Form", "NumberInput", "SplitOf",
		"Theme_Override", "Value", "DateInput", "SearchBar", "Shortcuts",
	},
	"charts":         {"LineChart", "BarChart", "Threshold"},
	"controls":       {"GaugeOf", "IndicatorOf", "AlarmListOf", "TrendOf"},
	"i18n":           {"", "CLDRPlural"},
	"fishapp":        {"", "LaunchAtLogin"},
	"fishapp/update": {"Updater_Check"},
	"canvas":         {"ViewOf"},
	"dock":           {"WorkspaceOf"},
}

// parse reads a library folder's files as the Linux build sees them:
// the package's own files, or its tests.
func parse(t *testing.T, dir string, tests bool) (*token.FileSet, []*ast.File) {
	t.Helper()
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = "linux", "amd64", true
	abs := filepath.Join("..", "..", filepath.FromSlash(dir))
	ents, err := os.ReadDir(abs)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") != tests {
			continue
		}
		if ok, err := ctx.MatchFile(abs, name); err != nil || !ok {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(abs, name), nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	return fset, files
}

// documented reports whether every name of a const or var group has a
// comment: the group's own, or one on its line or on a line before it
// in the group, as in "Up, Down and Flat show an arrow".
func documented(v *doc.Value) bool {
	if strings.TrimSpace(v.Doc) != "" {
		return true
	}
	seen := false
	for _, s := range v.Decl.Specs {
		vs := s.(*ast.ValueSpec)
		seen = seen || vs.Doc != nil || vs.Comment != nil
		exported := false
		for _, n := range vs.Names {
			exported = exported || n.IsExported()
		}
		if exported && !seen {
			return false
		}
	}
	return true
}

func TestEveryNameDocumented(t *testing.T) {
	for _, dir := range libraries {
		{
			fset, files := parse(t, dir, false)
			d, err := doc.NewFromFiles(fset, files, "github.com/Poseidoncode/fish/"+dir)
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimSpace(d.Doc) == "" {
				t.Errorf("%s: package %s has no package comment", dir, d.Name)
			}
			miss := func(what string) { t.Errorf("%s: %s has no doc comment", dir, what) }
			for _, v := range append(d.Consts, d.Vars...) {
				if !documented(v) {
					miss(strings.Join(v.Names, ", "))
				}
			}
			for _, f := range d.Funcs {
				if strings.TrimSpace(f.Doc) == "" {
					miss(f.Name)
				}
			}
			for _, ty := range d.Types {
				if strings.TrimSpace(ty.Doc) == "" {
					miss(ty.Name)
				}
				for _, f := range append(ty.Funcs, ty.Methods...) {
					if strings.TrimSpace(f.Doc) == "" {
						miss(ty.Name + "." + f.Name)
					}
				}
				for _, v := range append(ty.Consts, ty.Vars...) {
					if !documented(v) {
						miss(strings.Join(v.Names, ", "))
					}
				}
			}
		}
	}
}

func TestCommonNamesHaveExamples(t *testing.T) {
	for dir, names := range examples {
		have := map[string]bool{}
		{
			_, files := parse(t, dir, true)
			for _, f := range files {
				for _, decl := range f.Decls {
					if fd, ok := decl.(*ast.FuncDecl); ok && fd.Recv == nil && strings.HasPrefix(fd.Name.Name, "Example") {
						name := strings.TrimPrefix(fd.Name.Name, "Example")
						name = strings.TrimPrefix(name, "_")
						// ExampleButton_second is another example of Button.
						if i := strings.LastIndex(name, "_"); i >= 0 && name[i+1:] != "" && name[i+1] >= 'a' && name[i+1] <= 'z' {
							name = name[:i]
						}
						have[name] = true
					}
				}
			}
		}
		for _, n := range names {
			if !have[n] {
				what := "Example" + n
				if n != "" && !strings.Contains(n, "_") {
					what = "Example" + n
				}
				t.Errorf("%s: no %s", dir, what)
			}
		}
	}
}
