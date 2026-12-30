// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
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
)

// para is one paragraph: its runes, each rune's styles, its kind. The
// runes and styles are never changed in place once the paragraph is in
// the text: an edit gives the paragraph new slices. So undo steps share
// the paragraphs an edit didn't touch, and the layout of a paragraph
// whose slices didn't change is kept.
type para struct {
	text  []rune
	marks []Inline
	block Block
}

type snapshot struct {
	paras         []para
	caret, anchor int
}

// Editor is the state of a rich text editor. The zero Editor is empty.
type Editor struct {
	paras []para
	// caret and anchor are positions in the text as one string, with a
	// newline between paragraphs; the selection lies between them.
	caret, anchor int
	// typing holds the styles of the next typed text when set.
	typing    Inline
	typingSet bool
	// lastEdit names the last edit, so typing makes one undo step.
	lastEdit   string
	undo, redo []snapshot
	version    int
	changed    bool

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

// Text returns the text without styles, paragraphs on lines of their own.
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

// textRange returns the plain text between two positions.
func (e *Editor) textRange(start, end int) string {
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
			b.WriteByte('\n')
		}
		b.WriteString(string(t[from:to]))
	}
	return b.String()
}

// snapshot keeps the text for undo. It shares the paragraphs' runes and
// styles, which edits don't change in place (see para), so it takes time
// and memory for the paragraphs, not for their text.
func (e *Editor) snapshot() snapshot {
	ps := make([]para, len(e.paras))
	for i, p := range e.paras {
		ps[i] = para{text: p.text[:len(p.text):len(p.text)], marks: p.marks[:len(p.marks):len(p.marks)], block: p.block}
	}
	return snapshot{paras: ps, caret: e.caret, anchor: e.anchor}
}

// record keeps an undo step before an edit; edits of the same kind in a
// row, such as typed letters, make one step.
func (e *Editor) record(kind string) {
	e.init()
	if kind != "" && kind == e.lastEdit {
		return
	}
	e.lastEdit = kind
	e.undo = append(e.undo, e.snapshot())
	if len(e.undo) > 500 {
		e.undo = e.undo[1:]
	}
	e.redo = e.redo[:0]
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

func (e *Editor) step(from, to *[]snapshot) {
	if len(*from) == 0 {
		return
	}
	s := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = append(*to, e.snapshot())
	e.paras, e.caret, e.anchor = s.paras, s.caret, s.anchor
	e.lastEdit = ""
	e.typingSet = false
	e.edited()
}

// marksAt returns the styles typed text gets at the caret: the typing
// styles if set, else those of the rune before the caret.
func (e *Editor) marksAt() Inline {
	if e.typingSet {
		return e.typing
	}
	p, o := e.locate(min(e.caret, e.anchor))
	if o > 0 {
		return e.paras[p].marks[o-1]
	}
	if o < len(e.paras[p].marks) {
		return e.paras[p].marks[o] &^ Code
	}
	return 0
}

// replace puts text, with marks, in place of the runes between start and
// end. Newlines in text start new paragraphs of the first one's kind.
func (e *Editor) replace(start, end int, txt string, marks Inline) {
	e.init()
	if start > end {
		start, end = end, start
	}
	pa, oa := e.locate(start)
	pb, ob := e.locate(end)
	first := e.paras[pa]
	last := e.paras[pb]
	pieces := strings.Split(strings.ReplaceAll(txt, "\r\n", "\n"), "\n")
	var out []para
	for i, piece := range pieces {
		var p para
		p.block = first.block
		if i == 0 {
			p.text = append(p.text, first.text[:oa]...)
			p.marks = append(p.marks, first.marks[:oa]...)
		}
		for _, r := range piece {
			if r == '\r' {
				continue
			}
			p.text = append(p.text, r)
			p.marks = append(p.marks, marks)
		}
		if i == len(pieces)-1 {
			p.text = append(p.text, last.text[ob:]...)
			p.marks = append(p.marks, last.marks[ob:]...)
		}
		out = append(out, p)
	}
	e.paras = slices.Replace(e.paras, pa, pb+1, out...)
	n := utf8.RuneCountInString(strings.ReplaceAll(txt, "\r", ""))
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
		return e.marksAt()
	}
	all := Bold | Italic | Underline | Strike | Code
	e.each(start, end, func(p *para, i int) { all &= p.marks[i] })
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
			e.typing |= s
		} else {
			e.typing &^= s
		}
		e.typingSet = true
		return
	}
	e.record("")
	// The paragraphs get styles of their own before they change: undo
	// steps and the layout share the old ones.
	pa, _ := e.locate(start)
	pb, _ := e.locate(end)
	for i := pa; i <= pb; i++ {
		e.paras[i].marks = slices.Clone(e.paras[i].marks)
	}
	e.each(start, end, func(p *para, i int) {
		if on {
			p.marks[i] |= s
		} else {
			p.marks[i] &^= s
		}
	})
	e.edited()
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
	all := true
	for i := pa; i <= pb; i++ {
		all = all && e.paras[i].block == b
	}
	if all {
		b = Paragraph
	}
	e.record("")
	for i := pa; i <= pb; i++ {
		e.paras[i].block = b
	}
	e.edited()
}

// SetText replaces the text with plain paragraphs.
func (e *Editor) SetText(s string) {
	e.paras = []para{{}}
	e.replace(0, 0, s, 0)
	e.caret, e.anchor = 0, 0
	e.undo, e.redo = nil, nil
	e.lastEdit = ""
}

// Markdown returns the text as Markdown: "#" headings, "-" and "1."
// lists, ">" quotes, **bold**, *italic*, <u>underlined</u>, ~~struck~~
// and `code`. SetMarkdown reads it back unchanged.
func (e *Editor) Markdown() string {
	e.init()
	var b strings.Builder
	num := 0
	for i, p := range e.paras {
		if i > 0 {
			b.WriteByte('\n')
			// A blank line between paragraphs, not between list items.
			prev := e.paras[i-1].block
			if !(isList(prev) && prev == p.block) {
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
		var open []Inline
		for j, r := range p.text {
			m := p.marks[j]
			open = transition(&b, open, m)
			if strings.ContainsRune(specials, r) || j == 0 && startsBlock(p.text) {
				b.WriteByte('\\')
			}
			b.WriteRune(r)
		}
		transition(&b, open, 0)
	}
	return b.String()
}

// specials are the characters Markdown writes after a backslash.
const specials = "\\*~`<"

func isList(b Block) bool { return b == Bullet || b == Numbered }

// startsBlock reports whether a paragraph's text would read as a block
// marker at the start of a line.
func startsBlock(t []rune) bool {
	if len(t) == 0 {
		return false
	}
	switch t[0] {
	case '#', '-', '>', '+':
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
	md = strings.ReplaceAll(md, "\r\n", "\n")
	prevBlank := true
	for _, line := range strings.Split(md, "\n") {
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
		p := parseInline(rest)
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
// style, and a backslash makes the next character plain.
func parseInline(s string) para {
	var p para
	var m Inline
	for i := 0; i < len(s); {
		switch {
		case s[i] == '\\' && i+1 < len(s):
			r, n := utf8.DecodeRuneInString(s[i+1:])
			p.text, p.marks = append(p.text, r), append(p.marks, m)
			i += 1 + n
			continue
		case strings.HasPrefix(s[i:], "**"):
			m ^= Bold
			i += 2
			continue
		case s[i] == '*':
			m ^= Italic
			i++
			continue
		case strings.HasPrefix(s[i:], "~~"):
			m ^= Strike
			i += 2
			continue
		case s[i] == '`':
			m ^= Code
			i++
			continue
		case strings.HasPrefix(s[i:], "<u>"):
			m |= Underline
			i += 3
			continue
		case strings.HasPrefix(s[i:], "</u>"):
			m &^= Underline
			i += 4
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		p.text, p.marks = append(p.text, r), append(p.marks, m)
		i += n
	}
	return p
}
