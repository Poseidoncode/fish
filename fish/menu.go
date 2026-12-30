// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/op/clip"
	"image"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// MenuItem is one entry of a menu.
type MenuItem struct {
	Label string
	Icon  *widget.Icon
	// Shortcut is shown at the end, for example "Ctrl+S".
	Shortcut string
	Disabled bool
	// Danger colors the item as destructive.
	Danger bool
	// Divider draws a separator instead of an item.
	Divider bool
	// Checked shows a check mark, for example on the current choice.
	Checked bool
}

func (it *MenuItem) selectable() bool { return !it.Divider && !it.Disabled }

// Menu is the state of a dropdown menu.
type Menu struct {
	Popup
	clicks  []widget.Clickable
	chosen  int
	has     bool
	hl      int // keyboard highlight + 1
	wasOpen bool
	keyTag  int
	prev    focusMemo // had focus before the menu
	list    layout.List
	reveal  int // row to scroll into view + 1
}

// Chosen reports the index of the item picked since the last call.
func (m *Menu) Chosen() (int, bool) {
	c, ok := m.chosen, m.has
	m.has = false
	return c, ok
}

func (m *Menu) update(gtx layout.Context, th *Theme, items []MenuItem) {
	n := len(items)
	if len(m.clicks) < n {
		m.clicks = append(m.clicks, make([]widget.Clickable, n-len(m.clicks))...)
	}
	if m.IsOpen() && !m.wasOpen {
		// Just opened: take keyboard focus so the arrows work.
		m.hl = 0
		m.list.Position = layout.Position{}
		for i, it := range items {
			if it.Checked {
				m.reveal = i + 1
				break
			}
		}
		m.prev = th.saveFocus(gtx)
		gtx.Execute(key.FocusCmd{Tag: &m.keyTag})
	} else if !m.IsOpen() && m.wasOpen {
		if gtx.Focused(&m.keyTag) {
			th.restoreFocus(gtx, m.prev)
		}
		m.prev = focusMemo{}
	}
	m.wasOpen = m.IsOpen()
	if m.hl > n {
		m.hl = 0 // the items changed
	}
	for _, mv := range navKeys(gtx, &m.keyTag) {
		if !m.IsOpen() || n == 0 {
			continue
		}
		dir := mv.Y
		if mv.Home || mv.End {
			m.hl = 0
			dir = 1
			if mv.End {
				dir = -1
			}
		}
		if dir != 0 {
			i := m.hl - 1
			if i < 0 && dir < 0 {
				i = 0 // so that Up starts at the last item
			}
			for k := 0; k < n; k++ {
				i = ((i+dir)%n + n) % n
				if items[i].selectable() {
					m.hl = i + 1
					m.reveal = m.hl
					break
				}
			}
		}
		if mv.Activate && m.hl > 0 && m.hl <= n && items[m.hl-1].selectable() {
			m.chosen, m.has = m.hl-1, true
			m.Close()
		}
	}
	for i := 0; i < n; i++ {
		if m.clicks[i].Clicked(gtx) {
			m.chosen, m.has = i, true
			m.Close()
		}
	}
}

// MenuStyle draws a menu anchored to a widget.
type MenuStyle struct {
	Menu  *Menu
	Items []MenuItem
	// Width is the minimum width of the menu.
	Width unit.Dp
	// Above opens the menu above its anchor.
	Above bool
	// AlignEnd aligns the menu with the anchor's right edge.
	AlignEnd bool
	th       *Theme
}

// DropdownMenu returns a menu over items.
func DropdownMenu(th *Theme, m *Menu, items ...MenuItem) MenuStyle {
	return MenuStyle{Menu: m, Items: items, Width: 200, th: th}
}

// Layout draws anchor and, while the menu is open, the menu under it.
// Open the menu from the anchor, for example with m.Toggle() when the
// anchor's button is clicked.
func (s MenuStyle) Layout(gtx layout.Context, anchor layout.Widget) layout.Dimensions {
	s.Menu.update(gtx, s.th, s.Items)
	dims := anchor(gtx)
	s.th.layoutPopup(gtx, &s.Menu.Popup, dims.Size, popupPlacement{
		Above: s.Above, AlignEnd: s.AlignEnd, MatchWidth: true, Scroll: true, Gap: 6,
	}, s.list)
	return dims
}

func (s MenuStyle) list(gtx layout.Context) layout.Dimensions {
	th := s.th
	gtx.Constraints.Min.X = max(gtx.Constraints.Min.X, gtx.Dp(s.Width))
	w := gtx.Constraints.Min.X
	row := func(gtx layout.Context, i int) layout.Dimensions {
		it := s.Items[i]
		gtx.Constraints.Min.X = w - 2*gtx.Dp(6)
		gtx.Constraints.Max.X = gtx.Constraints.Min.X
		if it.Divider {
			return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, Divider(th))
		}
		if it.Disabled {
			gtx = gtx.Disabled()
		}
		if s.Menu.hl == i+1 {
			fillRRect(gtx, image.Rectangle{Max: image.Pt(gtx.Constraints.Min.X, gtx.Dp(th.dense(36)))}, gtx.Dp(th.Radius.Sm), WithAlpha(th.Scheme.Text, 0.07))
		}
		return menuRow(gtx, th, &s.Menu.clicks[i], it)
	}
	d := layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.Y = 0
		return th.menuList(gtx, &s.Menu.list, len(s.Items), &s.Menu.reveal, row)
	})
	area := clip.Rect{Max: d.Size}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.Menu.keyTag)
	pass.Pop()
	area.Pop()
	return d
}

func menuRow(gtx layout.Context, th *Theme, c *widget.Clickable, it MenuItem) layout.Dimensions {
	sc := &th.Scheme
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.LabelOp(it.Label).Add(gtx.Ops)
		st := clickState(gtx, th, c)
		fg := sc.Text
		if it.Danger {
			fg = sc.Danger.Base
		}
		if !gtx.Enabled() {
			fg = sc.TextDisabled
		}
		w := gtx.Constraints.Min.X
		h := gtx.Dp(th.dense(36))
		padX := gtx.Dp(10)
		rect := image.Rectangle{Max: image.Pt(w, h)}
		rr := gtx.Dp(th.Radius.Sm)
		base := sc.Text
		if it.Danger {
			base = sc.Danger.Base
		}
		fillRRect(gtx, rect, rr, stateOverlay(base, st.hover, st.press))
		cg := gtx
		cg.Constraints = layout.Constraints{Min: image.Pt(w-2*padX, 0), Max: image.Pt(w-2*padX, h)}
		m := op.Record(gtx.Ops)
		d := flexRow(cg, layout.Flex{Alignment: layout.Middle},
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if it.Icon == nil && !it.Checked {
					return layout.Dimensions{}
				}
				return startInset(gtx, layout.Inset{Right: 10}).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if it.Checked {
						return Glyph(GlyphCheck, 18, sc.Primary.Base)(gtx)
					}
					return iconWidget(it.Icon, 18, fg)(gtx)
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				l := Text(th, Body, it.Label)
				l.MaxLines = 1
				return l.layoutColor(gtx, fg)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if it.Shortcut == "" {
					return layout.Dimensions{}
				}
				return startInset(gtx, layout.Inset{Left: 16}).Layout(gtx, Text(th, Caption, it.Shortcut).Layout)
			}),
		)
		call := m.Stop()
		off := op.Offset(image.Pt(padX, (h-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		focusRingInside(gtx, th, rect.Inset(gtx.Dp(2)), rr, st.focus)
		return layout.Dimensions{Size: rect.Max}
	})
}

// Select is the state of a dropdown selection field.
type Select struct {
	// Selected is the index of the chosen option, or -1 for none.
	Selected int
	Menu     Menu
	field    widget.Clickable
	changed  bool
}

// Changed reports whether the selection changed since the last call.
func (s *Select) Changed() bool {
	c := s.changed
	s.changed = false
	return c
}

// SelectStyle draws a field that opens a list of options.
type SelectStyle struct {
	State       *Select
	Label       string
	Placeholder string
	Options     []string
	th          *Theme
}

// SelectField returns a dropdown field over options. A zero Select starts
// with the first option chosen; set Selected to -1 for none.
func SelectField(th *Theme, s *Select, label string, options ...string) SelectStyle {
	return SelectStyle{State: s, Label: label, Options: options, Placeholder: th.Strings.Select, th: th}
}

// Layout draws the field across the available width.
func (s SelectStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	st := s.State
	if i, ok := st.Menu.Chosen(); ok && i != st.Selected {
		st.Selected = i
		st.changed = true
	}
	if st.field.Clicked(gtx) {
		st.Menu.Toggle()
	}
	items := make([]MenuItem, len(s.Options))
	for i, o := range s.Options {
		items[i] = MenuItem{Label: o, Checked: i == st.Selected}
	}
	return Column(gtx, 6,
		func(gtx layout.Context) layout.Dimensions {
			if s.Label == "" {
				return layout.Dimensions{}
			}
			return Text(th, LabelText, s.Label).Muted().Layout(gtx)
		},
		func(gtx layout.Context) layout.Dimensions {
			return DropdownMenu(th, &st.Menu, items...).Layout(gtx, s.field)
		},
	)
}

func (s SelectStyle) field(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	st := s.State
	return st.field.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		cs := clickState(gtx, th, &st.field)
		open := th.AnimateBool(gtx, &st.Menu, slotFocus, st.Menu.IsOpen(), th.Motion.Fast)
		w := gtx.Constraints.Max.X
		h := gtx.Dp(th.dense(40))
		rect := image.Rectangle{Max: image.Pt(w, h)}
		rr := gtx.Dp(th.Radius.Md)
		border := Mix(Mix(sc.Border, sc.BorderStrong, cs.hover), sc.Primary.Base, open)
		bg := sc.Surface
		if !gtx.Enabled() {
			bg, border = sc.SurfaceSunken, sc.Border
		}
		if open > 0 {
			halo := gtx.Dp(3)
			fillRRect(gtx, rect.Inset(-halo), rr+halo, WithAlpha(sc.Primary.Base, 0.18*open))
		}
		fillRRect(gtx, rect, rr, bg)
		strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), border)
		padX := gtx.Dp(12)
		txt, col := s.Placeholder, sc.TextSubtle
		if st.Selected >= 0 && st.Selected < len(s.Options) {
			txt, col = s.Options[st.Selected], sc.Text
		}
		if !gtx.Enabled() {
			col = sc.TextDisabled
		}
		cg := gtx
		cg.Constraints = layout.Constraints{Min: image.Pt(w-2*padX, 0), Max: image.Pt(w-2*padX, h)}
		m := op.Record(gtx.Ops)
		d := flexRow(cg, layout.Flex{Alignment: layout.Middle},
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				l := Text(th, Body, txt)
				l.MaxLines = 1
				return l.layoutColor(gtx, col)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				kind := GlyphChevronDown
				if st.Menu.IsOpen() {
					kind = GlyphChevronUp
				}
				return Glyph(kind, 18, sc.TextSubtle)(gtx)
			}),
		)
		call := m.Stop()
		off := op.Offset(image.Pt(padX, (h-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		focusRingInside(gtx, th, rect, rr, cs.focus)
		return layout.Dimensions{Size: rect.Max}
	})
}
