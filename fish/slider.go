// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/semantic"
	"image"

	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// SliderStyle draws a horizontal slider over widget.Float, whose Value is
// in [0, 1].
type SliderStyle struct {
	Float *widget.Float
	// Steps, if above 1, snaps the value to that many intervals.
	Steps int
	// Label names the slider for screen readers, such as "Volume"; they
	// read the value after it. The program draws any visible label.
	Label string
	th    *Theme
}

// Slider returns a slider bound to f.
func Slider(th *Theme, f *widget.Float) SliderStyle {
	return SliderStyle{Float: f, th: th}
}

// WithLabel returns the slider with the name screen readers read.
func (s SliderStyle) WithLabel(label string) SliderStyle { s.Label = label; return s }

// Layout draws the slider across the available width.
func (s SliderStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	en := gtx.Enabled()
	h := gtx.Dp(24)
	w := gtx.Constraints.Max.X
	if w == 0 || w > gtx.Dp(100000) {
		w = gtx.Dp(200)
	}
	thumbR := gtx.Dp(8)
	trackW := w - 2*thumbR
	size := image.Pt(w, h)

	for _, m := range navKeys(gtx, s.Float) {
		if en {
			s.Float.Value = valueStep(s.Float.Value, m, s.Steps)
		}
	}
	focus := th.AnimateBool(gtx, s.Float, slotFocus, en && th.keyFocus(gtx, s.Float), th.Motion.Fast)
	g := th.gestures(gtx, s.Float)
	for {
		ev, ok := g.click.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindPress {
			gtx.Execute(key.FocusCmd{Tag: s.Float})
		}
	}
	hovered := g.hovered
	drag := s.Float.Dragging()
	if drag && !gtx.Focused(s.Float) {
		gtx.Execute(key.FocusCmd{Tag: s.Float})
	}
	hover := th.AnimateBool(gtx, s.Float, slotHover, en && (hovered || drag), th.Motion.Fast)
	active := th.AnimateBool(gtx, s.Float, slotPress, en && drag, th.Motion.Fast)

	// Input area, inset so the thumb center reaches both ends.
	{
		gtx := gtx
		gtx.Constraints.Min = image.Pt(trackW, h)
		st := clip.Rect{Min: image.Pt(thumbR, 0), Max: image.Pt(thumbR+trackW, h)}.Push(gtx.Ops)
		g.click.Add(gtx.Ops)
		of := opOffset(gtx, image.Pt(thumbR, 0))
		s.Float.Layout(gtx, layout.Horizontal, unit.Dp(th.FingerSize/2))
		of.Pop()
		{
			pass := pointer.PassOp{}.Push(gtx.Ops)
			event.Op(gtx.Ops, s.Float)
			pass.Pop()
		}
		if s.Label != "" {
			semantic.LabelOp(s.Label).Add(gtx.Ops)
		}
		semantic.DescriptionOp(percent(s.Float.Value)).Add(gtx.Ops)
		pointer.CursorPointer.Add(gtx.Ops)
		st.Pop()
	}
	if s.Steps > 1 {
		n := float32(s.Steps)
		s.Float.Value = float32(int(s.Float.Value*n+0.5)) / n
	}
	v := clamp01(s.Float.Value)
	if !drag {
		v = th.Animate(gtx, s.Float, slotValue, v, th.Motion.Fast)
	} else {
		th.Animate(gtx, s.Float, slotValue, v, 0)
	}

	tr := gtx.Dp(2)
	cy := h / 2
	track := image.Rect(thumbR, cy-tr, thumbR+trackW, cy+tr)
	fillRRect(gtx, track, tr, sc.SurfaceSunken)
	x := thumbR + int(float32(trackW)*v)
	fill := sc.Primary.Base
	if !en {
		fill = sc.TextDisabled
	}
	fillRRect(gtx, image.Rect(thumbR, cy-tr, x, cy+tr), tr, fill)
	if s.Steps > 1 && s.Steps <= 20 {
		for i := 0; i <= s.Steps; i++ {
			tx := thumbR + trackW*i/s.Steps
			c := sc.BorderStrong
			if tx <= x {
				c = WithAlpha(sc.Primary.On, 0.6)
			}
			fillCircle(gtx, image.Pt(tx, cy), gtx.Dp(1.25), c)
		}
	}
	center := image.Pt(x, cy)
	fillCircle(gtx, center, int(float32(thumbR)*(1.9+0.2*active)), WithAlpha(sc.Primary.Base, 0.14*hover))
	r := int(float32(thumbR) * (1 + 0.12*active))
	thumb := image.Rectangle{Min: center.Sub(image.Pt(r, r)), Max: center.Add(image.Pt(r, r))}
	if en {
		Shadow(gtx, th, thumb, r, 1.5)
	}
	fillCircle(gtx, center, r, fill)
	fillCircle(gtx, center, r-gtx.Dp(2.5), RGB(0xffffff))
	focusRing(gtx, th, thumb, r, focus)
	// Hover tracking goes on top, passing events through to the drag.
	th.trackHover(gtx, s.Float, size)
	return layout.Dimensions{Size: size}
}

func percent(v float32) string { return itoa(int(clamp01(v)*100+0.5)) + "%" }
