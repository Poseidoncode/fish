// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/semantic"
	"image"
	"time"

	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
)

// RangeSlider is the state of a slider with two thumbs that select a span.
// Low and High are in [0, 1] with Low <= High.
type RangeSlider struct {
	Low, High float32

	drag    gesture.Drag
	active  int // 0 none, 1 low, 2 high, 3 not decided yet
	pressX  float32
	changed bool
	init    bool
}

// move puts the dragged thumb at v.
func (r *RangeSlider) move(v float32) {
	switch r.active {
	case 1:
		r.set(v, r.High, 1)
	case 2:
		r.set(r.Low, v, 2)
	}
}

// set changes the values after thumb was moved, which stops at the other
// one.
func (r *RangeSlider) set(lo, hi float32, thumb int) {
	if thumb == 1 {
		lo = min(lo, hi)
	} else {
		hi = max(lo, hi)
	}
	if lo != r.Low || hi != r.High {
		r.Low, r.High, r.changed = lo, hi, true
	}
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
	// Label names the slider for screen readers, such as "Price"; they
	// read the range after it.
	Label string
	th    *Theme
}

// RangeSliderOf returns the style for r.
func RangeSliderOf(th *Theme, r *RangeSlider) RangeSliderStyle {
	return RangeSliderStyle{State: r, th: th}
}

// WithLabel returns the slider with the name screen readers read.
func (s RangeSliderStyle) WithLabel(label string) RangeSliderStyle { s.Label = label; return s }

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
	if !en {
		r.active = 0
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
			tag := &r.Low
			switch x := float32(thumbR) + r.Low*float32(trackW); {
			case r.Low == r.High && abs32(e.Position.X-x) <= 1.5*float32(thumbR):
				// Both thumbs are here. The drag decides which one moves.
				r.active, r.pressX = 3, e.Position.X
				if r.Low < 0.5 {
					tag = &r.High
				}
			case abs32(v-r.Low) < abs32(v-r.High) || r.Low == r.High && v < r.Low:
				r.active = 1
			default:
				r.active = 2
				tag = &r.High
			}
			gtx.Execute(key.FocusCmd{Tag: tag})
			r.move(v)
		case pointer.Drag:
			if r.active == 3 {
				switch to := snap(clamp01(r.Low + (e.Position.X-r.pressX)/float32(trackW))); {
				case to < r.Low:
					r.active = 1
					gtx.Execute(key.FocusCmd{Tag: &r.Low})
				case to > r.High:
					r.active = 2
					gtx.Execute(key.FocusCmd{Tag: &r.High})
				}
			}
			r.move(v)
		case pointer.Release, pointer.Cancel:
			r.active = 0
		}
	}
	for _, m := range navKeys(gtx, &r.Low) {
		if en {
			r.set(snap(valueStep(r.Low, m, s.Steps)), r.High, 1)
		}
	}
	for _, m := range navKeys(gtx, &r.High) {
		if en {
			r.set(r.Low, snap(valueStep(r.High, m, s.Steps)), 2)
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
	if s.Label != "" {
		semantic.LabelOp(s.Label).Add(gtx.Ops)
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
