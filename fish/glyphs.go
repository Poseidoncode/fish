// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"math"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
)

// GlyphKind names a built-in line icon. Glyphs are drawn with strokes, so
// they stay sharp at any size and need no icon font.
type GlyphKind uint8

// The glyphs, named after what they show.
const (
	GlyphChevronLeft GlyphKind = iota
	GlyphChevronRight
	GlyphChevronUp
	GlyphChevronDown
	GlyphClose
	GlyphCheck
	GlyphSearch
	GlyphPlus
	GlyphMinus
	GlyphMenu
	GlyphMore
	GlyphCalendar
	GlyphClock
	GlyphArrowBack
	GlyphFolder
	GlyphFile
	GlyphImage
	GlyphLink
	GlyphDrag
	GlyphTrash
	GlyphPalette
	GlyphUpload
	GlyphDownload
	GlyphArrowForward
	GlyphStar
)

// Glyph returns a widget drawing the line icon kind in a square of size.
func Glyph(kind GlyphKind, size unit.Dp, col color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		s := float32(gtx.Dp(size))
		drawGlyph(gtx, kind, s, col)
		return layout.Dimensions{Size: image.Pt(int(s), int(s))}
	}
}

func drawGlyph(gtx layout.Context, kind GlyphKind, s float32, col color.NRGBA) {
	w := max(s/12, 1.25)
	// Dots are filled after the stroked path is finished, because a path
	// under construction can't be interleaved with other drawing.
	var dots []image.Point
	dot := func(x, y float32) { dots = append(dots, image.Pt(int(x*s), int(y*s))) }
	var p clip.Path
	p.Begin(gtx.Ops)
	at := func(x, y float32) f32.Point { return f32.Pt(x*s, y*s) }
	line := func(x0, y0, x1, y1 float32) {
		p.MoveTo(at(x0, y0))
		p.LineTo(at(x1, y1))
	}
	poly := func(pts ...float32) {
		p.MoveTo(at(pts[0], pts[1]))
		for i := 2; i+1 < len(pts); i += 2 {
			p.LineTo(at(pts[i], pts[i+1]))
		}
	}
	circle := func(cx, cy, r float32) {
		c := at(cx, cy)
		p.MoveTo(f32.Pt(c.X+r*s, c.Y))
		p.ArcTo(c, c, 2*math.Pi)
	}
	switch kind {
	case GlyphChevronLeft:
		poly(0.6, 0.28, 0.38, 0.5, 0.6, 0.72)
	case GlyphChevronRight:
		poly(0.4, 0.28, 0.62, 0.5, 0.4, 0.72)
	case GlyphChevronUp:
		poly(0.28, 0.6, 0.5, 0.38, 0.72, 0.6)
	case GlyphChevronDown:
		poly(0.28, 0.4, 0.5, 0.62, 0.72, 0.4)
	case GlyphClose:
		line(0.28, 0.28, 0.72, 0.72)
		line(0.72, 0.28, 0.28, 0.72)
	case GlyphCheck:
		poly(0.24, 0.52, 0.42, 0.7, 0.78, 0.32)
	case GlyphSearch:
		circle(0.44, 0.44, 0.22)
		line(0.6, 0.6, 0.78, 0.78)
	case GlyphPlus:
		line(0.5, 0.24, 0.5, 0.76)
		line(0.24, 0.5, 0.76, 0.5)
	case GlyphMinus:
		line(0.24, 0.5, 0.76, 0.5)
	case GlyphMenu:
		line(0.22, 0.3, 0.78, 0.3)
		line(0.22, 0.5, 0.78, 0.5)
		line(0.22, 0.7, 0.78, 0.7)
	case GlyphMore:
		for _, x := range []float32{0.28, 0.5, 0.72} {
			dot(x, 0.5)
		}
	case GlyphCalendar:
		poly(0.22, 0.28, 0.78, 0.28, 0.78, 0.8, 0.22, 0.8, 0.22, 0.28)
		line(0.22, 0.44, 0.78, 0.44)
		line(0.36, 0.2, 0.36, 0.32)
		line(0.64, 0.2, 0.64, 0.32)
	case GlyphClock:
		circle(0.5, 0.5, 0.3)
		poly(0.5, 0.32, 0.5, 0.5, 0.63, 0.6)
	case GlyphArrowBack:
		line(0.24, 0.5, 0.78, 0.5)
		poly(0.46, 0.28, 0.24, 0.5, 0.46, 0.72)
	case GlyphArrowForward:
		line(0.22, 0.5, 0.76, 0.5)
		poly(0.54, 0.28, 0.76, 0.5, 0.54, 0.72)
	case GlyphFolder:
		poly(0.16, 0.3, 0.4, 0.3, 0.48, 0.38, 0.84, 0.38, 0.84, 0.76, 0.16, 0.76, 0.16, 0.3)
	case GlyphFile:
		poly(0.28, 0.18, 0.58, 0.18, 0.74, 0.34, 0.74, 0.82, 0.28, 0.82, 0.28, 0.18)
		poly(0.58, 0.18, 0.58, 0.34, 0.74, 0.34)
	case GlyphImage:
		poly(0.18, 0.24, 0.82, 0.24, 0.82, 0.76, 0.18, 0.76, 0.18, 0.24)
		poly(0.18, 0.68, 0.4, 0.48, 0.56, 0.62, 0.66, 0.54, 0.82, 0.68)
		circle(0.64, 0.38, 0.05)
	case GlyphLink:
		poly(0.46, 0.34, 0.56, 0.24, 0.66, 0.2, 0.76, 0.24, 0.8, 0.34, 0.76, 0.44, 0.62, 0.58)
		poly(0.54, 0.66, 0.44, 0.76, 0.34, 0.8, 0.24, 0.76, 0.2, 0.66, 0.24, 0.56, 0.38, 0.42)
		line(0.4, 0.6, 0.6, 0.4)
	case GlyphDrag:
		for _, y := range []float32{0.3, 0.5, 0.7} {
			for _, x := range []float32{0.4, 0.6} {
				dot(x, y)
			}
		}
	case GlyphTrash:
		line(0.2, 0.28, 0.8, 0.28)
		poly(0.4, 0.28, 0.42, 0.18, 0.58, 0.18, 0.6, 0.28)
		poly(0.28, 0.28, 0.32, 0.82, 0.68, 0.82, 0.72, 0.28)
		line(0.44, 0.42, 0.44, 0.68)
		line(0.56, 0.42, 0.56, 0.68)
	case GlyphPalette:
		circle(0.5, 0.5, 0.32)
		for _, d := range [][2]float32{{0.36, 0.4}, {0.5, 0.32}, {0.64, 0.4}, {0.4, 0.58}} {
			dot(d[0], d[1])
		}
	case GlyphUpload:
		line(0.5, 0.66, 0.5, 0.2)
		poly(0.32, 0.38, 0.5, 0.2, 0.68, 0.38)
		poly(0.2, 0.64, 0.2, 0.8, 0.8, 0.8, 0.8, 0.64)
	case GlyphDownload:
		line(0.5, 0.2, 0.5, 0.64)
		poly(0.32, 0.46, 0.5, 0.64, 0.68, 0.46)
		poly(0.2, 0.64, 0.2, 0.8, 0.8, 0.8, 0.8, 0.64)
	case GlyphStar:
		var pts []float32
		for i := 0; i <= 10; i++ {
			r := float32(0.34)
			if i%2 == 1 {
				r = 0.15
			}
			a := -math.Pi/2 + float64(i)*math.Pi/5
			pts = append(pts, 0.5+r*float32(math.Cos(a)), 0.53+r*float32(math.Sin(a)))
		}
		poly(pts...)
	}
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: w}.Op())
	for _, d := range dots {
		fillCircle(gtx, d, int(w*1.1), col)
	}
}
