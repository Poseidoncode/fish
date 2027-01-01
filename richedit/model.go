// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Poseidoncode/loaves/op/paint"
)

// Inline is a set of styles of text.
type Inline uint8

// The inline styles.
const (
	Bold Inline = 1 << iota
	Italic
	Underline
	Strike
	Code
)

// Block is the kind of a paragraph.
type Block uint8

// The kinds of paragraph.
const (
	Paragraph Block = iota
	Heading1
	Heading2
	Heading3
	Bullet
	Numbered
	Quote
	// TableCell is a cell of a table. InsertTable makes one; SetBlock
	// leaves cells as they are.
	TableCell
)

// para is one paragraph: its runes, each rune's styles, its kind. The
// runes and styles are never changed in place once the paragraph is in
// the text: an edit gives the paragraph new slices. So an undo step can
// keep a paragraph without copying its text, and the layout of a
// paragraph whose slices didn't change is kept.
type para struct {
	text  []rune
	marks []mark
	block Block
	cell  cell
}

// change is a step of undo or redo. It puts the paragraphs old in place
// of the n paragraphs from at on, and the caret back where it was. It
// holds only what an edit changed, so a step in a long text takes no
// more time and memory than in a short one.
type change struct {
	at, n         int
	old           []para
	caret, anchor int
}

// maxUndo is how many edits can be taken back.
const maxUndo = 500

// Editor is the state of a rich text editor. The zero Editor is empty.
type Editor struct {
	paras []para
	// caret and anchor are positions in the text as one string, with a
	// newline between paragraphs; the selection lies between them.
	caret, anchor int
	// typing holds the styles of the next typed text when set.
	typing    mark
	typingSet bool
	// lastEdit names the last edit, so typing makes one undo step.
	lastEdit   string
	undo, redo []change
	version    int
	changed    bool

	// urls are the addresses of the links, by number. Undo steps use
	// the numbers too, so only a new text empties the table.
	urls     []string
	urlIndex map[string]int
	// pics are the pictures, by number, and pixels what they look like,
	// by their names.
	pics     []Picture
	picIndex map[Picture]int
	pixels   map[string]paint.ImageOp

	view  view
	input input
}

func (e *Editor) init() {
	if len(e.paras) == 0 {
		e.paras = []para{{}}
	}
}

// Changed reports whether the text changed since the last call.
func (e *Editor) Changed() bool {
	c := e.changed
	e.changed = false
	return c
}

// Len returns the length of the text in runes, a newline between
// paragraphs counting as one.
func (e *Editor) Len() int {
	e.init()
	n := len(e.paras) - 1
	for _, p := range e.paras {
		n += len(p.text)
	}
	return n
}

// locate returns the paragraph and offset of a position.
func (e *Editor) locate(pos int) (int, int) {
	e.init()
	pos = max(0, pos)
	for i, p := range e.paras {
		if pos <= len(p.text) {
			return i, pos
		}
		pos -= len(p.text) + 1
	}
	last := len(e.paras) - 1
	return last, len(e.paras[last].text)
}

// position returns the position of a paragraph's offset.
func (e *Editor) position(para, off int) int {
	pos := 0
	for i := range para {
		pos += len(e.paras[i].text) + 1
	}
	return pos + off
}

// Selection returns the selection's start and end, start first.
func (e *Editor) Selection() (start, end int) {
	return min(e.caret, e.anchor), max(e.caret, e.anchor)
}

// Caret returns the caret's position.
func (e *Editor) Caret() int { return e.caret }

// SetCaret sets the caret, and the selection's other end at anchor.
func (e *Editor) SetCaret(caret, anchor int) {
	n := e.Len()
	e.caret, e.anchor = max(0, min(n, caret)), max(0, min(n, anchor))
	e.typingSet = false
	e.lastEdit = ""
	e.view.scrollToCaret = true
}

// Text returns the text without styles, paragraphs on lines of their
// own. A picture is the one rune U+FFFC.
func (e *Editor) Text() string {
	e.init()
	var b strings.Builder
	for i, p := range e.paras {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(string(p.text))
	}
	return b.String()
}

// textRange returns the text between two positions, a picture as the one
// rune that stands for it.
func (e *Editor) textRange(start, end int) string { return e.plain(start, end, false) }

// plain returns the text between two positions, with alt each picture as
// the text that says what it shows.
func (e *Editor) plain(start, end int, alt bool) string {
	pa, oa := e.locate(start)
	pb, ob := e.locate(end)
	var b strings.Builder
	for i := pa; i <= pb; i++ {
		t := e.paras[i].text
		from, to := 0, len(t)
		if i == pa {
			from = oa
		}
		if i == pb {
			to = ob
		}
		if i > pa {
			// To other programs a row's cells are apart by tabs.
			if alt && e.paras[i].cell.col > 0 {
				b.WriteByte('\t')
			} else {
				b.WriteByte('\n')
			}
		}
		if !alt {
			b.WriteString(string(t[from:to]))
			continue
		}
		for j := from; j < to; j++ {
			if m := e.paras[i].marks[j]; m.pic() != 0 {
				b.WriteString(e.picture(m).Alt)
			} else {
				b.WriteRune(t[j])
			}
		}
	}
	return b.String()
}

// record starts an undo step before an edit; edits of the same kind in a
// row, such as typed letters, make one step. splice fills it in.
func (e *Editor) record(kind string) {
	e.init()
	if kind != "" && kind == e.lastEdit {
		return
	}
	e.lastEdit = kind
	if len(e.undo) == maxUndo {
		e.undo = slices.Delete(e.undo, 0, 1)
	}
	e.undo = append(e.undo, change{caret: e.caret, anchor: e.anchor})
	e.redo = nil
}

// splice puts paragraphs in place of those from i up to j. Every edit
// changes the text through it, so that the last undo step knows what was
// there before.
func (e *Editor) splice(i, j int, with ...para) {
	if n := len(e.undo); n > 0 {
		e.undo[n-1].cover(e.paras, i, j, len(with))
	}
	e.paras = slices.Replace(e.paras, i, j, with...)
}

// cover makes the step take back one more change of the text ps: n
// paragraphs are about to stand in place of those from i up to j.
func (c *change) cover(ps []para, i, j, n int) {
	if c.n == 0 && len(c.old) == 0 {
		c.at = i // nothing changed so far
	}
	// The step covers the paragraphs from lo up to hi: its own, those
	// about to change, and any between the two.
	lo, hi := min(c.at, i), max(c.at+c.n, j)
	if lo < c.at || hi > c.at+c.n {
		c.old = slices.Concat(ps[lo:c.at], c.old, ps[c.at+c.n:hi])
	}
	c.at, c.n = lo, hi-lo-(j-i)+n
}

func (e *Editor) edited() {
	e.version++
	e.changed = true
	e.view.scrollToCaret = true
}

// Undo takes back the last edit.
func (e *Editor) Undo() { e.step(&e.undo, &e.redo) }

// Redo makes the edit Undo took back again.
func (e *Editor) Redo() { e.step(&e.redo, &e.undo) }

// CanUndo and CanRedo report whether Undo and Redo have anything to do.
func (e *Editor) CanUndo() bool { return len(e.undo) > 0 }

// CanRedo reports whether Redo has anything to do.
func (e *Editor) CanRedo() bool { return len(e.redo) > 0 }

// step makes the last change of one list, and puts the one that takes it
// back at the end of the other.
func (e *Editor) step(from, to *[]change) {
	last := len(*from) - 1
	if last < 0 {
		return
	}
	c := (*from)[last]
	*from = slices.Delete(*from, last, last+1)
	*to = append(*to, change{
		at: c.at, n: len(c.old), old: slices.Clone(e.paras[c.at : c.at+c.n]),
		caret: e.caret, anchor: e.anchor,
	})
	e.paras = slices.Replace(e.paras, c.at, c.at+c.n, c.old...)
	e.caret, e.anchor = c.caret, c.anchor
	e.lastEdit = ""
	e.typingSet = false
	e.edited()
}

// marksAt returns the styles typed text gets at the caret: the typing
// styles if set, else those of the rune before the caret.
func (e *Editor) marksAt() mark {
	if e.typingSet {
		return e.typing
	}
	p, o := e.locate(min(e.caret, e.anchor))
	marks := e.paras[p].marks
	if o > 0 {
		// Text typed at the end of a link is not part of it.
		m := marks[o-1]
		if m.link() != 0 && (o == len(marks) || marks[o].link() != m.link()) {
			m = m.unlinked()
		}
		return m.typed()
	}
	if o < len(marks) {
		return marks[o].unlinked().typed() &^ mark(Code)
	}
	return 0
}

// replace puts text, with marks, in place of the runes between start and
// end. Newlines in text start new paragraphs of the first one's kind; in
// a table's cell they are spaces. The cells of a table that is selected
// in part stay, without their text; one selected from end to end goes.
func (e *Editor) replace(start, end int, txt string, marks mark) {
	e.init()
	if start > end {
		start, end = end, start
	}
	pa, oa := e.locate(start)
	pb, ob := e.locate(end)
	first := e.paras[pa]
	last := e.paras[pb]
	var aTo, bFrom int
	if pa != pb {
		whole := func(from, to int) bool {
			return (pa < from || pa == from && oa == 0) && (pb >= to || pb == to-1 && ob == len(last.text))
		}
		if first.block == TableCell {
			var from int
			if from, aTo = e.tableAt(pa); whole(from, aTo) {
				first, oa = para{}, 0
			}
		}
		if last.block == TableCell {
			var to int
			if bFrom, to = e.tableAt(pb); whole(bFrom, to) {
				last, ob = para{}, 0
			}
		}
	}
	// Cells keep the two ends apart.
	apart := pa != pb && (first.block == TableCell || last.block == TableCell)
	txt = strings.ReplaceAll(txt, "\r", "")
	if first.block == TableCell {
		txt = strings.ReplaceAll(txt, "\n", " ")
	}
	pieces := strings.Split(txt, "\n")
	var out []para
	for i, piece := range pieces {
		p := para{block: first.block, cell: first.cell}
		if i == 0 {
			p.text = append(p.text, first.text[:oa]...)
			p.marks = append(p.marks, first.marks[:oa]...)
		}
		for _, r := range piece {
			p.text = append(p.text, r)
			p.marks = append(p.marks, marks)
		}
		if i == len(pieces)-1 && !apart {
			p.text = append(p.text, last.text[ob:]...)
			p.marks = append(p.marks, last.marks[ob:]...)
		}
		out = append(out, p)
	}
	if apart {
		for i := pa + 1; i < pb; i++ {
			if c := &e.paras[i]; c.block == TableCell && (first.block == TableCell && i < aTo || last.block == TableCell && i >= bFrom) {
				out = append(out, para{block: TableCell, cell: c.cell})
			}
		}
		out = append(out, para{
			text: slices.Clone(last.text[ob:]), marks: slices.Clone(last.marks[ob:]),
			block: last.block, cell: last.cell,
		})
	}
	e.splice(pa, pb+1, out...)
	n := utf8.RuneCountInString(txt)
	e.caret, e.anchor = start+n, start+n
	e.edited()
}

// Insert puts text in place of the selection, with the styles of the
// text before it, as typing does.
func (e *Editor) Insert(txt string) {
	e.record("insert")
	start, end := e.Selection()
	e.replace(start, end, txt, e.marksAt())
	e.lastEdit = ""
}

// Styles returns the styles at the caret, or those every rune of the
// selection has.
func (e *Editor) Styles() Inline {
	start, end := e.Selection()
	if start == end {
		return e.marksAt().inline()
	}
	all := Bold | Italic | Underline | Strike | Code
	e.each(start, end, func(p *para, i int) { all &= p.marks[i].inline() })
	return all
}

// each calls f for each rune between two positions.
func (e *Editor) each(start, end int, f func(p *para, i int)) {
	pa, oa := e.locate(start)
	pb, ob := e.locate(end)
	for pi := pa; pi <= pb; pi++ {
		p := &e.paras[pi]
		from, to := 0, len(p.text)
		if pi == pa {
			from = oa
		}
		if pi == pb {
			to = ob
		}
		for i := from; i < to; i++ {
			f(p, i)
		}
	}
}

// ToggleStyle sets a style on the selection, or takes it off when every
// rune has it. Without a selection it applies to the next typed text.
func (e *Editor) ToggleStyle(s Inline) {
	e.init()
	start, end := e.Selection()
	on := e.Styles()&s == 0
	if start == end {
		e.typing = e.marksAt()
		if on {
			e.typing |= mark(s)
		} else {
			e.typing &^= mark(s)
		}
		e.typingSet = true
		return
	}
	e.restyle(start, end, func(m mark) mark {
		if on {
			return m | mark(s)
		}
		return m &^ mark(s)
	})
}

// BlockAt returns the kind of the caret's paragraph.
func (e *Editor) BlockAt() Block {
	p, _ := e.locate(e.caret)
	return e.paras[p].block
}

// SetBlock makes the selected paragraphs of kind b, or plain paragraphs
// when they all are of kind b already.
func (e *Editor) SetBlock(b Block) {
	e.init()
	start, end := e.Selection()
	pa, _ := e.locate(start)
	pb, _ := e.locate(end)
	all, any := true, false
	for i := pa; i <= pb; i++ {
		if e.paras[i].block != TableCell {
			any, all = true, all && e.paras[i].block == b
		}
	}
	if !any || b >= TableCell {
		return
	}
	if all {
		b = Paragraph
	}
	e.record("")
	e.setBlock(pa, pb+1, b)
}

// setBlock makes the paragraphs from i up to j of kind b.
func (e *Editor) setBlock(i, j int, b Block) {
	ps := slices.Clone(e.paras[i:j])
	for k := range ps {
		if ps[k].block != TableCell {
			ps[k].block = b
		}
	}
	e.splice(i, j, ps...)
	e.edited()
}

// SetText replaces the text with plain paragraphs.
func (e *Editor) SetText(s string) {
	e.undo, e.redo = nil, nil
	e.urls, e.urlIndex = nil, nil
	e.pics, e.picIndex = nil, nil
	e.paras = []para{{}}
	e.replace(0, 0, s, 0)
	e.caret, e.anchor = 0, 0
	e.lastEdit, e.typingSet = "", false
}

// Markdown returns the text as Markdown: "#" headings, "-" and "1."
// lists, ">" quotes, **bold**, *italic*, <u>underlined</u>, ~~struck~~,
// `code`, [links](https://example.com) and ![pictures](name.png).
// SetMarkdown reads it back unchanged.
func (e *Editor) Markdown() string {
	e.init()
	var b strings.Builder
	num := 0
	for i, p := range e.paras {
		inRow := p.block == TableCell && !p.cell.starts()
		if i > 0 && !(inRow && p.cell.col > 0) {
			b.WriteByte('\n')
			// A blank line between paragraphs, not between list items
			// or a table's rows.
			prev := e.paras[i-1].block
			if !(isList(prev) && prev == p.block) && !inRow {
				b.WriteByte('\n')
			}
		}
		if p.block == Numbered {
			num++
		} else {
			num = 0
		}
		switch p.block {
		case Heading1:
			b.WriteString("# ")
		case Heading2:
			b.WriteString("## ")
		case Heading3:
			b.WriteString("### ")
		case Bullet:
			b.WriteString("- ")
		case Numbered:
			b.WriteString(strconv.Itoa(num) + ". ")
		case Quote:
			b.WriteString("> ")
		}
		if p.block == Paragraph && len(p.text) == 0 && len(e.paras) > 1 {
			// An empty paragraph would read as a blank line; a lone
			// backslash, a line break in Markdown, keeps it.
			b.WriteByte('\\')
			continue
		}
		if p.block != TableCell {
			e.writeInline(&b, p)
			continue
		}
		if p.cell.col == 0 {
			b.WriteByte('|')
		}
		var c strings.Builder
		e.writeInline(&c, p)
		b.WriteString(" " + escapePipes(c.String()) + " |")
		if p.cell.head && p.cell.col == p.cell.cols-1 {
			b.WriteString("\n|" + strings.Repeat(" --- |", int(p.cell.cols)))
		}
	}
	return b.String()
}

// writeInline writes a paragraph's text with its inline markers.
func (e *Editor) writeInline(b *strings.Builder, p para) {
	var open []Inline
	link := mark(0) // the link open, as a mark without styles
	closeLink := func() {
		open = transition(b, open, 0)
		if link != 0 {
			b.WriteString("](" + escapeURL(e.url(link)) + ")")
		}
	}
	for j, r := range p.text {
		m := p.marks[j]
		if l := m & linkMask; l != link {
			closeLink()
			if link = l; link != 0 {
				b.WriteByte('[')
			}
		}
		inline := m.inline()
		if m.pic() != 0 {
			inline &^= Code // a style of letters; "`" would hide "!["
		}
		open = transition(b, open, inline)
		if m.pic() != 0 {
			pic := e.picture(m)
			b.WriteString("![" + altReplacer.Replace(pic.Alt) + "](" + escapeURL(pic.Src) + ")")
			continue
		}
		// A "!" before a link would make it a picture.
		bang := r == '!' && j+1 < len(p.text) && p.marks[j+1]&linkMask != 0 && p.marks[j+1]&linkMask != link
		if bang || strings.ContainsRune(specials, r) || r == ']' && link != 0 || j == 0 && startsBlock(p.text) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	closeLink()
}

// specials are the characters Markdown writes after a backslash.
const specials = "\\*~`<["

func isList(b Block) bool { return b == Bullet || b == Numbered }

// startsBlock reports whether a paragraph's text would read as a block
// marker at the start of a line.
func startsBlock(t []rune) bool {
	if len(t) == 0 {
		return false
	}
	switch t[0] {
	case '#', '-', '>', '+', '|':
		return true
	}
	i := 0
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	return i > 0 && i < len(t) && t[i] == '.'
}

// order is the nesting order of inline markers.
var order = [...]Inline{Bold, Italic, Underline, Strike, Code}

func marker(s Inline, opening bool) string {
	switch s {
	case Bold:
		return "**"
	case Italic:
		return "*"
	case Underline:
		if opening {
			return "<u>"
		}
		return "</u>"
	case Strike:
		return "~~"
	}
	return "`"
}

// transition closes the open styles not in m, innermost first, and
// opens those of m not yet open. A style that stays is never closed and
// opened again: SetMarkdown reads each marker as a switch, and "****"
// (bold, then bold again) would read differently from "*" "**" "*".
func transition(b *strings.Builder, open []Inline, m Inline) []Inline {
	kept := open[:0:0]
	for i := len(open) - 1; i >= 0; i-- {
		if m&open[i] == 0 {
			b.WriteString(marker(open[i], false))
		}
	}
	have := Inline(0)
	for _, s := range open {
		if m&s != 0 {
			kept = append(kept, s)
			have |= s
		}
	}
	for _, s := range order {
		if m&s != 0 && have&s == 0 {
			b.WriteString(marker(s, true))
			kept = append(kept, s)
		}
	}
	return kept
}

// SetMarkdown replaces the text with Markdown as Markdown writes it.
// Other Markdown reads as plain text, apart from these markers.
func (e *Editor) SetMarkdown(md string) {
	e.paras = e.paras[:0]
	e.urls, e.urlIndex = nil, nil
	e.pics, e.picIndex = nil, nil
	md = strings.ReplaceAll(md, "\r\n", "\n")
	prevBlank := true
	lines := strings.Split(md, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if cells, n := e.parseTable(lines[i:]); n > 0 {
			e.paras = append(e.paras, cells...)
			i += n - 1
			prevBlank = false
			continue
		}
		if line == "" {
			prevBlank = true
			continue
		}
		if line == "\\" {
			e.paras = append(e.paras, para{})
			prevBlank = false
			continue
		}
		block, rest := Paragraph, line
		for _, m := range []struct {
			prefix string
			b      Block
		}{{"### ", Heading3}, {"## ", Heading2}, {"# ", Heading1}, {"- ", Bullet}, {"> ", Quote}} {
			if strings.HasPrefix(line, m.prefix) {
				block, rest = m.b, line[len(m.prefix):]
				break
			}
		}
		if block == Paragraph {
			i := 0
			for i < len(line) && line[i] >= '0' && line[i] <= '9' {
				i++
			}
			if i > 0 && strings.HasPrefix(line[i:], ". ") {
				block, rest = Numbered, line[i+2:]
			}
		}
		p := e.parseInline(rest)
		p.block = block
		// A line right after a paragraph, not a list item, continues it.
		if !prevBlank && block == Paragraph && len(e.paras) > 0 && e.paras[len(e.paras)-1].block == Paragraph {
			last := &e.paras[len(e.paras)-1]
			last.text = append(last.text, ' ')
			last.marks = append(last.marks, 0)
			last.text = append(last.text, p.text...)
			last.marks = append(last.marks, p.marks...)
		} else {
			e.paras = append(e.paras, p)
		}
		prevBlank = false
	}
	if len(e.paras) == 0 {
		e.paras = []para{{}}
	}
	e.caret, e.anchor = 0, 0
	e.undo, e.redo = nil, nil
	e.lastEdit, e.typingSet = "", false
	e.edited()
}

// parseInline reads a line's inline markers; each marker toggles its
// style, a backslash makes the next character plain,
// "[text](address)" is a link and "![text](name)" a picture.
func (e *Editor) parseInline(s string) para {
	var p para
	var m, link mark
	textEnd, linkEnd := -1, 0
	for i := 0; i < len(s); {
		switch {
		case i == textEnd:
			i, textEnd, link = linkEnd, -1, 0
			continue
		case s[i] == '[' && link == 0 && m&mark(Code) == 0:
			if end, u, next, ok := markdownLink(s, i, false); ok {
				textEnd, linkEnd, link = end, next, e.linkTo(u)
				i++
				continue
			}
		case strings.HasPrefix(s[i:], "![") && m&mark(Code) == 0:
			if end, u, next, ok := markdownLink(s, i+1, true); ok {
				if pic, ok := newPicture(u, unescapeAlt(s[i+2:end])); ok {
					p.text, p.marks = append(p.text, pictureRune), append(p.marks, m|link|e.picTo(pic))
					i = next
					continue
				}
			}
		case s[i] == '\\' && i+1 < len(s):
			r, n := utf8.DecodeRuneInString(s[i+1:])
			p.text, p.marks = append(p.text, r), append(p.marks, m|link)
			i += 1 + n
			continue
		case strings.HasPrefix(s[i:], "**"):
			m ^= mark(Bold)
			i += 2
			continue
		case s[i] == '*':
			m ^= mark(Italic)
			i++
			continue
		case strings.HasPrefix(s[i:], "~~"):
			m ^= mark(Strike)
			i += 2
			continue
		case s[i] == '`':
			m ^= mark(Code)
			i++
			continue
		case strings.HasPrefix(s[i:], "<u>"):
			m |= mark(Underline)
			i += 3
			continue
		case strings.HasPrefix(s[i:], "</u>"):
			m &^= mark(Underline)
			i += 4
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		p.text, p.marks = append(p.text, r), append(p.marks, m|link)
		i += n
	}
	return p
}
