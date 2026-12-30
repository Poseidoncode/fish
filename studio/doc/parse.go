// SPDX-License-Identifier: Apache-2.0

package doc

import (
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

// ErrNotScreen is returned by Parse for Go files that hold no screen: no
// struct with a Layout method written the way Generate writes it.
var ErrNotScreen = errors.New("doc: the file has no screen Studio can read; Studio opens files it wrote, or files written like them")

// Parse reads a Go file made by Generate, perhaps edited since. What it
// doesn't recognize is kept as written, so Generate(Parse(src)) gives
// back src, as gofmt would format it, until the screen is changed.
func Parse(src []byte) (*Screen, error) {
	// Work on the formatted source, so that kept code is formatted the
	// way Generate's output is.
	if f, err := format.Source(src); err == nil {
		src = f
	} else {
		return nil, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	p := &reader{src: src, fset: fset, file: f}
	return p.read()
}

type reader struct {
	src  []byte
	fset *token.FileSet
	file *ast.File
	s    *Screen
}

func (p *reader) off(pos token.Pos) int { return p.fset.Position(pos).Offset }

func (p *reader) text(n ast.Node) string { return string(p.src[p.off(n.Pos()):p.off(n.End())]) }

func (p *reader) span(from, to token.Pos) string { return string(p.src[p.off(from):p.off(to)]) }

func (p *reader) read() (*Screen, error) {
	f := p.file
	// The screen's type is the receiver of a Layout method.
	var layout *ast.FuncDecl
	typ := ""
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "Layout" || fd.Recv == nil || len(fd.Recv.List) != 1 || fd.Body == nil {
			continue
		}
		if st, ok := fd.Recv.List[0].Type.(*ast.StarExpr); ok {
			if id, ok := st.X.(*ast.Ident); ok {
				layout, typ = fd, id.Name
				break
			}
		}
	}
	if layout == nil {
		return nil, ErrNotScreen
	}
	s := &Screen{Package: f.Name.Name, Type: typ, docs: map[string]string{}, read: true}
	p.s = s
	s.header = string(p.src[:p.off(f.Package)])

	var typeDecl *ast.GenDecl
	var newDecl, themeDecl *ast.FuncDecl
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			if d.Tok == token.TYPE && len(d.Specs) == 1 && d.Lparen == 0 {
				if ts := d.Specs[0].(*ast.TypeSpec); ts.Name.Name == typ {
					if _, ok := ts.Type.(*ast.StructType); ok && ts.TypeParams == nil {
						typeDecl = d
					}
				}
			}
		case *ast.FuncDecl:
			if d.Recv == nil && d.Body != nil && d.Name.Name == "New"+typ {
				newDecl = d
			}
			if d.Recv == nil && d.Body != nil && d.Name.Name == "newTheme" {
				themeDecl = d
			}
		}
	}
	if typeDecl == nil {
		return nil, ErrNotScreen
	}

	// The layout first: it tells which fields belong to nodes.
	if root, ok := p.layout(layout); ok {
		s.Root = root
	} else {
		s.rawLayout = p.declText(layout)
		s.Root = &Node{Kind: Code, Dims: true, Code: p.text(layout.Body)}
	}
	nodes := map[string]*Node{}
	s.Root.Walk(func(n, _ *Node) bool {
		if n.Kind.Control() {
			nodes[n.Name] = n
		}
		return true
	})
	if s.rawLayout == "" {
		p.typeFields(typeDecl, nodes)
	} else {
		s.rawType = p.declText(typeDecl)
	}
	if newDecl != nil {
		p.constructor(newDecl, nodes)
	}
	if themeDecl != nil {
		p.theme(themeDecl)
	}

	// A comment at the end of the package clause's line stays there.
	pkgLine := p.fset.Position(f.Name.End()).Line
	for _, cg := range f.Comments {
		if cg.Pos() > f.Name.End() && p.fset.Position(cg.Pos()).Line == pkgLine {
			s.pkgNote = p.text(cg)
		}
	}

	// The order of declarations, with the code between them.
	prev := token.Pos(0)
	for _, d := range f.Decls {
		start := d.Pos()
		if doc := declDoc(d); doc != nil {
			start = doc.Pos()
		}
		if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
			s.imports = p.text(gd)
			prev = d.End()
			continue
		}
		// Comments standing between declarations are kept.
		for _, cg := range f.Comments {
			if cg.Pos() >= prev && cg.End() <= start && cg.Pos() > f.Name.End() && p.fset.Position(cg.Pos()).Line != pkgLine {
				if prev.IsValid() && p.fset.Position(cg.Pos()).Line == p.fset.Position(prev).Line {
					// A comment at the end of the declaration's last line
					// stays there.
					s.order = append(s.order, trailing+p.text(cg))
					continue
				}
				s.order = append(s.order, p.text(cg))
			}
		}
		prev = d.End()
		switch {
		case d == layout:
			s.order = append(s.order, "layout")
			p.keepDoc("layout", layout.Doc)
		case d == typeDecl:
			s.order = append(s.order, "type")
			p.keepDoc("type", typeDecl.Doc)
		case d == ast.Decl(newDecl) && newDecl != nil:
			s.order = append(s.order, "new")
			p.keepDoc("new", newDecl.Doc)
		case d == ast.Decl(themeDecl) && themeDecl != nil && s.Theme != nil:
			s.order = append(s.order, "theme")
			p.keepDoc("theme", themeDecl.Doc)
		default:
			s.order = append(s.order, p.declText(d))
		}
	}
	// Declarations Studio reads are checked: written again, each must be
	// what the file has. Those that aren't are kept as written.
	p.verify(layout, typeDecl, newDecl, themeDecl)
	return s, nil
}

// trailing marks an entry of Screen.order that is a comment at the end
// of the line before it.
const trailing = "\x00"

func declDoc(d ast.Decl) *ast.CommentGroup {
	switch d := d.(type) {
	case *ast.GenDecl:
		return d.Doc
	case *ast.FuncDecl:
		return d.Doc
	}
	return nil
}

// declText returns a declaration with its doc comment.
func (p *reader) declText(d ast.Decl) string {
	start := d.Pos()
	if doc := declDoc(d); doc != nil {
		start = doc.Pos()
	}
	return p.span(start, d.End())
}

func (p *reader) keepDoc(key string, cg *ast.CommentGroup) {
	if cg == nil {
		p.s.docs[key] = ""
		return
	}
	p.s.docs[key] = p.text(cg) + "\n"
}

// comments returns the comment groups between two positions. The file's
// comments are in source order, so the first one is found by binary
// search rather than by looking at every comment of the file.
func (p *reader) comments(from, to token.Pos) []*ast.CommentGroup {
	all := p.file.Comments
	i := sort.Search(len(all), func(i int) bool { return all[i].Pos() >= from })
	var cs []*ast.CommentGroup
	for ; i < len(all) && all[i].Pos() < to; i++ {
		if all[i].End() <= to {
			cs = append(cs, all[i])
		}
	}
	return cs
}

// lineStart returns the offset where pos's line starts.
func (p *reader) lineStart(pos token.Pos) int {
	o := p.off(pos)
	for o > 0 && p.src[o-1] != '\n' {
		o--
	}
	return o
}

// typeFields reads the struct's fields: those Generate writes for nodes
// become placeholders, the others are kept.
func (p *reader) typeFields(d *ast.GenDecl, nodes map[string]*Node) {
	st := d.Specs[0].(*ast.TypeSpec).Type.(*ast.StructType)
	owner := map[string]string{} // field name → node name
	types := map[string]string{}
	for name, n := range nodes {
		for _, f := range fieldsOf(n) {
			owner[f.name], types[f.name] = name, f.typ
		}
	}
	prev := st.Fields.Opening + 1
	for _, fd := range st.Fields.List {
		start := fd.Pos()
		if fd.Doc != nil {
			start = fd.Doc.Pos()
		}
		for _, cg := range p.comments(prev, start) {
			p.s.fields = append(p.s.fields, entry{raw: string(p.src[p.lineStart(cg.Pos()):p.off(cg.End())])})
		}
		end := fd.End()
		if fd.Comment != nil {
			end = fd.Comment.End()
		}
		prev = end
		if len(fd.Names) == 1 && fd.Doc == nil && fd.Comment == nil {
			name := fd.Names[0].Name
			if o, ok := owner[name]; ok && p.text(fd.Type) == types[name] {
				p.s.fields = append(p.s.fields, entry{node: o})
				continue
			}
		}
		p.s.fields = append(p.s.fields, entry{raw: string(p.src[p.lineStart(start):p.off(end)])})
	}
	for _, cg := range p.comments(prev, st.Fields.Closing) {
		p.s.fields = append(p.s.fields, entry{raw: string(p.src[p.lineStart(cg.Pos()):p.off(cg.End())])})
	}
}

// constructor reads New<Type>: s := &T{th: th}, statements, return s.
func (p *reader) constructor(d *ast.FuncDecl, nodes map[string]*Node) {
	raw := func() { p.s.rawNew = p.declText(d) }
	t := p.s.Type
	b := d.Body.List
	sig := p.span(d.Type.Pos(), d.Type.End())
	if sig != fmt.Sprintf("func New%s(th *fish.Theme) *%s", t, t) || len(b) < 2 ||
		p.text(b[0]) != fmt.Sprintf("s := &%s{th: th}", t) || p.text(b[len(b)-1]) != "return s" {
		raw()
		return
	}
	prev := b[0].End()
	for _, st := range b[1 : len(b)-1] {
		cs := p.comments(prev, st.Pos())
		for _, cg := range cs {
			p.s.init = append(p.s.init, entry{raw: string(p.src[p.lineStart(cg.Pos()):p.off(cg.End())])})
		}
		end := st.End()
		for _, cg := range p.comments(st.End(), d.Body.Rbrace) {
			// A comment on the statement's line goes with it.
			if p.fset.Position(cg.Pos()).Line == p.fset.Position(st.End()).Line {
				end = cg.End()
			}
		}
		prev = end
		if end == st.End() {
			if name := p.initOf(st, nodes); name != "" {
				p.s.init = append(p.s.init, entry{node: name})
				continue
			}
		}
		p.s.init = append(p.s.init, entry{raw: string(p.src[p.lineStart(st.Pos()):p.off(end)])})
	}
	for _, cg := range p.comments(prev, b[len(b)-1].Pos()) {
		p.s.init = append(p.s.init, entry{raw: string(p.src[p.lineStart(cg.Pos()):p.off(cg.End())])})
	}
}

// initOf reads a statement Generate writes for a chart or table, and
// returns the node's name.
func (p *reader) initOf(st ast.Stmt, nodes map[string]*Node) string {
	as, ok := st.(*ast.AssignStmt)
	if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return ""
	}
	sel, ok := as.Lhs[0].(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	// s.name.XTime = true
	if f, ok := sel.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "XTime" && isIdentNamed(f.X, "s") && isIdentNamed(as.Rhs[0], "true") {
		if n := nodes[f.Sel.Name]; n != nil && n.Kind == Chart {
			return n.Name
		}
		return ""
	}
	// s.name.Editor.SingleLine = true
	if e, ok := sel.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "SingleLine" && e.Sel.Name == "Editor" && isIdentNamed(as.Rhs[0], "true") {
		if f, ok := e.X.(*ast.SelectorExpr); ok && isIdentNamed(f.X, "s") {
			if n := nodes[f.Sel.Name]; n != nil && n.Kind == TextField {
				return n.Name
			}
		}
		return ""
	}
	if !isIdentNamed(sel.X, "s") {
		return ""
	}
	field := sel.Sel.Name
	call, ok := as.Rhs[0].(*ast.CallExpr)
	if !ok {
		return ""
	}
	switch {
	case strings.HasSuffix(field, "Data"):
		n := nodes[strings.TrimSuffix(field, "Data")]
		if n == nil || n.Kind != Chart || !isSel(call.Fun, "data", "NewStream") || len(call.Args) != 1 {
			return ""
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.INT {
			return ""
		}
		size, err := strconv.Atoi(lit.Value)
		if err != nil || strconv.Itoa(size) != lit.Value {
			return ""
		}
		n.Size = size
		return n.Name
	case strings.HasSuffix(field, "View"):
		n := nodes[strings.TrimSuffix(field, "View")]
		if n == nil || n.Kind != Table || !isSel(call.Fun, "data", "NewView") || len(call.Args) != 1 {
			return ""
		}
		fr, ok := call.Args[0].(*ast.CallExpr)
		if !ok || !isSel(fr.Fun, "data", "NewFrame") {
			return ""
		}
		var cols []string
		for _, a := range fr.Args {
			c, ok := a.(*ast.CallExpr)
			if !ok || !isSel(c.Fun, "data", "Col") || len(c.Args) != 2 {
				return ""
			}
			name, ok := str(c.Args[0])
			if !ok {
				return ""
			}
			k, ok := c.Args[1].(*ast.SelectorExpr)
			if !ok || !isIdentNamed(k.X, "data") {
				return ""
			}
			switch k.Sel.Name {
			case "Int", "Float", "String", "Time":
			default:
				return ""
			}
			cols = append(cols, joinColumn(name, k.Sel.Name))
		}
		n.Options = cols
		return n.Name
	}
	return ""
}

// layout reads the Layout method.
func (p *reader) layout(d *ast.FuncDecl) (*Node, bool) {
	b := d.Body.List
	recv := d.Recv.List[0]
	if len(recv.Names) != 1 || recv.Names[0].Name != "s" || len(b) != 3 ||
		p.span(d.Type.Params.Pos(), d.Type.End()) != "(gtx layout.Context) layout.Dimensions" ||
		p.text(b[0]) != "th := s.th" || p.text(b[1]) != "paint.Fill(gtx.Ops, th.Scheme.Background)" {
		return nil, false
	}
	ret, ok := b[2].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || len(p.comments(d.Body.Lbrace, ret.Pos())) > 0 {
		return nil, false
	}
	return p.dims(ret.Results[0]), true
}

func isIdentNamed(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

func isSel(e ast.Expr, pkg, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == name && isIdentNamed(sel.X, pkg)
}

// selName returns name for pkg.name.
func selName(e ast.Expr, pkg string) (string, bool) {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || !isIdentNamed(sel.X, pkg) {
		return "", false
	}
	return sel.Sel.Name, true
}

// str reads a string literal written as strconv.Quote writes it.
func str(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil || strconv.Quote(s) != lit.Value {
		return "", false
	}
	return s, true
}

// stateField reads &s.name.
func stateField(e ast.Expr) (string, bool) {
	u, ok := e.(*ast.UnaryExpr)
	if !ok || u.Op != token.AND {
		return "", false
	}
	sel, ok := u.X.(*ast.SelectorExpr)
	if !ok || !isIdentNamed(sel.X, "s") {
		return "", false
	}
	return sel.Sel.Name, true
}

// isGtx reports whether e is gtx.
func isGtx(e ast.Expr) bool { return isIdentNamed(e, "gtx") }

// dims reads an expression of type layout.Dimensions.
func (p *reader) dims(e ast.Expr) *Node {
	code := &Node{Kind: Code, Dims: true, Code: p.text(e)}
	call, ok := e.(*ast.CallExpr)
	if !ok || call.Ellipsis != token.NoPos {
		return code
	}
	a := call.Args
	switch {
	case isSel(call.Fun, "fish", "Column") && len(a) >= 2 && isGtx(a[0]):
		n := &Node{Kind: Column, Gap: p.text(a[1])}
		if !p.children(n, a[2:], a[1].End(), false) {
			return code
		}
		return n
	case isSel(call.Fun, "fish", "Row") && len(a) >= 3 && isGtx(a[0]):
		align, ok := selName(a[1], "layout")
		if !ok {
			return code
		}
		n := &Node{Kind: Row, Role: align, Gap: p.text(a[2])}
		if !p.children(n, a[3:], a[2].End(), false) {
			return code
		}
		return n
	}
	fun, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || fun.Sel.Name != "Layout" || len(a) < 1 || !isGtx(a[0]) {
		return p.call(call, code)
	}
	switch x := fun.X.(type) {
	case *ast.CompositeLit:
		// layout.Flex{…}.Layout(gtx, children…)
		if !isSel(x.Type, "layout", "Flex") {
			return code
		}
		n := &Node{Kind: Row, Role: "Middle", flex: true}
		for _, el := range x.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				return code
			}
			key := p.text(kv.Key)
			switch {
			case key == "Axis" && isSel(kv.Value, "layout", "Vertical") && len(x.Elts) == 1:
				n.Kind, n.Role = Column, ""
			case key == "Alignment":
				al, ok := selName(kv.Value, "layout")
				if !ok {
					return code
				}
				n.Role = al
			default:
				return code
			}
		}
		if !p.children(n, a[1:], a[0].End(), true) {
			return code
		}
		return n
	case *ast.CallExpr:
		if len(a) != 2 {
			return code
		}
		switch {
		case isSel(x.Fun, "fish", "Card") && len(x.Args) == 1 && isIdentNamed(x.Args[0], "th"):
			return &Node{Kind: Card, Children: []*Node{p.widget(a[1])}}
		case isSel(x.Fun, "layout", "UniformInset") && len(x.Args) == 1:
			return &Node{Kind: Inset, Gap: p.text(x.Args[0]), Children: []*Node{p.widget(a[1])}}
		}
	}
	return p.call(call, code)
}

// call reads w(gtx), where w is a widget.
func (p *reader) call(call *ast.CallExpr, code *Node) *Node {
	if len(call.Args) != 1 || !isGtx(call.Args[0]) {
		return code
	}
	w := p.widget(call.Fun)
	if w.Kind == Code || w.Kind.Container() {
		return code
	}
	return w
}

// children reads a column's or row's children; in a layout.Flex, they
// are wrapped in layout.Rigid and layout.Flexed, with gaps between.
func (p *reader) children(n *Node, args []ast.Expr, before token.Pos, flex bool) bool {
	// Each child keeps the argument holding it, so finding where the
	// argument starts and ends needs no search of the arguments.
	type child struct {
		e      ast.Expr
		arg    ast.Expr
		weight float32
		gap    string
	}
	var cs []child
	for _, a := range args {
		if !flex {
			cs = append(cs, child{e: a, arg: a})
			continue
		}
		c, ok := a.(*ast.CallExpr)
		if !ok {
			return false
		}
		switch {
		case isSel(c.Fun, "layout", "Rigid") && len(c.Args) == 1:
			ch := child{e: c.Args[0], arg: a}
			if g, ok := c.Args[0].(*ast.CallExpr); ok && isSel(g.Fun, "fish", "Gap") && len(g.Args) == 1 {
				ch.gap = p.text(g.Args[0])
			}
			cs = append(cs, ch)
		case isSel(c.Fun, "layout", "Flexed") && len(c.Args) == 2:
			lit, ok := c.Args[0].(*ast.BasicLit)
			if !ok {
				return false
			}
			w, err := strconv.ParseFloat(lit.Value, 32)
			if err != nil || w <= 0 || strconv.FormatFloat(w, 'g', -1, 32) != lit.Value {
				return false
			}
			cs = append(cs, child{e: c.Args[1], arg: a, weight: float32(w)})
		default:
			return false
		}
	}
	if flex {
		// Gaps between every two children are the flex's gap.
		gap := ""
		if len(cs) >= 3 && len(cs)%2 == 1 {
			gap = cs[1].gap
			for i := 1; i < len(cs); i += 2 {
				if cs[i].gap == "" || cs[i].gap != gap {
					gap = ""
					break
				}
			}
		}
		if gap != "" {
			var kept []child
			for i := 0; i < len(cs); i += 2 {
				kept = append(kept, cs[i])
			}
			cs = kept
			n.Gap = gap
		} else {
			n.Gap = "0"
		}
	}
	for i, c := range cs {
		node := p.widget(c.e)
		node.Weight = c.weight
		// The comment lines just before a child are its comment.
		from := before
		if i > 0 {
			from = cs[i-1].arg.End()
		}
		var lines []string
		for _, cg := range p.comments(from, c.arg.Pos()) {
			lines = append(lines, p.text(cg))
		}
		node.Comment = strings.Join(lines, "\n")
		n.Children = append(n.Children, node)
	}
	return true
}

// widget reads an expression of type layout.Widget.
func (p *reader) widget(e ast.Expr) *Node {
	code := &Node{Kind: Code, Code: p.text(e)}
	if fl, ok := e.(*ast.FuncLit); ok {
		if p.text(fl.Type) != "func(gtx layout.Context) layout.Dimensions" {
			return code
		}
		if g := p.gauge(fl); g != nil && len(p.comments(fl.Body.Lbrace, fl.Body.Rbrace)) == 0 {
			return g
		}
		if len(fl.Body.List) != 1 {
			return code
		}
		ret, ok := fl.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return code
		}
		if sl := p.slider(ret.Results[0]); sl != nil {
			return sl
		}
		n := p.dims(ret.Results[0])
		if n.Kind != Code && !n.Kind.Container() {
			// A single widget is written as w.Layout, not wrapped.
			return code
		}
		// Written again, the function must come out the same: comments
		// Studio has no place for keep it as code.
		var b strings.Builder
		(&gen{s: p.s}).widget(&b, n, 0)
		if !sameTokens(b.String(), p.text(fl)) {
			return code
		}
		return n
	}
	// layout.Spacer{}.Layout
	if p.text(e) == "layout.Spacer{}.Layout" {
		return &Node{Kind: Spacer, Gap: "0"}
	}
	// fish.Divider(th), fish.Gap(x)
	if call, ok := e.(*ast.CallExpr); ok {
		switch {
		case isSel(call.Fun, "fish", "Divider") && len(call.Args) == 1 && isIdentNamed(call.Args[0], "th"):
			return &Node{Kind: Divider}
		case isSel(call.Fun, "fish", "Gap") && len(call.Args) == 1:
			return &Node{Kind: Spacer, Gap: p.text(call.Args[0])}
		}
		return code
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Layout" {
		return code
	}
	if n := p.styled(sel.X); n != nil {
		return n
	}
	return code
}

// styled reads the style before .Layout.
func (p *reader) styled(e ast.Expr) *Node {
	call, ok := e.(*ast.CallExpr)
	if !ok || call.Ellipsis != token.NoPos {
		return nil
	}
	// Methods: Muted() on a text, WithLabel(x) on a slider.
	if m, ok := call.Fun.(*ast.SelectorExpr); ok {
		switch m.Sel.Name {
		case "Muted":
			if len(call.Args) != 0 {
				return nil
			}
			n := p.styled(m.X)
			if n == nil || n.Kind != Text || n.Muted {
				return nil
			}
			n.Muted = true
			return n
		}
	}
	a := call.Args
	if len(a) < 1 || !isIdentNamed(a[0], "th") {
		return nil
	}
	if fn, ok := selName(call.Fun, "charts"); ok && fn == "LineChart" && len(a) == 3 {
		name, ok := stateField(a[1])
		if !ok {
			return nil
		}
		lit, ok := a[2].(*ast.CompositeLit)
		if !ok || !isSel(lit.Type, "charts", "Line") || len(lit.Elts) != 2 {
			return nil
		}
		k0, ok0 := lit.Elts[0].(*ast.KeyValueExpr)
		k1, ok1 := lit.Elts[1].(*ast.KeyValueExpr)
		if !ok0 || !ok1 || p.text(k0.Key) != "Name" || p.text(k1.Key) != "Data" || p.text(k1.Value) != "s."+name+"Data.Series()" {
			return nil
		}
		title, ok := str(k0.Value)
		if !ok {
			return nil
		}
		return &Node{Kind: Chart, Name: name, Text: title, Size: 4096}
	}
	if fn, ok := selName(call.Fun, "data"); ok && fn == "GridView" && len(a) == 3 {
		name, ok := stateField(a[1])
		if !ok || p.text(a[2]) != "s."+name+"View" {
			return nil
		}
		return &Node{Kind: Table, Name: name}
	}
	fn, ok := selName(call.Fun, "fish")
	if !ok {
		return nil
	}
	switch fn {
	case "Text", "Badge":
		role, ok := selName(argOr(a, 1), "fish")
		txt, ok2 := str(argOr(a, 2))
		if !ok || !ok2 || len(a) != 3 {
			return nil
		}
		if fn == "Text" {
			return &Node{Kind: Text, Role: role, Text: txt}
		}
		return &Node{Kind: Badge, Role: role, Text: txt}
	case "Button", "OutlineButton", "GhostButton", "Switch", "Checkbox":
		name, ok := stateField(argOr(a, 1))
		txt, ok2 := str(argOr(a, 2))
		if !ok || !ok2 || len(a) != 3 {
			return nil
		}
		switch fn {
		case "Switch":
			return &Node{Kind: Switch, Name: name, Text: txt}
		case "Checkbox":
			return &Node{Kind: Checkbox, Name: name, Text: txt}
		}
		return &Node{Kind: Button, Role: fn, Name: name, Text: txt}
	case "FormField":
		name, ok := stateField(argOr(a, 1))
		label, ok2 := str(argOr(a, 2))
		hint, ok3 := str(argOr(a, 3))
		if !ok || !ok2 || !ok3 || len(a) != 4 {
			return nil
		}
		return &Node{Kind: TextField, Name: name, Text: label, Hint: hint}
	case "SelectField":
		name, ok := stateField(argOr(a, 1))
		label, ok2 := str(argOr(a, 2))
		if !ok || !ok2 {
			return nil
		}
		n := &Node{Kind: Select, Name: name, Text: label, Options: []string{}}
		for _, o := range a[3:] {
			s, ok := str(o)
			if !ok {
				return nil
			}
			n.Options = append(n.Options, s)
		}
		return n
	}
	return nil
}

// slider reads the column Generate writes for a slider: its label as
// text above it.
func (p *reader) slider(e ast.Expr) *Node {
	call, ok := e.(*ast.CallExpr)
	if !ok || !isSel(call.Fun, "fish", "Column") || len(call.Args) != 4 || !isGtx(call.Args[0]) || p.text(call.Args[1]) != "fish.S2" {
		return nil
	}
	label := p.styled(layoutOf(call.Args[2]))
	if label == nil || label.Kind != Text || label.Role != "LabelText" || label.Muted {
		return nil
	}
	// fish.Slider(th, &s.name).WithLabel(text)
	with, ok := layoutOf(call.Args[3]).(*ast.CallExpr)
	if !ok {
		return nil
	}
	m, ok := with.Fun.(*ast.SelectorExpr)
	if !ok || m.Sel.Name != "WithLabel" || len(with.Args) != 1 {
		return nil
	}
	if t, ok := str(with.Args[0]); !ok || t != label.Text {
		return nil
	}
	in, ok := m.X.(*ast.CallExpr)
	if !ok || !isSel(in.Fun, "fish", "Slider") || len(in.Args) != 2 || !isIdentNamed(in.Args[0], "th") {
		return nil
	}
	name, ok := stateField(in.Args[1])
	if !ok {
		return nil
	}
	return &Node{Kind: Slider, Name: name, Text: label.Text}
}

// layoutOf returns x for x.Layout.
func layoutOf(e ast.Expr) ast.Expr {
	if sel, ok := e.(*ast.SelectorExpr); ok && sel.Sel.Name == "Layout" {
		return sel.X
	}
	return &ast.BadExpr{}
}

func argOr(a []ast.Expr, i int) ast.Expr {
	if i < len(a) {
		return a[i]
	}
	return &ast.BadExpr{}
}

// gauge reads the function Generate writes for a gauge.
func (p *reader) gauge(fl *ast.FuncLit) *Node {
	b := fl.Body.List
	if len(b) < 3 {
		return nil
	}
	as, ok := b[0].(*ast.AssignStmt)
	if !ok || as.Tok != token.DEFINE || len(as.Rhs) != 1 || p.text(as.Lhs[0]) != "g" {
		return nil
	}
	call, ok := as.Rhs[0].(*ast.CallExpr)
	if !ok || !isSel(call.Fun, "controls", "GaugeOf") || len(call.Args) != 3 || !isIdentNamed(call.Args[0], "th") {
		return nil
	}
	name, ok := stateField(call.Args[1])
	if !ok || p.text(call.Args[2]) != "s."+name+"Value" {
		return nil
	}
	n := &Node{Kind: Gauge, Name: name, Max: 100}
	if p.text(b[len(b)-1]) != "return g.Layout(gtx)" {
		return nil
	}
	seen := map[string]bool{}
	for _, st := range b[1 : len(b)-1] {
		as, ok := st.(*ast.AssignStmt)
		if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 {
			return nil
		}
		key := strings.TrimPrefix(p.text(as.Lhs[0]), "g.")
		if seen[key] {
			return nil
		}
		seen[key] = true
		switch key {
		case "Label", "Unit":
			s, ok := str(as.Rhs[0])
			if !ok {
				return nil
			}
			if key == "Label" {
				n.Text = s
			} else {
				n.Hint = s
			}
		case "Min", "Max":
			v, ok := number(as.Rhs[0])
			if !ok {
				return nil
			}
			if key == "Min" {
				n.Min = v
			} else {
				n.Max = v
			}
		default:
			return nil
		}
	}
	if !seen["Label"] {
		return nil
	}
	return n
}

// number reads a number literal, perhaps negative, written as num writes it.
func number(e ast.Expr) (float64, bool) {
	neg := false
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		neg, e = true, u.X
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || (lit.Kind != token.INT && lit.Kind != token.FLOAT) {
		return 0, false
	}
	v, err := strconv.ParseFloat(lit.Value, 64)
	if err != nil || num(v) != lit.Value {
		return 0, false
	}
	if neg {
		v = -v
	}
	return v, true
}

// theme reads a newTheme function as Theme.code writes it.
func (p *reader) theme(d *ast.FuncDecl) {
	t := Theme{Radius: 8, Scale: 1}
	ok := true
	ast.Inspect(d.Body, func(n ast.Node) bool {
		call, isCall := n.(*ast.CallExpr)
		if !isCall {
			return true
		}
		fn, isFish := selName(call.Fun, "fish")
		if !isFish || len(call.Args) != 1 {
			return true
		}
		switch fn {
		case "WithDark", "WithHighContrast":
			v := p.text(call.Args[0])
			if v != "true" && v != "false" {
				ok = false
			}
			if fn == "WithDark" {
				t.Dark = v == "true"
			} else {
				t.HighContrast = v == "true"
			}
		case "WithAccent":
			acc, isSelector := selName(call.Args[0], "fish")
			if !isSelector {
				ok = false
			}
			t.Accent = acc
		}
		return true
	})
	for _, st := range d.Body.List {
		txt := p.text(st)
		switch {
		case strings.HasPrefix(txt, "th.Radius = fish.Radii{"):
			lit := st.(*ast.AssignStmt).Rhs[0].(*ast.CompositeLit)
			for _, el := range lit.Elts {
				if kv, isKV := el.(*ast.KeyValueExpr); isKV && p.text(kv.Key) == "Md" {
					if v, isNum := number(kv.Value); isNum {
						t.Radius = float32(v)
					}
				}
			}
		case txt == "th.Density = fish.Compact":
			t.Compact = true
		case strings.HasPrefix(txt, "for i := range th.Type {"):
			fs := st.(*ast.RangeStmt).Body.List
			if len(fs) == 1 {
				if as, isAs := fs[0].(*ast.AssignStmt); isAs && len(as.Rhs) == 1 {
					if v, isNum := number(as.Rhs[0]); isNum {
						t.Scale = float32(v)
					}
				}
			}
		}
	}
	if ok && t.Accent != "" {
		p.s.Theme = &t
	}
}

// verify writes each read declaration again and keeps as written those
// that don't come out the same.
func (p *reader) verify(layout *ast.FuncDecl, typeDecl *ast.GenDecl, newDecl, themeDecl *ast.FuncDecl) {
	s := p.s
	g := &gen{s: s}
	check := func(d ast.Decl, write func(*strings.Builder)) bool {
		var b strings.Builder
		write(&b)
		return sameTokens(p.declText(d), b.String())
	}
	if s.rawLayout == "" && !check(layout, func(b *strings.Builder) { g.layoutDecl(b) }) {
		s.rawLayout = p.declText(layout)
		s.Root = &Node{Kind: Code, Dims: true, Code: p.text(layout.Body)}
		// Without the layout, no field belongs to a node.
		s.fields = nil
		s.rawType = p.declText(typeDecl)
	}
	if s.rawType == "" && !check(typeDecl, func(b *strings.Builder) { g.typeDecl(b) }) {
		s.rawType = p.declText(typeDecl)
	}
	if newDecl != nil && s.rawNew == "" && !check(newDecl, func(b *strings.Builder) { g.newDecl(b) }) {
		s.rawNew = p.declText(newDecl)
	}
	if themeDecl != nil && s.Theme != nil && !check(themeDecl, func(b *strings.Builder) {
		b.WriteString(s.Theme.code(g.doc("theme", "")))
	}) {
		s.Theme = nil
		for i, o := range s.order {
			if o == "theme" {
				s.order[i] = p.declText(themeDecl)
			}
		}
	}
}

// sameTokens reports whether two pieces of Go have the same tokens,
// comments included.
func sameTokens(a, b string) bool {
	ta, tb := tokens(a), tokens(b)
	if len(ta) != len(tb) {
		return false
	}
	for i := range ta {
		if ta[i] != tb[i] {
			return false
		}
	}
	return true
}

func tokens(src string) []string {
	var s scanner.Scanner
	fset := token.NewFileSet()
	f := fset.AddFile("", -1, len(src))
	s.Init(f, []byte(src), nil, scanner.ScanComments)
	var ts []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return ts
		}
		if tok == token.SEMICOLON && lit == "\n" {
			continue
		}
		if tok == token.COMMENT {
			lit = strings.TrimRight(lit, " \t\r\n")
		}
		ts = append(ts, tok.String()+" "+lit)
	}
}
