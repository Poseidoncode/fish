// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/op/clip"
	"image"
	"slices"
	"sort"

	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// Table is the state of a data table: scroll position, sort column and
// selected row. Rows are drawn lazily, so tables with many thousands of
// rows stay fast. A zero Table starts unsorted with no row selected.
type Table struct {
	List widget.List
	// SortColumn is the column rows are sorted by, or -1.
	SortColumn int
	// SortDescending reverses the sort.
	SortDescending bool
	// Selected is the selected row index (in data order), or -1.
	Selected int

	headers  []widget.Clickable
	rows     map[int]*widget.Clickable
	order    []int
	spare    []int // the order before, reused by sortAppended
	sortedBy [2]int
	rowCount int
	changed  bool
	// selKey is the key of the selected row, when TableStyle.Key is set.
	selKey   any
	init     bool
	focusKey int
}

// SelectionChanged reports whether the user selected a row since the last
// call.
func (t *Table) SelectionChanged() bool {
	c := t.changed
	t.changed = false
	return c
}

// sortCheckRows is the largest table whose order is checked every frame.
const sortCheckRows = 1000

// Resort sorts the rows again in the next frame. Tables of up to 1000 rows
// notice by themselves that their data changed. Call Resort after changing
// the data of a larger table without changing its number of rows.
func (t *Table) Resort() { t.rowCount = -1 }

// TableColumn describes one column.
type TableColumn struct {
	Title string
	// Width fixes the column width. If zero, the column shares the
	// remaining width by Weight (default 1).
	Width  unit.Dp
	Weight float32
	// Align aligns header and cells; End suits numbers.
	Align text.Alignment
	// Sortable lets the user sort by this column by clicking its header.
	Sortable bool
}

// TableStyle draws a Table.
type TableStyle struct {
	State   *Table
	Columns []TableColumn
	Rows    int
	// Cell draws the cell at data row and column. Use TableText for plain
	// text.
	Cell func(gtx layout.Context, row, col int) layout.Dimensions
	// Less compares data rows a and b by column col, for sorting.
	Less func(a, b, col int) bool
	// Striped tints every other row.
	Striped bool
	// Key, if set, returns a value that identifies a data row, such as a
	// record ID. When the rows change, for example after filtering, the
	// selection then follows the row with the same key, or is cleared if
	// it is gone. Without Key, the selection is a row index and stays on
	// the same index.
	Key func(row int) any
	th  *Theme
}

// DataTable returns a table of rows rows.
func DataTable(th *Theme, t *Table, columns []TableColumn, rows int, cell func(gtx layout.Context, row, col int) layout.Dimensions) TableStyle {
	return TableStyle{State: t, Columns: columns, Rows: rows, Cell: cell, th: th}
}

// TableText draws plain cell text with the column's alignment.
func TableText(th *Theme, s string, align text.Alignment) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := Text(th, Body, s)
		l.MaxLines = 1
		l.Alignment = align
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return l.Layout(gtx)
	}
}

// rememberKey records the key of the selected row, for followKey.
func (s TableStyle) rememberKey() {
	t := s.State
	if t.Selected >= 0 && t.Selected < s.Rows {
		t.selKey = s.Key(t.Selected)
	} else {
		t.selKey = nil
	}
}

// followKey moves the selection to the row whose key was selected, after
// the rows changed.
func (s TableStyle) followKey() {
	t := s.State
	if t.selKey == nil {
		return
	}
	for i := 0; i < s.Rows; i++ {
		if s.Key(i) == t.selKey {
			if t.Selected != i {
				t.Selected = i
			}
			return
		}
	}
	t.Selected, t.selKey = -1, nil
}

// less reports whether data row a comes before b in the current order.
func (s TableStyle) less(a, b int) bool {
	if s.State.SortDescending {
		a, b = b, a
	}
	return s.Less(a, b, s.State.SortColumn)
}

// sorted reports whether the rows are still in order.
func (s TableStyle) sorted() bool {
	o := s.State.order
	for i := 1; i < len(o); i++ {
		if s.less(o[i], o[i-1]) {
			return false
		}
	}
	return true
}

// sortAppended sorts rows added at the end into the sorted order, for a
// table that grows, such as a live log: a full sort of every row in
// every frame costs far more. The rows of the old order may have changed
// too, so the result is checked to be exactly what a full stable sort
// gives, ordered by value and then by row; sortAppended reports false,
// leaving the order to be made again, when it isn't.
func (s TableStyle) sortAppended() bool {
	t := s.State
	old := t.order
	add := make([]int, 0, s.Rows-len(old))
	for i := len(old); i < s.Rows; i++ {
		add = append(add, i)
	}
	sort.SliceStable(add, func(i, j int) bool { return s.less(add[i], add[j]) })
	// The orders take turns in two slices, so a table that grows in
	// every frame doesn't allocate a new one each time.
	merged := slices.Grow(t.spare[:0], s.Rows)
	i := 0
	for _, r := range add {
		// After the old rows equal to r: they come first, as their rows
		// are lower.
		j := i + sort.Search(len(old)-i, func(k int) bool { return s.less(r, old[i+k]) })
		merged = append(merged, old[i:j]...)
		merged = append(merged, r)
		i = j
	}
	merged = append(merged, old[i:]...)
	for k := 1; k < len(merged); k++ {
		// Rows that are in data order may be equal; others must be in
		// order by value.
		if a, b := merged[k-1], merged[k]; a < b && s.less(b, a) || a > b && !s.less(a, b) {
			t.spare = merged
			return false
		}
	}
	t.order, t.spare = merged, old
	return true
}

func (s TableStyle) update(gtx layout.Context) {
	t := s.State
	if !t.init {
		t.init = true
		t.List.Axis = layout.Vertical
		if t.SortColumn == 0 && t.Selected == 0 {
			t.SortColumn, t.Selected = -1, -1
		}
	}
	if len(t.headers) < len(s.Columns) {
		t.headers = make([]widget.Clickable, len(s.Columns))
	}
	for i, c := range s.Columns {
		if c.Sortable && t.headers[i].Clicked(gtx) {
			if t.SortColumn == i {
				t.SortDescending = !t.SortDescending
			} else {
				t.SortColumn, t.SortDescending = i, false
			}
		}
	}
	desc := 0
	if t.SortDescending {
		desc = 1
	}
	if t.SortColumn >= 0 && s.Less != nil && s.Rows <= sortCheckRows && len(t.order) == s.Rows && !s.sorted() {
		t.Resort() // the data changed
	}
	if len(t.order) != s.Rows || t.sortedBy != [2]int{t.SortColumn, desc} || t.rowCount != s.Rows {
		if s.Key != nil && t.rowCount != s.Rows || s.Key != nil && t.rowCount == -1 {
			s.followKey()
		}
		grown := t.SortColumn >= 0 && s.Less != nil && t.sortedBy == [2]int{t.SortColumn, desc} &&
			t.rowCount == len(t.order) && len(t.order) > 0 && s.Rows > len(t.order)
		t.rowCount = s.Rows
		if !grown || !s.sortAppended() {
			t.order = t.order[:0]
			for i := 0; i < s.Rows; i++ {
				t.order = append(t.order, i)
			}
			if t.SortColumn >= 0 && s.Less != nil {
				sort.SliceStable(t.order, func(i, j int) bool { return s.less(t.order[i], t.order[j]) })
			}
		}
		t.sortedBy = [2]int{t.SortColumn, desc}
	}
	if t.rows == nil {
		t.rows = make(map[int]*widget.Clickable)
	}
	// Arrow keys move the selection while the table has focus.
	for {
		ev, ok := gtx.Event(
			key.FocusFilter{Target: &t.focusKey},
			key.Filter{Focus: &t.focusKey, Name: key.NameUpArrow},
			key.Filter{Focus: &t.focusKey, Name: key.NameDownArrow},
			key.Filter{Focus: &t.focusKey, Name: key.NameHome},
			key.Filter{Focus: &t.focusKey, Name: key.NameEnd},
		)
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press || s.Rows == 0 {
			continue
		}
		pos := t.position()
		switch e.Name {
		case key.NameUpArrow:
			pos = max(0, pos-1)
		case key.NameDownArrow:
			pos = min(s.Rows-1, pos+1)
		case key.NameHome:
			pos = 0
		case key.NameEnd:
			pos = s.Rows - 1
		}
		t.Selected = t.order[pos]
		t.changed = true
		if pos < t.List.Position.First || pos >= t.List.Position.First+t.List.Position.Count-1 {
			t.List.ScrollTo(max(0, pos-2))
		}
	}
}

// prune forgets the state of rows that scrolled out of view, once there
// are many more of them than visible rows.
func (t *Table) prune() {
	first, count := t.List.Position.First, t.List.Position.Count
	if len(t.rows) <= 64+4*count {
		return
	}
	keep := make(map[int]*widget.Clickable, count+4)
	for pos := max(0, first-2); pos < min(len(t.order), first+count+2); pos++ {
		if c := t.rows[t.order[pos]]; c != nil {
			keep[t.order[pos]] = c
		}
	}
	t.rows = keep
}

// keyArea lets the available space take keyboard focus for tag, without
// keeping clicks from what is below, and draws its focus ring.
func keyArea(gtx layout.Context, th *Theme, tag event.Tag) {
	r := image.Rectangle{Max: gtx.Constraints.Max}
	area := clip.Rect(r).Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, tag)
	pass.Pop()
	area.Pop()
	focus := th.AnimateBool(gtx, tag, slotFocus, th.keyFocus(gtx, tag), th.Motion.Fast)
	focusRing(gtx, th, r.Inset(gtx.Dp(4)), 0, focus)
}

// position returns the visual position of the selected row.
func (t *Table) position() int {
	for i, r := range t.order {
		if r == t.Selected {
			return i
		}
	}
	return -1
}

func (s TableStyle) widths(total int, gtx layout.Context) []int {
	ws := make([]int, len(s.Columns))
	fixed, weights := 0, float32(0)
	for i, c := range s.Columns {
		if c.Width > 0 {
			ws[i] = gtx.Dp(c.Width)
			fixed += ws[i]
		} else {
			w := c.Weight
			if w == 0 {
				w = 1
			}
			weights += w
		}
	}
	rest := max(0, total-fixed)
	for i, c := range s.Columns {
		if c.Width == 0 {
			w := c.Weight
			if w == 0 {
				w = 1
			}
			ws[i] = int(float32(rest) * w / weights)
		}
	}
	return ws
}

// Layout draws the header row and the visible rows.
func (s TableStyle) Layout(gtx layout.Context) layout.Dimensions {
	if s.Key != nil {
		defer s.rememberKey()
	}
	th := s.th
	sc := &th.Scheme
	t := s.State
	s.update(gtx)
	padX := gtx.Dp(12)
	w := gtx.Constraints.Max.X
	ws := s.widths(w-2*padX*len(s.Columns), gtx)
	rowH := gtx.Dp(th.dense(44))
	defer func() {
		// Make the table focusable for the arrow keys.
		keyArea(gtx, th, &t.focusKey)
		t.prune()
	}()
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			h := gtx.Dp(th.dense(40))
			fillRRect(gtx, image.Rectangle{Max: image.Pt(w, h)}, 0, sc.SurfaceSunken)
			x := 0
			for i, c := range s.Columns {
				cw := ws[i] + 2*padX
				st := opOffset(gtx, image.Pt(startX(gtx, w, x, cw), 0))
				cg := gtx
				cg.Constraints = layout.Exact(image.Pt(cw, h))
				s.header(cg, i, c)
				st.Pop()
				x += cw
			}
			fillRRect(gtx, image.Rect(0, h-max(1, gtx.Dp(1)), w, h), 0, sc.Border)
			return layout.Dimensions{Size: image.Pt(w, h)}
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return List(th, &t.List).Layout(gtx, len(t.order), func(gtx layout.Context, pos int) layout.Dimensions {
				row := t.order[pos]
				c := t.rows[row]
				if c == nil {
					c = new(widget.Clickable)
					t.rows[row] = c
				}
				if c.Clicked(gtx) {
					t.Selected, t.changed = row, true
					gtx.Execute(key.FocusCmd{Tag: &t.focusKey})
				}
				return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					semantic.Button.Add(gtx.Ops)
					st := clickState(gtx, th, c)
					size := image.Pt(w, rowH)
					rect := image.Rectangle{Max: size}
					switch {
					case row == t.Selected:
						fillRRect(gtx, rect, 0, sc.Primary.Soft)
					case s.Striped && pos%2 == 1:
						fillRRect(gtx, rect, 0, WithAlpha(sc.Text, 0.025))
					}
					fillRRect(gtx, rect, 0, stateOverlay(sc.Text, st.hover*0.6, st.press))
					x := 0
					for i := range s.Columns {
						cw := ws[i]
						off := opOffset(gtx, image.Pt(startX(gtx, w, x+padX, cw), 0))
						cg := gtx
						cg.Constraints = layout.Constraints{Min: image.Pt(cw, 0), Max: image.Pt(cw, rowH)}
						m := op.Record(gtx.Ops)
						if isRTL(gtx) {
							cg.Constraints.Min.X = 0 // the cell may be narrower
						}
						d := s.Cell(cg, row, i)
						call := m.Stop()
						cx := 0
						if isRTL(gtx) {
							cx = alignedX(s.Columns[i].Align, cw, d.Size.X)
						}
						op.Offset(image.Pt(cx, (rowH-d.Size.Y)/2)).Add(gtx.Ops)
						call.Add(gtx.Ops)
						off.Pop()
						x += cw + 2*padX
					}
					fillRRect(gtx, image.Rect(0, rowH-max(1, gtx.Dp(1)), w, rowH), 0, WithAlpha(sc.Border, 0.7))
					return layout.Dimensions{Size: size}
				})
			})
		}),
	)
}

func (s TableStyle) header(gtx layout.Context, i int, c TableColumn) layout.Dimensions {
	th := s.th
	t := s.State
	draw := func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Min
		var hover float32
		if c.Sortable {
			semantic.Button.Add(gtx.Ops)
			st := clickState(gtx, th, &t.headers[i])
			hover = st.hover
			fillRRect(gtx, image.Rectangle{Max: size}, 0, stateOverlay(th.Scheme.Text, hover, st.press))
		}
		padX := gtx.Dp(12)
		cg := gtx
		cg.Constraints = layout.Constraints{Min: image.Pt(size.X-2*padX, 0), Max: image.Pt(size.X-2*padX, size.Y)}
		m := op.Record(gtx.Ops)
		d := flexRow(cg, layout.Flex{Alignment: layout.Middle, Spacing: spacingFor(c.Align)},
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := Text(th, LabelText, c.Title).Muted()
				l.MaxLines = 1
				if t.SortColumn == i {
					l.Color = th.Scheme.Text
				}
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !c.Sortable {
					return layout.Dimensions{}
				}
				kind, col := GlyphChevronDown, WithAlpha(th.Scheme.TextSubtle, 0.35+0.4*hover)
				if t.SortColumn == i {
					col = th.Scheme.Primary.Base
					if !t.SortDescending {
						kind = GlyphChevronUp
					}
				}
				return startInset(gtx, layout.Inset{Left: 4}).Layout(gtx, Glyph(kind, 14, col))
			}),
		)
		call := m.Stop()
		op.Offset(image.Pt(padX, (size.Y-d.Size.Y)/2)).Add(gtx.Ops)
		call.Add(gtx.Ops)
		return layout.Dimensions{Size: size}
	}
	if !c.Sortable {
		return draw(gtx)
	}
	return t.headers[i].Layout(gtx, draw)
}

// alignedX returns where content of width w goes in a right-to-left cell.
func alignedX(a text.Alignment, cell, w int) int {
	switch a {
	case text.End:
		return 0
	case text.Middle:
		return (cell - w) / 2
	}
	return cell - w
}

func spacingFor(a text.Alignment) layout.Spacing {
	switch a {
	case text.End:
		return layout.SpaceStart
	case text.Middle:
		return layout.SpaceSides
	}
	return layout.SpaceEnd
}
