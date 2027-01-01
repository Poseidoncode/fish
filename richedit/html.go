// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// htmlRange returns the text between two positions as an HTML fragment: <p>,
// <h1> to <h3>, <ul>, <ol>, <blockquote>, <table>, and <b>, <i>, <u>, <s> and
// <code> for the styles, <a> for links and <img> for pictures. Other
// programs read it from the clipboard.
func (e *Editor) htmlRange(start, end int) string {
	e.init()
	pa, oa := e.locate(start)
	pb, ob := e.locate(end)
	var b strings.Builder
	list := Paragraph // the kind of list open, or Paragraph
	inTable := false
	closeTable := func() {
		if inTable {
			b.WriteString("</table>")
		}
		inTable = false
	}
	closeList := func() {
		switch list {
		case Bullet:
			b.WriteString("</ul>")
		case Numbered:
			b.WriteString("</ol>")
		}
		list = Paragraph
	}
	for i := pa; i <= pb; i++ {
		p := e.paras[i]
		from, to := 0, len(p.text)
		if i == pa {
			from = oa
		}
		if i == pb {
			to = ob
		}
		if list != Paragraph && p.block != list {
			closeList()
		}
		// Part of one cell is text; more is a table.
		if p.block == TableCell && pa != pb {
			tag := "td"
			if p.cell.head {
				tag = "th"
			}
			switch {
			case !inTable || p.cell.starts():
				closeTable()
				inTable = true
				b.WriteString("<table data-richedit><tr>" + strings.Repeat("<"+tag+"></"+tag+">", int(p.cell.col)))
			case p.cell.col == 0:
				b.WriteString("<tr>")
			}
			b.WriteString("<" + tag + ">")
			e.writeLinks(&b, p.text[from:to], p.marks[from:to])
			b.WriteString("</" + tag + ">")
			if p.cell.col == p.cell.cols-1 || i == pb {
				b.WriteString("</tr>")
			}
			continue
		}
		closeTable()
		tag := "p"
		switch p.block {
		case Heading1:
			tag = "h1"
		case Heading2:
			tag = "h2"
		case Heading3:
			tag = "h3"
		case Quote:
			tag = "blockquote"
		case Bullet, Numbered:
			if list == Paragraph {
				list = p.block
				if p.block == Bullet {
					b.WriteString("<ul>")
				} else {
					b.WriteString("<ol>")
				}
			}
			tag = "li"
		}
		b.WriteString("<" + tag + ">")
		e.writeLinks(&b, p.text[from:to], p.marks[from:to])
		b.WriteString("</" + tag + ">")
	}
	closeList()
	closeTable()
	return b.String()
}

var inlineTags = []struct {
	m   Inline
	tag string
}{{Bold, "b"}, {Italic, "i"}, {Underline, "u"}, {Strike, "s"}, {Code, "code"}}

// writeLinks writes a paragraph's text, its links around the runs of
// styles. Addresses that safeURL refuses are left out.
func (e *Editor) writeLinks(b *strings.Builder, text []rune, marks []mark) {
	for i := 0; i < len(text); {
		j := i
		for j < len(text) && marks[j].link() == marks[i].link() {
			j++
		}
		u := e.url(marks[i])
		if u = cleanURL(u); safeURL(u) {
			b.WriteString(`<a href="` + html.EscapeString(u) + `">`)
		}
		e.writeRuns(b, text[i:j], marks[i:j])
		if safeURL(u) {
			b.WriteString("</a>")
		}
		i = j
	}
}

// writeRuns writes runs of text of equal style, each in its own tags.
func (e *Editor) writeRuns(b *strings.Builder, text []rune, marks []mark) {
	for i := 0; i < len(text); {
		if marks[i].pic() != 0 {
			e.writePicture(b, e.picture(marks[i]))
			i++
			continue
		}
		j := i
		for j < len(text) && marks[j] == marks[i] {
			j++
		}
		for _, t := range inlineTags {
			if marks[i].inline()&t.m != 0 {
				b.WriteString("<" + t.tag + ">")
			}
		}
		b.WriteString(html.EscapeString(string(text[i:j])))
		for k := len(inlineTags) - 1; k >= 0; k-- {
			if marks[i].inline()&inlineTags[k].m != 0 {
				b.WriteString("</" + inlineTags[k].tag + ">")
			}
		}
		i = j
	}
}

// webURL reports whether u is a web address.
func webURL(u string) bool {
	l := strings.ToLower(u)
	return (strings.HasPrefix(l, "http:") || strings.HasPrefix(l, "https:")) && safeURL(u)
}

// writePicture writes a picture. Only a web address is one to other
// programs; another name may be a file of the user's, so it goes in an
// attribute that only an editor that knows it reads.
func (e *Editor) writePicture(b *strings.Builder, p Picture) {
	attr := "data-richedit"
	if webURL(p.Src) {
		attr = "src"
	}
	b.WriteString("<img " + attr + `="` + html.EscapeString(p.Src) + `" alt="` + html.EscapeString(p.Alt) + `">`)
}

// image reads <img>. A paste can't make the program load anything but a
// web address, or what the editor showed before.
func (h *htmlReader) image(n *html.Node, m mark, pre bool) {
	var src, own, alt string
	for _, a := range n.Attr {
		switch a.Key {
		case "src":
			src = cleanURL(a.Val)
		case "data-richedit":
			own = cleanURL(a.Val)
		case "alt":
			alt = a.Val
		}
	}
	switch {
	case own != "" && h.editor.knowsPicture(own):
		src = own
	case !webURL(src):
		h.text(alt, m, pre)
		return
	}
	if p, ok := newPicture(src, alt); ok {
		h.open = true
		h.cur.text = append(h.cur.text, pictureRune)
		h.cur.marks = append(h.cur.marks, m|h.editor.picTo(p))
	}
}

// parseHTML reads the paragraphs of an HTML document or fragment, as
// browsers, word processors and other editors put it on the clipboard.
// Styles it doesn't know are dropped, and its text is kept.
func (e *Editor) parseHTML(s string) []para {
	root, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return nil
	}
	h := &htmlReader{editor: e}
	h.walk(root, 0, Paragraph, false)
	h.flush()
	return h.out
}

type htmlReader struct {
	editor *Editor
	out    []para
	cur    para
	block  Block
	// open is whether cur holds a paragraph, even an empty one.
	open bool
}

func (h *htmlReader) flush() {
	if h.open && len(h.cur.text) > 0 {
		// Trailing space is a line's end, not text.
		for n := len(h.cur.text); n > 0 && h.cur.text[n-1] == ' '; n-- {
			h.cur.text, h.cur.marks = h.cur.text[:n-1], h.cur.marks[:n-1]
		}
		if len(h.cur.text) > 0 {
			h.cur.block = h.block
			h.out = append(h.out, h.cur)
		}
	}
	h.cur, h.open = para{}, false
}

func (h *htmlReader) text(s string, m mark, pre bool) {
	for _, r := range s {
		switch {
		case r == '\r':
			continue
		case pre && r == '\n':
			h.flush()
			h.open = true
			continue
		case r == ' ' || r == '\t' || r == '\n' || r == '\u00a0' && !pre:
			if !pre && (len(h.cur.text) == 0 || h.cur.text[len(h.cur.text)-1] == ' ') {
				continue
			}
			r = ' '
		}
		h.open = true
		h.cur.text = append(h.cur.text, r)
		h.cur.marks = append(h.cur.marks, m)
	}
}

// styleMarks returns the styles an inline style attribute asks for.
func styleMarks(style string) Inline {
	var m Inline
	for _, decl := range strings.Split(strings.ToLower(style), ";") {
		k, v, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "font-weight":
			if n, err := strconv.Atoi(v); v == "bold" || v == "bolder" || err == nil && n >= 600 {
				m |= Bold
			}
		case "font-style":
			if v == "italic" || v == "oblique" {
				m |= Italic
			}
		case "text-decoration", "text-decoration-line":
			if strings.Contains(v, "underline") {
				m |= Underline
			}
			if strings.Contains(v, "line-through") {
				m |= Strike
			}
		case "font-family":
			if strings.Contains(v, "monospace") {
				m |= Code
			}
		}
	}
	return m
}

func (h *htmlReader) walk(n *html.Node, m mark, block Block, pre bool) {
	switch n.Type {
	case html.TextNode:
		h.block = block
		h.text(n.Data, m, pre)
		return
	case html.ElementNode:
		switch n.DataAtom {
		case atom.Head, atom.Style, atom.Script, atom.Title, atom.Meta, atom.Template, atom.Noscript:
			return
		case atom.Table:
			if h.table(n, m) {
				return
			}
		case atom.Br:
			h.block = block
			h.flush()
			h.open = true
			return
		case atom.Img:
			h.block = block
			h.image(n, m, pre)
			return
		}
		for _, a := range n.Attr {
			if a.Key == "style" {
				m |= mark(styleMarks(a.Val))
			}
		}
		switch n.DataAtom {
		case atom.A:
			for _, a := range n.Attr {
				if u := cleanURL(a.Val); a.Key == "href" && safeURL(u) {
					m = m.unlinked() | h.editor.linkTo(u)
				}
			}
		case atom.B, atom.Strong:
			m |= mark(Bold)
		case atom.I, atom.Em, atom.Cite, atom.Var:
			m |= mark(Italic)
		case atom.U, atom.Ins:
			m |= mark(Underline)
		case atom.S, atom.Strike, atom.Del:
			m |= mark(Strike)
		case atom.Code, atom.Kbd, atom.Tt, atom.Samp:
			m |= mark(Code)
		case atom.Pre:
			pre = true
			m |= mark(Code)
		}
		kind, isBlock := block, false
		switch n.DataAtom {
		case atom.H1:
			kind, isBlock = Heading1, true
		case atom.H2:
			kind, isBlock = Heading2, true
		case atom.H3, atom.H4, atom.H5, atom.H6:
			kind, isBlock = Heading3, true
		case atom.Blockquote:
			kind, isBlock = Quote, true
		case atom.Ul:
			kind, isBlock = Bullet, true
		case atom.Ol:
			kind, isBlock = Numbered, true
		case atom.P, atom.Div, atom.Li, atom.Tr, atom.Pre, atom.Table, atom.Section,
			atom.Article, atom.Header, atom.Footer, atom.Dd, atom.Dt, atom.Dl, atom.Figure, atom.Hr:
			isBlock = true
		}
		if isBlock {
			h.block = block
			h.flush()
			// Bold wrappers of a whole heading add nothing to read back.
			if kind >= Heading1 && kind <= Heading3 {
				m &^= mark(Bold)
			}
		}
		if n.DataAtom == atom.Li && (block == Bullet || block == Numbered) {
			kind = block
		}
		if n.DataAtom == atom.Ul || n.DataAtom == atom.Ol {
			// The list kind goes to its items; the list itself holds none.
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				h.walk(c, m, kind, pre)
			}
			h.block = block
			h.flush()
			return
		}
		if isBlock && n.DataAtom != atom.Li && block != Bullet && block != Numbered {
			block = kind
		} else if isBlock && (kind == Bullet || kind == Numbered) {
			block = kind
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		h.walk(c, m, block, pre)
	}
	if n.Type == html.ElementNode {
		switch n.DataAtom {
		case atom.P, atom.Div, atom.Li, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6,
			atom.Blockquote, atom.Pre, atom.Tr, atom.Table, atom.Section, atom.Article,
			atom.Header, atom.Footer, atom.Dd, atom.Dt, atom.Dl, atom.Figure:
			h.block = block
			h.flush()
		}
	}
}

// insertParas puts paragraphs in place of the selection. One paragraph
// joins the text it lands in, as typed text does; several keep their
// kinds. A table's cell takes them all as one line.
func (e *Editor) insertParas(ins []para) {
	if len(ins) == 0 {
		return
	}
	e.record("insert")
	start, end := e.Selection()
	pa, oa := e.locate(start)
	pb, ob := e.locate(end)
	if start != end && (e.paras[pa].block == TableCell || e.paras[pb].block == TableCell) {
		// Cells stay; the text goes in what is left at the start.
		e.replace(start, end, "", 0)
		pa, oa = e.locate(e.caret)
		pb, ob = pa, oa
	}
	first, last := e.paras[pa], e.paras[pb]
	if first.block == TableCell && len(ins) > 1 {
		ins = []para{joinParas(ins)}
	}
	var out []para
	at, off := 0, 0 // where the caret goes: a paragraph of out
	if len(ins) == 1 {
		out = []para{{
			text:  slices.Concat(first.text[:oa], ins[0].text, last.text[ob:]),
			marks: slices.Concat(first.marks[:oa], ins[0].marks, last.marks[ob:]),
			block: first.block,
			cell:  first.cell,
		}}
		off = oa + len(ins[0].text)
	} else {
		out = slices.Clone(ins)
		// A table's cells take none of the text around them.
		switch head := &out[0]; {
		case head.block != TableCell:
			head.text = slices.Concat(first.text[:oa], head.text)
			head.marks = slices.Concat(first.marks[:oa], head.marks)
			if oa > 0 {
				head.block = first.block
			}
		case oa > 0:
			out = slices.Insert(out, 0, para{text: slices.Clone(first.text[:oa]), marks: slices.Clone(first.marks[:oa]), block: first.block})
		}
		at = len(out) - 1
		if tail := &out[at]; tail.block != TableCell {
			off = len(tail.text)
			tail.text = slices.Concat(tail.text, last.text[ob:])
			tail.marks = slices.Concat(tail.marks, last.marks[ob:])
		} else {
			after := para{text: slices.Clone(last.text[ob:]), marks: slices.Clone(last.marks[ob:]), block: last.block}
			if len(after.text) == 0 {
				after.block = Paragraph
			}
			out = append(out, after)
			at++
		}
	}
	e.splice(pa, pb+1, out...)
	e.caret = e.position(pa+at, off)
	e.anchor = e.caret
	e.lastEdit = ""
	e.edited()
}

// joinParas makes one paragraph of several, with spaces between them.
func joinParas(ps []para) para {
	var p para
	for i, q := range ps {
		if i > 0 && len(p.text) > 0 && len(q.text) > 0 {
			p.text, p.marks = append(p.text, ' '), append(p.marks, 0)
		}
		p.text, p.marks = append(p.text, q.text...), append(p.marks, q.marks...)
	}
	return p
}

// table reads <table> as a table of the editor's. It reports false for
// one that only lays a page out, with one column or tables inside it:
// that is read as paragraphs.
func (h *htmlReader) table(n *html.Node, m mark) bool {
	own := slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "data-richedit" })
	var rows [][]*html.Node // a nil cell is one that another spans
	var caption *html.Node
	cols, nested := 0, false
	var find func(*html.Node)
	find = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			switch c.DataAtom {
			case atom.Table:
				nested = true
			case atom.Caption:
				caption = c
				continue
			case atom.Tr:
				rows = append(rows, nil)
			case atom.Td, atom.Th:
				if len(rows) == 0 {
					continue
				}
				row := &rows[len(rows)-1]
				*row = append(*row, c)
				for _, a := range c.Attr {
					if span, err := strconv.Atoi(a.Val); a.Key == "colspan" && err == nil {
						for range min(span, maxCols+1) - 1 {
							*row = append(*row, nil)
						}
					}
				}
				cols = max(cols, len(*row))
			}
			find(c)
		}
	}
	find(n)
	if nested || cols > maxCols || cols < 2 && !(own && cols == 1) {
		return false
	}
	h.flush()
	if caption != nil {
		h.walk(caption, m, Paragraph, false)
		h.flush()
	}
	rows = slices.DeleteFunc(rows, func(r []*html.Node) bool { return len(r) == 0 })
	for r, row := range rows {
		for c := range cols {
			p := newCell(c, cols, r == 0)
			if c < len(row) && row[c] != nil {
				in := &htmlReader{editor: h.editor}
				cm := m
				for _, a := range row[c].Attr {
					if a.Key == "style" {
						cm |= mark(styleMarks(a.Val))
					}
				}
				// A header is bold as it is.
				if r == 0 {
					cm &^= mark(Bold)
				}
				for child := row[c].FirstChild; child != nil; child = child.NextSibling {
					in.walk(child, cm, Paragraph, false)
				}
				in.flush()
				q := joinParas(in.out)
				p.text, p.marks = q.text, q.marks
			}
			h.out = append(h.out, p)
		}
	}
	return true
}
