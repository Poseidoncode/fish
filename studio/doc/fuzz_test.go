// SPDX-License-Identifier: Apache-2.0

package doc

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// FuzzParse feeds Parse edited screens: it must not panic, and a file it
// reads must write back as itself, gofmt'd, and read again the same.
func FuzzParse(f *testing.F) {
	if src, err := Generate(every()); err == nil {
		f.Add(src)
	}
	for _, name := range Starters {
		if s := Starter(name, "ui"); s != nil {
			if src, err := Generate(s); err == nil {
				f.Add(src)
			}
		}
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		s, err := Parse(src)
		if err != nil {
			return
		}
		if unusedImport(src) {
			return // Generate fixes imports on purpose
		}
		want, err := format.Source(src)
		if err != nil {
			t.Fatalf("Parse read a file gofmt refuses: %v", err)
		}
		got, err := Generate(s)
		if err != nil {
			t.Fatalf("Generate of a parsed screen: %v\n%s", err, src)
		}
		// Parse checks what it reads token by token (Studio puts a blank
		// line between declarations and may break a long line), so the
		// tokens, comments included, must be the same.
		if !slices.Equal(tokens(string(got)), tokens(string(want))) {
			t.Fatalf("written back differently:\n%s\n----\n%s", want, got)
		}
		s2, err := Parse(got)
		if err != nil {
			t.Fatalf("Parse of its own output: %v\n%s", err, got)
		}
		again, err := Generate(s2)
		if err != nil || !bytes.Equal(again, got) {
			t.Fatalf("second round differs (%v):\n%s\n----\n%s", err, got, again)
		}
	})
}

func unusedImport(src []byte) bool {
	f, err := parser.ParseFile(token.NewFileSet(), "", src, 0)
	if err != nil {
		return false
	}
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				used[id.Name] = true
			}
		}
		return true
	})
	imported := map[string]bool{}
	for _, im := range f.Imports {
		path, _ := strconv.Unquote(im.Path.Value)
		imported[path[strings.LastIndex(path, "/")+1:]] = true
		name := path[strings.LastIndex(path, "/")+1:]
		if im.Name != nil {
			name = im.Name.Name
		}
		if path == "" || strings.ContainsAny(path, " !\"#$%&'()*,:;<=>?[\\]^`{|}") || name != "_" && name != "." && !used[name] {
			return true
		}
	}
	// Generate adds the imports of packages it knows that the code uses.
	for name := range importPaths {
		if used[name] && !imported[name] {
			return true
		}
	}
	return false
}
