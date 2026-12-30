// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
)

// SpinnerStyle is an indeterminate circular activity indicator.
type SpinnerStyle struct {
	Size  unit.Dp
	Color color.NRGBA
	// Track is drawn behind the arc; transparent hides it.
	Track color.NRGBA
	th    *Theme
}

// Spinner returns a 20dp spinner in the accent color.
func Spinner(th *Theme) SpinnerStyle {
	return SpinnerStyle{Size: 20, Color: th.Scheme.Primary.Base, Track: color.NRGBA{}, th: th}
}

// Layout draws the spinner and keeps it animating.
func (s SpinnerStyle) Layout(gtx layout.Context) layout.Dimensions {
	d := gtx.Dp(s.Size)
	size := image.Pt(d, d)
	w := float32(d) / 8
	c := f32.Pt(float32(d)/2, float32(d)/2)
	r := float32(d)/2 - w/2
	if s.Track.A > 0 {
		strokeArc(gtx, c, r, 0, 2*math.Pi, w, s.Track)
	}
	secs := float64(gtx.Now.UnixNano()%int64(1000*time.Second)) / 1e9
	rot := float32(math.Mod(secs*2*math.Pi*0.9, 2*math.Pi))
	// The arc grows and shrinks while it turns.
	sweep := float32(0.25+0.5*(0.5+0.5*math.Sin(secs*3))) * 2 * math.Pi * 0.8
	strokeArc(gtx, c, r, rot, sweep, w, s.Color)
	s.th.invalidate(gtx, op.InvalidateCmd{})
	return layout.Dimensions{Size: size}
}

func strokeArc(gtx layout.Context, c f32.Point, r, start, sweep, width float32, col color.NRGBA) {
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(c.X+r*float32(math.Cos(float64(start))), c.Y+r*float32(math.Sin(float64(start)))))
	p.ArcTo(c, c, sweep)
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: width}.Op())
}

// ProgressBarStyle is a linear progress indicator.
type ProgressBarStyle struct {
	// Progress is the completed fraction in [0, 1]. Changes animate.
	Progress float32
	// Indeterminate shows a moving segment instead of Progress.
	Indeterminate bool
	Height        unit.Dp
	Color, Track  color.NRGBA
	th            *Theme
	id            any
}

// ProgressBar returns a determinate progress bar. id identifies the bar
// for animation, typically a pointer to the value it shows; it may be nil.
func ProgressBar(th *Theme, id any, progress float32) ProgressBarStyle {
	return ProgressBarStyle{
		Progress: progress, Height: 6, th: th, id: id,
		Color: th.Scheme.Primary.Base, Track: th.Scheme.SurfaceSunken,
	}
}

// Layout draws the bar across the available width.
func (p ProgressBarStyle) Layout(gtx layout.Context) layout.Dimensions {
	w := gtx.Constraints.Max.X
	h := gtx.Dp(p.Height)
	size := image.Pt(w, h)
	full := image.Rectangle{Max: size}
	fillRRect(gtx, full, h/2, p.Track)
	defer rrect(full, h/2).Push(gtx.Ops).Pop()
	if p.Indeterminate {
		secs := float64(gtx.Now.UnixNano()%int64(1000*time.Second)) / 1e9
		t := float32(math.Mod(secs/1.4, 1))
		seg := float32(w) * 0.35
		x := lerp(-seg, float32(w), EaseInOutCubic(t))
		fillRRect(gtx, image.Rect(int(x), 0, int(x+seg), h), h/2, p.Color)
		p.th.invalidate(gtx, op.InvalidateCmd{})
		return layout.Dimensions{Size: size}
	}
	v := clamp01(p.Progress)
	if p.id != nil {
		v = p.th.Animate(gtx, p.id, slotValue, v, p.th.Motion.Slow)
	}
	if fw := int(float32(w) * v); fw > 0 {
		fillRRect(gtx, image.Rect(0, 0, max(fw, h), h), h/2, p.Color)
	}
	return layout.Dimensions{Size: size}
}
