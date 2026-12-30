// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/printer"
	"go/token"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// libraries are the packages of the API reference, the same as the
// ones the documentation check covers.
var libraries = []string{
	"fish", "fish/files", "fish/fonts", "charts", "controls", "canvas", "dock", "i18n",
	"fishapp", "fishapp/update", "raster",
}

const modulePath = "github.com/Poseidoncode/fish/"

// apiFile is the page of a package in the API reference.
func apiFile(dir string) string { return "api-" + strings.ReplaceAll(dir, "/", "-") + ".html" }

// apiPackage is a parsed package of the reference.
type apiPackage struct {
	Dir      string
	Doc      *doc.Package
	fset     *token.FileSet
	comments []*ast.CommentGroup
}

// loadAPI parses a library folder as the Linux build sees it, with its
// tests for the examples.
func loadAPI(root, dir string) (*apiPackage, error) {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = "linux", "amd64", true
	abs := filepath.Join(root, filepath.FromSlash(dir))
	ents, err := os.ReadDir(abs)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	var comments []*ast.CommentGroup
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		if ok, err := ctx.MatchFile(abs, name); err != nil || !ok {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(abs, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		// External tests (package x_test) hold most examples.
		files = append(files, f)
		comments = append(comments, f.Comments...)
	}
	p, err := doc.NewFromFiles(fset, files, modulePath+dir)
	if err != nil {
		return nil, err
	}
	return &apiPackage{Dir: dir, Doc: p, fset: fset, comments: comments}, nil
}

// html turns a doc comment into HTML, linking names in brackets.
func (a *apiPackage) html(text string) string {
	pr := a.Doc.Printer()
	pr.HeadingLevel = 4
	pr.DocLinkURL = func(l *comment.DocLink) string {
		name := l.Name
		if l.Recv != "" {
			name = l.Recv + "." + l.Name
		}
		if l.ImportPath == "" || l.ImportPath == a.Doc.ImportPath {
			return "#" + name
		}
		if dir, ok := strings.CutPrefix(l.ImportPath, modulePath); ok {
			for _, lib := range libraries {
				if lib == dir {
					return apiFile(dir) + "#" + name
				}
			}
		}
		u := "https://pkg.go.dev/" + l.ImportPath
		if name != "" {
			u += "#" + name
		}
		return u
	}
	return string(pr.HTML(a.Doc.Parser().Parse(text)))
}

// code prints a declaration or an example's body.
func (a *apiPackage) code(n ast.Node, comments []*ast.CommentGroup) string {
	if comments == nil {
		comments = a.comments
	}
	if fd, ok := n.(*ast.FuncDecl); ok {
		c := *fd
		c.Body = nil
		c.Doc = nil
		n = &c
	}
	var buf bytes.Buffer
	cfg := printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 4}
	cfg.Fprint(&buf, a.fset, &printer.CommentedNode{Node: n, Comments: comments})
	s := buf.String()
	if _, ok := n.(*ast.BlockStmt); ok {
		// An example's body: drop the braces and one level of indent.
		s = strings.TrimSuffix(strings.TrimPrefix(s, "{\n"), "}")
		var lines []string
		for _, l := range strings.Split(s, "\n") {
			lines = append(lines, strings.TrimPrefix(l, "\t"))
		}
		s = strings.TrimRight(strings.Join(lines, "\n"), "\n")
	}
	return s
}

func (a *apiPackage) examples(w *bytes.Buffer, exs []*doc.Example) {
	for _, ex := range exs {
		label := "Example"
		if ex.Suffix != "" {
			label += " (" + ex.Suffix + ")"
		}
		fmt.Fprintf(w, "<details><summary>%s</summary>\n", label)
		if ex.Doc != "" {
			w.WriteString(a.html(ex.Doc))
		}
		fmt.Fprintf(w, "<pre><code class=\"language-go\">%s</code></pre>\n", html.EscapeString(a.code(ex.Code, ex.Comments)))
		if ex.Output != "" {
			fmt.Fprintf(w, "<p>Output:</p><pre><code>%s</code></pre>\n", html.EscapeString(ex.Output))
		}
		w.WriteString("</details>\n")
	}
}

func (a *apiPackage) values(w *bytes.Buffer, vs []*doc.Value) {
	for _, v := range vs {
		w.WriteString(`<div class="decl">`)
		for _, n := range v.Names {
			fmt.Fprintf(w, `<a id="%s"></a>`, n)
		}
		fmt.Fprintf(w, "<pre><code class=\"language-go\">%s</code></pre>\n", html.EscapeString(a.code(v.Decl, nil)))
		w.WriteString(a.html(v.Doc))
		w.WriteString("</div>\n")
	}
}

func (a *apiPackage) funcs(w *bytes.Buffer, fs []*doc.Func, recv string) {
	for _, f := range fs {
		id := f.Name
		heading := "func " + f.Name
		if f.Recv != "" {
			id = recv + "." + f.Name
			heading = "func (" + f.Recv + ") " + f.Name
		}
		fmt.Fprintf(w, "<div class=\"decl\"><h3 id=\"%s\">%s</h3>\n", id, html.EscapeString(heading))
		fmt.Fprintf(w, "<pre><code class=\"language-go\">%s</code></pre>\n", html.EscapeString(a.code(f.Decl, nil)))
		w.WriteString(a.html(f.Doc))
		a.examples(w, f.Examples)
		w.WriteString("</div>\n")
	}
}

// page renders the package's reference page.
func (a *apiPackage) page() []byte {
	var w bytes.Buffer
	p := a.Doc
	fmt.Fprintf(&w, "<h1>package %s</h1>\n<p><code>import \"%s\"</code></p>\n", p.Name, p.ImportPath)
	w.WriteString(a.html(p.Doc))
	a.examples(&w, p.Examples)

	// An index of the names.
	w.WriteString("<h2 id=\"index\">Index</h2>\n<ul>\n")
	for _, f := range p.Funcs {
		fmt.Fprintf(&w, "<li><a href=\"#%s\">func %s</a></li>\n", f.Name, f.Name)
	}
	for _, t := range p.Types {
		fmt.Fprintf(&w, "<li><a href=\"#%s\">type %s</a>", t.Name, t.Name)
		if len(t.Funcs)+len(t.Methods) > 0 {
			w.WriteString("<ul>")
			for _, f := range t.Funcs {
				fmt.Fprintf(&w, "<li><a href=\"#%s\">func %s</a></li>", f.Name, f.Name)
			}
			for _, f := range t.Methods {
				fmt.Fprintf(&w, "<li><a href=\"#%s.%s\">%s</a></li>", t.Name, f.Name, f.Name)
			}
			w.WriteString("</ul>")
		}
		w.WriteString("</li>\n")
	}
	w.WriteString("</ul>\n")

	if len(p.Consts) > 0 {
		w.WriteString("<h2 id=\"constants\">Constants</h2>\n")
		a.values(&w, p.Consts)
	}
	if len(p.Vars) > 0 {
		w.WriteString("<h2 id=\"variables\">Variables</h2>\n")
		a.values(&w, p.Vars)
	}
	if len(p.Funcs) > 0 {
		w.WriteString("<h2 id=\"functions\">Functions</h2>\n")
		a.funcs(&w, p.Funcs, "")
	}
	if len(p.Types) > 0 {
		w.WriteString("<h2 id=\"types\">Types</h2>\n")
	}
	for _, t := range p.Types {
		fmt.Fprintf(&w, "<div class=\"decl\"><h3 id=\"%s\">type %s</h3>\n", t.Name, t.Name)
		fmt.Fprintf(&w, "<pre><code class=\"language-go\">%s</code></pre>\n", html.EscapeString(a.code(t.Decl, nil)))
		w.WriteString(a.html(t.Doc))
		a.examples(&w, t.Examples)
		w.WriteString("</div>\n")
		a.values(&w, t.Consts)
		a.values(&w, t.Vars)
		a.funcs(&w, t.Funcs, t.Name)
		a.funcs(&w, t.Methods, t.Name)
	}
	return w.Bytes()
}

// apiIndex is the reference's first page: every package with the first
// sentence of its doc.
func apiIndex(pkgs []*apiPackage, lang string) []byte {
	var w bytes.Buffer
	if lang == "zh-TW" {
		w.WriteString("<h1>API 參考</h1>\n<p>每個函式庫套件的每個公開名稱，以及它們的範例。</p>\n")
	} else {
		w.WriteString("<h1>API reference</h1>\n<p>Every exported name of every library package, with their examples.</p>\n")
	}
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].Dir < pkgs[j].Dir })
	w.WriteString("<table><thead><tr><th>Package</th><th>About</th></tr></thead><tbody>\n")
	for _, a := range pkgs {
		fmt.Fprintf(&w, "<tr><td><a href=\"%s\"><code>%s</code></a></td><td>%s</td></tr>\n",
			apiFile(a.Dir), html.EscapeString(a.Doc.ImportPath), html.EscapeString(a.Doc.Synopsis(a.Doc.Doc)))
	}
	w.WriteString("</tbody></table>\n")
	return w.Bytes()
}
