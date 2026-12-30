// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/Poseidoncode/loaves/f32"

	"github.com/Poseidoncode/fish/canvas"
)

// scenario is one measured situation: an image, a starting view and a
// change made before each frame.
type scenario struct {
	name string
	what string
	img  func() *canvas.Image
	// setup sets the view after the image was fitted.
	setup func(v *canvas.View)
	// step changes the image or the view before frame i.
	step func(i int, img *canvas.Image, v *canvas.View)
}

// images are made once and shared by scenarios of the same size.
var images = map[int]*canvas.Image{}

func filled(n int) func() *canvas.Image {
	return func() *canvas.Image {
		if m, ok := images[n]; ok {
			return m
		}
		m := canvas.NewImage(n, n)
		m.Paint(m.Bounds(), func(dst *image.RGBA) {
			for y := dst.Rect.Min.Y; y < dst.Rect.Max.Y; y++ {
				row := dst.Pix[dst.PixOffset(dst.Rect.Min.X, y):]
				for x := 0; x < dst.Rect.Dx(); x++ {
					px := dst.Rect.Min.X + x
					row[x*4+0] = uint8(px)
					row[x*4+1] = uint8(y)
					row[x*4+2] = uint8(px ^ y)
					row[x*4+3] = 255
				}
			}
		})
		images[n] = m
		return m
	}
}

func dab(img *canvas.Image, x, y, size int) {
	img.Fill(image.Rect(x-size/2, y-size/2, x+size/2, y+size/2), color.RGBA{200, 30, 30, 255})
}

func scenarios() []scenario {
	none := func(int, *canvas.Image, *canvas.View) {}
	return []scenario{
		{"4k-rest", "4096² image at 1:1, nothing changes", filled(4096), func(v *canvas.View) { v.SetZoom(1) }, none},
		{"4k-dab", "4096² at 1:1, a 24 px dab every frame", filled(4096), func(v *canvas.View) { v.SetZoom(1) },
			func(i int, img *canvas.Image, v *canvas.View) {
				c := v.ToImage(f32.Pt(400+float32(i*7%800), 300+float32(i*5%400)))
				dab(img, int(c.X), int(c.Y), 24)
			}},
		{"4k-big-brush", "4096² at 1:1, a 300 px dab every frame (several tiles)", filled(4096), func(v *canvas.View) { v.SetZoom(1) },
			func(i int, img *canvas.Image, v *canvas.View) {
				c := v.ToImage(f32.Pt(400+float32(i*13%800), 300+float32(i*7%400)))
				dab(img, int(c.X), int(c.Y), 300)
			}},
		{"4k-filter", "4096² at 1:1, every visible pixel changes each frame (a live filter)", filled(4096), func(v *canvas.View) { v.SetZoom(1) },
			func(i int, img *canvas.Image, v *canvas.View) {
				a, b := v.ToImage(f32.Pt(0, 0)), v.ToImage(f32.Pt(4000, 4000))
				r := image.Rect(int(a.X), int(a.Y), int(b.X), int(b.Y))
				g := uint8(i * 3)
				img.Paint(r, func(dst *image.RGBA) {
					for y := dst.Rect.Min.Y; y < dst.Rect.Max.Y; y++ {
						row := dst.Pix[dst.PixOffset(dst.Rect.Min.X, y):][:dst.Rect.Dx()*4]
						for x := 1; x < len(row); x += 4 {
							row[x] = g
						}
					}
				})
			}},
		{"4k-fit-dab", "4096² fitted in the window, a 24 px dab every frame", filled(4096), func(v *canvas.View) {},
			func(i int, img *canvas.Image, v *canvas.View) { dab(img, 200+i*17%3600, 200+i*11%3600, 24) }},
		{"4k-pan", "4096² at 1.5x, panning 12 px a frame", filled(4096), func(v *canvas.View) { v.SetZoom(1.5) },
			func(i int, img *canvas.Image, v *canvas.View) { v.PanBy(f32.Pt(panStep(i), panStep(i)*0.6)) }},
		{"4k-pan-turned", "4096² at 1.5x, turned 17°, panning 12 px a frame", filled(4096), func(v *canvas.View) { v.SetZoom(1.5); v.SetRotation(0.3) },
			func(i int, img *canvas.Image, v *canvas.View) { v.PanBy(f32.Pt(panStep(i), panStep(i)*0.6)) }},
		{"4k-zoom", "4096², zooming in and out about the middle every frame", filled(4096), func(v *canvas.View) {},
			func(i int, img *canvas.Image, v *canvas.View) {
				v.SetZoom(float32(0.2 * math.Pow(2, 3*(0.5+0.5*math.Sin(float64(i)/40)))))
			}},
		{"8k-fit", "8192² fitted in the window, nothing changes", filled(8192), func(v *canvas.View) {}, none},
		{"8k-fit-dab", "8192² fitted, a 24 px dab every frame", filled(8192), func(v *canvas.View) {},
			func(i int, img *canvas.Image, v *canvas.View) { dab(img, 300+i*37%7600, 300+i*23%7600, 24) }},
	}
}

func panStep(i int) float32 {
	if (i/120)%2 == 1 {
		return -12
	}
	return 12
}

// sample is one frame's measurements.
type sample struct {
	interval time.Duration // since the previous frame began
	layout   time.Duration // laying out and recording ops
	submit   time.Duration // FrameEvent.Frame: rendering and presenting
}

// result sums up a scenario.
type result struct {
	name, what string
	samples    []sample
}

func pct(ds []time.Duration, p float64) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	s := slices.Clone(ds)
	slices.Sort(s)
	return s[min(len(s)-1, int(float64(len(s))*p))]
}

func ms(d time.Duration) string { return fmt.Sprintf("%6.2f", float64(d.Microseconds())/1000) }

// report writes the results as a table.
func report(rs []result, header string) string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("\n")
	fmt.Fprintf(&b, "%-14s %6s | %-22s | %-15s | %-15s | %s\n", "scenario", "frames", "interval p50 p95 p99", "layout p50 p95", "submit p50 p95", "over 16.7 / 8.3 ms")
	for _, r := range rs {
		var iv, lo, su []time.Duration
		over16, over8 := 0, 0
		for _, s := range r.samples {
			iv = append(iv, s.interval)
			lo = append(lo, s.layout)
			su = append(su, s.submit)
			if s.interval > 16700*time.Microsecond {
				over16++
			}
			if s.interval > 8300*time.Microsecond {
				over8++
			}
		}
		n := len(r.samples)
		share := func(k int) string {
			if n == 0 {
				return "-"
			}
			return fmt.Sprintf("%.0f%%", 100*float64(k)/float64(n))
		}
		fmt.Fprintf(&b, "%-14s %6d | %s %s %s | %s %s | %s %s | %s / %s\n", r.name, n,
			ms(pct(iv, 0.5)), ms(pct(iv, 0.95)), ms(pct(iv, 0.99)),
			ms(pct(lo, 0.5)), ms(pct(lo, 0.95)),
			ms(pct(su, 0.5)), ms(pct(su, 0.95)),
			share(over16), share(over8))
	}
	b.WriteString("\n")
	for _, r := range rs {
		fmt.Fprintf(&b, "%-14s %s\n", r.name, r.what)
	}
	return b.String()
}
