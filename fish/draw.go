// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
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
	fillRRectSplit(gtx, rrect(r, radius), c)
}

// fillRRectSplit fills rr as plain rectangles and a small rounded square
// at each rounded corner. Gio draws a rounded rectangle by first drawing
// its whole area into a stencil, in every frame, while plain rectangles
// need no stencil and a corner is small enough for Loaves to keep
// from one frame to the next. Its edges are whole pixels, so the corners
// cover exactly the pixels the whole shape would.
func fillRRectSplit(gtx layout.Context, rr clip.RRect, c color.NRGBA) {
	r := rr.Rect
	if c.A == 0 || r.Empty() {
		return
	}
	if rr.NW <= 0 && rr.NE <= 0 && rr.SE <= 0 && rr.SW <= 0 {
		paint.FillShape(gtx.Ops, c, clip.Rect(r).Op())
		return
	}
	nw, ne, se, sw := max(rr.NW, 0), max(rr.NE, 0), max(rr.SE, 0), max(rr.SW, 0)
	// The rectangle less the corners' squares, in horizontal bands.
	ys := []int{r.Min.Y, r.Min.Y + nw, r.Min.Y + ne, r.Max.Y - se, r.Max.Y - sw, r.Max.Y}
	slices.Sort(ys)
	ys = slices.Compact(ys)
	for i := 0; i+1 < len(ys); i++ {
		y0, y1 := ys[i], ys[i+1]
		x0, x1 := r.Min.X, r.Max.X
		if y0 < r.Min.Y+nw {
			x0 = r.Min.X + nw
		}
		if y1 > r.Max.Y-sw {
			x0 = max(x0, r.Min.X+sw)
		}
		if y0 < r.Min.Y+ne {
			x1 = r.Max.X - ne
		}
		if y1 > r.Max.Y-se {
			x1 = min(x1, r.Max.X-se)
		}
		if x1 > x0 && y1 > y0 {
			paint.FillShape(gtx.Ops, c, clip.Rect(image.Rect(x0, y0, x1, y1)).Op())
		}
	}
	if nw > 0 {
		box := image.Rect(r.Min.X, r.Min.Y, r.Min.X+nw, r.Min.Y+nw)
		paint.FillShape(gtx.Ops, c, clip.RRect{Rect: box, NW: nw}.Op(gtx.Ops))
	}
	if ne > 0 {
		box := image.Rect(r.Max.X-ne, r.Min.Y, r.Max.X, r.Min.Y+ne)
		paint.FillShape(gtx.Ops, c, clip.RRect{Rect: box, NE: ne}.Op(gtx.Ops))
	}
	if se > 0 {
		box := image.Rect(r.Max.X-se, r.Max.Y-se, r.Max.X, r.Max.Y)
		paint.FillShape(gtx.Ops, c, clip.RRect{Rect: box, SE: se}.Op(gtx.Ops))
	}
	if sw > 0 {
		box := image.Rect(r.Min.X, r.Max.Y-sw, r.Min.X+sw, r.Max.Y)
		paint.FillShape(gtx.Ops, c, clip.RRect{Rect: box, SW: sw}.Op(gtx.Ops))
	}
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
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: insetPath(gtx, rrect(r, radius), width/2), Width: width}.Op())
}

// insetPath returns the outline of rr moved inwards by d, so that a stroke
// of width 2*d stays inside rr. Unlike clip.RRect it can lie between
// pixels, which keeps lines with an odd width sharp.
func insetPath(gtx layout.Context, rr clip.RRect, d float32) clip.PathSpec {
	// The distance of the control points that make a cubic curve follow a
	// quarter circle, as in clip.RRect.
	const iq = 1 - 4*(math.Sqrt2-1)/3
	w, n := float32(rr.Rect.Min.X)+d, float32(rr.Rect.Min.Y)+d
	e, s := max(float32(rr.Rect.Max.X)-d, w), max(float32(rr.Rect.Max.Y)-d, n)
	nw, ne := max(float32(rr.NW)-d, 0), max(float32(rr.NE)-d, 0)
	se, sw := max(float32(rr.SE)-d, 0), max(float32(rr.SW)-d, 0)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(w+nw, n))
	p.LineTo(f32.Pt(e-ne, n))
	p.CubeTo(f32.Pt(e-ne*iq, n), f32.Pt(e, n+ne*iq), f32.Pt(e, n+ne))
	p.LineTo(f32.Pt(e, s-se))
	p.CubeTo(f32.Pt(e, s-se*iq), f32.Pt(e-se*iq, s), f32.Pt(e-se, s))
	p.LineTo(f32.Pt(w+sw, s))
	p.CubeTo(f32.Pt(w+sw*iq, s), f32.Pt(w, s-sw*iq), f32.Pt(w, s-sw))
	p.LineTo(f32.Pt(w, n+nw))
	p.CubeTo(f32.Pt(w, n+nw*iq), f32.Pt(w+nw*iq, n), f32.Pt(w+nw, n))
	return p.End()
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

// focusRingInside is focusRing for widgets drawn inside a widget.Clickable,
// which clips away everything outside r. The ring runs along the inner edge
// of r, with a thin gap that keeps it visible on filled buttons.
func focusRingInside(gtx layout.Context, th *Theme, r image.Rectangle, radius int, t float32) {
	if t <= 0 {
		return
	}
	w := gtx.Dp(2)
	strokeRRect(gtx, r, radius, float32(w+max(1, gtx.Dp(1))), WithAlpha(th.Scheme.Surface, t))
	strokeRRect(gtx, r, radius, float32(w), WithAlpha(th.Scheme.Focus, t))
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

// mirror swaps the left and right corners for right-to-left layouts.
func (c corners) mirror(rtl bool) corners {
	if rtl {
		c.nw, c.ne, c.sw, c.se = c.ne, c.nw, c.se, c.sw
	}
	return c
}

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
	fillRRectSplit(gtx, c.rrect(r), col)
}

func strokeCorners(gtx layout.Context, r image.Rectangle, c corners, width float32, col color.NRGBA) {
	if col.A == 0 || width <= 0 {
		return
	}
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: insetPath(gtx, c.rrect(r), width/2), Width: width}.Op())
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
