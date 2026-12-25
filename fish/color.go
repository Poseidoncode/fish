// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image/color"
	"math"
)

// RGB returns an opaque color from a 0xRRGGBB value.
func RGB(c uint32) color.NRGBA {
	return color.NRGBA{R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c), A: 0xff}
}

// ARGB returns a color from a 0xAARRGGBB value.
func ARGB(c uint32) color.NRGBA {
	return color.NRGBA{A: uint8(c >> 24), R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c)}
}

// WithAlpha returns c with its alpha scaled by a in [0, 1].
func WithAlpha(c color.NRGBA, a float32) color.NRGBA {
	c.A = uint8(clamp01(a)*float32(c.A) + 0.5)
	return c
}

// Mix linearly interpolates between a and b; t=0 gives a and t=1 gives b.
func Mix(a, b color.NRGBA, t float32) color.NRGBA {
	t = clamp01(t)
	l := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return color.NRGBA{R: l(a.R, b.R), G: l(a.G, b.G), B: l(a.B, b.B), A: l(a.A, b.A)}
}

// Over composites the translucent color top over the opaque color bottom.
func Over(bottom, top color.NRGBA) color.NRGBA {
	a := float32(top.A) / 255
	r := Mix(bottom, color.NRGBA{R: top.R, G: top.G, B: top.B, A: bottom.A}, a)
	return r
}

// Lighten moves c toward white by t in [0, 1].
func Lighten(c color.NRGBA, t float32) color.NRGBA {
	return Mix(c, color.NRGBA{R: 255, G: 255, B: 255, A: c.A}, t)
}

// Darken moves c toward black by t in [0, 1].
func Darken(c color.NRGBA, t float32) color.NRGBA {
	return Mix(c, color.NRGBA{A: c.A}, t)
}

// Luminance returns the relative luminance of c as defined by WCAG 2.
func Luminance(c color.NRGBA) float64 {
	lin := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// Contrast returns the WCAG contrast ratio between two opaque colors, from
// 1 (none) to 21 (black on white).
func Contrast(a, b color.NRGBA) float64 {
	la, lb := Luminance(a), Luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// OnColor returns the content color for text on bg: white when it meets
// the WCAG AA contrast ratio of 4.5:1, otherwise whichever of white and a
// near-black reads better.
func OnColor(bg color.NRGBA) color.NRGBA {
	white, ink := RGB(0xffffff), RGB(0x111114)
	cw, ci := Contrast(bg, white), Contrast(bg, ink)
	if cw >= 4.5 || cw >= ci {
		return white
	}
	return ink
}

func clamp01(v float32) float32 {
	switch {
	case v < 0:
		return 0
	case v > 1:
		return 1
	}
	return v
}
