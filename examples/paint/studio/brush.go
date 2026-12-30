// SPDX-License-Identifier: Apache-2.0

package studio

import (
	"image"
	"image/color"
	"math"

	"github.com/Poseidoncode/loaves/f32"

	"github.com/Poseidoncode/fish/canvas"
)

// Brush is a round brush that stamps dabs along a stroke.
type Brush struct {
	// Size is the diameter in image pixels.
	Size float32
	// Flow is how much paint one dab puts down, from 0 to 1; dabs
	// overlap, so a stroke builds up to full cover.
	Flow float32
	// Hardness is the share of the radius at full strength, from 0 (soft)
	// to 1 (hard edge).
	Hardness float32
	Color    color.NRGBA
	Erase    bool
	// PressureSize and PressureFlow let pen pressure scale the size and
	// the flow.
	PressureSize, PressureFlow bool
}

// Stroke spaces dabs evenly along the pointer's path, with the pressure
// between two readings blended along the way.
type Stroke struct {
	last     f32.Point
	pressure float32
	has      bool
	left     float32 // distance to the next dab
}

// To moves the stroke to p, where the pressure is pressure, and calls
// dab at each point where a dab goes, spacing them a quarter of the size
// apart.
func (s *Stroke) To(p f32.Point, pressure, size float32, dab func(at f32.Point, pressure float32)) {
	spacing := max(0.5, size*0.25)
	if !s.has {
		s.has, s.last, s.pressure, s.left = true, p, pressure, spacing
		dab(p, pressure)
		return
	}
	d := p.Sub(s.last)
	dist := float32(math.Hypot(float64(d.X), float64(d.Y)))
	total := dist
	from := s.pressure
	for dist >= s.left {
		s.last = s.last.Add(d.Mul(s.left / dist))
		dist -= s.left
		d = p.Sub(s.last)
		s.left = spacing
		t := float32(1)
		if total > 0 {
			t = 1 - dist/total
		}
		dab(s.last, from+(pressure-from)*t)
	}
	s.left -= dist
	s.last, s.pressure = p, pressure
}

// Dab paints one dab at the image point at, with pressure from 0 to 1,
// and returns the rectangle it touched.
func (b *Brush) Dab(img *canvas.Image, at f32.Point, pressure float32) image.Rectangle {
	size, flow := b.Size, b.Flow
	if b.PressureSize {
		size *= max(0.05, pressure)
	}
	if b.PressureFlow {
		flow *= pressure
	}
	r := max(0.5, size/2)
	rect := image.Rect(int(math.Floor(float64(at.X-r))), int(math.Floor(float64(at.Y-r))), int(math.Ceil(float64(at.X+r))), int(math.Ceil(float64(at.Y+r))))
	hard := min(0.999, max(0, b.Hardness))
	// Premultiplied color of full strength.
	cr, cg, cb := float32(b.Color.R)/255, float32(b.Color.G)/255, float32(b.Color.B)/255
	img.Paint(rect, func(dst *image.RGBA) {
		for y := dst.Rect.Min.Y; y < dst.Rect.Max.Y; y++ {
			for x := dst.Rect.Min.X; x < dst.Rect.Max.X; x++ {
				dx, dy := float32(x)+0.5-at.X, float32(y)+0.5-at.Y
				d := float32(math.Sqrt(float64(dx*dx+dy*dy))) / r
				if d >= 1 {
					continue
				}
				a := float32(1)
				if d > hard {
					t := (d - hard) / (1 - hard)
					a = 1 - t*t*(3-2*t) // smoothstep falloff
				}
				a *= flow
				if a <= 0 {
					continue
				}
				o := dst.PixOffset(x, y)
				p := dst.Pix[o : o+4 : o+4]
				if b.Erase {
					k := 1 - a
					for i := range p {
						p[i] = uint8(float32(p[i])*k + 0.5)
					}
					continue
				}
				k := 1 - a
				p[0] = uint8(min(255, cr*a*255+float32(p[0])*k+0.5))
				p[1] = uint8(min(255, cg*a*255+float32(p[1])*k+0.5))
				p[2] = uint8(min(255, cb*a*255+float32(p[2])*k+0.5))
				p[3] = uint8(min(255, a*255+float32(p[3])*k+0.5))
			}
		}
	})
	return rect
}
