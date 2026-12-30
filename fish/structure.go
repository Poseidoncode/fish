// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"cmp"
	"image"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// AppBarSize selects the height and title placement of a top app bar.
type AppBarSize uint8

const (
	// AppBarSmall puts the title next to the navigation button.
	AppBarSmall AppBarSize = iota
	// AppBarCentered centers the title.
	AppBarCentered
	// AppBarMedium puts a larger title on a second row.
	AppBarMedium
	// AppBarLarge puts a display-size title on a second row.
	AppBarLarge
)

// AppBarStyle is a top app bar with a title, an optional navigation
// button and trailing actions.
type AppBarStyle struct {
	Title    string
	Subtitle string
	Size     AppBarSize
	// Navigation is drawn before the title, typically a back or menu
	// IconButton.
	Navigation layout.Widget
	Actions    []layout.Widget
	// Scrolled tints the bar and draws its bottom border, to show that
	// content scrolls under it.
	Scrolled bool
	th       *Theme
}

// TopAppBar returns a small top app bar.
func TopAppBar(th *Theme, title string, actions ...layout.Widget) AppBarStyle {
	return AppBarStyle{Title: title, Actions: actions, th: th}
}

type appBarID struct{ title string }

// Layout draws the bar across the available width.
func (a AppBarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := a.th
	sc := &th.Scheme
	w := gtx.Constraints.Max.X
	rowH := gtx.Dp(64)
	h := rowH
	switch a.Size {
	case AppBarMedium:
		h = gtx.Dp(112)
	case AppBarLarge:
		h = gtx.Dp(152)
	}
	s := th.AnimateBool(gtx, th.appBarKeys.get(gtx.Now, appBarID{a.Title}), slotValue, a.Scrolled, th.Motion.Normal)
	bg := Mix(sc.Surface, Mix(sc.Surface, sc.Primary.Base, 0.05), s)
	paint.FillShape(gtx.Ops, bg, clip.Rect{Max: image.Pt(w, h)}.Op())
	lh := max(1, gtx.Dp(1))
	paint.FillShape(gtx.Ops, WithAlpha(sc.Border, 0.3+0.7*s), clip.Rect{Min: image.Pt(0, h-lh), Max: image.Pt(w, h)}.Op())

	pad := gtx.Dp(12)
	title := func(gtx layout.Context, role TextRole) layout.Dimensions {
		l := Text(th, role, a.Title)
		l.MaxLines = 1
		return Column(gtx, 0, l.Layout, func(gtx layout.Context) layout.Dimensions {
			if a.Subtitle == "" {
				return layout.Dimensions{}
			}
			return Text(th, Caption, a.Subtitle).Layout(gtx)
		})
	}
	// Top row: navigation, small title, actions.
	row := gtx
	row.Constraints = layout.Exact(image.Pt(w-2*pad, rowH))
	st := op.Offset(image.Pt(pad, 0)).Push(gtx.Ops)
	flexRow(row, layout.Flex{Alignment: layout.Middle},
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			if a.Navigation == nil {
				return layout.Dimensions{Size: image.Pt(gtx.Dp(4), 0)}
			}
			return startInset(gtx, layout.Inset{Right: 8}).Layout(gtx, a.Navigation)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			switch a.Size {
			case AppBarSmall:
				return title(gtx, Heading)
			case AppBarCentered:
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return title(gtx, Heading) })
			}
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return Row(gtx, layout.Middle, 4, a.Actions...)
		}),
	)
	st.Pop()
	if a.Size == AppBarMedium || a.Size == AppBarLarge {
		role := Title
		if a.Size == AppBarLarge {
			role = Display
		}
		m := op.Record(gtx.Ops)
		tg := gtx
		tg.Constraints = layout.Constraints{Max: image.Pt(w-2*pad-gtx.Dp(8), h)}
		d := title(tg, role)
		call := m.Stop()
		o := op.Offset(image.Pt(startX(gtx, w, pad+gtx.Dp(8), d.Size.X), h-d.Size.Y-gtx.Dp(18))).Push(gtx.Ops)
		call.Add(gtx.Ops)
		o.Pop()
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// ToolbarStyle groups frequently used actions in a bar.
type ToolbarStyle struct {
	Items []layout.Widget
	// Floating draws a raised pill instead of a docked full-width bar.
	Floating bool
	// Vertical stacks the items.
	Vertical bool
	th       *Theme
}

// FloatingToolbar returns a floating toolbar.
func FloatingToolbar(th *Theme, items ...layout.Widget) ToolbarStyle {
	return ToolbarStyle{Items: items, Floating: true, th: th}
}

// DockedToolbar returns a full-width toolbar.
func DockedToolbar(th *Theme, items ...layout.Widget) ToolbarStyle {
	return ToolbarStyle{Items: items, th: th}
}

// Layout draws the toolbar.
func (t ToolbarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := t.th
	sc := &th.Scheme
	pad := gtx.Dp(8)
	axis := layout.Horizontal
	if t.Vertical {
		axis = layout.Vertical
	}
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints.Min = image.Point{}
	d := stackFunc(cg, axis, layout.Middle, 4, isRTL(gtx), len(t.Items), func(gtx layout.Context, i int) (layout.Dimensions, bool) {
		if t.Items[i] == nil {
			return layout.Dimensions{}, false
		}
		return t.Items[i](gtx), true
	})
	call := m.Stop()
	size := d.Size.Add(image.Pt(2*pad, 2*pad))
	off := image.Pt(pad, pad)
	if !t.Floating {
		size.X = gtx.Constraints.Max.X
		off.X = (size.X - d.Size.X) / 2
		paint.FillShape(gtx.Ops, sc.Surface, clip.Rect{Max: size}.Op())
		paint.FillShape(gtx.Ops, sc.Border, clip.Rect{Max: image.Pt(size.X, max(1, gtx.Dp(1)))}.Op())
	} else {
		rect := image.Rectangle{Max: size}
		r := min(size.X, size.Y) / 2
		Shadow(gtx, th, rect, r, Mid)
		fillRRect(gtx, rect, r, sc.SurfaceRaised)
		strokeRRect(gtx, rect, r, float32(gtx.Dp(1)), sc.Border)
	}
	o := op.Offset(off).Push(gtx.Ops)
	call.Add(gtx.Ops)
	o.Pop()
	return layout.Dimensions{Size: size}
}

// Destination is an entry of a navigation bar or rail.
type Destination struct {
	Icon  *widget.Icon
	Label string
	// Badge shows a count; "•" shows a dot.
	Badge string
}

// NavBarStyle is a bottom navigation bar for small windows.
type NavBarStyle struct {
	State *Tabs
	Items []Destination
	th    *Theme
}

// NavigationBar returns a bottom navigation bar; State.Selected is the
// active destination.
func NavigationBar(th *Theme, state *Tabs, items ...Destination) NavBarStyle {
	return NavBarStyle{State: state, Items: items, th: th}
}

// Layout draws the bar across the available width.
func (n NavBarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := n.th
	sc := &th.Scheme
	k := len(n.Items)
	n.State.update(gtx, k)
	w := gtx.Constraints.Max.X
	h := gtx.Dp(72)
	paint.FillShape(gtx.Ops, sc.Surface, clip.Rect{Max: image.Pt(w, h)}.Op())
	paint.FillShape(gtx.Ops, sc.Border, clip.Rect{Max: image.Pt(w, max(1, gtx.Dp(1)))}.Op())
	if k == 0 {
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
	cw := w / k
	for i, it := range n.Items {
		x := i * cw
		if isRTL(gtx) {
			x = w - x - cw
		}
		o := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(cw, h))
		destination(cg, th, &n.State.clicks[i], it, i == n.State.Selected, false)
		o.Pop()
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// NavRailStyle is a vertical navigation rail for medium windows.
type NavRailStyle struct {
	State *Tabs
	Items []Destination
	// Header is drawn above the destinations, for example a FAB.
	Header layout.Widget
	th     *Theme
}

// NavigationRail returns a navigation rail.
func NavigationRail(th *Theme, state *Tabs, items ...Destination) NavRailStyle {
	return NavRailStyle{State: state, Items: items, th: th}
}

// Layout draws the rail down the available height.
func (n NavRailStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := n.th
	sc := &th.Scheme
	k := len(n.Items)
	n.State.update(gtx, k)
	w := gtx.Dp(88)
	h := gtx.Constraints.Max.Y
	paint.FillShape(gtx.Ops, sc.Surface, clip.Rect{Max: image.Pt(w, h)}.Op())
	paint.FillShape(gtx.Ops, sc.Border, endLine(gtx, w, h).Op())
	y := gtx.Dp(16)
	if n.Header != nil {
		m := op.Record(gtx.Ops)
		hg := gtx
		hg.Constraints = layout.Constraints{Max: image.Pt(w, h)}
		d := n.Header(hg)
		call := m.Stop()
		o := op.Offset(image.Pt((w-d.Size.X)/2, y)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		o.Pop()
		y += d.Size.Y + gtx.Dp(20)
	}
	ih := gtx.Dp(68)
	for i, it := range n.Items {
		o := op.Offset(image.Pt(0, y+i*ih)).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(w, ih))
		destination(cg, th, &n.State.clicks[i], it, i == n.State.Selected, true)
		o.Pop()
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// endLine is a thin line along the end edge of an area of size w by h.
func endLine(gtx layout.Context, w, h int) clip.Rect {
	t := max(1, gtx.Dp(1))
	x := startX(gtx, w, w-t, t)
	return clip.Rect{Min: image.Pt(x, 0), Max: image.Pt(x+t, h)}
}

// destination draws an icon with an active pill and a label below it.
func destination(gtx layout.Context, th *Theme, c *widget.Clickable, d Destination, selected, rail bool) layout.Dimensions {
	sc := &th.Scheme
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.LabelOp(d.Label).Add(gtx.Ops)
		semantic.SelectedOp(selected).Add(gtx.Ops)
		st := clickState(gtx, th, c)
		sel := th.AnimateBool(gtx, c, slotValue, selected, th.Motion.Normal)
		size := gtx.Constraints.Min
		pillW, pillH := gtx.Dp(56), gtx.Dp(32)
		top := gtx.Dp(12)
		if rail {
			top = gtx.Dp(6)
		}
		cx := size.X / 2
		pill := image.Rect(cx-pillW/2, top, cx+pillW/2, top+pillH)
		// The pill grows from the center when selected.
		pw := int(float32(pillW) * (0.5 + 0.5*sel))
		active := image.Rect(cx-pw/2, top, cx+pw/2, top+pillH)
		fillRRect(gtx, pill, pillH/2, WithAlpha(sc.Text, 0.06*st.hover*(1-sel)+0.08*st.press))
		fillRRect(gtx, active, pillH/2, WithAlpha(sc.Primary.Soft, sel))
		fg := Mix(sc.TextMuted, sc.Primary.OnSoft, sel)
		is := gtx.Dp(22)
		io := op.Offset(image.Pt(cx-is/2, top+(pillH-is)/2)).Push(gtx.Ops)
		if d.Icon != nil {
			ig := gtx
			ig.Constraints = layout.Exact(image.Pt(is, is))
			iconCopy(d.Icon, is, fg).Layout(ig, fg)
		}
		io.Pop()
		if d.Badge != "" {
			bx, by := cx+is/2-gtx.Dp(2), top+gtx.Dp(2)
			if d.Badge == "•" {
				fillCircle(gtx, image.Pt(startX(gtx, size.X, bx+gtx.Dp(2), 0), by+gtx.Dp(2)), gtx.Dp(4), sc.Danger.Base)
			} else {
				m := op.Record(gtx.Ops)
				bg := gtx
				bg.Constraints.Min = image.Point{}
				b := Badge(th, Critical, d.Badge)
				b.Solid = true
				bd := b.Layout(bg)
				call := m.Stop()
				o := op.Offset(image.Pt(startX(gtx, size.X, bx-gtx.Dp(4), bd.Size.X), by-bd.Size.Y/2)).Push(gtx.Ops)
				call.Add(gtx.Ops)
				o.Pop()
			}
		}
		l := Text(th, Caption, d.Label)
		l.MaxLines = 1
		if selected {
			l.Weight = th.Type[LabelText].Weight + 100
		}
		m := op.Record(gtx.Ops)
		lg := gtx
		lg.Constraints.Min = image.Point{}
		ld := l.layoutColor(lg, Mix(sc.TextMuted, sc.Text, sel))
		call := m.Stop()
		lo := op.Offset(image.Pt(cx-ld.Size.X/2, top+pillH+gtx.Dp(4))).Push(gtx.Ops)
		call.Add(gtx.Ops)
		lo.Pop()
		focusRing(gtx, th, pill, pillH/2, st.focus)
		return layout.Dimensions{Size: size}
	})
}

// Carousel is the state of a horizontally scrolling row of items.
type Carousel struct {
	list       widget.List
	rtl        bool
	prev, next widget.Clickable
}

// CarouselStyle draws a carousel. Items are clipped to rounded cards;
// arrow buttons scroll by one item.
type CarouselStyle struct {
	State     *Carousel
	Count     int
	ItemWidth unit.Dp
	Height    unit.Dp
	// Item draws item i filling its constraints.
	Item func(gtx layout.Context, i int) layout.Dimensions
	th   *Theme
}

// CarouselOf returns a carousel of count items.
func CarouselOf(th *Theme, c *Carousel, count int, item func(gtx layout.Context, i int) layout.Dimensions) CarouselStyle {
	return CarouselStyle{State: c, Count: count, ItemWidth: 280, Height: 200, Item: item, th: th}
}

// Layout draws the carousel across the available width.
func (c CarouselStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := c.th
	st := c.State
	st.list.Axis = layout.Horizontal
	// In right-to-left layouts the list holds the items in reverse and
	// starts at its far end.
	rtl := isRTL(gtx)
	if rtl != st.rtl {
		st.rtl = rtl
		st.list.Position = layout.Position{}
	}
	st.list.ScrollToEnd = rtl
	forward := float32(1)
	if rtl {
		forward = -1
	}
	if st.prev.Clicked(gtx) {
		st.list.ScrollBy(-forward)
	}
	if st.next.Clicked(gtx) {
		st.list.ScrollBy(forward)
	}
	w := gtx.Constraints.Max.X
	h := gtx.Dp(c.Height)
	gap := gtx.Dp(12)
	rr := gtx.Dp(th.Radius.XL)
	lg := gtx
	lg.Constraints = layout.Exact(image.Pt(w, h))
	st.list.Layout(lg, c.Count, func(gtx layout.Context, i int) layout.Dimensions {
		iw := gtx.Dp(c.ItemWidth)
		if rtl {
			i = c.Count - 1 - i
			defer op.Offset(image.Pt(gap, 0)).Push(gtx.Ops).Pop()
		}
		r := image.Rectangle{Max: image.Pt(iw, h)}
		cl := rrect(r, rr).Push(gtx.Ops)
		ig := gtx
		ig.Constraints = layout.Exact(r.Max)
		c.Item(ig, i)
		cl.Pop()
		return layout.Dimensions{Size: image.Pt(iw+gap, h)}
	})
	// Arrow buttons over the edges.
	pos := st.list.Position
	arrow := func(cl *widget.Clickable, g GlyphKind, label string, x int, show bool) {
		if !show {
			return
		}
		m := op.Record(gtx.Ops)
		bg := gtx
		bg.Constraints.Min = image.Point{}
		d := c.arrow(bg, cl, g, label)
		call := m.Stop()
		if x < 0 {
			x = w - d.Size.X + x
		}
		x = startX(gtx, w, x, d.Size.X)
		o := op.Offset(image.Pt(x, (h-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		o.Pop()
	}
	before := pos.First > 0 || pos.Offset > 0
	after := pos.First+pos.Count < c.Count || pos.OffsetLast < 0
	prev, next := GlyphChevronLeft, GlyphChevronRight
	if rtl {
		before, after = after, before
		prev, next = next, prev
	}
	arrow(&st.prev, prev, cmp.Or(th.Strings.Previous, EnglishStrings.Previous), gtx.Dp(10), before)
	arrow(&st.next, next, cmp.Or(th.Strings.Next, EnglishStrings.Next), -gtx.Dp(10), after)
	return layout.Dimensions{Size: image.Pt(w, h)}
}

func (c CarouselStyle) arrow(gtx layout.Context, cl *widget.Clickable, g GlyphKind, label string) layout.Dimensions {
	th := c.th
	sc := &th.Scheme
	return cl.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.DescriptionOp(label).Add(gtx.Ops)
		st := clickState(gtx, th, cl)
		s := gtx.Dp(th.dense(36))
		rect := image.Rectangle{Max: image.Pt(s, s)}
		Shadow(gtx, th, rect, s/2, Low)
		fillRRect(gtx, rect, s/2, sc.SurfaceRaised)
		fillRRect(gtx, rect, s/2, stateOverlay(sc.Text, st.hover, st.press))
		is := gtx.Dp(20)
		o := op.Offset(image.Pt((s-is)/2, (s-is)/2)).Push(gtx.Ops)
		drawGlyph(gtx, g, float32(is), sc.Text)
		o.Pop()
		focusRingInside(gtx, th, rect, s/2, st.focus)
		return layout.Dimensions{Size: rect.Max}
	})
}
