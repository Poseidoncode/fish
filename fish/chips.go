// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/widget"
)

// ActionChipStyle is an assist or suggestion chip: a small button that
// triggers an action or fills in a suggestion.
type ActionChipStyle struct {
	Text      string
	Icon      *widget.Icon
	Clickable *widget.Clickable
	// Raised draws a shadow instead of a border.
	Raised bool
	th     *Theme
}

// AssistChip returns a chip with a leading icon that starts an action.
func AssistChip(th *Theme, c *widget.Clickable, ic *widget.Icon, txt string) ActionChipStyle {
	return ActionChipStyle{Text: txt, Icon: ic, Clickable: c, th: th}
}

// SuggestionChip returns a chip offering a suggested reply or query.
func SuggestionChip(th *Theme, c *widget.Clickable, txt string) ActionChipStyle {
	return ActionChipStyle{Text: txt, Clickable: c, th: th}
}

// Layout draws the chip.
func (c ActionChipStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := c.th
	sc := &th.Scheme
	return c.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.LabelOp(c.Text).Add(gtx.Ops)
		st := clickState(gtx, th, c.Clickable)
		fg := sc.Text
		if !gtx.Enabled() {
			fg = sc.TextDisabled
		}
		icol := sc.Primary.Base
		if !gtx.Enabled() {
			icol = sc.TextDisabled
		}
		dims, call := chipContent(gtx, th, iconWidget(c.Icon, 16, icol), c.Text, fg, nil)
		h := gtx.Dp(th.dense(30))
		padL, padR := gtx.Dp(12), gtx.Dp(12)
		if c.Icon != nil {
			padL = gtx.Dp(8)
		}
		if isRTL(gtx) {
			padL, padR = padR, padL
		}
		size := image.Pt(dims.Size.X+padL+padR, h)
		rect := image.Rectangle{Max: size}
		rr := gtx.Dp(th.Radius.Sm)
		t := pressScale(gtx, size, st.press)
		if c.Raised && gtx.Enabled() {
			Shadow(gtx, th, rect, rr, Low)
		}
		fillRRect(gtx, rect, rr, sc.Surface)
		fillRRect(gtx, rect, rr, stateOverlay(sc.Text, st.hover, st.press))
		if !c.Raised {
			strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), sc.BorderStrong)
		}
		o := op.Offset(image.Pt(padL, (h-dims.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		o.Pop()
		t.Pop()
		focusRingInside(gtx, th, rect, rr, st.focus)
		return layout.Dimensions{Size: size}
	})
}

func chipContent(gtx layout.Context, th *Theme, lead layout.Widget, txt string, fg color.NRGBA, trail layout.Widget) (layout.Dimensions, op.CallOp) {
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints.Min = image.Point{}
	d := Row(cg, layout.Middle, 6, lead, func(gtx layout.Context) layout.Dimensions {
		l := Text(th, LabelText, txt)
		l.MaxLines = 1
		return l.layoutColor(gtx, fg)
	}, trail)
	return d, m.Stop()
}

// InputChip is the state of a chip that stands for an entered item, such
// as a recipient, and can be removed.
type InputChip struct {
	remove  widget.Clickable
	body    widget.Clickable
	removed bool
}

// Removed reports whether the remove button was clicked since the last
// call.
func (c *InputChip) Removed() bool {
	r := c.removed
	c.removed = false
	return r
}

// InputChipStyle draws an InputChip.
type InputChipStyle struct {
	State *InputChip
	Text  string
	// Avatar, if set, shows initials of this name before the text.
	Avatar string
	th     *Theme
}

// EntryChip returns an input chip labeled txt.
func EntryChip(th *Theme, c *InputChip, txt string) InputChipStyle {
	return InputChipStyle{State: c, Text: txt, th: th}
}

// Layout draws the chip.
func (c InputChipStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := c.th
	sc := &th.Scheme
	st := c.State
	if st.remove.Clicked(gtx) {
		st.removed = true
	}
	return st.body.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		cs := clickState(gtx, th, &st.body)
		var lead layout.Widget
		if c.Avatar != "" {
			lead = func(gtx layout.Context) layout.Dimensions {
				a := Avatar(th, c.Avatar)
				a.Size = 22
				return a.Layout(gtx)
			}
		}
		trail := func(gtx layout.Context) layout.Dimensions {
			return closeButton(gtx, th, &st.remove, 20)
		}
		dims, call := chipContent(gtx, th, lead, c.Text, sc.Text, trail)
		h := gtx.Dp(th.dense(30))
		padL, padR := gtx.Dp(12), gtx.Dp(5)
		if c.Avatar != "" {
			padL = gtx.Dp(4)
		}
		if isRTL(gtx) {
			padL, padR = padR, padL
		}
		size := image.Pt(dims.Size.X+padL+padR, h)
		rect := image.Rectangle{Max: size}
		rr := h / 2
		fillRRect(gtx, rect, rr, sc.SurfaceSunken)
		fillRRect(gtx, rect, rr, stateOverlay(sc.Text, cs.hover*0.6, cs.press))
		o := op.Offset(image.Pt(padL, (h-dims.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		o.Pop()
		focusRingInside(gtx, th, rect, rr, cs.focus)
		return layout.Dimensions{Size: size}
	})
}
