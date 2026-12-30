// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"cmp"
	"image"
	"math"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// FABStyle is a floating action button: the most important action of a
// screen, raised above the content.
type FABStyle struct {
	Icon *widget.Icon
	// Glyph is drawn when Icon is nil.
	Glyph GlyphKind
	// Label, if set, makes an extended FAB with text next to the icon.
	Label string
	Size  ControlSize
	// Tonal uses the soft accent instead of the solid one.
	Tonal       bool
	Description string
	Clickable   *widget.Clickable
	th          *Theme
	// rotate turns the icon, in turns; used by FabMenu.
	rotate float32
}

// FAB returns a 56dp floating action button.
func FAB(th *Theme, c *widget.Clickable, ic *widget.Icon, description string) FABStyle {
	return FABStyle{Icon: ic, Glyph: GlyphPlus, Description: description, Clickable: c, th: th}
}

// ExtendedFAB returns a floating action button with a label.
func ExtendedFAB(th *Theme, c *widget.Clickable, ic *widget.Icon, label string) FABStyle {
	f := FAB(th, c, ic, label)
	f.Label = label
	return f
}

// Layout draws the button.
func (f FABStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := f.th
	sc := &th.Scheme
	var side, icon unit.Dp
	var radius unit.Dp
	switch f.Size {
	case Small:
		side, icon, radius = 40, 20, 12
	case Large:
		side, icon, radius = 96, 36, 28
	default:
		side, icon, radius = 56, 24, 16
	}
	return f.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		if f.Description != "" {
			semantic.DescriptionOp(f.Description).Add(gtx.Ops)
		}
		st := clickState(gtx, th, f.Clickable)
		bg, fg := sc.Primary.Base, sc.Primary.On
		if f.Tonal {
			bg, fg = sc.Primary.Soft, sc.Primary.OnSoft
			if !sc.Dark {
				bg = Mix(sc.Surface, sc.Primary.Base, 0.16)
			}
		}
		if !gtx.Enabled() {
			bg, fg = sc.SurfaceSunken, sc.TextDisabled
		}
		h := gtx.Dp(side)
		is := gtx.Dp(icon)
		var label layout.Dimensions
		var labelCall op.CallOp
		if f.Label != "" {
			m := op.Record(gtx.Ops)
			lg := gtx
			lg.Constraints.Min = image.Point{}
			l := Text(th, LabelText, f.Label)
			l.Size = th.Type[Body].Size
			l.Weight = th.Type[Subheading].Weight
			l.MaxLines = 1
			label = l.layoutColor(lg, fg)
			labelCall = m.Stop()
		}
		w := h
		pad := (h - is) / 2
		if f.Label != "" {
			pad = gtx.Dp(18)
			w = pad + is + gtx.Dp(10) + label.Size.X + gtx.Dp(22)
		}
		size := image.Pt(w, h)
		rect := image.Rectangle{Max: size}
		rr := gtx.Dp(radius)
		t := pressScale(gtx, size, st.press)
		if gtx.Enabled() {
			Shadow(gtx, th, rect, rr, Mid+unit.Dp(float32(High-Mid)*st.hover*0.5))
		}
		fillRRect(gtx, rect, rr, bg)
		fillRRect(gtx, rect, rr, stateOverlay(fg, st.hover, st.press))
		io := op.Offset(image.Pt(startX(gtx, w, pad, is), (h-is)/2)).Push(gtx.Ops)
		c := f32.Pt(float32(is)/2, float32(is)/2)
		rot := op.Affine(f32.Affine2D{}.Rotate(c, f.rotate*2*math.Pi)).Push(gtx.Ops)
		ig := gtx
		ig.Constraints = layout.Exact(image.Pt(is, is))
		if f.Icon != nil {
			iconCopy(f.Icon, is, fg).Layout(ig, fg)
		} else {
			drawGlyph(ig, f.Glyph, float32(is), fg)
		}
		rot.Pop()
		io.Pop()
		if f.Label != "" {
			lo := op.Offset(image.Pt(startX(gtx, w, pad+is+gtx.Dp(10), label.Size.X), (h-label.Size.Y)/2)).Push(gtx.Ops)
			labelCall.Add(gtx.Ops)
			lo.Pop()
		}
		t.Pop()
		focusRingInside(gtx, th, rect, rr, st.focus)
		return layout.Dimensions{Size: size}
	})
}

// FabMenuItem is an action of a FAB menu.
type FabMenuItem struct {
	Icon  *widget.Icon
	Label string
}

// FabMenu is the state of a FAB that opens a list of related actions.
type FabMenu struct {
	open  bool
	main  widget.Clickable
	items []widget.Clickable
	back  gesture.Click // catches clicks outside
	// closing is an event tag that covers the items while they fade out.
	closing int
	chosen  int
	has     bool
}

// Toggle expands or collapses the menu.
func (m *FabMenu) Toggle() { m.open = !m.open }

// Open reports whether the menu is expanded.
func (m *FabMenu) Open() bool { return m.open }

// Chosen reports the index of the action picked since the last call.
func (m *FabMenu) Chosen() (int, bool) {
	c, ok := m.chosen, m.has
	m.has = false
	return c, ok
}

// FabMenuStyle draws a FabMenu. The actions stack above the button,
// right-aligned, so place it in a bottom-right corner. In right-to-left
// layouts they are left-aligned, for the bottom-left corner.
type FabMenuStyle struct {
	State *FabMenu
	Items []FabMenuItem
	th    *Theme
}

// FABMenu returns the style for m.
func FABMenu(th *Theme, m *FabMenu, items ...FabMenuItem) FabMenuStyle {
	return FabMenuStyle{State: m, Items: items, th: th}
}

// Layout draws the FAB and, while open, its actions.
func (s FabMenuStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	m := s.State
	if len(m.items) < len(s.Items) {
		m.items = append(m.items, make([]widget.Clickable, len(s.Items)-len(m.items))...)
	}
	if m.main.Clicked(gtx) {
		m.open = !m.open
	}
	for i := range s.Items {
		if m.items[i].Clicked(gtx) {
			m.chosen, m.has, m.open = i, true, false
		}
	}
	for {
		ev, ok := m.back.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindPress {
			m.open = false
		}
	}
	if m.open {
		th.overlayOpen(gtx, m, false)
		if th.overlayEscape(gtx, m, false) {
			m.open = false
		}
	}
	if !m.open {
		th.overlayClosed(gtx, m)
	}
	t := th.AnimateBool(gtx, m, slotOpen, m.open, th.Motion.Normal)
	f := FAB(th, &m.main, nil, th.Strings.Actions)
	f.Glyph = GlyphPlus
	f.rotate = t * 0.125
	dims := f.Layout(gtx)
	if t <= 0 && !m.open {
		return dims
	}
	rec := op.Record(gtx.Ops)
	if m.open {
		st := clip.Rect(image.Rect(-1e6, -1e6, 1e6, 1e6)).Push(gtx.Ops)
		m.back.Add(gtx.Ops)
		st.Pop()
	}
	y := -gtx.Dp(12)
	gap := gtx.Dp(8)
	for i := range s.Items {
		it := s.Items[i]
		mi := op.Record(gtx.Ops)
		cg := gtx
		cg.Constraints.Min = image.Point{}
		e := ExtendedFAB(th, &m.items[i], it.Icon, it.Label)
		e.Size = Small
		e.Tonal = true
		d := e.Layout(cg)
		call := mi.Stop()
		y -= d.Size.Y
		// Later items arrive a little later.
		k := clamp01(t*1.4 - float32(i)*0.12)
		st := op.Offset(image.Pt(startX(gtx, dims.Size.X, dims.Size.X-d.Size.X, d.Size.X), y+int((1-k)*float32(gtx.Dp(12))))).Push(gtx.Ops)
		o := paint.PushOpacity(gtx.Ops, k)
		call.Add(gtx.Ops)
		o.Pop()
		if !m.open {
			blockInput(gtx, image.Rectangle{Max: d.Size}, &m.closing)
		}
		st.Pop()
		y -= gap
	}
	op.Defer(gtx.Ops, rec.Stop())
	return dims
}

// SplitButton is the state of a split button: a main action plus a menu
// of related actions.
type SplitButton struct {
	Main   widget.Clickable
	Menu   Menu
	toggle widget.Clickable
}

// SplitButtonStyle draws a split button.
type SplitButtonStyle struct {
	State *SplitButton
	Text  string
	Icon  *widget.Icon
	Kind  ButtonKind
	Items []MenuItem
	th    *Theme
}

// SplitButtonOf returns a primary split button; its menu lists items.
func SplitButtonOf(th *Theme, s *SplitButton, txt string, items ...MenuItem) SplitButtonStyle {
	return SplitButtonStyle{State: s, Text: txt, Items: items, th: th}
}

// Layout draws the two halves.
func (s SplitButtonStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	st := s.State
	if st.toggle.Clicked(gtx) {
		st.Menu.Toggle()
	}
	gtx.Constraints.Min = image.Point{}
	rr := gtx.Dp(th.Radius.Md)
	inner := gtx.Dp(3)
	return DropdownMenu(th, &st.Menu, s.Items...).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return Row(gtx, layout.Middle, 2,
			func(gtx layout.Context) layout.Dimensions {
				b := Button(th, &st.Main, s.Text).WithIcon(s.Icon)
				b.Kind = s.Kind
				return b.layoutCorners(gtx, corners{rr, inner, inner, rr}.mirror(isRTL(gtx)))
			},
			func(gtx layout.Context) layout.Dimensions {
				open := th.AnimateBool(gtx, &st.toggle, slotExtra, st.Menu.IsOpen(), th.Motion.Fast)
				b := Button(th, &st.toggle, "")
				b.Kind = s.Kind
				b.glyph = GlyphChevronDown
				b.glyphTurn = open * 0.5
				b.iconOnly = true
				b.name = cmp.Or(th.Strings.Actions, EnglishStrings.Actions)
				r := int(float32(inner) + float32(rr-inner)*1)
				return b.layoutCorners(gtx, corners{inner, r, r, inner}.mirror(isRTL(gtx)))
			},
		)
	})
}

// ButtonGroup is the state of a row of connected toggle buttons.
type ButtonGroup struct {
	// Selected marks the selected buttons.
	Selected []bool
	// Multiple allows several buttons to be selected at once.
	Multiple bool
	clicks   []widget.Clickable
	changed  bool
}

// Changed reports whether the selection changed since the last call.
func (g *ButtonGroup) Changed() bool {
	c := g.changed
	g.changed = false
	return c
}

// Index returns the first selected button, or -1.
func (g *ButtonGroup) Index() int {
	for i, s := range g.Selected {
		if s {
			return i
		}
	}
	return -1
}

func (g *ButtonGroup) update(gtx layout.Context, n int) {
	if len(g.clicks) < n {
		g.clicks = append(g.clicks, make([]widget.Clickable, n-len(g.clicks))...)
	}
	if len(g.Selected) < n {
		g.Selected = append(g.Selected, make([]bool, n-len(g.Selected))...)
	}
	for i := 0; i < n; i++ {
		for g.clicks[i].Clicked(gtx) {
			g.changed = g.changed || g.Multiple || !g.Selected[i]
			if g.Multiple {
				g.Selected[i] = !g.Selected[i]
				continue
			}
			for j := range g.Selected {
				g.Selected[j] = j == i
			}
		}
	}
}

// ButtonGroupStyle draws connected toggle buttons. The selected button's
// inner corners round off.
type ButtonGroupStyle struct {
	State  *ButtonGroup
	Labels []string
	Icons  []*widget.Icon
	Size   ControlSize
	th     *Theme
}

// ButtonGroupOf returns a connected button group.
func ButtonGroupOf(th *Theme, g *ButtonGroup, labels ...string) ButtonGroupStyle {
	return ButtonGroupStyle{State: g, Labels: labels, th: th}
}

// Layout draws the group.
func (s ButtonGroupStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	n := len(s.Labels)
	s.State.update(gtx, n)
	gtx.Constraints.Min = image.Point{}
	rr := gtx.Dp(th.Radius.Md)
	inner := gtx.Dp(3)
	return RowFunc(gtx, layout.Middle, 2, n, func(gtx layout.Context, i int) (layout.Dimensions, bool) {
		{
			c := &s.State.clicks[i]
			sel := th.AnimateBool(gtx, c, slotValue, s.State.Selected[i], th.Motion.Normal)
			b := OutlineButton(th, c, s.Labels[i])
			b.Size = s.Size
			if i < len(s.Icons) {
				b.Icon = s.Icons[i]
			}
			b.selected = sel
			// Inner corners round off when selected.
			ri := inner + int(float32(rr-inner)*sel)
			k := corners{ri, ri, ri, ri}
			if i == 0 {
				k.nw, k.sw = rr, rr
			}
			if i == n-1 {
				k.ne, k.se = rr, rr
			}
			return b.layoutCorners(gtx, k.mirror(isRTL(gtx))), true
		}
	})
}
