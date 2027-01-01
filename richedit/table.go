// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"slices"
	"strings"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"

	"github.com/Poseidoncode/fish/fish"
)

// A table is a run of paragraphs of kind TableCell, one for each cell,
// row by row. Every row has all its cells; every edit keeps it so.

// maxCols is the most columns a table can have.
const maxCols = 64

// cell is a paragraph's place in a table; zero for one that is in none.
type cell struct {
	col, cols uint8
	// head is set in the first row, whose first cell starts the table.
	head bool
}

// starts reports whether a table starts here.
func (c cell) starts() bool { return c.head && c.col == 0 }

func newCell(col, cols int, head bool) para {
	return para{block: TableCell, cell: cell{col: uint8(col), cols: uint8(cols), head: head}}
}

// tableAt returns the paragraphs from up to to of the table that
// paragraph i is a cell of.
func (e *Editor) tableAt(i int) (from, to int) {
	for from = i; from > 0 && !e.paras[from].cell.starts(); from-- {
	}
	for to = i + 1; to < len(e.paras) && e.paras[to].block == TableCell && !e.paras[to].cell.starts(); to++ {
	}
	return from, to
}

// InTable reports whether the caret is in a table.
func (e *Editor) InTable() bool { return e.BlockAt() == TableCell }

// InsertTable puts an empty table of rows by cols cells at the caret, in
// place of the selection. The first row is its header. Inside a table it
// does nothing.
func (e *Editor) InsertTable(rows, cols int) {
	e.init()
	start, end := e.Selection()
	pa, _ := e.locate(start)
	pb, _ := e.locate(end)
	if e.paras[pa].block == TableCell || e.paras[pb].block == TableCell {
		return
	}
	rows, cols = max(1, min(rows, 1000)), max(1, min(cols, maxCols))
	ins := make([]para, 0, rows*cols)
	for r := range rows {
		for c := range cols {
			ins = append(ins, newCell(c, cols, r == 0))
		}
	}
	e.record("")
	if start != end {
		e.replace(start, end, "", 0)
	}
	pi, off := e.locate(start)
	p := e.paras[pi]
	var out []para
	if off > 0 {
		out = append(out, para{text: slices.Clone(p.text[:off]), marks: slices.Clone(p.marks[:off]), block: p.block})
	}
	at := pi + len(out)
	out = append(out, ins...)
	// A paragraph follows, to go on writing in.
	after := para{text: slices.Clone(p.text[off:]), marks: slices.Clone(p.marks[off:]), block: p.block}
	if len(after.text) == 0 {
		after.block = Paragraph
	}
	e.splice(pi, pi+1, append(out, after)...)
	e.caret = e.position(at, 0)
	e.anchor = e.caret
	e.lastEdit, e.typingSet = "", false
	e.edited()
}

// here returns the caret's paragraph and the table it is in.
func (e *Editor) here() (pi, from, to int, ok bool) {
	pi, _ = e.locate(e.caret)
	if e.paras[pi].block != TableCell {
		return pi, 0, 0, false
	}
	from, to = e.tableAt(pi)
	return pi, from, to, true
}

// reshape puts the paragraphs with in place of the table from up to to,
// with the caret at the start of the one at offset at.
func (e *Editor) reshape(from, to int, with []para, at int) {
	e.record("")
	e.splice(from, to, with...)
	e.caret = e.position(from+at, 0)
	e.anchor = e.caret
	e.lastEdit, e.typingSet = "", false
	e.edited()
}

// InsertRow adds a row below the caret's, and moves the caret to it.
func (e *Editor) InsertRow() {
	pi, from, to, ok := e.here()
	if !ok {
		return
	}
	c := e.paras[pi].cell
	row := make([]para, c.cols)
	for i := range row {
		row[i] = newCell(i, int(c.cols), false)
	}
	end := pi - int(c.col) + int(c.cols) // of the caret's row
	e.reshape(from, to, slices.Concat(e.paras[from:end], row, e.paras[end:to]), end-from+int(c.col))
}

// DeleteRow removes the caret's row, and the table with its last one.
func (e *Editor) DeleteRow() {
	pi, from, to, ok := e.here()
	if !ok {
		return
	}
	c := e.paras[pi].cell
	a := pi - int(c.col)
	b := a + int(c.cols)
	if to-from == int(c.cols) {
		e.DeleteTable()
		return
	}
	out := slices.Concat(e.paras[from:a], e.paras[b:to])
	for i := range int(c.cols) {
		out[i].cell.head = true // the next row may be the header now
	}
	at := min(a-from, len(out)-int(c.cols)) + int(c.col)
	e.reshape(from, to, out, at)
}

// InsertColumn adds a column after the caret's.
func (e *Editor) InsertColumn() {
	pi, from, to, ok := e.here()
	if !ok || e.paras[pi].cell.cols >= maxCols {
		return
	}
	c := e.paras[pi].cell
	var out []para
	at := 0
	for i := from; i < to; i++ {
		p := e.paras[i]
		p.cell.cols++
		if p.cell.col > c.col {
			p.cell.col++
		}
		out = append(out, p)
		if e.paras[i].cell.col == c.col {
			out = append(out, newCell(int(c.col)+1, int(c.cols)+1, p.cell.head))
			if i == pi {
				at = len(out) - 1
			}
		}
	}
	e.reshape(from, to, out, at)
}

// DeleteColumn removes the caret's column, and the table with its last
// one.
func (e *Editor) DeleteColumn() {
	pi, from, to, ok := e.here()
	if !ok {
		return
	}
	c := e.paras[pi].cell
	if c.cols == 1 {
		e.DeleteTable()
		return
	}
	var out []para
	at := 0
	for i := from; i < to; i++ {
		p := e.paras[i]
		if p.cell.col == c.col {
			if i == pi {
				at = len(out) - min(1, int(c.col)/int(c.cols-1))
			}
			continue
		}
		p.cell.cols--
		if p.cell.col > c.col {
			p.cell.col--
		}
		out = append(out, p)
	}
	e.reshape(from, to, out, at)
}

// DeleteTable removes the table the caret is in.
func (e *Editor) DeleteTable() {
	_, from, to, ok := e.here()
	if !ok {
		return
	}
	e.record("")
	var with []para
	if to-from == len(e.paras) {
		with = []para{{}}
	}
	e.splice(from, to, with...)
	e.caret = e.position(min(from, len(e.paras)-1), 0)
	e.anchor = e.caret
	e.lastEdit, e.typingSet = "", false
	e.edited()
}

// tab moves to the next cell, adding a row after the last one, or back
// to the cell before.
func (e *Editor) tab(back bool) {
	pi, from, to, ok := e.here()
	if !ok {
		return
	}
	switch {
	case back && pi == from:
		return
	case back:
		pi--
	case pi == to-1:
		e.InsertRow()
		e.SetCaret(e.position(to, 0), e.position(to, 0))
		return
	default:
		pi++
	}
	// The cell's text is selected, so that typing replaces it.
	a := e.position(pi, 0)
	e.SetCaret(a+len(e.paras[pi].text), a)
}

// cellEnter is Enter in a table: it moves down a row, and out of the
// table from the last one. At the very start of a table that starts the
// text it makes room for a paragraph before it.
func (e *Editor) cellEnter() {
	pi, from, to, _ := e.here()
	_, off := e.locate(e.caret)
	c := e.paras[pi].cell
	switch next := pi + int(c.cols); {
	case pi == 0 && off == 0:
		e.reshape(0, 0, []para{{}}, 0)
	case next < to:
		pos := e.position(next, len(e.paras[next].text))
		e.SetCaret(pos, pos)
	case to < len(e.paras) && e.paras[to].block != TableCell:
		pos := e.position(to, 0)
		e.SetCaret(pos, pos)
	default:
		e.reshape(from, to, append(slices.Clone(e.paras[from:to]), para{}), to-from)
	}
}

// tableDelete is Backspace (back) or Delete without a selection where a
// table's structure is in the way: the cells stay. An empty paragraph
// next to a table goes. It reports whether it dealt with the key.
func (e *Editor) tableDelete(back bool, pi, off int) bool {
	p := &e.paras[pi]
	other := pi + 1
	if back {
		other = pi - 1
	}
	atEdge := back && off == 0 || !back && off == len(p.text)
	if !atEdge || other < 0 || other >= len(e.paras) || p.block != TableCell && e.paras[other].block != TableCell {
		// Nothing of a table's is next to the caret.
		return atEdge && p.block == TableCell
	}
	if p.block != TableCell && len(p.text) == 0 {
		e.record("")
		e.splice(pi, pi+1)
		if back {
			e.caret = e.position(other, len(e.paras[other].text))
		} else {
			e.caret = e.position(pi, 0)
		}
		e.anchor = e.caret
		e.lastEdit, e.typingSet = "", false
		e.edited()
		return true
	}
	pos := e.position(other, 0)
	if back {
		pos += len(e.paras[other].text)
	}
	e.SetCaret(pos, pos)
	return true
}

// Columns are equally wide. A pixel at the right is kept for the border.
func (v *view) column(c cell) (x0, x1 int) {
	w := max(0, v.key.width-max(1, v.key.px.Dp(1)))
	return w * int(c.col) / int(c.cols), w * (int(c.col) + 1) / int(c.cols)
}

// columnAt returns the column of a table of cols columns at x.
func (v *view) columnAt(x, cols int) int {
	for i := range cols - 1 {
		if _, x1 := v.column(cell{col: uint8(i), cols: uint8(cols)}); x < x1 {
			return i
		}
	}
	return max(0, cols-1)
}

// cellPad is the room between a cell's border and its text.
func (v *view) cellPad() (x, y int) { return v.key.px.Dp(8), v.key.px.Dp(4) }

// rowStart returns the first paragraph of the row that paragraph i is in:
// itself for one that is not in a table.
func (v *view) rowStart(i int) int {
	for i > 0 && v.paras[i].src.cell.col > 0 {
		i--
	}
	return i
}

// neighbor returns the paragraph above (by is -1) or below (1) paragraph
// pi, which is -1 or len(e.paras) past the ends. x picks the column of a
// table that is entered.
func (e *Editor) neighbor(pi, by, x int) int {
	from, to := -1, -1
	q := pi + by
	if e.paras[pi].block == TableCell {
		from, to = e.tableAt(pi)
		if q = pi + by*int(e.paras[pi].cell.cols); q >= from && q < to {
			return q
		}
		if by < 0 {
			q = from - 1
		} else {
			q = to
		}
	}
	if q >= 0 && q < len(e.paras) && e.paras[q].block == TableCell {
		c := e.paras[q].cell
		q += e.view.columnAt(x, int(c.cols)) - int(c.col)
	}
	return q
}

// drawCell draws the border of a cell, and the ground of a header's. The
// row is h pixels high.
func (e *Editor) drawCell(gtx layout.Context, th *fish.Theme, pi, h int) {
	sc := &th.Scheme
	c := e.paras[pi].cell
	x0, x1 := e.view.column(c)
	line := max(1, gtx.Dp(1))
	fill := func(r image.Rectangle) { paint.FillShape(gtx.Ops, sc.BorderStrong, clip.Rect(r).Op()) }
	if c.head {
		paint.FillShape(gtx.Ops, sc.SurfaceSunken, clip.Rect(image.Rect(x0, 0, x1, h)).Op())
	}
	fill(image.Rect(x0, 0, x1+line, line))
	fill(image.Rect(x0, 0, x0+line, h))
	if c.col == c.cols-1 {
		fill(image.Rect(x1, 0, x1+line, h))
	}
	// The table's last row has a line below it too.
	next := pi - int(c.col) + int(c.cols)
	if next >= len(e.paras) || e.paras[next].block != TableCell || e.paras[next].cell.starts() {
		fill(image.Rect(x0, h-line, x1+line, h))
	}
}

// Markdown for tables.

// escapePipes puts a backslash before each "|" that has none.
func escapePipes(s string) string {
	var b strings.Builder
	slashes := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '|' && slashes%2 == 0 {
			b.WriteByte('\\')
		}
		if c == '\\' {
			slashes++
		} else {
			slashes = 0
		}
		b.WriteByte(c)
	}
	return b.String()
}

// splitRow returns the cells of a line "| a | b |", or nil.
func splitRow(line string) []string {
	if !strings.HasPrefix(line, "|") {
		return nil
	}
	var cells []string
	start := 1
	for i := 1; i < len(line); i++ {
		switch line[i] {
		case '\\':
			i++
		case '|':
			cells = append(cells, line[start:i])
			start = i + 1
		}
	}
	if start < len(line) {
		cells = append(cells, line[start:])
	}
	for i, c := range cells {
		cells[i] = strings.TrimSuffix(strings.TrimPrefix(c, " "), " ")
	}
	return cells
}

// isDelimiter reports whether line is the one below a table's header, of
// cols columns.
func isDelimiter(line string, cols int) bool {
	cells := splitRow(line)
	if len(cells) != cols {
		return false
	}
	for _, c := range cells {
		c = strings.TrimSpace(c)
		c = strings.TrimSuffix(strings.TrimPrefix(c, ":"), ":")
		if c == "" || strings.Trim(c, "-") != "" {
			return false
		}
	}
	return true
}

// parseTable reads the table that lines start with, and returns its
// cells and how many lines it took, or none.
func (e *Editor) parseTable(lines []string) ([]para, int) {
	if len(lines) < 2 {
		return nil, 0
	}
	head := splitRow(lines[0])
	cols := len(head)
	if cols == 0 || cols > maxCols || !isDelimiter(lines[1], cols) {
		return nil, 0
	}
	var out []para
	row := func(cells []string, isHead bool) {
		// Cells too many are kept, in the last one.
		if len(cells) > cols {
			cells[cols-1] = strings.Join(cells[cols-1:], " | ")
		}
		for i := range cols {
			p := newCell(i, cols, isHead)
			if i < len(cells) {
				q := e.parseInline(cells[i])
				p.text, p.marks = q.text, q.marks
			}
			out = append(out, p)
		}
	}
	row(head, true)
	n := 2
	for ; n < len(lines) && strings.HasPrefix(lines[n], "|"); n++ {
		row(splitRow(lines[n]), false)
	}
	return out, n
}
