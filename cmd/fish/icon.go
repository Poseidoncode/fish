// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"
)

var (
	iconOnce sync.Once
	iconPNG  []byte
)

// defaultIcon returns a 1024 × 1024 PNG icon for new projects: a white
// fish on a blue rounded square. Projects are meant to replace it.
func defaultIcon() []byte {
	iconOnce.Do(func() {
		var b bytes.Buffer
		if err := png.Encode(&b, drawIcon(1024)); err != nil {
			panic(err)
		}
		iconPNG = b.Bytes()
	})
	return iconPNG
}

// drawIcon draws the default icon at size × size pixels, with 4 × 4
// samples a pixel for smooth edges.
func drawIcon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const ss = 4
	top := [3]float64{0x3b, 0x82, 0xf6}
	bottom := [3]float64{0x1d, 0x4e, 0xd8}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var bg, fish, eye float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					u := (float64(x) + (float64(sx)+0.5)/ss) / float64(size)
					v := (float64(y) + (float64(sy)+0.5)/ss) / float64(size)
					if inRoundRect(u, v, 0.04, 0.22) {
						bg++
						if inFish(u, v) {
							fish++
							if math.Hypot(u-0.33, v-0.46) < 0.032 {
								eye++
							}
						}
					}
				}
			}
			if bg == 0 {
				continue
			}
			n := float64(ss * ss)
			t := float64(y) / float64(size)
			var c [3]float64
			for i := range c {
				base := top[i] + (bottom[i]-top[i])*t
				white := 255.0
				c[i] = base + (white-base)*(fish/bg) - (white-base)*(eye/bg)
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), uint8(255 * bg / n)})
		}
	}
	return img
}

// inRoundRect reports whether (u, v) is inside the square inset by m
// with corner radius r, all in fractions of the size.
func inRoundRect(u, v, m, r float64) bool {
	if u < m || v < m || u > 1-m || v > 1-m {
		return false
	}
	cx := math.Max(m+r, math.Min(u, 1-m-r))
	cy := math.Max(m+r, math.Min(v, 1-m-r))
	return math.Hypot(u-cx, v-cy) <= r
}

// inFish reports whether (u, v) is inside the fish: an oval body and a
// forked tail.
func inFish(u, v float64) bool {
	dx, dy := (u-0.45)/0.27, (v-0.5)/0.17
	if dx*dx+dy*dy <= 1 {
		return true
	}
	// The tail: a triangle from the body's back to two points, with a
	// notch cut out.
	if u >= 0.66 && u <= 0.86 {
		h := (u - 0.66) / 0.20 * 0.17
		notch := math.Max(0, (u-0.78)/0.08*0.07)
		d := math.Abs(v - 0.5)
		return d <= h && d >= notch
	}
	return false
}
