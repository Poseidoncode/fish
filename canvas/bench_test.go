// SPDX-License-Identifier: Apache-2.0

package canvas

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// benchView draws img in a 1600 x 1000 headless window for each frame,
// after step changes the view or the image, and waits for the GPU by
// reading the frame back, as the evaluation's measurements did.
func benchView(b *testing.B, img *Image, setup func(v *View), step func(i int, v *View)) {
	size := image.Pt(1600, 1000)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		b.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	th := fish.NewTheme(fish.WithSystemFonts(false))
	var v View
	var r input.Router
	var ops op.Ops
	shot := image.NewRGBA(image.Rectangle{Max: size})
	now := time.Unix(1e6, 0)
	frame := func() {
		ops.Reset()
		now = now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size), Source: r.Source()}
		ViewOf(th, &v, img).Layout(gtx)
		r.Frame(&ops)
		if err := win.Frame(&ops); err != nil {
			b.Fatal(err)
		}
		if err := win.Screenshot(shot); err != nil {
			b.Fatal(err)
		}
	}
	frame()
	setup(&v)
	for i := 0; i < 3; i++ {
		frame()
	}
	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		step(i, &v)
		frame()
	}
	b.ReportMetric(float64(time.Since(start).Microseconds())/1000/float64(b.N), "ms/frame")
}

func filled(n int) *Image {
	m := NewImage(n, n)
	m.Paint(m.Bounds(), func(dst *image.RGBA) {
		for y := dst.Rect.Min.Y; y < dst.Rect.Max.Y; y++ {
			for x := dst.Rect.Min.X; x < dst.Rect.Max.X; x++ {
				dst.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), uint8(x ^ y), 255})
			}
		}
	})
	return m
}

func dab(m *Image, i int) {
	x, y := 200+(i*17)%3600, 200+(i*11)%3600
	m.Fill(image.Rect(x, y, x+24, y+24), color.RGBA{200, 30, 30, 255})
}

// 4096 x 4096 at 1:1: the frame of a canvas at rest.
func BenchmarkView4KSteady(b *testing.B) {
	benchView(b, filled(4096), func(v *View) { v.Zoom, v.Offset = 1, f32.Pt(-1000, -1000) }, func(int, *View) {})
}

// 1:1 with a 24 px brush dab per frame.
func BenchmarkView4KDab(b *testing.B) {
	m := filled(4096)
	benchView(b, m, func(v *View) { v.Zoom, v.Offset = 1, f32.Pt(-100, -100) }, func(i int, v *View) {
		x, y := 300+(i*7)%1200, 300+(i*5)%700
		m.Fill(image.Rect(x, y, x+24, y+24), color.RGBA{200, 30, 30, 255})
	})
}

// The whole image in view, a dab per frame.
func BenchmarkView4KFitDab(b *testing.B) {
	m := filled(4096)
	benchView(b, m, func(v *View) {}, func(i int, v *View) { dab(m, i) })
}

// Panning a turned view at 1.5x: new tiles come into view.
func BenchmarkView4KPanTurned(b *testing.B) {
	benchView(b, filled(4096), func(v *View) { v.SetZoom(1.5); v.SetRotation(0.3) }, func(i int, v *View) {
		d := float32(12)
		if (i/100)%2 == 1 {
			d = -12
		}
		v.PanBy(f32.Pt(d, d*0.6))
	})
}

// 8192 x 8192, the whole image in view.
func BenchmarkView8KFit(b *testing.B) {
	benchView(b, filled(8192), func(v *View) {}, func(int, *View) {})
}

// A turned view at rest.
func BenchmarkView4KTurnedSteady(b *testing.B) {
	benchView(b, filled(4096), func(v *View) { v.SetZoom(1.5); v.SetRotation(0.3) }, func(int, *View) {})
}
