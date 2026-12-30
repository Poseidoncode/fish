// SPDX-License-Identifier: Apache-2.0

package data

import (
	"image"
	"image/color"

	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// Grid is the state of a data grid: scroll position and selection. Its
// state doesn't grow with the number of rows, so a grid of ten million
// rows costs what a grid of a hundred does.
type Grid struct {
	List widget.List

	selected  int64
	hasSel    bool
	changed   bool
	activated bool
	// selIndex is where the selection was last seen, or -1.
	selIndex int
	headers  []widget.Clickable
	rows     map[int64]*widget.Clickable
	focusTag int
	init     bool
	// texts caches cell text of rows that don't change, by key.
	texts map[int64][]string
	frame int
	seen  map[int64]int
	buf   []byte
}

// Selection returns the key of the selected row, if any. Group headers,
// which the keyboard and the mouse select too, have negative keys.
func (g *Grid) Selection() (key int64, ok bool) { return g.selected, g.hasSel }

// Select selects the row with key.
func (g *Grid) Select(key int64) { g.selected, g.hasSel, g.selIndex = key, true, -1 }

// ClearSelection selects no row.
func (g *Grid) ClearSelection() { g.hasSel, g.selIndex = false, -1 }

// Refresh draws the cells' text again, after something their formats
// depend on changed, such as the language. The grid keeps the text of a
// View's rows, which never change by themselves.
func (g *Grid) Refresh() { clear(g.texts) }

// SelectionChanged reports, once, that the user selected a row.
func (g *Grid) SelectionChanged() bool {
	c := g.changed
	g.changed = false
	return c
}

// Activated reports, once, that the user double-clicked a data row or
// pressed Enter on it.
func (g *Grid) Activated() bool {
	a := g.activated
	g.activated = false
	return a
}

// GridStyle draws a Model in a Grid.
type GridStyle struct {
	State *Grid
	Model Model
	// Striped tints every other row.
	Striped bool
	// Empty is shown when there are no rows.
	Empty string
	// Titles, if set, replace the columns' names in the header, such as
	// with their translations.
	Titles []string
	th     *fish.Theme
}

// GridView returns a style that draws m in g.
func GridView(th *fish.Theme, g *Grid, m Model) GridStyle {
	return GridStyle{State: g, Model: m, th: th, Empty: "No rows"}
}

// stableRows is implemented by models whose data rows never change once
// shown, so their text can be kept.
type stableRows interface{ stableRows() }

func (v *View) stableRows() {}

func (s GridStyle) rowHeight(gtx layout.Context) int {
	h := unit.Dp(40)
	if s.th.Density == fish.Compact {
		h = 34
	}
	return gtx.Dp(h)
}

// widths shares w among the columns: fixed widths first, the rest by
// weight.
func widths(gtx layout.Context, cols []Column, w int, out []int) []int {
	out = out[:0]
	fixed, weights := 0, float32(0)
	for _, c := range cols {
		if c.Width > 0 {
			fixed += gtx.Dp(unit.Dp(c.Width))
		} else {
			weights += max(c.Weight, 0) + float32(boolDefault(c.Weight <= 0))
		}
	}
	rest := max(0, w-fixed)
	for _, c := range cols {
		if c.Width > 0 {
			out = append(out, gtx.Dp(unit.Dp(c.Width)))
			continue
		}
		wt := c.Weight
		if wt <= 0 {
			wt = 1
		}
		out = append(out, int(float32(rest)*wt/weights))
	}
	return out
}

func boolDefault(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Layout draws the grid: a header, a progress line while the model works
// in the background, and the rows in view.
func (s GridStyle) Layout(gtx layout.Context) layout.Dimensions {
	g := s.State
	th := s.th
	m := s.Model
	if !g.init {
		g.init = true
		g.List.Axis = layout.Vertical
		g.selIndex = -1
		g.rows = map[int64]*widget.Clickable{}
		g.texts = map[int64][]string{}
		g.seen = map[int64]int{}
	}
	if sy, ok := m.(Syncer); ok {
		sy.Sync()
	}
	g.frame++
	cols := m.Columns()
	if len(g.headers) < len(cols) {
		g.headers = make([]widget.Clickable, len(cols))
	}
	sorter, _ := m.(Sorter)
	if sorter != nil {
		for i := range cols {
			if g.headers[i].Clicked(gtx) {
				col, desc := sorter.Sort()
				if col == i {
					desc = !desc
				} else {
					col, desc = i, false
				}
				sorter.SetSort(col, desc)
			}
		}
	}
	n := m.Len()
	s.keys(gtx, n)
	full := gtx.Constraints.Max
	padX := gtx.Dp(12)
	ws := widths(gtx, cols, full.X-2*padX*len(cols), make([]int, 0, len(cols)))
	headH := gtx.Dp(38)
	sc := &th.Scheme

	// Header.
	fill(gtx.Ops, image.Rect(0, 0, full.X, headH), sc.SurfaceSunken)
	x := 0
	var sortCol = -1
	var desc bool
	if sorter != nil {
		sortCol, desc = sorter.Sort()
	}
	for i, c := range cols {
		cw := ws[i] + 2*padX
		r := image.Rect(x, 0, x+cw, headH)
		if th.RTL {
			r = image.Rect(full.X-x-cw, 0, full.X-x, headH)
		}
		title := c.Name
		if i < len(s.Titles) {
			title = s.Titles[i]
		}
		if i == sortCol {
			if desc {
				title += " ↓"
			} else {
				title += " ↑"
			}
		}
		s.header(gtx, r, padX, title, c, &g.headers[i], sorter != nil, i == sortCol)
		x += cw
	}
	fill(gtx.Ops, image.Rect(0, headH-max(1, gtx.Dp(1)), full.X, headH), sc.Border)
	top := headH
	if b, ok := m.(Busy); ok {
		if _, p, busy := b.Busy(); busy {
			h := gtx.Dp(3)
			fill(gtx.Ops, image.Rect(0, top, full.X, top+h), fish.WithAlpha(sc.Primary.Base, 0.2))
			if p >= 0 {
				fill(gtx.Ops, image.Rect(0, top, int(float64(full.X)*min(1, p)), top+h), sc.Primary.Base)
			}
			gtx.Execute(op.InvalidateCmd{})
		}
	}

	// Rows.
	rowH := s.rowHeight(gtx)
	off := op.Offset(image.Pt(0, top)).Push(gtx.Ops)
	lg := gtx
	lg.Constraints = layout.Exact(image.Pt(full.X, max(0, full.Y-top)))
	if n == 0 && s.Empty != "" {
		layout.Center.Layout(lg, fish.Text(th, fish.Body, s.Empty).Muted().Layout)
	}
	_, stable := m.(stableRows)
	fish.List(th, &g.List).Layout(lg, n, func(gtx layout.Context, i int) layout.Dimensions {
		return s.row(gtx, i, rowH, padX, ws, stable)
	})
	off.Pop()
	if p, ok := m.(Prefetcher); ok && n > 0 {
		first := g.List.Position.First
		p.Want(first, min(n-1, first+max(g.List.Position.Count, full.Y/max(1, rowH))+1))
	}
	// The grid takes keyboard focus for the arrow keys.
	area := clip.Rect{Max: full}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &g.focusTag)
	pass.Pop()
	area.Pop()
	s.prune()
	return layout.Dimensions{Size: full}
}

func (s GridStyle) header(gtx layout.Context, r image.Rectangle, padX int, title string, c Column, click *widget.Clickable, sortable, sorted bool) {
	th := s.th
	defer op.Offset(r.Min).Push(gtx.Ops).Pop()
	cg := gtx
	cg.Constraints = layout.Exact(r.Size())
	draw := func(gtx layout.Context) layout.Dimensions {
		if click.Hovered() {
			fill(gtx.Ops, image.Rectangle{Max: r.Size()}, th.Scheme.SurfaceHover)
		}
		l := fish.Text(th, fish.LabelText, title)
		l.MaxLines = 1
		if sorted {
			l.Color = th.Scheme.Text
		} else {
			l.Color = th.Scheme.TextMuted
		}
		s.cell(gtx, image.Rect(padX, 0, r.Dx()-padX, r.Dy()), l, right(c, th.RTL))
		return layout.Dimensions{Size: r.Size()}
	}
	if !sortable {
		draw(cg)
		return
	}
	click.Layout(cg, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		return draw(gtx)
	})
}

// right reports whether a column's text sits at the right of its cell:
// numbers at the end, text at the start, mirrored right to left.
func right(c Column, rtl bool) bool { return c.End != rtl }

func (s GridStyle) row(gtx layout.Context, i, rowH, padX int, ws []int, stable bool) layout.Dimensions {
	g := s.State
	th := s.th
	sc := &th.Scheme
	m := s.Model
	r := m.Row(i)
	w := gtx.Constraints.Max.X
	size := image.Pt(w, rowH)
	g.seen[r.Key] = g.frame
	c := g.rows[r.Key]
	if c == nil {
		c = new(widget.Clickable)
		g.rows[r.Key] = c
	}
	for {
		ev, ok := c.Update(gtx)
		if !ok {
			break
		}
		gtx.Execute(key.FocusCmd{Tag: &g.focusTag})
		if r.Kind == LoadingRow {
			continue
		}
		if !g.hasSel || g.selected != r.Key {
			g.changed = true
		}
		g.selected, g.hasSel, g.selIndex = r.Key, true, i
		switch r.Kind {
		case GroupRow:
			if e, ok := m.(Expander); ok {
				e.Toggle(i)
			}
		case DataRow:
			if ev.NumClicks == 2 {
				g.activated = true
			}
		}
	}
	selected := g.hasSel && r.Kind != LoadingRow && g.selected == r.Key
	if selected {
		g.selIndex = i
	}
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		rect := image.Rectangle{Max: size}
		switch {
		case selected:
			fill(gtx.Ops, rect, sc.Primary.Soft)
		case r.Kind == GroupRow:
			fill(gtx.Ops, rect, fish.WithAlpha(sc.Text, 0.04))
		case s.Striped && i%2 == 1:
			fill(gtx.Ops, rect, fish.WithAlpha(sc.Text, 0.025))
		}
		if c.Hovered() {
			fill(gtx.Ops, rect, fish.WithAlpha(sc.Text, 0.04))
		}
		if selected {
			semantic.SelectedOp(true).Add(gtx.Ops)
		}
		switch r.Kind {
		case GroupRow:
			hdr := r.Group.Text
			if v, ok := m.(*View); ok {
				hdr = v.GroupHeader(r.Group)
			}
			mark := "▸ "
			state := "collapsed"
			if r.Group.Expanded {
				mark, state = "▾ ", "expanded"
			}
			semantic.LabelOp(hdr).Add(gtx.Ops)
			semantic.DescriptionOp(state).Add(gtx.Ops)
			l := fish.Text(th, fish.Body, mark+hdr)
			l.MaxLines = 1
			l.Weight = font.SemiBold
			s.cell(gtx, image.Rect(padX, 0, w-padX, rowH), l, th.RTL)
		case LoadingRow:
			x := padX
			for k := range ws {
				bar := image.Rect(x, rowH/2-gtx.Dp(5), x+ws[k]*2/3, rowH/2+gtx.Dp(5))
				if th.RTL {
					bar = image.Rect(w-bar.Max.X, bar.Min.Y, w-bar.Min.X, bar.Max.Y)
				}
				fill(gtx.Ops, bar, fish.WithAlpha(sc.Text, 0.07))
				x += ws[k] + 2*padX
			}
		default:
			cells := s.texts(r.Key, i, len(ws), stable)
			x := padX
			for k, cw := range ws {
				cr := image.Rect(x, 0, x+cw, rowH)
				if th.RTL {
					cr = image.Rect(w-x-cw, 0, w-x, rowH)
				}
				l := fish.Text(th, fish.Body, cells[k])
				l.MaxLines = 1
				s.cell(gtx, cr, l, right(m.Columns()[k], th.RTL))
				x += cw + 2*padX
			}
		}
		fill(gtx.Ops, image.Rect(0, rowH-max(1, gtx.Dp(1)), w, rowH), fish.WithAlpha(sc.Border, 0.7))
		return layout.Dimensions{Size: size}
	})
}

// texts returns the text of a data row's cells, kept for rows that don't
// change.
func (s GridStyle) texts(key int64, i, ncols int, stable bool) []string {
	g := s.State
	if stable {
		if t, ok := g.texts[key]; ok && len(t) == ncols {
			return t
		}
	}
	t := make([]string, ncols)
	for k := range t {
		g.buf = s.Model.AppendText(g.buf[:0], i, k)
		t[k] = string(g.buf)
	}
	if stable {
		g.texts[key] = t
	}
	return t
}

// cell draws a label in r, vertically centered, at its left or right
// whatever the direction of its text.
func (s GridStyle) cell(gtx layout.Context, r image.Rectangle, l fish.LabelStyle, atRight bool) {
	defer op.Offset(r.Min).Push(gtx.Ops).Pop()
	cg := gtx
	cg.Constraints = layout.Constraints{Max: r.Size()}
	l.Alignment = text.Start
	rec := op.Record(gtx.Ops)
	d := l.Layout(cg)
	call := rec.Stop()
	x := 0
	if atRight && d.Size.X < r.Dx() {
		// Lay it out again as wide as the text, so its area, which
		// screen readers and clicks see, is where the text is.
		x = r.Dx() - d.Size.X
		cg.Constraints.Max.X = d.Size.X
		rec = op.Record(gtx.Ops)
		d = l.Layout(cg)
		call = rec.Stop()
	}
	defer op.Offset(image.Pt(x, (r.Dy()-d.Size.Y)/2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

// prune forgets rows that left the view a while ago.
func (s GridStyle) prune() {
	g := s.State
	if len(g.seen) < 256 {
		return
	}
	for k, f := range g.seen {
		if g.frame-f > 2 {
			delete(g.seen, k)
			delete(g.rows, k)
			delete(g.texts, k)
		}
	}
}

// keys moves the selection with the arrow keys while the grid has focus.
func (s GridStyle) keys(gtx layout.Context, n int) {
	g := s.State
	m := s.Model
	for {
		ev, ok := gtx.Event(
			key.FocusFilter{Target: &g.focusTag},
			key.Filter{Focus: &g.focusTag, Name: key.NameUpArrow},
			key.Filter{Focus: &g.focusTag, Name: key.NameDownArrow},
			key.Filter{Focus: &g.focusTag, Name: key.NamePageUp},
			key.Filter{Focus: &g.focusTag, Name: key.NamePageDown},
			key.Filter{Focus: &g.focusTag, Name: key.NameHome},
			key.Filter{Focus: &g.focusTag, Name: key.NameEnd},
			key.Filter{Focus: &g.focusTag, Name: key.NameReturn},
			key.Filter{Focus: &g.focusTag, Name: key.NameSpace},
		)
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press || n == 0 {
			continue
		}
		pos := s.selectedIndex(n)
		page := max(1, g.List.Position.Count-1)
		switch e.Name {
		case key.NameUpArrow:
			pos = max(0, pos-1)
		case key.NameDownArrow:
			pos = min(n-1, pos+1)
		case key.NamePageUp:
			pos = max(0, pos-page)
		case key.NamePageDown:
			pos = min(n-1, pos+page)
		case key.NameHome:
			pos = 0
		case key.NameEnd:
			pos = n - 1
		case key.NameReturn, key.NameSpace:
			if pos >= 0 && pos < n {
				switch r := m.Row(pos); r.Kind {
				case GroupRow:
					if ex, ok := m.(Expander); ok {
						ex.Toggle(pos)
					}
				case DataRow:
					g.activated = e.Name == key.NameReturn
				}
			}
			continue
		}
		pos = max(0, pos)
		r := m.Row(pos)
		g.selected, g.hasSel, g.selIndex, g.changed = r.Key, true, pos, true
		if pos < g.List.Position.First || pos >= g.List.Position.First+g.List.Position.Count-1 {
			g.List.ScrollTo(max(0, pos-2))
		}
	}
}

// selectedIndex finds the selected row: where it was last seen, then in
// view, then everywhere for a View; -1 starts from the first row in view.
func (s GridStyle) selectedIndex(n int) int {
	g := s.State
	m := s.Model
	if !g.hasSel {
		return g.List.Position.First - 1
	}
	if i := g.selIndex; i >= 0 && i < n {
		if r := m.Row(i); r.Key == g.selected {
			return i
		}
	}
	first := g.List.Position.First
	for i := max(0, first-2); i < min(n, first+g.List.Position.Count+2); i++ {
		if m.Row(i).Key == g.selected {
			return i
		}
	}
	if v, ok := m.(*View); ok {
		if i := v.Index(g.selected); i >= 0 {
			return i
		}
	}
	return first - 1
}

func fill(o *op.Ops, r image.Rectangle, c color.NRGBA) {
	if c.A == 0 {
		return
	}
	defer clip.Rect(r).Push(o).Pop()
	paint.ColorOp{Color: c}.Add(o)
	paint.PaintOp{}.Add(o)
}
