// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// CardStyle is a rounded surface that groups related content.
type CardStyle struct {
	Padding   unit.Dp
	Radius    unit.Dp
	Elevation unit.Dp
	// Bordered draws a hairline border.
	Bordered   bool
	Background color.NRGBA
	// Clickable, if set, makes the whole card interactive; it lifts on
	// hover.
	Clickable *widget.Clickable
	th        *Theme
}

// Card returns a bordered card with a low shadow.
func Card(th *Theme) CardStyle {
	return CardStyle{
		Padding: S5, Radius: th.Radius.Lg, Elevation: Low, Bordered: true,
		Background: th.Scheme.Surface, th: th,
	}
}

// Layout draws the card around w. The card is as wide as the minimum
// width constraint or w, whichever is wider.
func (c CardStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	if c.Clickable != nil {
		return c.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			st := clickState(gtx, c.th, c.Clickable)
			return c.layout(gtx, w, st)
		})
	}
	return c.layout(gtx, w, interaction{})
}

func (c CardStyle) layout(gtx layout.Context, w layout.Widget, st interaction) layout.Dimensions {
	th := c.th
	sc := &th.Scheme
	pad := gtx.Dp(c.Padding)
	m := op.Record(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints.Min = image.Pt(max(0, gtx.Constraints.Min.X-2*pad), max(0, gtx.Constraints.Min.Y-2*pad))
	cgtx.Constraints.Max = image.Pt(max(0, gtx.Constraints.Max.X-2*pad), max(0, gtx.Constraints.Max.Y-2*pad))
	dims := w(cgtx)
	call := m.Stop()
	size := dims.Size.Add(image.Pt(2*pad, 2*pad))
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(c.Radius)

	lift := st.hover - 0.6*st.press
	elev := c.Elevation + unit.Dp(float32(Mid-c.Elevation)*max(lift, 0))
	t := op.Offset(image.Pt(0, -int(float32(gtx.Dp(2))*max(lift, 0)))).Push(gtx.Ops)
	k := chromeKey{
		kind: chromeCard, rect: rect, corners: uniform(rr), elev: elev,
		fill: c.Background, width: float32(gtx.Dp(1)),
	}
	if c.Bordered {
		k.border = Mix(sc.Border, sc.BorderStrong, st.hover)
	}
	th.chrome(gtx, k, func(gtx layout.Context) {
		Shadow(gtx, th, k.rect, rr, k.elev)
		fillRRect(gtx, k.rect, rr, k.fill)
		strokeRRect(gtx, k.rect, rr, k.width, k.border)
	})
	off := op.Offset(image.Pt(pad, pad)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	off.Pop()
	t.Pop()
	focusRingInside(gtx, th, rect, rr, st.focus)
	return layout.Dimensions{Size: size, Baseline: dims.Baseline + pad}
}

// Divider draws a horizontal hairline across the available width.
func Divider(th *Theme) layout.Widget {
	if th.divider == nil {
		// Made once per theme, so calling Divider each frame is free.
		th.divider = func(gtx layout.Context) layout.Dimensions {
			h := max(1, gtx.Dp(1))
			size := image.Pt(gtx.Constraints.Max.X, h)
			fillRRect(gtx, image.Rectangle{Max: size}, 0, th.Scheme.Border)
			return layout.Dimensions{Size: size}
		}
	}
	return th.divider
}
