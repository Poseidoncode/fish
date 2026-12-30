// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/widget"
	"github.com/Poseidoncode/loaves/widget/material"
)

// ListItemStyle is a row with a title, optional subtitle and leading and
// trailing widgets.
type ListItemStyle struct {
	Title    string
	Subtitle string
	Leading  layout.Widget
	Trailing layout.Widget
	Selected bool
	// Clickable, if set, makes the row interactive.
	Clickable *widget.Clickable
	th        *Theme
}

// ListItem returns a list row.
func ListItem(th *Theme, c *widget.Clickable, title, subtitle string) ListItemStyle {
	return ListItemStyle{Title: title, Subtitle: subtitle, Clickable: c, th: th}
}

// Layout draws the row across the available width.
func (l ListItemStyle) Layout(gtx layout.Context) layout.Dimensions {
	if l.Clickable == nil {
		return l.layout(gtx, interaction{}, l.Selected)
	}
	return l.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.LabelOp(l.Title).Add(gtx.Ops)
		st := clickState(gtx, l.th, l.Clickable)
		sel := l.th.AnimateBool(gtx, l.Clickable, slotValue, l.Selected, l.th.Motion.Normal)
		return l.layout(gtx, st, sel > 0.5)
	})
}

func (l ListItemStyle) layout(gtx layout.Context, st interaction, selected bool) layout.Dimensions {
	th := l.th
	sc := &th.Scheme
	padX, padY := gtx.Dp(12), gtx.Dp(10)
	w := gtx.Constraints.Max.X
	m := op.Record(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints = layout.Constraints{Min: image.Pt(w-2*padX, 0), Max: image.Pt(w-2*padX, gtx.Constraints.Max.Y)}
	dims := flexRow(cgtx, layout.Flex{Alignment: layout.Middle},
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if l.Leading == nil {
				return layout.Dimensions{}
			}
			return startInset(gtx, layout.Inset{Right: 12}).Layout(gtx, l.Leading)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return Column(gtx, 1,
				func(gtx layout.Context) layout.Dimensions {
					t := Text(th, BodyStrong, l.Title)
					t.MaxLines = 1
					if selected {
						t.Color = sc.Primary.OnSoft
					}
					return t.Layout(gtx)
				},
				func(gtx layout.Context) layout.Dimensions {
					if l.Subtitle == "" {
						return layout.Dimensions{}
					}
					t := Text(th, Caption, l.Subtitle)
					t.MaxLines = 1
					return t.Layout(gtx)
				},
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if l.Trailing == nil {
				return layout.Dimensions{}
			}
			return startInset(gtx, layout.Inset{Left: 12}).Layout(gtx, l.Trailing)
		}),
	)
	call := m.Stop()
	size := image.Pt(w, max(dims.Size.Y+2*padY, gtx.Dp(th.dense(0))))
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(th.Radius.Md)
	if selected {
		fillRRect(gtx, rect, rr, sc.Primary.Soft)
	}
	fillRRect(gtx, rect, rr, stateOverlay(sc.Text, st.hover*0.7, st.press))
	off := op.Offset(image.Pt(padX, (size.Y-dims.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	off.Pop()
	focusRingInside(gtx, th, rect, rr, st.focus)
	return layout.Dimensions{Size: size}
}

// NavItemStyle is an entry of a navigation sidebar.
type NavItemStyle struct {
	Label    string
	Icon     *widget.Icon
	Selected bool
	// Badge, if not empty, is shown at the end, for example a count.
	Badge     string
	Clickable *widget.Clickable
	th        *Theme
}

// NavItem returns a sidebar entry.
func NavItem(th *Theme, c *widget.Clickable, ic *widget.Icon, label string, selected bool) NavItemStyle {
	return NavItemStyle{Label: label, Icon: ic, Selected: selected, Clickable: c, th: th}
}

// Layout draws the entry across the available width.
func (n NavItemStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := n.th
	sc := &th.Scheme
	return n.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.SelectedOp(n.Selected).Add(gtx.Ops)
		st := clickState(gtx, th, n.Clickable)
		sel := th.AnimateBool(gtx, n.Clickable, slotValue, n.Selected, th.Motion.Normal)
		fg := Mix(sc.TextMuted, sc.Primary.OnSoft, sel)
		padX := gtx.Dp(10)
		h := gtx.Dp(th.dense(36))
		w := gtx.Constraints.Max.X
		m := op.Record(gtx.Ops)
		cgtx := gtx
		cgtx.Constraints = layout.Constraints{Min: image.Pt(w-2*padX, 0), Max: image.Pt(w-2*padX, h)}
		dims := flexRow(cgtx, layout.Flex{Alignment: layout.Middle},
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				ic := iconWidget(n.Icon, 18, fg)
				if ic == nil {
					return layout.Dimensions{}
				}
				return startInset(gtx, layout.Inset{Right: 10}).Layout(gtx, ic)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				l := Text(th, LabelText, n.Label)
				l.Size = th.Type[Body].Size
				l.MaxLines = 1
				return l.layoutColor(gtx, fg)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if n.Badge == "" {
					return layout.Dimensions{}
				}
				b := Badge(th, Neutral, n.Badge)
				if n.Selected {
					b.Intent = Info
				}
				return b.Layout(gtx)
			}),
		)
		call := m.Stop()
		size := image.Pt(w, h)
		rect := image.Rectangle{Max: size}
		rr := gtx.Dp(th.Radius.Md)
		fillRRect(gtx, rect, rr, WithAlpha(sc.Primary.Soft, sel))
		fillRRect(gtx, rect, rr, stateOverlay(sc.Text, st.hover*0.7*(1-sel), st.press))
		// Accent bar on the leading edge of the selected item.
		bh := int(float32(gtx.Dp(16)) * sel)
		if bh > 0 {
			x := startX(gtx, w, 0, gtx.Dp(3))
			fillRRect(gtx, image.Rect(x, (h-bh)/2, x+gtx.Dp(3), (h+bh)/2), gtx.Dp(1.5), sc.Primary.Base)
		}
		off := op.Offset(image.Pt(padX, (h-dims.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		focusRingInside(gtx, th, rect, rr, st.focus)
		return layout.Dimensions{Size: size}
	})
}

// List returns a scrollable list over state with a slim scrollbar that
// overlays the content. It returns Gio's material.ListStyle, so that
// type's fields and methods are part of what List offers.
func List(th *Theme, state *widget.List) material.ListStyle {
	mt := &material.Theme{FingerSize: th.FingerSize}
	mt.Palette.Fg = th.Scheme.Text
	l := material.List(mt, state)
	l.AnchorStrategy = material.Overlay
	l.Indicator.Color = WithAlpha(th.Scheme.Text, 0.22)
	l.Indicator.HoverColor = WithAlpha(th.Scheme.Text, 0.4)
	l.Indicator.MinorWidth = 6
	l.Indicator.CornerRadius = 3
	l.Track.MinorPadding = 3
	return l
}
