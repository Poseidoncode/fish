// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"image"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
)

// RangeSlider is the state of a slider with two thumbs that select a span.
// Low and High are in [0, 1] with Low <= High.
type RangeSlider struct {
	Low, High float32

	drag    gesture.Drag
	active  int // 0 none, 1 low, 2 high
	changed bool
	init    bool
}

// Changed reports whether the user moved a thumb since the last call.
func (r *RangeSlider) Changed() bool {
	c := r.changed
	r.changed = false
	return c
}

// Dragging reports whether a thumb is being dragged.
func (r *RangeSlider) Dragging() bool { return r.active != 0 }

// RangeSliderStyle draws a RangeSlider.
type RangeSliderStyle struct {
	State *RangeSlider
	// Steps, if above 1, snaps both values to that many intervals.
	Steps int
	th    *Theme
}

// RangeSliderOf returns the style for r.
func RangeSliderOf(th *Theme, r *RangeSlider) RangeSliderStyle {
	return RangeSliderStyle{State: r, th: th}
}

// Layout draws the slider across the available width.
func (s RangeSliderStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	r := s.State
	if !r.init {
		r.init = true
		if r.High == 0 && r.Low == 0 {
			r.High = 1
		}
	}
	en := gtx.Enabled()
	h := gtx.Dp(24)
	w := gtx.Constraints.Max.X
	thumbR := gtx.Dp(8)
	trackW := max(w-2*thumbR, 1)
	size := image.Pt(w, h)
	toVal := func(x float32) float32 { return clamp01((x - float32(thumbR)) / float32(trackW)) }
	snap := func(v float32) float32 {
		if s.Steps > 1 {
			n := float32(s.Steps)
			return float32(int(v*n+0.5)) / n
		}
		return v
	}
	for en {
		e, ok := r.drag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		v := snap(toVal(e.Position.X))
		switch e.Kind {
		case pointer.Press:
			// Grab the nearer thumb.
			if abs32(v-r.Low) <= abs32(v-r.High) && !(r.Low == r.High && v > r.High) {
				r.active = 1
				gtx.Execute(key.FocusCmd{Tag: &r.Low})
			} else {
				r.active = 2
				gtx.Execute(key.FocusCmd{Tag: &r.High})
			}
			fallthrough
		case pointer.Drag:
			switch r.active {
			case 1:
				r.Low = min(v, r.High)
			case 2:
				r.High = max(v, r.Low)
			}
			r.changed = true
		case pointer.Release, pointer.Cancel:
			r.active = 0
		}
	}
	for _, m := range navKeys(gtx, &r.Low) {
		if en {
			r.Low = min(snap(valueStep(r.Low, m, s.Steps)), r.High)
			r.changed = true
		}
	}
	for _, m := range navKeys(gtx, &r.High) {
		if en {
			r.High = max(snap(valueStep(r.High, m, s.Steps)), r.Low)
			r.changed = true
		}
	}
	focus := [2]float32{
		th.AnimateBool(gtx, &r.Low, slotFocus, en && th.keyFocus(gtx, &r.Low), th.Motion.Fast),
		th.AnimateBool(gtx, &r.High, slotFocus, en && th.keyFocus(gtx, &r.High), th.Motion.Fast),
	}
	hovered := th.gestures(gtx, r).hovered
	hover := th.AnimateBool(gtx, r, slotHover, en && (hovered || r.active != 0), th.Motion.Fast)
	lo := th.Animate(gtx, r, slotValue, r.Low, animDur(th, r.active != 0))
	hi := th.Animate(gtx, r, slotExtra, r.High, animDur(th, r.active != 0))

	tr := gtx.Dp(2)
	cy := h / 2
	fill := sc.Primary.Base
	if !en {
		fill = sc.TextDisabled
	}
	fillRRect(gtx, image.Rect(thumbR, cy-tr, thumbR+trackW, cy+tr), tr, sc.SurfaceSunken)
	x0 := thumbR + int(float32(trackW)*lo)
	x1 := thumbR + int(float32(trackW)*hi)
	fillRRect(gtx, image.Rect(x0, cy-tr, x1, cy+tr), tr, fill)
	for i, x := range []int{x0, x1} {
		c := image.Pt(x, cy)
		act := float32(0)
		if r.active == i+1 {
			act = 1
		}
		fillCircle(gtx, c, int(float32(thumbR)*(1.9+0.2*act)), WithAlpha(sc.Primary.Base, 0.14*hover*max(act, 0.5)))
		rr := int(float32(thumbR) * (1 + 0.12*act))
		tb := image.Rectangle{Min: c.Sub(image.Pt(rr, rr)), Max: c.Add(image.Pt(rr, rr))}
		if en {
			Shadow(gtx, th, tb, rr, 1.5)
		}
		fillCircle(gtx, c, rr, fill)
		fillCircle(gtx, c, rr-gtx.Dp(2.5), RGB(0xffffff))
		focusRing(gtx, th, tb, rr, focus[i])
	}
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	r.drag.Add(gtx.Ops)
	{
		pass := pointer.PassOp{}.Push(gtx.Ops)
		event.Op(gtx.Ops, &r.Low)
		pass.Pop()
	}
	{
		pass := pointer.PassOp{}.Push(gtx.Ops)
		event.Op(gtx.Ops, &r.High)
		pass.Pop()
	}
	semantic.DescriptionOp(percent(r.Low) + " – " + percent(r.High)).Add(gtx.Ops)
	pointer.CursorPointer.Add(gtx.Ops)
	area.Pop()
	// Hover tracking goes on top, passing events through to the drag.
	th.trackHover(gtx, r, size)
	return layout.Dimensions{Size: size}
}

func animDur(th *Theme, instant bool) time.Duration {
	if instant {
		return 0
	}
	return th.Motion.Fast
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
