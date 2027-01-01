// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"strings"
	"testing"

	"github.com/Poseidoncode/loaves/io/key"
)

// checkTables fails unless every row of every table has all its cells.
func checkTables(t *testing.T, e *Editor) {
	t.Helper()
	e.init()
	cols, next := 0, 0
	for i, p := range e.paras {
		c := p.cell
		if (p.block == TableCell) != (c.cols > 0) {
			t.Fatalf("paragraph %d: block %d with cell %+v", i, p.block, c)
		}
		if next > 0 {
			if int(c.col) != next || int(c.cols) != cols || c.starts() {
				t.Fatalf("paragraph %d: cell %+v, want column %d of %d", i, c, next, cols)
			}
		} else if c.cols > 0 {
			inTable := i > 0 && e.paras[i-1].block == TableCell
			if c.col != 0 || !c.head && (!inTable || int(c.cols) != cols) {
				t.Fatalf("paragraph %d: cell %+v starts a row", i, c)
			}
		}
		cols = int(c.cols)
		if next = 0; int(c.col)+1 < cols {
			next = int(c.col) + 1
		}
	}
	if next > 0 {
		t.Fatalf("the last row ends before column %d of %d", next, cols)
	}
}

// cells returns the text with "|" between a row's cells and "/" between
// paragraphs and rows.
func cells(e *Editor) string {
	var b strings.Builder
	for i, p := range e.paras {
		if i > 0 {
			if p.cell.col > 0 {
				b.WriteByte('|')
			} else {
				b.WriteByte('/')
			}
		}
		b.WriteString(string(p.text))
	}
	return b.String()
}

const tableSample = "before\n\n| a | b |\n| --- | --- |\n| c | d |\n\nafter"

func tableEditor(t *testing.T) *Editor {
	t.Helper()
	e := new(Editor)
	e.SetMarkdown(tableSample)
	checkTables(t, e)
	if got := cells(e); got != "before/a|b/c|d/after" {
		t.Fatalf("read as %q", got)
	}
	return e
}

// in puts the caret at the end of the paragraph that has text s.
func in(t *testing.T, e *Editor, s string) {
	t.Helper()
	for i, p := range e.paras {
		if string(p.text) == s {
			e.SetCaret(e.position(i, len(p.text)), e.position(i, len(p.text)))
			return
		}
	}
	t.Fatalf("no paragraph %q in %q", s, cells(e))
}

func TestTableMarkdown(t *testing.T) {
	e := tableEditor(t)
	if got := e.Markdown(); got != tableSample {
		t.Errorf("written as %q", got)
	}
	// Pipes, styles, empty cells, and text that only looks like a table.
	md := "| **x** | a\\|b | `c\\|d` |\n| --- | --- | --- |\n|  | [e\\|f](https://example.com/\\|) |  |\n\n\\| not one |"
	e.SetMarkdown(md)
	checkTables(t, e)
	if got := cells(e); got != "x|a|b|c|d/|e|f|/| not one |" {
		t.Errorf("read as %q", got)
	}
	if got := e.Markdown(); got != md {
		t.Errorf("written as %q, want %q", got, md)
	}
	// Rows short and long, and no table without its second line.
	e.SetMarkdown("|a|b|\n|:--|--:|\n|c|\n|d|e|f|")
	checkTables(t, e)
	if got := cells(e); got != "a|b/c|/d|e | f" {
		t.Errorf("read as %q", got)
	}
	e.SetMarkdown("| a | b |\nc")
	if got := cells(e); got != "| a | b | c" {
		t.Errorf("read as %q", got)
	}
}

func TestTableEdits(t *testing.T) {
	for _, tc := range []struct {
		name, at string
		edit     func(*Editor)
		want     string
	}{
		{"row", "a", (*Editor).InsertRow, "before/a|b/|/c|d/after"},
		{"column", "a", (*Editor).InsertColumn, "before/a||b/c||d/after"},
		{"column at the end", "d", (*Editor).InsertColumn, "before/a|b|/c|d|/after"},
		{"delete header", "b", (*Editor).DeleteRow, "before/c|d/after"},
		{"delete row", "c", (*Editor).DeleteRow, "before/a|b/after"},
		{"delete column", "c", (*Editor).DeleteColumn, "before/b/d/after"},
		{"delete table", "c", (*Editor).DeleteTable, "before/after"},
		{"typed newline", "a", func(e *Editor) { e.Insert("1\n2") }, "before/a1 2|b/c|d/after"},
		{"no kind", "a", func(e *Editor) { e.SetBlock(Heading1) }, "before/a|b/c|d/after"},
		{"no table inside", "a", func(e *Editor) { e.InsertTable(2, 2) }, "before/a|b/c|d/after"},
		{"table", "after", func(e *Editor) { e.InsertTable(1, 2) }, "before/a|b/c|d/after/|/"},
		{"plain paste", "a", func(e *Editor) { e.insertParas(e.parseHTML("<p>1</p><p>2</p>")) }, "before/a1 2|b/c|d/after"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := tableEditor(t)
			in(t, e, tc.at)
			tc.edit(e)
			checkTables(t, e)
			if got := cells(e); got != tc.want {
				t.Fatalf("%q, want %q", got, tc.want)
			}
			if e.CanUndo() {
				e.Undo()
				checkTables(t, e)
				if got := e.Markdown(); got != tableSample {
					t.Errorf("undone to %q", got)
				}
			}
		})
	}
}

func TestTableSelections(t *testing.T) {
	// Positions: "before" 0-6, a 7-8, b 9-10, c 11-12, d 13-14, "after" 15-20.
	for _, tc := range []struct {
		start, end int
		want       string
	}{
		{7, 14, "before//after"},         // the whole table
		{6, 15, "beforeafter"},           // and the breaks around it
		{8, 13, "before/a|/|d/after"},    // some cells
		{2, 9, "be/|b/c|d/after"},        // from above into it
		{13, 17, "before/a|b/c|/ter"},    // out of it
		{2, 17, "beter"},                 // over it
		{7, 10, "before/|/c|d/after"},    // a row of it
		{0, 14, "/after"},                // up to its end
		{7, 20, "before/"},               // from its start on
		{9, 12, "before/a|/|d/after"},    // across rows
		{14, 15, "before/a|b/c|d/after"}, // the break after it
		{6, 7, "before/a|b/c|d/after"},   // the break before it
		{8, 9, "before/a|b/c|d/after"},   // between cells
		{12, 20, "before/a|b/c|/"},       // to the end
		{3, 14, "bef/after"},             // from above to its end
	} {
		e := tableEditor(t)
		e.SetCaret(tc.end, tc.start)
		e.replace(tc.start, tc.end, "", 0)
		checkTables(t, e)
		if got := cells(e); got != tc.want {
			t.Errorf("without %d to %d: %q, want %q", tc.start, tc.end, got, tc.want)
		}
	}
}

func TestTableHTML(t *testing.T) {
	e := tableEditor(t)
	html := e.htmlRange(0, e.Len())
	const want = "<p>before</p><table data-richedit><tr><th>a</th><th>b</th></tr><tr><td>c</td><td>d</td></tr></table><p>after</p>"
	if html != want {
		t.Errorf("written as %q", html)
	}
	var d Editor
	d.insertParas(d.parseHTML(html))
	checkTables(t, &d)
	if got := d.Markdown(); got != tableSample {
		t.Errorf("read as %q", got)
	}
	// A part of a table keeps its columns.
	d = Editor{}
	d.insertParas(d.parseHTML(e.htmlRange(9, 12)))
	checkTables(t, &d)
	if got := cells(&d); got != "|b/c|/" {
		t.Errorf("part read as %q", got)
	}
	// One cell's text is only text.
	if got := e.htmlRange(7, 8); got != "<p>a</p>" {
		t.Errorf("a cell as %q", got)
	}
	if got := e.plain(7, 14, true); got != "a\tb\nc\td" {
		t.Errorf("plain %q", got)
	}
	// Spans, a caption, paragraphs in a cell; and tables for layout.
	for in, want := range map[string]string{
		"<table><caption>t</caption><thead><tr><th>a</th><th>b</th></tr></thead><tbody><tr><td colspan=2><p>c</p><p>d</p></td></tr></tbody></table>": "t/a|b/c d|",
		"<table><tr><td>a</td></tr><tr><td>b</td></tr></table>":                         "a/b",
		"<table><tr><td><table><tr><td>a</td></tr></table></td><td>b</td></tr></table>": "a/b",
	} {
		d = Editor{}
		d.insertParas(d.parseHTML(in))
		checkTables(t, &d)
		if got := cells(&d); !strings.HasPrefix(got, want) {
			t.Errorf("%s read as %q, want %q", in, got, want)
		}
	}
}

// TestTableInput uses a table with the keyboard and the mouse.
func TestTableInput(t *testing.T) {
	e := tableEditor(t)
	w := newWindow(e, image.Pt(400, 300))
	w.check(t, "a frame")
	sel := func() string {
		a, b := e.Selection()
		pi, off := e.locate(e.Caret())
		return strings.Join([]string{e.textRange(a, b), string(e.paras[pi].text[:off])}, ",")
	}
	// A click finds the cell under it.
	at := func(s string) image.Point {
		t.Helper()
		in(t, e, s)
		x, top, h, _ := e.caretAt(e.Caret())
		return image.Pt(x-1, top+h/2-e.view.scrollY)
	}
	for _, s := range []string{"a", "b", "c", "d", "after"} {
		p := at(s)
		pi, _ := e.locate(e.hit(p))
		if got := string(e.paras[pi].text); got != s {
			t.Errorf("a click on %q lands in %q", s, got)
		}
	}
	a, b, c := at("a"), at("b"), at("c")
	if a.Y != b.Y || b.X <= a.X || c.X != a.X || c.Y <= a.Y {
		t.Errorf("cells at %v %v %v", a, b, c)
	}
	in(t, e, "a")
	w.frame()
	w.press(key.NameTab)
	if got := sel(); got != "b,b" {
		t.Errorf("Tab: %q", got)
	}
	w.chord(key.NameTab, key.ModShift)
	if got := sel(); got != "a,a" {
		t.Errorf("Shift+Tab: %q", got)
	}
	w.press(key.NameDownArrow)
	if got := sel(); got != ",c" {
		t.Errorf("down: %q", got)
	}
	w.press(key.NameDownArrow)
	if pi, _ := e.locate(e.Caret()); string(e.paras[pi].text) != "after" {
		t.Errorf("down out of the table: %q", sel())
	}
	w.press(key.NameUpArrow)
	if pi, _ := e.locate(e.Caret()); string(e.paras[pi].text) != "c" {
		t.Errorf("up into the table: %q", sel())
	}
	w.press(key.NameReturn)
	if pi, _ := e.locate(e.Caret()); string(e.paras[pi].text) != "after" {
		t.Errorf("Enter in the last row: %q", sel())
	}
	w.press(key.NameDeleteBackward)
	if got := cells(e); got != "before/a|b/c|d/after" {
		t.Errorf("Backspace after the table: %q", got)
	}
	in(t, e, "d")
	w.frame()
	w.press(key.NameDeleteForward)
	if got, at := cells(e), sel(); got != "before/a|b/c|d/after" || at != "," {
		t.Errorf("Delete at the end of the table: %q, caret at %q", got, at)
	}
	in(t, e, "d")
	w.frame()
	w.press(key.NameTab)
	checkTables(t, e)
	if got := cells(e); got != "before/a|b/c|d/|/after" {
		t.Errorf("Tab in the last cell: %q", got)
	}
	w.input("long text that goes on and on, long text that goes on and on")
	w.check(t, "typing in a cell")
	if l := e.laid(5); len(l.lines) < 2 {
		t.Errorf("a long cell has %d lines", len(l.lines))
	}
	if e.view.paras[6].top != e.view.paras[5].top || e.view.paras[6].span != e.view.paras[5].height {
		t.Errorf("the row isn't as high as its highest cell")
	}
}
