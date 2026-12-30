// SPDX-License-Identifier: Apache-2.0

package dock

import (
	"github.com/Poseidoncode/loaves/f32"
	"image"
	"io"
	"slices"
	"strings"

	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/io/transfer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// panelMIME is the type of a dragged panel, for Gio's drag and drop.
const panelMIME = "application/x-fish-dock-panel"

// Panel is one panel that a workspace can show: a tool palette, a layer
// list, a canvas.
type Panel struct {
	ID    string
	Title string
	// Content draws the panel; it gets the panel's area.
	Content layout.Widget
	// Closable shows a close button on the panel's tab.
	Closable bool
	// Floatable shows a button on the panel's tab that puts it in a
	// window of its own, and lets the user drag the tab out of the
	// workspace to do the same (Workspace.Float, FloatWindows). In its
	// window, the button puts it back.
	Floatable bool
}

// Workspace is the state of a docking workspace: panels in groups of
// tabs, groups in splits that the user resizes, and panels the user
// drags between groups, to a group's side to split it, or along the tabs
// to reorder them. Set Root to the first layout; Save and Load keep the
// user's.
type Workspace struct {
	Root *Node
	// Floating are the groups in windows of their own (Float). The
	// program shows them with FloatWindows.
	Floating []*Float

	changed  bool
	closed   []string
	dragging string // the panel being dragged
	hover    dropAt // where it would go
	pending  *dropAt
	last     *Node     // the group last used, where Show adds panels
	pressed  string    // the tab pressed, for telling a drag from a click
	pressAt  f32.Point // the first drag position
	anchored bool      // pressAt is set
	dragPos  f32.Point // the latest drag position, in workspace pixels
	size     image.Point
	toggle   []string // panels to float or dock after the layout
	// panelAt holds the index of each panel by ID, for panel, made from
	// panelsLen panels.
	panelAt   map[string]int
	panelsLen int
}

// applyToggles floats or docks the panels whose buttons were pressed.
func (w *Workspace) applyToggles() {
	for _, id := range w.toggle {
		if w.Floats(id) {
			w.Dock(id)
		} else {
			w.Float(id)
		}
	}
	w.toggle = w.toggle[:0]
}

type dropAt struct {
	id     string
	target *Node
	side   Side
	at     int // tab index for Center, -1 for the end
}

type tabTag struct {
	id    string
	close widget.Clickable
	float widget.Clickable // puts the panel in a window, or back
	drop  int              // tag of the tab as a drop target
}

// zoneTag is a drop zone of a group: the five sides, then the end of
// the tab strip. It has a size, so that each zone has its own address
// and so its own event tag.
type zoneTag struct{ _ byte }

const (
	zoneStrip = 5
	zoneCount = 6
)

// Changed reports whether the user changed the layout since the last
// call: moved, closed or chose a panel, or moved a divider. Save the
// layout then.
func (w *Workspace) Changed() bool {
	c := w.changed
	w.changed = false
	return c
}

// Closed returns a panel the user closed with its tab's close button
// since the last call.
func (w *Workspace) Closed() (string, bool) {
	if len(w.closed) == 0 {
		return "", false
	}
	id := w.closed[0]
	w.closed = w.closed[1:]
	return id, true
}

// Dragging returns the panel being dragged, or "".
func (w *Workspace) Dragging() string { return w.dragging }

// Has reports whether panel id is in the layout or floating.
func (w *Workspace) Has(id string) bool {
	g, _ := w.findAny(id)
	return g != nil
}

// Front reports whether panel id is the one its group shows.
func (w *Workspace) Front(id string) bool {
	g, _ := w.findAny(id)
	return g != nil && g.Panels[g.Active] == id
}

// Show brings panel id to the front of its group, or, when it is
// nowhere, adds it to the group used last.
func (w *Workspace) Show(id string) {
	if g, _ := w.findAny(id); g != nil {
		g.Active = slices.Index(g.Panels, id)
		return
	}
	g := w.last
	if g == nil || g.IsSplit() || !slices.Contains(w.Root.groups(), g) {
		gs := w.Root.groups()
		if len(gs) == 0 {
			w.Root = Group(id)
			return
		}
		g = gs[0]
	}
	g.Panels = append(g.Panels, id)
	g.Active = len(g.Panels) - 1
	g.tags = nil
}

// Close takes panel id out of the layout, or out of its floating window.
func (w *Workspace) Close(id string) {
	g, f := w.findAny(id)
	switch {
	case g == nil:
	case f != nil:
		removePanel(g, g, id)
		if len(g.Panels) == 0 {
			w.Floating = slices.DeleteFunc(w.Floating, func(o *Float) bool { return o == f })
		}
	default:
		w.Root = removePanel(w.Root, g, id)
	}
}

// Move puts panel id into the group that holds panel beside: as a tab
// for Center, or in a new group on that side. It is what a drop does.
func (w *Workspace) Move(id, beside string, side Side) {
	g, _ := w.Root.find(beside)
	if g == nil {
		return
	}
	w.Root = move(w.Root, id, g, side, -1)
}

// WorkspaceStyle draws a Workspace.
type WorkspaceStyle struct {
	State  *Workspace
	Panels []Panel
	// MinPanel is the smallest width or height of a group; zero means
	// 120 dp.
	MinPanel unit.Dp
	th       *fish.Theme
}

// WorkspaceOf returns a style that draws w with panels. Panels in the
// layout but not in panels are left out, and panels not in the layout
// are hidden until Show adds them.
func WorkspaceOf(th *fish.Theme, w *Workspace, panels ...Panel) WorkspaceStyle {
	return WorkspaceStyle{State: w, Panels: panels, th: th}
}

// panel returns the panel with an ID, or nil. Every tab asks in every
// frame, so the workspace keeps the panels' indexes by ID, made again
// when they don't match the panels given.
func (s WorkspaceStyle) panel(id string) *Panel {
	w := s.State
	if w == nil {
		for i := range s.Panels {
			if s.Panels[i].ID == id {
				return &s.Panels[i]
			}
		}
		return nil
	}
	if i, ok := w.panelAt[id]; ok && i < len(s.Panels) && s.Panels[i].ID == id && w.panelsLen == len(s.Panels) {
		return &s.Panels[i]
	}
	if w.panelAt == nil {
		w.panelAt = make(map[string]int, len(s.Panels))
	}
	clear(w.panelAt)
	for i := len(s.Panels) - 1; i >= 0; i-- { // the first of equal IDs wins
		w.panelAt[s.Panels[i].ID] = i
	}
	w.panelsLen = len(s.Panels)
	if i, ok := w.panelAt[id]; ok {
		return &s.Panels[i]
	}
	return nil
}

// Layout fills the space offered by gtx with the workspace.
func (s WorkspaceStyle) Layout(gtx layout.Context) layout.Dimensions {
	w := s.State
	size := gtx.Constraints.Max
	w.size = size
	if w.Root == nil {
		paint.FillShape(gtx.Ops, s.th.Scheme.SurfaceSunken, clip.Rect{Max: size}.Op())
		return layout.Dimensions{Size: size}
	}
	s.node(gtx, w.Root)
	// While a tab is pressed, its area covers the whole workspace, passing
	// the pointer through: Gio starts a drag and drop only while the
	// pointer is over the source, and a quick hand, or a close button at
	// the tab's end, leaves the tab before the first move arrives.
	if w.pressed != "" {
		if g, _ := w.Root.find(w.pressed); g != nil {
			for i := range g.tags {
				if g.tags[i].id == w.pressed {
					a := clip.Rect{Max: size}.Push(gtx.Ops)
					p := pointer.PassOp{}.Push(gtx.Ops)
					event.Op(gtx.Ops, &g.tags[i])
					p.Pop()
					a.Pop()
				}
			}
		}
	}
	w.applyToggles()
	// A drop changes the tree after the frame's layout.
	if p := w.pending; p != nil {
		w.pending = nil
		if g, _ := w.Root.find(p.id); g != nil && slices.Contains(w.Root.groups(), p.target) {
			w.Root = move(w.Root, p.id, p.target, p.side, p.at)
			w.last = nil
			if ng, _ := w.Root.find(p.id); ng != nil {
				w.last = ng
			}
			w.changed = true
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	return layout.Dimensions{Size: size}
}

func (s WorkspaceStyle) node(gtx layout.Context, n *Node) layout.Dimensions {
	if !n.IsSplit() {
		return s.group(gtx, n, false)
	}
	if n.split.Ratio == 0 {
		n.split.Ratio = n.Ratio
	}
	st := fish.SplitOf(s.th, &n.split,
		func(gtx layout.Context) layout.Dimensions { return s.node(gtx, n.First) },
		func(gtx layout.Context) layout.Dimensions { return s.node(gtx, n.Second) },
	)
	st.Axis = n.Axis
	min := s.MinPanel
	if min == 0 {
		min = 120
	}
	st.MinFirst, st.MinSecond = min, min
	d := st.Layout(gtx)
	if n.split.Changed() {
		n.Ratio = n.split.Ratio
		s.State.changed = true
	}
	return d
}

// syncTags gives a group one tab tag per panel.
func syncTags(n *Node) {
	ok := len(n.tags) == len(n.Panels)
	for i := 0; ok && i < len(n.tags); i++ {
		ok = n.tags[i].id == n.Panels[i]
	}
	if ok {
		return
	}
	old := n.tags
	n.tags = make([]tabTag, len(n.Panels))
	for i, id := range n.Panels {
		n.tags[i].id = id
		for j := range old {
			if old[j].id == id {
				n.tags[i].close = old[j].close
			}
		}
	}
}

func (s WorkspaceStyle) group(gtx layout.Context, n *Node, floating bool) layout.Dimensions {
	th := s.th
	w := s.State
	sc := &th.Scheme
	size := gtx.Constraints.Max
	syncTags(n)
	n.Active = max(0, min(n.Active, len(n.Panels)-1))
	headerH := gtx.Dp(32)
	if th.Density == fish.Compact {
		headerH = gtx.Dp(27)
	}

	// Tab events: press to choose, drag to move, keys to step.
	for i := range n.tags {
		t := &n.tags[i]
		filters := []event.Filter{
			pointer.Filter{Target: t, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel},
			key.FocusFilter{Target: t},
			key.Filter{Focus: t, Name: key.NameLeftArrow},
			key.Filter{Focus: t, Name: key.NameRightArrow},
		}
		if !floating {
			// Panels move between groups of the main window only: Gio's
			// drag and drop doesn't cross windows.
			filters = append(filters, transfer.SourceFilter{Target: t, Type: panelMIME})
		}
		for {
			ev, ok := gtx.Event(filters...)
			if !ok {
				break
			}
			switch e := ev.(type) {
			case pointer.Event:
				switch e.Kind {
				case pointer.Press:
					if e.Buttons.Contain(pointer.ButtonPrimary) || e.Source == pointer.Touch {
						if n.Active != i {
							n.Active, w.changed = i, true
						}
						w.last = n
						w.pressed, w.anchored = t.id, false
						gtx.Execute(op.InvalidateCmd{})
					}
				case pointer.Drag:
					// The drop zones show once the pointer has moved a
					// little. Positions are measured from the first drag
					// event, since the tab's area grows to the whole
					// workspace while it is pressed (see Layout), which
					// changes the coordinates.
					if w.pressed == t.id {
						w.dragPos = e.Position
					}
					if w.pressed == t.id && w.dragging == "" && !floating {
						if !w.anchored {
							w.pressAt, w.anchored = e.Position, true
						} else if d := e.Position.Sub(w.pressAt); d.X*d.X+d.Y*d.Y > float32(gtx.Dp(4)*gtx.Dp(4)) {
							w.dragging = t.id
						}
					}
				case pointer.Release, pointer.Cancel:
					// Let go outside the workspace, where no group can
					// take it: a floatable panel goes to a window of its
					// own.
					if e.Kind == pointer.Release && w.dragging == t.id && !in(w.dragPos, w.size) {
						if p := s.panel(t.id); p != nil && p.Floatable {
							w.toggle = append(w.toggle, t.id)
							gtx.Execute(op.InvalidateCmd{})
						}
					}
					w.pressed = ""
				}
			case transfer.RequestEvent:
				gtx.Execute(transfer.OfferCmd{Tag: t, Type: panelMIME, Data: io.NopCloser(strings.NewReader(t.id))})
			case transfer.CancelEvent:
				w.dragging, w.hover = "", dropAt{}
			case key.Event:
				if e.State != key.Press {
					break
				}
				d := 1
				if e.Name == key.NameLeftArrow {
					d = -1
				}
				j := (i + d + len(n.tags)) % len(n.tags)
				n.Active, w.changed, w.last = j, true, n
				gtx.Execute(key.FocusCmd{Tag: &n.tags[j]})
			}
		}
		if t.float.Clicked(gtx) {
			// Applied after the layout, which reads the group.
			w.toggle = append(w.toggle, t.id)
			gtx.Execute(op.InvalidateCmd{})
		}
		if t.close.Clicked(gtx) {
			id := t.id
			w.Close(id)
			w.closed = append(w.closed, id)
			w.changed = true
			gtx.Execute(op.InvalidateCmd{})
		}
	}

	// The tab strip.
	paint.FillShape(gtx.Ops, sc.SurfaceSunken, clip.Rect{Max: image.Pt(size.X, headerH)}.Op())
	x := 0
	tabRects := make([]image.Rectangle, len(n.tags))
	for i := range n.tags {
		t := &n.tags[i]
		p := s.panel(t.id)
		title := t.id
		if p != nil && p.Title != "" {
			title = p.Title
		}
		active := i == n.Active
		m := op.Record(gtx.Ops)
		lgtx := gtx
		lgtx.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(200), headerH)}
		txt := fish.Text(th, fish.LabelText, title)
		if !active {
			txt = txt.Muted()
		}
		ld := txt.Layout(lgtx)
		label := m.Stop()
		padX := gtx.Dp(12)
		closeW, floatW := 0, 0
		if p != nil && p.Closable {
			closeW = gtx.Dp(20)
		}
		if p != nil && p.Floatable {
			floatW = gtx.Dp(20)
		}
		tw := ld.Size.X + 2*padX + closeW + floatW
		r := image.Rect(x, 0, x+tw, headerH)
		tabRects[i] = r
		if active {
			paint.FillShape(gtx.Ops, sc.Surface, clip.Rect(r).Op())
			paint.FillShape(gtx.Ops, sc.Primary.Base, clip.Rect{Min: r.Min, Max: image.Pt(r.Max.X, r.Min.Y+gtx.Dp(2))}.Op())
		}
		o := op.Offset(image.Pt(x+padX, (headerH-ld.Size.Y)/2)).Push(gtx.Ops)
		label.Add(gtx.Ops)
		o.Pop()
		// Input: the tab presses, drags and takes focus.
		a := clip.Rect(r).Push(gtx.Ops)
		event.Op(gtx.Ops, t)
		semantic.LabelOp(title).Add(gtx.Ops)
		semantic.SelectedOp(active).Add(gtx.Ops)
		pointer.CursorPointer.Add(gtx.Ops)
		a.Pop()
		if floatW > 0 {
			fr := image.Rect(r.Max.X-padX/2-closeW-floatW, (headerH-floatW)/2, r.Max.X-padX/2-closeW, (headerH+floatW)/2)
			s.floatButton(gtx, &t.float, fr, title, floating)
		}
		if closeW > 0 {
			cr := image.Rect(r.Max.X-padX/2-closeW, (headerH-closeW)/2, r.Max.X-padX/2, (headerH+closeW)/2)
			o := op.Offset(cr.Min).Push(gtx.Ops)
			cgtx := gtx
			cgtx.Constraints = layout.Exact(cr.Size())
			t.close.Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
				c := sc.TextSubtle
				if t.close.Hovered() {
					paint.FillShape(gtx.Ops, sc.SurfaceSunken, clip.UniformRRect(image.Rectangle{Max: cr.Size()}, gtx.Dp(4)).Op(gtx.Ops))
					c = sc.Text
				}
				fish.Text(th, fish.Caption, "×").WithColor(c).Layout(gtx)
				semantic.LabelOp("Close " + title).Add(gtx.Ops)
				return layout.Dimensions{Size: cr.Size()}
			})
			o.Pop()
		}
		if th.KeyFocused(gtx, t) {
			fish.FocusRing(gtx, th, r.Inset(gtx.Dp(2)), gtx.Dp(4))
		}
		x += tw
	}

	// The content of the panel in front.
	body := image.Rect(0, headerH, size.X, size.Y)
	paint.FillShape(gtx.Ops, sc.Surface, clip.Rect(body).Op())
	if len(n.Panels) > 0 {
		if p := s.panel(n.Panels[n.Active]); p != nil && p.Content != nil {
			o := op.Offset(body.Min).Push(gtx.Ops)
			c := clip.Rect{Max: body.Size()}.Push(gtx.Ops)
			cgtx := gtx
			cgtx.Constraints = layout.Exact(body.Size())
			p.Content(cgtx)
			c.Pop()
			o.Pop()
		}
	}

	// Drop zones over the group. Their events are read in every frame,
	// since the drop can arrive after the dragged tab ended the drag.
	if !floating {
		s.dropZones(gtx, n, size, headerH, tabRects, x)
	}
	return layout.Dimensions{Size: size}
}

// dropZones lays out the drop targets of a group: its five areas, each
// tab (to drop before it) and the rest of the tab strip, and shades
// where the dragged panel would go.
func (s WorkspaceStyle) dropZones(gtx layout.Context, n *Node, size image.Point, headerH int, tabs []image.Rectangle, stripX int) {
	w := s.State
	sc := &s.th.Scheme
	body := image.Rect(0, headerH, size.X, size.Y)
	bw, bh := body.Dx()/4, body.Dy()/4
	areas := [zoneCount]image.Rectangle{
		Center:    image.Rect(bw, headerH+bh, size.X-bw, size.Y-bh),
		Left:      image.Rect(0, headerH, bw, size.Y),
		Right:     image.Rect(size.X-bw, headerH, size.X, size.Y),
		Top:       image.Rect(bw, headerH, size.X-bw, headerH+bh),
		Bottom:    image.Rect(bw, size.Y-bh, size.X-bw, size.Y),
		zoneStrip: image.Rect(stripX, 0, size.X, headerH),
	}
	targets := func(tag event.Tag, d dropAt) {
		for {
			ev, ok := gtx.Event(
				pointer.Filter{Target: tag, Kinds: pointer.Enter | pointer.Leave},
				transfer.TargetFilter{Target: tag, Type: panelMIME},
			)
			if !ok {
				break
			}
			switch e := ev.(type) {
			case pointer.Event:
				if e.Kind == pointer.Enter {
					w.hover = d
				} else if w.hover == d {
					w.hover = dropAt{}
				}
			case transfer.DataEvent:
				r := e.Open()
				b, _ := io.ReadAll(io.LimitReader(r, 1024))
				r.Close()
				d.id = string(b)
				w.pending = &d
				w.dragging, w.hover = "", dropAt{}
			case transfer.CancelEvent:
				// The dragged tab clears the drag when it hears the same;
				// it may still need to know where it was let go.
				w.hover = dropAt{}
			}
		}
	}
	for z := 0; z < zoneCount; z++ {
		d := dropAt{target: n, side: Side(z), at: -1}
		if z == zoneStrip {
			d.side = Center
		}
		targets(&n.zones[z], d)
	}
	for i := range n.tags {
		targets(&n.tags[i].drop, dropAt{target: n, side: Center, at: i})
	}
	if w.dragging == "" {
		return
	}
	// Shade the place the panel would take.
	if h := w.hover; h.target == n {
		var r image.Rectangle
		switch {
		case h.side == Center && h.at >= 0 && h.at < len(tabs):
			t := tabs[h.at]
			r = image.Rect(t.Min.X, 0, t.Min.X+gtx.Dp(3), headerH)
		case h.side == Center:
			r = body
		case h.side == Left:
			r = image.Rect(0, headerH, size.X/2, size.Y)
		case h.side == Right:
			r = image.Rect(size.X/2, headerH, size.X, size.Y)
		case h.side == Top:
			r = image.Rect(0, headerH, size.X, headerH+body.Dy()/2)
		case h.side == Bottom:
			r = image.Rect(0, headerH+body.Dy()/2, size.X, size.Y)
		}
		paint.FillShape(gtx.Ops, fish.WithAlpha(sc.Primary.Base, 0.22), clip.Rect(r).Op())
	}
	// The targets, on top of the content.
	for z := 0; z < zoneCount; z++ {
		a := clip.Rect(areas[z]).Push(gtx.Ops)
		event.Op(gtx.Ops, &n.zones[z])
		a.Pop()
	}
	for i := range n.tags {
		if i < len(tabs) {
			a := clip.Rect(tabs[i]).Push(gtx.Ops)
			event.Op(gtx.Ops, &n.tags[i].drop)
			a.Pop()
		}
	}
}

// in reports whether p lies inside a rectangle of size.
func in(p f32.Point, size image.Point) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < float32(size.X) && p.Y < float32(size.Y)
}

// floatButton draws the button that puts a panel in a window of its own
// (a window with a smaller one over its corner) or, in that window, back
// into the workspace (a window with its lower half filled).
func (s WorkspaceStyle) floatButton(gtx layout.Context, c *widget.Clickable, r image.Rectangle, title string, floating bool) {
	sc := &s.th.Scheme
	o := op.Offset(r.Min).Push(gtx.Ops)
	defer o.Pop()
	gtx.Constraints = layout.Exact(r.Size())
	c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		col := sc.TextSubtle
		if c.Hovered() {
			paint.FillShape(gtx.Ops, sc.SurfaceSunken, clip.UniformRRect(image.Rectangle{Max: r.Size()}, gtx.Dp(4)).Op(gtx.Ops))
			col = sc.Text
		}
		u := gtx.Dp(1)
		box := image.Rect(r.Dx()/2-5*u, r.Dy()/2-4*u, r.Dx()/2+5*u, r.Dy()/2+4*u)
		outline := func(b image.Rectangle) {
			paint.FillShape(gtx.Ops, col, clip.Stroke{Path: clip.Rect(b).Path(), Width: float32(u)}.Op())
		}
		outline(box)
		if floating {
			paint.FillShape(gtx.Ops, col, clip.Rect{Min: image.Pt(box.Min.X, box.Min.Y+box.Dy()/2), Max: box.Max}.Op())
			semantic.LabelOp("Dock " + title).Add(gtx.Ops)
		} else {
			small := image.Rect(box.Max.X-4*u, box.Min.Y-2*u, box.Max.X+2*u, box.Min.Y+3*u)
			paint.FillShape(gtx.Ops, col, clip.Rect(small).Op())
			semantic.LabelOp("Float " + title).Add(gtx.Ops)
		}
		return layout.Dimensions{Size: r.Size()}
	})
}

// FloatLayout fills the space offered by gtx with floating group f, as
// its own window shows it: tabs whose button puts a panel back into the
// workspace, and the panel in front. FloatWindows calls it; programs
// that open windows themselves can too.
func (s WorkspaceStyle) FloatLayout(gtx layout.Context, f *Float) layout.Dimensions {
	size := gtx.Constraints.Max
	if f == nil || f.Group == nil || len(f.Group.Panels) == 0 {
		paint.FillShape(gtx.Ops, s.th.Scheme.SurfaceSunken, clip.Rect{Max: size}.Op())
		return layout.Dimensions{Size: size}
	}
	d := s.group(gtx, f.Group, true)
	s.State.applyToggles()
	return d
}
