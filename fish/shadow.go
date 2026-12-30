// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"math"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
)

// Shadow paints a soft drop shadow for a rounded rectangle at the given
// elevation (see Low, Mid and High). It paints outside r, so draw it
// before the surface.
//
// The shadow is a real Gaussian blur, rendered once on the CPU into a
// small nine-patch image and then stretched to any size, so each shadow
// costs nine textured quads from a single texture, which a renderer that
// merges draws can paint in one draw call. Fractional elevations blend the two nearest
// whole levels, so animated elevations reuse the same images.
func Shadow(gtx layout.Context, th *Theme, r image.Rectangle, radius int, elevation unit.Dp) {
	if elevation <= 0 || r.Empty() {
		return
	}
	col := th.Scheme.Shadow
	// Key light: a tight shadow that grounds the surface.
	th.shadowLayer(gtx, r, radius, 1, 0.5, WithAlpha(col, 0.35))
	// Ambient light: a wide, soft shadow that grows with elevation.
	lo := float32(math.Floor(float64(elevation)))
	f := float32(elevation) - lo
	if f > 0.01 {
		o := paint.PushOpacity(gtx.Ops, f)
		th.shadowLayer(gtx, r, radius, lo+1, 0, col)
		o.Pop()
	}
	if lo > 0 && f < 0.99 {
		// Whole elevations draw straight away: an opacity of 1 would
		// still cost Gio an extra layer.
		if f <= 0.01 {
			th.shadowLayer(gtx, r, radius, lo, 0, col)
		} else {
			o := paint.PushOpacity(gtx.Ops, 1-f)
			th.shadowLayer(gtx, r, radius, lo, 0, col)
			o.Pop()
		}
	}
}

// shadowLayer draws one blurred copy of r for elevation e (in dp).
func (th *Theme) shadowLayer(gtx layout.Context, r image.Rectangle, radius int, e float32, extraDy float32, col color.NRGBA) {
	blur := max(1, gtx.Dp(unit.Dp(e*1.4)))
	dy := gtx.Dp(unit.Dp(e*0.4 + extraDy))
	radius = min(radius, r.Dx()/2, r.Dy()/2)
	img := th.shadows.get(radius, blur, col)
	img.draw(gtx, r.Add(image.Pt(0, dy)))
}

type shadowKey struct {
	r, blur int
	col     color.NRGBA
}

type shadowCache struct {
	m map[shadowKey]*shadowImage
}

func (c *shadowCache) get(r, blur int, col color.NRGBA) *shadowImage {
	k := shadowKey{r, blur, col}
	if s, ok := c.m[k]; ok {
		return s
	}
	if c.m == nil || len(c.m) > 256 {
		c.m = make(map[shadowKey]*shadowImage)
	}
	s := newShadowImage(r, blur, col)
	c.m[k] = s
	return s
}

// shadowImage is a blurred rounded corner cut into nine pieces, kept
// side by side in one image.
type shadowImage struct {
	ext    int // how far the blur reaches outside the rectangle
	corner int // size of a corner piece: radius + ext
	img    paint.ImageOp
	// pieces are the places of the nine pieces in img. Each piece has a
	// border of copied edge pixels around it, so stretching it samples
	// the same colors as a separate image would.
	pieces [9]image.Rectangle
	// center is the color of the middle piece, a single pixel.
	center color.NRGBA
}

func newShadowImage(r, blur int, col color.NRGBA) *shadowImage {
	ext := blur * 2
	c := r + ext
	size := 2*c + 1
	// Mask of a rounded rectangle inset by ext, so the blur has room.
	mask := make([]float32, size*size)
	lo, hi := float32(ext), float32(size-ext)
	rr := float32(r)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			px, py := float32(x)+0.5, float32(y)+0.5
			mask[y*size+x] = roundRectCoverage(px, py, lo, hi, rr)
		}
	}
	// Three box blurs approximate a Gaussian with sigma ~ blur/2.
	box := max(1, blur/2)
	tmp := make([]float32, len(mask))
	for i := 0; i < 3; i++ {
		boxBlur(mask, tmp, size, box, true)
		boxBlur(tmp, mask, size, box, false)
	}
	full := image.NewNRGBA(image.Rect(0, 0, size, size))
	for i, a := range mask {
		full.Pix[i*4+0] = col.R
		full.Pix[i*4+1] = col.G
		full.Pix[i*4+2] = col.B
		full.Pix[i*4+3] = uint8(clamp01(a)*float32(col.A) + 0.5)
	}
	s := &shadowImage{ext: ext, corner: c}
	s.center = full.NRGBAAt(c, c)
	cuts := [3][2]int{{0, c}, {c, c + 1}, {c + 1, size}}
	// Each piece takes its width plus a pixel of border on both sides.
	at := [3]int{1, c + 3, c + 6}
	atlas := image.NewNRGBA(image.Rect(0, 0, size+6, size+6))
	for row := 0; row < 3; row++ {
		for colI := 0; colI < 3; colI++ {
			src := image.Rect(cuts[colI][0], cuts[row][0], cuts[colI][1], cuts[row][1])
			dst := src.Sub(src.Min).Add(image.Pt(at[colI], at[row]))
			s.pieces[row*3+colI] = dst
			// Copy the piece with its border: the pixels just outside it
			// repeat its edge.
			for y := dst.Min.Y - 1; y < dst.Max.Y+1; y++ {
				sy := min(max(y, dst.Min.Y), dst.Max.Y-1) - dst.Min.Y + src.Min.Y
				for x := dst.Min.X - 1; x < dst.Max.X+1; x++ {
					sx := min(max(x, dst.Min.X), dst.Max.X-1) - dst.Min.X + src.Min.X
					copy(atlas.Pix[atlas.PixOffset(x, y):][:4], full.Pix[full.PixOffset(sx, sy):][:4])
				}
			}
		}
	}
	s.img = paint.NewImageOp(atlas)
	return s
}

// draw stretches the nine pieces around r.
func (s *shadowImage) draw(gtx layout.Context, r image.Rectangle) {
	o := r.Inset(-s.ext)
	c := s.corner
	xs := [4]int{o.Min.X, o.Min.X + c, o.Max.X - c, o.Max.X}
	ys := [4]int{o.Min.Y, o.Min.Y + c, o.Max.Y - c, o.Max.Y}
	// Small rectangles: let the middle collapse.
	if xs[2] < xs[1] {
		m := (xs[1] + xs[2]) / 2
		xs[1], xs[2] = m, m
	}
	if ys[2] < ys[1] {
		m := (ys[1] + ys[2]) / 2
		ys[1], ys[2] = m, m
	}
	s.img.Add(gtx.Ops)
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			dst := image.Rect(xs[col], ys[row], xs[col+1], ys[row+1])
			if dst.Empty() || row == 1 && col == 1 {
				continue
			}
			src := s.pieces[row*3+col]
			sx := float32(dst.Dx()) / float32(src.Dx())
			sy := float32(dst.Dy()) / float32(src.Dy())
			// Map the piece's place in the image onto dst.
			tr := f32.Affine2D{}.Offset(f32.Pt(-float32(src.Min.X), -float32(src.Min.Y))).
				Scale(f32.Pt(0, 0), f32.Pt(sx, sy)).
				Offset(f32.Pt(float32(dst.Min.X), float32(dst.Min.Y)))
			// Clip to dst before the transform: a whole-pixel rectangle
			// is a plain rectangle to Gio, while the same rectangle
			// clipped under the stretching transform would become a path
			// that Gio draws into a stencil in every frame.
			cl := clip.Rect(dst).Push(gtx.Ops)
			st := op.Affine(tr).Push(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			st.Pop()
			cl.Pop()
		}
	}
	// The middle piece is one pixel stretched, so a plain fill draws it
	// the same without a stretched image, which Gio would also stencil.
	if mid := image.Rect(xs[1], ys[1], xs[2], ys[2]); !mid.Empty() {
		cl := clip.Rect(mid).Push(gtx.Ops)
		paint.ColorOp{Color: s.center}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		cl.Pop()
	}
}

// roundRectCoverage approximates how much of the pixel at (x, y) lies
// inside the rounded square [lo, hi]² with corner radius r.
func roundRectCoverage(x, y, lo, hi, r float32) float32 {
	cx := min(max(x, lo+r), hi-r)
	cy := min(max(y, lo+r), hi-r)
	dx, dy := x-cx, y-cy
	d := float32(math.Sqrt(float64(dx*dx+dy*dy))) - r
	if x < lo || x > hi || y < lo || y > hi {
		d = max(d, max(lo-x, x-hi, lo-y, y-hi))
	}
	return clamp01(0.5 - d)
}

// boxBlur blurs src into dst along one axis with the given radius.
func boxBlur(src, dst []float32, size, radius int, horizontal bool) {
	w := float32(2*radius + 1)
	for line := 0; line < size; line++ {
		at := func(i int) float32 {
			if i < 0 || i >= size {
				return 0
			}
			if horizontal {
				return src[line*size+i]
			}
			return src[i*size+line]
		}
		var sum float32
		for i := -radius; i <= radius; i++ {
			sum += at(i)
		}
		for i := 0; i < size; i++ {
			v := sum / w
			if horizontal {
				dst[line*size+i] = v
			} else {
				dst[i*size+line] = v
			}
			sum += at(i+radius+1) - at(i-radius)
		}
	}
}
