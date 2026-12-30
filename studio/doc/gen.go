// SPDX-License-Identifier: Apache-2.0

package doc

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// importPaths are the packages generated code may use, by name.
var importPaths = map[string]string{
	"layout":   "github.com/Poseidoncode/loaves/layout",
	"paint":    "github.com/Poseidoncode/loaves/op/paint",
	"unit":     "github.com/Poseidoncode/loaves/unit",
	"widget":   "github.com/Poseidoncode/loaves/widget",
	"charts":   "github.com/Poseidoncode/fish/charts",
	"controls": "github.com/Poseidoncode/fish/controls",
	"data":     "github.com/Poseidoncode/fish/data",
	"fish":     "github.com/Poseidoncode/fish/fish",
}

const defaultHeader = `// This file was laid out with Fish Studio. Edit it here or in Studio:
// Studio reads it back and keeps the code it doesn't know as it is.
`

// Generate writes the screen as a Go file, formatted by gofmt.
func Generate(s *Screen) ([]byte, error) {
	if ps := s.Problems(); len(ps) > 0 {
		return nil, fmt.Errorf("doc: %s", strings.Join(ps, "; "))
	}
	g := &gen{s: s}
	var b bytes.Buffer
	header := s.header
	if header == "" && !s.read {
		header = defaultHeader
	}
	b.WriteString(header)
	b.WriteString("\npackage " + s.Package)
	if s.pkgNote != "" {
		b.WriteString(" " + s.pkgNote)
	}
	b.WriteString("\n\n")
	// Every import generated code may need, and those of the read file;
	// the unused ones are dropped below.
	b.WriteString("import (\n")
	seen := map[string]bool{}
	// names are the package names the read file's imports take; a
	// package of its own with the name of one of Fish's or Gio's wins.
	names := map[string]bool{}
	for _, l := range importLines(s.imports) {
		names[importName(l)] = true
		if !seen[l] {
			seen[l] = true
			b.WriteString("\t" + l + "\n")
		}
	}
	paths := make([]string, 0, len(importPaths))
	for _, p := range importPaths {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		l := strconv.Quote(p)
		if names[importName(l)] {
			continue
		}
		if !seen[l] {
			seen[l] = true
			b.WriteString("\t" + l + "\n")
		}
	}
	b.WriteString(")\n")
	order := s.order
	if len(order) == 0 {
		order = []string{"type", "new", "layout"}
	}
	hasTheme := false
	for _, o := range order {
		hasTheme = hasTheme || o == "theme"
	}
	if s.Theme != nil && !hasTheme {
		order = append(order, "theme")
	}
	for _, o := range order {
		if c, ok := strings.CutPrefix(o, trailing); ok {
			b.Truncate(len(bytes.TrimRight(b.Bytes(), "\n")))
			b.WriteString(" " + c + "\n")
			continue
		}
		b.WriteString("\n")
		switch o {
		case "type":
			if s.rawType != "" {
				b.WriteString(s.rawType + "\n")
			} else {
				g.typeDecl(&b)
			}
		case "new":
			if s.rawNew != "" {
				b.WriteString(s.rawNew + "\n")
			} else {
				g.newDecl(&b)
			}
		case "layout":
			if s.rawLayout != "" {
				b.WriteString(s.rawLayout + "\n")
			} else {
				g.layoutDecl(&b)
			}
		case "theme":
			if s.Theme != nil {
				b.WriteString(s.Theme.code(g.doc("theme", "// newTheme returns the screen's theme, made in Fish Studio.\n")))
			}
		default:
			b.WriteString(o)
			b.WriteString("\n")
		}
	}
	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("doc: the generated code doesn't parse: %v\n%s", err, b.Bytes())
	}
	return pruneImports(src, s.imports)
}

// writer is a bytes.Buffer or strings.Builder.
type writer interface {
	io.Writer
	WriteString(string) (int, error)
}

type gen struct {
	s *Screen
}

func (g *gen) doc(key, def string) string {
	if d, ok := g.s.docs[key]; ok {
		return d
	}
	return def
}

func (g *gen) typeDecl(b writer) {
	t := g.s.Type
	b.WriteString(g.doc("type", fmt.Sprintf("// %s is a screen laid out in Fish Studio. It holds the screen's state.\n", t)))
	fmt.Fprintf(b, "type %s struct {\n", t)
	fields := g.s.fields
	if fields == nil {
		fields = []entry{{raw: "th *fish.Theme"}}
	}
	nodes := g.nodes()
	done := map[string]bool{}
	for _, e := range fields {
		if e.node == "" {
			b.WriteString(e.raw + "\n")
			for _, n := range fieldNames(e.raw) {
				done[n] = true
			}
			continue
		}
		n := nodes[e.node]
		if n == nil || done[e.node] {
			continue
		}
		done[e.node] = true
		for _, f := range fieldsOf(n) {
			fmt.Fprintf(b, "\t%s %s\n", f.name, f.typ)
		}
	}
	g.s.Root.Walk(func(n, _ *Node) bool {
		if n.Kind.Control() && !done[n.Name] {
			for _, f := range fieldsOf(n) {
				if !done[f.name] {
					done[f.name] = true
					fmt.Fprintf(b, "\t%s %s\n", f.name, f.typ)
				}
			}
		}
		return true
	})
	b.WriteString("}\n")
}

// nodes returns the screen's controls by name.
func (g *gen) nodes() map[string]*Node {
	m := map[string]*Node{}
	g.s.Root.Walk(func(n, _ *Node) bool {
		if n.Kind.Control() && n.Name != "" {
			m[n.Name] = n
		}
		return true
	})
	return m
}

// fieldNames returns the names a field declaration declares.
func fieldNames(raw string) []string {
	f, err := parser.ParseFile(token.NewFileSet(), "", "package p\ntype t struct {\n"+raw+"\n}", 0)
	if err != nil {
		return nil
	}
	var names []string
	ast.Inspect(f, func(n ast.Node) bool {
		if fd, ok := n.(*ast.Field); ok {
			for _, id := range fd.Names {
				names = append(names, id.Name)
			}
		}
		return true
	})
	return names
}

func (g *gen) newDecl(b writer) {
	t := g.s.Type
	b.WriteString(g.doc("new", fmt.Sprintf("// New%s returns the screen's state.\n", t)))
	fmt.Fprintf(b, "func New%s(th *fish.Theme) *%s {\n\ts := &%s{th: th}\n", t, t, t)
	nodes := g.nodes()
	done := map[string]bool{}
	for _, e := range g.s.init {
		if e.node == "" {
			b.WriteString(e.raw + "\n")
			// A statement that sets up a node's data replaces the one
			// Studio would write.
			for name, n := range nodes {
				if initPrefix(n) != "" && strings.HasPrefix(strings.TrimSpace(e.raw), initPrefix(n)) {
					done[name] = true
				}
			}
			continue
		}
		if n := nodes[e.node]; n != nil && !done[e.node] {
			done[e.node] = true
			initOf(b, n)
		}
	}
	g.s.Root.Walk(func(n, _ *Node) bool {
		if !done[n.Name] {
			initOf(b, n)
		}
		return true
	})
	b.WriteString("\treturn s\n}\n")
}

// initPrefix returns how the statement that sets up a node's data
// starts, or "" if the node has none.
func initPrefix(n *Node) string {
	switch n.Kind {
	case TextField:
		return "s." + n.Name + ".Editor.SingleLine ="
	case Chart:
		return "s." + n.Name + "Data ="
	case Table:
		return "s." + n.Name + "View ="
	}
	return ""
}

// initOf writes the statement that sets up a node's data, if it has any.
func initOf(b writer, n *Node) {
	switch n.Kind {
	case TextField:
		fmt.Fprintf(b, "\ts.%s.Editor.SingleLine = true\n", n.Name)
	case Chart:
		size := n.Size
		if size <= 0 {
			size = 4096
		}
		fmt.Fprintf(b, "\ts.%sData = data.NewStream(%d)\n\ts.%s.XTime = true\n", n.Name, size, n.Name)
	case Table:
		fmt.Fprintf(b, "\ts.%sView = data.NewView(data.NewFrame(", n.Name)
		for i, c := range n.Options {
			if i > 0 {
				b.WriteString(", ")
			}
			name, kind := splitColumn(c)
			fmt.Fprintf(b, "data.Col(%s, data.%s)", strconv.Quote(name), kind)
		}
		b.WriteString("))\n")
	}
}

// splitColumn splits "Name:int" into a name and a data kind.
func splitColumn(c string) (name, kind string) {
	name, k, _ := strings.Cut(c, ":")
	switch strings.ToLower(k) {
	case "int":
		return name, "Int"
	case "float":
		return name, "Float"
	case "time":
		return name, "Time"
	}
	return name, "String"
}

func joinColumn(name, kind string) string {
	switch kind {
	case "Int", "Float", "Time":
		return name + ":" + strings.ToLower(kind)
	}
	return name
}

func (g *gen) layoutDecl(b writer) {
	t := g.s.Type
	b.WriteString(g.doc("layout", "// Layout draws the screen.\n"))
	fmt.Fprintf(b, "func (s *%s) Layout(gtx layout.Context) layout.Dimensions {\n\tth := s.th\n\tpaint.Fill(gtx.Ops, th.Scheme.Background)\n\treturn ", t)
	g.dims(b, g.s.Root, 1)
	b.WriteString("\n}\n")
}

func indent(b writer, depth int) { b.WriteString(strings.Repeat("\t", depth)) }

func comment(b writer, n *Node, depth int) {
	if n.Comment == "" {
		return
	}
	for _, l := range strings.Split(strings.TrimRight(n.Comment, "\n"), "\n") {
		indent(b, depth)
		b.WriteString(l + "\n")
	}
}

// dims writes n as an expression of type layout.Dimensions.
func (g *gen) dims(b writer, n *Node, depth int) {
	switch n.Kind {
	case Column, Row:
		g.flex(b, n, depth)
	case Card:
		b.WriteString("fish.Card(th).Layout(gtx, ")
		g.widget(b, only(n), depth)
		b.WriteString(")")
	case Inset:
		fmt.Fprintf(b, "layout.UniformInset(%s).Layout(gtx, ", n.Gap)
		g.widget(b, only(n), depth)
		b.WriteString(")")
	case Code:
		if n.Dims {
			b.WriteString(n.Code)
			return
		}
		g.widget(b, n, depth)
		b.WriteString("(gtx)")
	default:
		g.widget(b, n, depth)
		b.WriteString("(gtx)")
	}
}

func only(n *Node) *Node {
	if len(n.Children) == 0 {
		return &Node{Kind: Spacer, Gap: "0"}
	}
	return n.Children[0]
}

// flex writes a column or row: fish.Column and fish.Row when no child has
// a weight, layout.Flex otherwise.
func (g *gen) flex(b writer, n *Node, depth int) {
	weighted := false
	for _, c := range n.Children {
		weighted = weighted || c.Weight > 0
	}
	align := n.Role
	if align == "" {
		align = "Middle"
	}
	if !weighted && !n.flex {
		if n.Kind == Column {
			fmt.Fprintf(b, "fish.Column(gtx, %s,\n", n.Gap)
		} else {
			fmt.Fprintf(b, "fish.Row(gtx, layout.%s, %s,\n", align, n.Gap)
		}
		for _, c := range n.Children {
			comment(b, c, depth+1)
			indent(b, depth+1)
			g.widget(b, c, depth+1)
			b.WriteString(",\n")
		}
		indent(b, depth)
		b.WriteString(")")
		return
	}
	if n.Kind == Column {
		b.WriteString("layout.Flex{Axis: layout.Vertical}.Layout(gtx,\n")
	} else {
		fmt.Fprintf(b, "layout.Flex{Alignment: layout.%s}.Layout(gtx,\n", align)
	}
	for i, c := range n.Children {
		if i > 0 && n.Gap != "" && n.Gap != "0" {
			indent(b, depth+1)
			fmt.Fprintf(b, "layout.Rigid(fish.Gap(%s)),\n", n.Gap)
		}
		comment(b, c, depth+1)
		indent(b, depth+1)
		if c.Weight > 0 {
			fmt.Fprintf(b, "layout.Flexed(%s, ", strconv.FormatFloat(float64(c.Weight), 'g', -1, 32))
		} else {
			b.WriteString("layout.Rigid(")
		}
		g.widget(b, c, depth+1)
		b.WriteString("),\n")
	}
	indent(b, depth)
	b.WriteString(")")
}

// widget writes n as an expression of type layout.Widget.
func (g *gen) widget(b writer, n *Node, depth int) {
	q := strconv.Quote
	switch n.Kind {
	case Column, Row, Card, Inset:
		b.WriteString("func(gtx layout.Context) layout.Dimensions {\n")
		indent(b, depth+1)
		b.WriteString("return ")
		g.dims(b, n, depth+1)
		b.WriteString("\n")
		indent(b, depth)
		b.WriteString("}")
	case Text:
		fmt.Fprintf(b, "fish.Text(th, fish.%s, %s)", roleOr(n.Role, "Body"), q(n.Text))
		if n.Muted {
			b.WriteString(".Muted()")
		}
		b.WriteString(".Layout")
	case Button:
		fmt.Fprintf(b, "fish.%s(th, &s.%s, %s).Layout", roleOr(n.Role, "Button"), n.Name, q(n.Text))
	case TextField:
		fmt.Fprintf(b, "fish.FormField(th, &s.%s, %s, %s).Layout", n.Name, q(n.Text), q(n.Hint))
	case Switch:
		fmt.Fprintf(b, "fish.Switch(th, &s.%s, %s).Layout", n.Name, q(n.Text))
	case Checkbox:
		fmt.Fprintf(b, "fish.Checkbox(th, &s.%s, %s).Layout", n.Name, q(n.Text))
	case Slider:
		// A slider's label is for screen readers; the text above it shows.
		b.WriteString("func(gtx layout.Context) layout.Dimensions {\n")
		indent(b, depth+1)
		fmt.Fprintf(b, "return fish.Column(gtx, fish.S2,\n")
		indent(b, depth+2)
		fmt.Fprintf(b, "fish.Text(th, fish.LabelText, %s).Layout,\n", q(n.Text))
		indent(b, depth+2)
		fmt.Fprintf(b, "fish.Slider(th, &s.%s).WithLabel(%s).Layout,\n", n.Name, q(n.Text))
		indent(b, depth+1)
		b.WriteString(")\n")
		indent(b, depth)
		b.WriteString("}")
	case Select:
		fmt.Fprintf(b, "fish.SelectField(th, &s.%s, %s", n.Name, q(n.Text))
		for _, o := range n.Options {
			b.WriteString(", " + q(o))
		}
		b.WriteString(").Layout")
	case Badge:
		fmt.Fprintf(b, "fish.Badge(th, fish.%s, %s).Layout", roleOr(n.Role, "Info"), q(n.Text))
	case Divider:
		b.WriteString("fish.Divider(th)")
	case Spacer:
		if n.Weight > 0 && (n.Gap == "" || n.Gap == "0") {
			// fish.Gap keeps its size; a spacer fills its share.
			b.WriteString("layout.Spacer{}.Layout")
			return
		}
		fmt.Fprintf(b, "fish.Gap(%s)", n.Gap)
	case Gauge:
		b.WriteString("func(gtx layout.Context) layout.Dimensions {\n")
		lines := []string{
			fmt.Sprintf("g := controls.GaugeOf(th, &s.%s, s.%sValue)", n.Name, n.Name),
			"g.Label = " + q(n.Text),
		}
		if n.Hint != "" {
			lines = append(lines, "g.Unit = "+q(n.Hint))
		}
		if n.Min != 0 {
			lines = append(lines, "g.Min = "+num(n.Min))
		}
		if n.Max != 100 {
			lines = append(lines, "g.Max = "+num(n.Max))
		}
		lines = append(lines, "return g.Layout(gtx)")
		for _, l := range lines {
			indent(b, depth+1)
			b.WriteString(l + "\n")
		}
		indent(b, depth)
		b.WriteString("}")
	case Chart:
		fmt.Fprintf(b, "charts.LineChart(th, &s.%s, charts.Line{Name: %s, Data: s.%sData.Series()}).Layout", n.Name, q(n.Text), n.Name)
	case Table:
		fmt.Fprintf(b, "data.GridView(th, &s.%s, s.%sView).Layout", n.Name, n.Name)
	case Code:
		if n.Dims {
			b.WriteString("func(gtx layout.Context) layout.Dimensions {\n")
			indent(b, depth+1)
			b.WriteString("return " + n.Code + "\n")
			indent(b, depth)
			b.WriteString("}")
			return
		}
		b.WriteString(n.Code)
	}
}

func roleOr(r, def string) string {
	if r == "" {
		return def
	}
	return r
}

func num(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }

// pruneImports drops the imports the file doesn't use, and sorts the
// rest as gofmt groups them: the standard library, then the others.
func pruneImports(src []byte, orig string) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		return nil, err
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
	var std, other []string
	for _, im := range f.Imports {
		path, _ := strconv.Unquote(im.Path.Value)
		name := path[strings.LastIndex(path, "/")+1:]
		if im.Name != nil {
			name = im.Name.Name
		}
		if name == "_" || name == "." || used[name] {
			line := im.Path.Value
			if im.Name != nil {
				line = im.Name.Name + " " + line
			}
			if strings.Contains(strings.SplitN(path, "/", 2)[0], ".") {
				other = append(other, line)
			} else {
				std = append(std, line)
			}
		}
	}
	// The read file's own import declaration stays as it was when it
	// imports exactly what the file now uses.
	if orig != "" {
		want := importLines(orig)
		got := append(append([]string{}, std...), other...)
		sort.Strings(want)
		sort.Strings(got)
		if slices.Equal(want, got) {
			return replaceImports(fset, f, src, orig)
		}
	}
	sort.Slice(std, func(i, j int) bool { return importPath(std[i]) < importPath(std[j]) })
	sort.Slice(other, func(i, j int) bool { return importPath(other[i]) < importPath(other[j]) })
	// gioui.org first, then Fish, as Fish's own code groups them.
	var gio, rest []string
	for _, l := range other {
		if strings.HasPrefix(importPath(l), "gioui.org") {
			gio = append(gio, l)
		} else {
			rest = append(rest, l)
		}
	}
	if len(std)+len(other) == 0 {
		// Nothing imported: no import declaration at all.
		return replaceImports(fset, f, src, "")
	}
	var blk strings.Builder
	blk.WriteString("import (\n")
	groups := [][]string{std, gio, rest}
	first := true
	for _, gr := range groups {
		if len(gr) == 0 {
			continue
		}
		if !first {
			blk.WriteString("\n")
		}
		first = false
		for _, l := range gr {
			blk.WriteString("\t" + l + "\n")
		}
	}
	blk.WriteString(")")
	return replaceImports(fset, f, src, blk.String())
}

// replaceImports replaces the file's import declaration with decl.
func replaceImports(fset *token.FileSet, f *ast.File, src []byte, decl string) ([]byte, error) {
	var gd *ast.GenDecl
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			gd = g
			break
		}
	}
	if gd == nil {
		return src, nil
	}
	start, end := fset.Position(gd.Pos()).Offset, fset.Position(gd.End()).Offset
	out := append([]byte{}, src[:start]...)
	out = append(out, decl...)
	rest := src[end:]
	if decl == "" {
		rest = bytes.TrimLeft(rest, "\n")
	}
	out = append(out, rest...)
	return format.Source(out)
}

// importLines returns the import lines of an import declaration, such
// as `"github.com/Poseidoncode/loaves/layout"` or `w "github.com/Poseidoncode/loaves/widget"`.
func importLines(decl string) []string {
	if decl == "" {
		return nil
	}
	f, err := parser.ParseFile(token.NewFileSet(), "", "package p\n"+decl, parser.ImportsOnly)
	if err != nil {
		return nil
	}
	var ls []string
	for _, im := range f.Imports {
		l := im.Path.Value
		if im.Name != nil {
			l = im.Name.Name + " " + l
		}
		ls = append(ls, l)
	}
	return ls
}

// importName returns the name an import line gives its package.
func importName(line string) string {
	if i := strings.IndexByte(line, ' '); i >= 0 && !strings.HasPrefix(line, `"`) {
		return line[:i]
	}
	p := importPath(line)
	return p[strings.LastIndex(p, "/")+1:]
}

func importPath(line string) string {
	if i := strings.LastIndexByte(line, ' '); i >= 0 {
		line = line[i+1:]
	}
	p, _ := strconv.Unquote(line)
	return p
}
