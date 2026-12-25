// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

func fillRRect(gtx layout.Context, r image.Rectangle, radius int, c color.NRGBA) {
	if c.A == 0 || r.Empty() {
		return
	}
	if radius <= 0 {
		// A plain rectangle needs no path, which is much cheaper to
		// encode and to process.
		paint.FillShape(gtx.Ops, c, clip.Rect(r).Op())
		return
	}
	paint.FillShape(gtx.Ops, c, rrect(r, radius).Op(gtx.Ops))
}

func strokeRRect(gtx layout.Context, r image.Rectangle, radius int, width float32, c color.NRGBA) {
	if c.A == 0 || width <= 0 || r.Empty() {
		return
	}
	if radius <= 0 && float32(int(width)) == width {
		// Four rectangles instead of a stroked path.
		w := int(width)
		for _, e := range [4]image.Rectangle{
			{Min: r.Min, Max: image.Pt(r.Max.X, r.Min.Y+w)},
			{Min: image.Pt(r.Min.X, r.Max.Y-w), Max: r.Max},
			{Min: image.Pt(r.Min.X, r.Min.Y+w), Max: image.Pt(r.Min.X+w, r.Max.Y-w)},
			{Min: image.Pt(r.Max.X-w, r.Min.Y+w), Max: image.Pt(r.Max.X, r.Max.Y-w)},
		} {
			paint.FillShape(gtx.Ops, c, clip.Rect(e).Op())
		}
		return
	}
	// Inset by half the width so the stroke stays inside r.
	h := int(width / 2)
	r = r.Inset(h)
	radius = max(radius-h, 0)
	paint.FillShape(gtx.Ops, c, clip.Stroke{
		Path:  rrect(r, radius).Path(gtx.Ops),
		Width: width,
	}.Op())
}

func fillCircle(gtx layout.Context, center image.Point, radius int, c color.NRGBA) {
	if c.A == 0 || radius <= 0 {
		return
	}
	r := image.Rectangle{Min: center.Sub(image.Pt(radius, radius)), Max: center.Add(image.Pt(radius, radius))}
	paint.FillShape(gtx.Ops, c, clip.Ellipse(r).Op(gtx.Ops))
}

// focusRing outlines r with the theme's focus color, offset from its edge.
func focusRing(gtx layout.Context, th *Theme, r image.Rectangle, radius int, t float32) {
	if t <= 0 {
		return
	}
	off := gtx.Dp(3)
	w := float32(gtx.Dp(2))
	strokeRRect(gtx, r.Inset(-off), radius+off, w, WithAlpha(th.Scheme.Focus, t))
}

// stateOverlay returns the translucent tint that marks hover and press
// states on top of a surface whose content color is fg.
func stateOverlay(fg color.NRGBA, hover, press float32) color.NRGBA {
	return WithAlpha(fg, 0.08*hover+0.10*press)
}

func opOffset(gtx layout.Context, p image.Point) op.TransformStack {
	return op.Offset(p).Push(gtx.Ops)
}

// deferOps draws c after, and so above, the rest of the frame.
func deferOps(gtx layout.Context, c op.CallOp) {
	op.Defer(gtx.Ops, c)
}

// corners holds per-corner radii in pixels.
type corners struct{ nw, ne, se, sw int }

func uniform(r int) corners { return corners{r, r, r, r} }

func (c corners) rrect(r image.Rectangle) clip.RRect {
	m := maxRadius(r)
	return clip.RRect{Rect: r, NW: min(c.nw, m), NE: min(c.ne, m), SE: min(c.se, m), SW: min(c.sw, m)}
}

// rrect is clip.UniformRRect with the radius limited to half the shorter
// side, so that a large radius, such as Rounded(999), draws a pill.
func rrect(r image.Rectangle, radius int) clip.RRect {
	return clip.UniformRRect(r, min(radius, maxRadius(r)))
}

func maxRadius(r image.Rectangle) int {
	return max(0, min(r.Dx(), r.Dy())/2)
}

func fillCorners(gtx layout.Context, r image.Rectangle, c corners, col color.NRGBA) {
	if col.A == 0 {
		return
	}
	paint.FillShape(gtx.Ops, col, c.rrect(r).Op(gtx.Ops))
}

func strokeCorners(gtx layout.Context, r image.Rectangle, c corners, width float32, col color.NRGBA) {
	if col.A == 0 || width <= 0 {
		return
	}
	h := int(width / 2)
	r = r.Inset(h)
	c = corners{max(c.nw-h, 0), max(c.ne-h, 0), max(c.se-h, 0), max(c.sw-h, 0)}
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: c.rrect(r).Path(gtx.Ops), Width: width}.Op())
}

// dashedRRect outlines r with a dashed line, as for drop zones.
func dashedRRect(gtx layout.Context, r image.Rectangle, radius int, c color.NRGBA) {
	w := max(1, gtx.Dp(1))
	dash, gapL := gtx.Dp(6), gtx.Dp(4)
	edge := func(horizontal bool, from, to, fixed int) {
		for p := from; p < to; p += dash + gapL {
			e := min(p+dash, to)
			if horizontal {
				fillRRect(gtx, image.Rect(p, fixed, e, fixed+w), 0, c)
			} else {
				fillRRect(gtx, image.Rect(fixed, p, fixed+w, e), 0, c)
			}
		}
	}
	edge(true, r.Min.X+radius, r.Max.X-radius, r.Min.Y)
	edge(true, r.Min.X+radius, r.Max.X-radius, r.Max.Y-w)
	edge(false, r.Min.Y+radius, r.Max.Y-radius, r.Min.X)
	edge(false, r.Min.Y+radius, r.Max.Y-radius, r.Max.X-w)
	// Solid corners keep the shape crisp.
	for _, k := range []image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y, r.Min.X+radius, r.Min.Y+radius),
		image.Rect(r.Max.X-radius, r.Min.Y, r.Max.X, r.Min.Y+radius),
		image.Rect(r.Min.X, r.Max.Y-radius, r.Min.X+radius, r.Max.Y),
		image.Rect(r.Max.X-radius, r.Max.Y-radius, r.Max.X, r.Max.Y),
	} {
		st := clip.Rect(k).Push(gtx.Ops)
		strokeRRect(gtx, r, radius, float32(w), c)
		st.Pop()
	}
}
