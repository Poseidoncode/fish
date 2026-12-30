// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"cmp"
	"github.com/Poseidoncode/loaves/text"
	"image"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// Expander is the state of something that opens and closes, such as an
// accordion section or a tree node.
type Expander struct {
	Open  bool
	click widget.Clickable
}

// Toggled reports whether the user opened or closed it since the last
// call to Layout.
func (e *Expander) update(gtx layout.Context) bool {
	if e.click.Clicked(gtx) {
		e.Open = !e.Open
		return true
	}
	return false
}

// AccordionStyle is one collapsible section of an accordion: a header row
// that reveals its content with an animated height.
type AccordionStyle struct {
	State    *Expander
	Title    string
	Subtitle string
	Content  layout.Widget
	// Exclusive, if set, closes the other sections of the group when this
	// one opens.
	Exclusive []*Expander
	th        *Theme
}

// Accordion returns a collapsible section.
func Accordion(th *Theme, e *Expander, title string, content layout.Widget) AccordionStyle {
	return AccordionStyle{State: e, Title: title, Content: content, th: th}
}

// Layout draws the section across the available width.
func (a AccordionStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := a.th
	sc := &th.Scheme
	e := a.State
	if e.update(gtx) && e.Open {
		for _, o := range a.Exclusive {
			if o != e {
				o.Open = false
			}
		}
	}
	t := th.AnimateBool(gtx, e, slotOpen, e.Open, th.Motion.Normal)
	w := gtx.Constraints.Max.X
	head := e.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.LabelOp(a.Title).Add(gtx.Ops)
		semantic.SelectedOp(e.Open).Add(gtx.Ops)
		st := clickState(gtx, th, &e.click)
		pad := gtx.Dp(16)
		m := op.Record(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Constraints{Min: image.Pt(w-2*pad, 0), Max: image.Pt(w-2*pad, gtx.Constraints.Max.Y)}
		d := flexRow(cg, layout.Flex{Alignment: layout.Middle},
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return Column(gtx, 2, Text(th, Subheading, a.Title).Layout, func(gtx layout.Context) layout.Dimensions {
					if a.Subtitle == "" {
						return layout.Dimensions{}
					}
					return Text(th, Caption, a.Subtitle).Layout(gtx)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return rotated(gtx, 180*t, Glyph(GlyphChevronDown, 18, sc.TextMuted))
			}),
		)
		call := m.Stop()
		size := image.Pt(w, max(d.Size.Y+2*gtx.Dp(th.densePad(14)), gtx.Dp(th.dense(0))))
		rr := gtx.Dp(th.Radius.Md)
		fillRRect(gtx, image.Rectangle{Max: size}, rr, stateOverlay(sc.Text, st.hover*0.7, st.press))
		op.Offset(image.Pt(pad, (size.Y-d.Size.Y)/2)).Add(gtx.Ops)
		call.Add(gtx.Ops)
		op.Offset(image.Pt(-pad, -(size.Y-d.Size.Y)/2)).Add(gtx.Ops)
		focusRingInside(gtx, th, image.Rectangle{Max: size}, rr, st.focus)
		return layout.Dimensions{Size: size}
	})
	if t <= 0 {
		return layout.Dimensions{Size: image.Pt(w, head.Size.Y)}
	}
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints.Min = image.Point{}
	cg.Constraints.Max.Y = 1 << 20
	body := layout.Inset{Left: 16, Right: 16, Bottom: 14}.Layout(cg, func(gtx layout.Context) layout.Dimensions {
		if isRTL(gtx) {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
		}
		return Start(gtx, a.Content)
	})
	call := m.Stop()
	h := int(float32(body.Size.Y) * EaseInOutCubic(t))
	st := opOffset(gtx, image.Pt(0, head.Size.Y))
	cl := clip.Rect{Max: image.Pt(w, h)}.Push(gtx.Ops)
	call.Add(gtx.Ops)
	cl.Pop()
	st.Pop()
	return layout.Dimensions{Size: image.Pt(w, head.Size.Y+h)}
}

// rotated draws w rotated by deg degrees around its center.
func rotated(gtx layout.Context, deg float32, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	d := w(gtx)
	call := m.Stop()
	c := f32.Pt(float32(d.Size.X)/2, float32(d.Size.Y)/2)
	st := op.Affine(f32.Affine2D{}.Rotate(c, deg*3.14159265/180)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	st.Pop()
	return d
}

// TreeNode is a node of a tree: a label, optional children and the
// node's open state.
type TreeNode struct {
	Label    string
	Icon     GlyphKind
	HasIcon  bool
	Children []*TreeNode
	Expander
	// Value can hold anything the application needs.
	Value any

	select_ widget.Clickable
}

// Tree is the state of a tree view.
type Tree struct {
	List     widget.List
	Selected *TreeNode
	changed  bool
	focusKey int
	rows     []treeRow
	widths   []int // column widths of a tree table, reused each frame
}

// SelectionChanged reports whether the user selected a node since the last
// call.
func (t *Tree) SelectionChanged() bool {
	c := t.changed
	t.changed = false
	return c
}

// TreeStyle draws a hierarchical list with expandable nodes.
type TreeStyle struct {
	State *Tree
	Roots []*TreeNode
	// Indent is the extra inset of each level.
	Indent unit.Dp
	// Columns, if set, make the tree a tree table: a header row, the tree
	// in the first column and Cell's widgets in the others. Set by
	// TreeTable. Experimental, like TreeTable.
	Columns []TableColumn
	// Cell draws a node's cell in column col, from 1 on. Experimental,
	// like TreeTable.
	Cell func(gtx layout.Context, n *TreeNode, col int) layout.Dimensions
	th   *Theme
}

// TreeView returns a tree of roots.
func TreeView(th *Theme, t *Tree, roots ...*TreeNode) TreeStyle {
	return TreeStyle{State: t, Roots: roots, Indent: 18, th: th}
}

type treeRow struct {
	n     *TreeNode
	depth int
}

func (s TreeStyle) flatten() []treeRow {
	// The rows are rebuilt into the same slice each frame.
	s.State.rows = appendRows(s.State.rows[:0], s.Roots, 0)
	return s.State.rows
}

func appendRows(out []treeRow, ns []*TreeNode, d int) []treeRow {
	for _, n := range ns {
		out = append(out, treeRow{n, d})
		if n.Open && len(n.Children) > 0 {
			out = appendRows(out, n.Children, d+1)
		}
	}
	return out
}

// Layout draws the visible rows. Arrow keys move the selection; Right
// opens a node and Left closes it or moves to its parent.
func (s TreeStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	t := s.State
	t.List.Axis = layout.Vertical
	rows := s.flatten()
	// Only the rows laid out in the last frame can have been clicked.
	// Asking the others would cost every frame as much as the tree is
	// long, however little of it shows.
	pos := t.List.Position
	from := min(len(rows), max(0, pos.First-2))
	to := min(len(rows), max(from, pos.First+pos.Count+2))
	for _, r := range rows[from:to] {
		if r.n.select_.Clicked(gtx) {
			t.Selected, t.changed = r.n, true
			gtx.Execute(key.FocusCmd{Tag: &t.focusKey})
		}
		if r.n.update(gtx) {
			gtx.Execute(key.FocusCmd{Tag: &t.focusKey})
		}
	}
	s.keys(gtx)
	rows = s.flatten()
	w := gtx.Constraints.Max.X
	defer keyArea(gtx, th, &t.focusKey)
	if len(s.Columns) > 0 {
		return s.table(gtx, rows)
	}
	return List(th, &t.List).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
		r := rows[i]
		n := r.n
		return n.select_.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			semantic.LabelOp(n.Label).Add(gtx.Ops)
			semantic.SelectedOp(t.Selected == n).Add(gtx.Ops)
			st := clickState(gtx, th, &n.select_)
			h := gtx.Dp(th.dense(34))
			size := image.Pt(w, h)
			rr := gtx.Dp(th.Radius.Sm)
			sel := t.Selected == n
			if sel {
				fillRRect(gtx, image.Rectangle{Max: size}, rr, sc.Primary.Soft)
			}
			fillRRect(gtx, image.Rectangle{Max: size}, rr, stateOverlay(sc.Text, st.hover*0.7, st.press))
			s.treeCell(gtx, r, w, w, h, sel)
			focusRingInside(gtx, th, image.Rectangle{Max: size}, rr, st.focus)
			return layout.Dimensions{Size: size}
		})
	})
}

// treeCell draws a row's indent, open button, icon and label in the
// first width pixels of a row of width w and height h.
func (s TreeStyle) treeCell(gtx layout.Context, r treeRow, w, width, h int, sel bool) {
	th := s.th
	sc := &th.Scheme
	n := r.n
	x := gtx.Dp(6) + r.depth*gtx.Dp(s.Indent)
	tw := gtx.Dp(22)
	if th.Density == Touch {
		tw = min(h, gtx.Dp(TouchTarget)) // the expander takes taps over the row's height
	}
	if len(n.Children) > 0 {
		off := opOffset(gtx, image.Pt(startX(gtx, w, x, tw), (h-tw)/2))
		n.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			if n.Open {
				semantic.LabelOp(cmp.Or(th.Strings.Collapse, EnglishStrings.Collapse)).Add(gtx.Ops)
			} else {
				semantic.LabelOp(cmp.Or(th.Strings.Expand, EnglishStrings.Expand)).Add(gtx.Ops)
			}
			semantic.DescriptionOp(n.Label).Add(gtx.Ops)
			tt := th.AnimateBool(gtx, &n.Expander, slotOpen, n.Open, th.Motion.Fast)
			gtx.Constraints = layout.Exact(image.Pt(tw, tw))
			hv := clickState(gtx, th, &n.click)
			fillRRect(gtx, image.Rectangle{Max: image.Pt(tw, tw)}, gtx.Dp(4), stateOverlay(sc.Text, hv.hover, hv.press))
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if isRTL(gtx) {
					return rotated(gtx, -90*tt, Glyph(GlyphChevronLeft, 14, sc.TextMuted))
				}
				return rotated(gtx, 90*tt, Glyph(GlyphChevronRight, 14, sc.TextMuted))
			})
		})
		off.Pop()
	}
	x += tw + gtx.Dp(4)
	if n.HasIcon {
		off := opOffset(gtx, image.Pt(startX(gtx, w, x, gtx.Dp(16)), (h-gtx.Dp(16))/2))
		col := sc.TextMuted
		if sel {
			col = sc.Primary.OnSoft
		}
		Glyph(n.Icon, 16, col)(gtx)
		off.Pop()
		x += gtx.Dp(24)
	}
	l := Text(th, Body, n.Label)
	l.MaxLines = 1
	if sel {
		l.Color = sc.Primary.OnSoft
		l.Weight = font.Medium
	}
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(max(0, width-x-gtx.Dp(8)), h)}
	d := l.Layout(cg)
	call := m.Stop()
	off := opOffset(gtx, image.Pt(startX(gtx, w, x, d.Size.X), (h-d.Size.Y)/2))
	call.Add(gtx.Ops)
	off.Pop()
}

func (s TreeStyle) keys(gtx layout.Context) {
	t := s.State
	for {
		ev, ok := gtx.Event(
			key.FocusFilter{Target: &t.focusKey},
			key.Filter{Focus: &t.focusKey, Name: key.NameUpArrow},
			key.Filter{Focus: &t.focusKey, Name: key.NameDownArrow},
			key.Filter{Focus: &t.focusKey, Name: key.NameLeftArrow},
			key.Filter{Focus: &t.focusKey, Name: key.NameRightArrow},
			key.Filter{Focus: &t.focusKey, Name: key.NameReturn},
			key.Filter{Focus: &t.focusKey, Name: key.NameSpace},
		)
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		rows := s.flatten() // the previous key may have opened a node
		if len(rows) == 0 {
			continue
		}
		at := -1
		for i, r := range rows {
			if r.n == t.Selected {
				at = i
			}
		}
		move := func(i int) {
			i = max(0, min(len(rows)-1, i))
			t.Selected, t.changed = rows[i].n, true
			if i < t.List.Position.First || i >= t.List.Position.First+t.List.Position.Count-1 {
				t.List.ScrollTo(max(0, i-2))
			}
		}
		switch e.Name {
		case key.NameUpArrow:
			move(at - 1)
		case key.NameDownArrow:
			move(at + 1)
		case key.NameRightArrow, key.NameLeftArrow:
			if at < 0 {
				move(0)
				break
			}
			n := rows[at].n
			// In right-to-left layouts the arrows swap meaning.
			open := (e.Name == key.NameRightArrow) != isRTL(gtx)
			switch {
			case open && len(n.Children) > 0 && !n.Open:
				n.Open = true
			case open && n.Open && len(n.Children) > 0:
				move(at + 1)
			case !open && n.Open:
				n.Open = false
			case !open:
				for i := at - 1; i >= 0; i-- {
					if rows[i].depth < rows[at].depth {
						move(i)
						break
					}
				}
			}
		case key.NameReturn, key.NameSpace:
			if at >= 0 && len(rows[at].n.Children) > 0 {
				rows[at].n.Open = !rows[at].n.Open
			}
		}
	}
}

// StepperStyle shows progress through a sequence of steps.
type StepperStyle struct {
	Steps []string
	// Current is the index of the active step; earlier steps are done.
	Current int
	// Vertical stacks the steps; Content, if set, is shown under the
	// active step.
	Vertical bool
	Content  layout.Widget
	th       *Theme
	id       any
}

// Stepper returns a horizontal stepper. id keys its animation.
func Stepper(th *Theme, id any, current int, steps ...string) StepperStyle {
	return StepperStyle{Steps: steps, Current: current, th: th, id: id}
}

func (s StepperStyle) dot(gtx layout.Context, i int, progress float32) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	gtx.Constraints.Min = image.Point{}
	d := gtx.Dp(28)
	c := image.Pt(d/2, d/2)
	done := progress - float32(i)
	switch {
	case done >= 1:
		fillCircle(gtx, c, d/2, sc.Primary.Base)
		off := opOffset(gtx, image.Pt((d-gtx.Dp(16))/2, (d-gtx.Dp(16))/2))
		Glyph(GlyphCheck, 16, sc.Primary.On)(gtx)
		off.Pop()
	case done > -1:
		t := max(0, done+1) // 0..1 while becoming current
		fillCircle(gtx, c, d/2, Mix(sc.Border, sc.Primary.Base, min(1, t)))
		fillCircle(gtx, c, d/2-gtx.Dp(2), Mix(sc.Surface, sc.Primary.Soft, min(1, t)))
		fallthrough
	default:
		if done < 1 {
			if done <= -1 {
				strokeRRect(gtx, image.Rectangle{Max: image.Pt(d, d)}, d/2, float32(gtx.Dp(1.5)), sc.BorderStrong)
			}
			l := Text(th, LabelText, itoa(i+1))
			l.Color = sc.TextMuted
			if done > -1 {
				l.Color = sc.Primary.OnSoft
			}
			m := op.Record(gtx.Ops)
			ld := l.Layout(gtx)
			call := m.Stop()
			off := opOffset(gtx, image.Pt((d-ld.Size.X)/2, (d-ld.Size.Y)/2))
			call.Add(gtx.Ops)
			off.Pop()
		}
	}
	return layout.Dimensions{Size: image.Pt(d, d)}
}

// Layout draws the stepper.
func (s StepperStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	p := th.Animate(gtx, s.id, slotValue, float32(s.Current), th.Motion.Slow)
	n := len(s.Steps)
	if n == 0 {
		return layout.Dimensions{}
	}
	if s.Vertical {
		return ColumnFunc(gtx, 0, n, func(gtx layout.Context, i int) (layout.Dimensions, bool) {
			{
				m := op.Record(gtx.Ops)
				right := func(gtx layout.Context) layout.Dimensions {
					return Column(gtx, 8,
						func(gtx layout.Context) layout.Dimensions {
							l := Text(th, BodyStrong, s.Steps[i])
							if i > s.Current {
								l.Color = sc.TextMuted
							}
							return layout.Inset{Top: 4}.Layout(gtx, l.Layout)
						},
						func(gtx layout.Context) layout.Dimensions {
							if i != s.Current || s.Content == nil {
								return layout.Dimensions{}
							}
							return s.Content(gtx)
						},
					)
				}
				d := flexRow(gtx, layout.Flex{},
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.dot(gtx, i, p) }),
					layout.Rigid(Gap(12)),
					layout.Flexed(1, right),
				)
				call := m.Stop()
				h := d.Size.Y + gtx.Dp(16)
				if i < n-1 {
					x := startX(gtx, d.Size.X, gtx.Dp(14)-gtx.Dp(1), gtx.Dp(2))
					fill := clamp01(p - float32(i))
					top, bot := gtx.Dp(32), h-gtx.Dp(4)
					fillRRect(gtx, image.Rect(x, top, x+gtx.Dp(2), bot), 1, sc.Border)
					fillRRect(gtx, image.Rect(x, top, x+gtx.Dp(2), top+int(float32(bot-top)*fill)), 1, sc.Primary.Base)
				}
				call.Add(gtx.Ops)
				return layout.Dimensions{Size: image.Pt(d.Size.X, h)}, true
			}
		})
	}
	w := gtx.Constraints.Max.X
	seg := w / n
	h := 0
	for i := range s.Steps {
		off := opOffset(gtx, image.Pt(startX(gtx, w, i*seg, seg), 0))
		dot := gtx.Dp(28)
		dg := gtx
		st := opOffset(gtx, image.Pt((seg-dot)/2, 0))
		s.dot(dg, i, p)
		st.Pop()
		l := Text(th, LabelText, s.Steps[i])
		l.MaxLines = 1
		l.Alignment = text.Middle
		if i > s.Current {
			l.Color = sc.TextMuted
		}
		lg := gtx
		lg.Constraints = layout.Constraints{Min: image.Pt(seg, 0), Max: image.Pt(seg, gtx.Constraints.Max.Y)}
		lo := opOffset(gtx, image.Pt(0, dot+gtx.Dp(8)))
		ld := l.Layout(lg)
		lo.Pop()
		h = max(h, dot+gtx.Dp(8)+ld.Size.Y)
		if i < n-1 {
			x0 := (seg+dot)/2 + gtx.Dp(8)
			x1 := seg + (seg-dot)/2 - gtx.Dp(8)
			y := dot/2 - gtx.Dp(1)
			fill := clamp01(p - float32(i))
			done := int(float32(x1-x0) * fill)
			line := startX(gtx, seg, x0, x1-x0)
			fillRRect(gtx, image.Rect(line, y, line+x1-x0, y+gtx.Dp(2)), 1, sc.Border)
			line = startX(gtx, seg, x0, done)
			fillRRect(gtx, image.Rect(line, y, line+done, y+gtx.Dp(2)), 1, sc.Primary.Base)
		}
		off.Pop()
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		p--
		b[p] = '-'
	}
	return string(b[p:])
}
