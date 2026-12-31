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
// <h1> to <h3>, <ul>, <ol>, <blockquote>, and <b>, <i>, <u>, <s> and
// <code> for the styles. Other programs read it from the clipboard.
func (e *Editor) htmlRange(start, end int) string {
	e.init()
	pa, oa := e.locate(start)
	pb, ob := e.locate(end)
	var b strings.Builder
	list := Paragraph // the kind of list open, or Paragraph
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
		writeRuns(&b, p.text[from:to], p.marks[from:to])
		b.WriteString("</" + tag + ">")
	}
	closeList()
	return b.String()
}

var inlineTags = []struct {
	m   Inline
	tag string
}{{Bold, "b"}, {Italic, "i"}, {Underline, "u"}, {Strike, "s"}, {Code, "code"}}

// writeRuns writes runs of text of equal style, each in its own tags.
func writeRuns(b *strings.Builder, text []rune, marks []Inline) {
	for i := 0; i < len(text); {
		j := i
		for j < len(text) && marks[j] == marks[i] {
			j++
		}
		for _, t := range inlineTags {
			if marks[i]&t.m != 0 {
				b.WriteString("<" + t.tag + ">")
			}
		}
		b.WriteString(html.EscapeString(string(text[i:j])))
		for k := len(inlineTags) - 1; k >= 0; k-- {
			if marks[i]&inlineTags[k].m != 0 {
				b.WriteString("</" + inlineTags[k].tag + ">")
			}
		}
		i = j
	}
}

// parseHTML reads the paragraphs of an HTML document or fragment, as
// browsers, word processors and other editors put it on the clipboard.
// Styles it doesn't know are dropped, and its text is kept.
func parseHTML(s string) []para {
	root, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return nil
	}
	h := &htmlReader{}
	h.walk(root, 0, Paragraph, false)
	h.flush()
	return h.out
}

type htmlReader struct {
	out   []para
	cur   para
	block Block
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

func (h *htmlReader) text(s string, m Inline, pre bool) {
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

func (h *htmlReader) walk(n *html.Node, m Inline, block Block, pre bool) {
	switch n.Type {
	case html.TextNode:
		h.block = block
		h.text(n.Data, m, pre)
		return
	case html.ElementNode:
		switch n.DataAtom {
		case atom.Head, atom.Style, atom.Script, atom.Title, atom.Meta, atom.Template, atom.Noscript:
			return
		case atom.Br:
			h.block = block
			h.flush()
			h.open = true
			return
		}
		for _, a := range n.Attr {
			if a.Key == "style" {
				m |= styleMarks(a.Val)
			}
		}
		switch n.DataAtom {
		case atom.B, atom.Strong:
			m |= Bold
		case atom.I, atom.Em, atom.Cite, atom.Var:
			m |= Italic
		case atom.U, atom.Ins:
			m |= Underline
		case atom.S, atom.Strike, atom.Del:
			m |= Strike
		case atom.Code, atom.Kbd, atom.Tt, atom.Samp:
			m |= Code
		case atom.Pre:
			pre = true
			m |= Code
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
				m &^= Bold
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
// kinds.
func (e *Editor) insertParas(ins []para) {
	if len(ins) == 0 {
		return
	}
	e.record("insert")
	start, end := e.Selection()
	pa, oa := e.locate(start)
	pb, ob := e.locate(end)
	first, last := e.paras[pa], e.paras[pb]
	n := len(ins) - 1
	for _, p := range ins {
		n += len(p.text)
	}
	cat := func(a, b []rune) []rune { return slices.Concat(a, b) }
	catm := func(a, b []Inline) []Inline { return slices.Concat(a, b) }
	var out []para
	if len(ins) == 1 {
		out = []para{{
			text:  slices.Concat(first.text[:oa], ins[0].text, last.text[ob:]),
			marks: slices.Concat(first.marks[:oa], ins[0].marks, last.marks[ob:]),
			block: first.block,
		}}
	} else {
		head := para{text: cat(first.text[:oa], ins[0].text), marks: catm(first.marks[:oa], ins[0].marks), block: first.block}
		if oa == 0 {
			head.block = ins[0].block
		}
		out = append(out, head)
		out = append(out, ins[1:len(ins)-1]...)
		li := ins[len(ins)-1]
		out = append(out, para{text: cat(li.text, last.text[ob:]), marks: catm(li.marks, last.marks[ob:]), block: li.block})
	}
	e.paras = slices.Replace(e.paras, pa, pb+1, out...)
	e.caret, e.anchor = start+n, start+n
	e.lastEdit = ""
	e.edited()
}
