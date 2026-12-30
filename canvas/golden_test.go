// SPDX-License-Identifier: Apache-2.0

package canvas

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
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

var updateGolden = flag.Bool("update", false, "rewrite the golden screenshots")

// testPicture is 300 x 200: a color ramp, a half-transparent band and a
// transparent corner, with single pixels to show the grid.
func testPicture() *Image {
	m := NewImage(300, 200)
	m.Paint(m.Bounds(), func(dst *image.RGBA) {
		for y := dst.Rect.Min.Y; y < dst.Rect.Max.Y; y++ {
			for x := dst.Rect.Min.X; x < dst.Rect.Max.X; x++ {
				switch {
				case x > 220 && y < 60:
					// transparent
				case y >= 120 && y < 150:
					dst.SetRGBA(x, y, color.RGBA{0, 60, 120, 128}) // premultiplied
				default:
					dst.SetRGBA(x, y, color.RGBA{uint8(x * 255 / 300), uint8(y * 255 / 200), 160, 255})
				}
			}
		}
	})
	m.Fill(image.Rect(40, 40, 41, 41), color.RGBA{255, 255, 255, 255})
	m.Fill(image.Rect(42, 40, 43, 41), color.RGBA{0, 0, 0, 255})
	return m
}

// TestViewGolden renders the view fitted, turned and zoomed in to the
// pixel grid. Refresh with
//
//	go test ./canvas -run ViewGolden -update
func TestViewGolden(t *testing.T) {
	size := image.Pt(480, 320)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	big := NewImage(1100, 1100)
	big.Paint(big.Bounds(), func(dst *image.RGBA) {
		for y := dst.Rect.Min.Y; y < dst.Rect.Max.Y; y++ {
			for x := dst.Rect.Min.X; x < dst.Rect.Max.X; x++ {
				dst.SetRGBA(x, y, color.RGBA{uint8(80 + x/8), uint8(60 + y/8), 140, 255})
			}
		}
	})
	cases := []struct {
		name string
		dark bool
		set  func(v *View)
		img  *Image
	}{
		{"canvas-fit-light", false, func(v *View) {}, nil},
		{"canvas-turned-dark", true, func(v *View) { v.SetZoom(1.2); v.SetRotation(0.35) }, nil},
		{"canvas-pixels-light", false, func(v *View) { v.ZoomAt(16/v.Zoom, v.ToView(f32.Pt(41, 41))) }, nil},
		// Opaque tiles inside the image are drawn unclipped when turned.
		{"canvas-turned-tiles-light", false, func(v *View) { v.SetZoom(0.45); v.SetRotation(-0.5) }, big},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			img := c.img
			if img == nil {
				img = testPicture()
			}
			th := fish.NewTheme(fish.WithDark(c.dark), fish.WithSystemFonts(false))
			var v View
			var r input.Router
			var ops op.Ops
			now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
			frame := func() {
				ops.Reset()
				now = now.Add(time.Second)
				gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size), Source: r.Source()}
				th.Root(gtx, ViewOf(th, &v, img).Layout)
				r.Frame(&ops)
			}
			frame()
			c.set(&v)
			frame()
			if err := win.Frame(&ops); err != nil {
				t.Fatal(err)
			}
			got := image.NewRGBA(image.Rectangle{Max: size})
			if err := win.Screenshot(got); err != nil {
				t.Fatal(err)
			}
			checkGolden(t, c.name, got)
		})
	}
}

func checkGolden(t *testing.T, name string, got *image.RGBA) {
	t.Helper()
	size := got.Bounds().Size()
	path := filepath.Join("testdata", "golden", name+".png")
	if *updateGolden {
		os.MkdirAll(filepath.Dir(path), 0o755)
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, got); err != nil {
			t.Fatal(err)
		}
		return
	}
	f, err := os.Open(path)
	if err != nil {
		t.Skipf("no golden screenshot (%v); run with -update", err)
	}
	defer f.Close()
	want, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	diff := 0
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			r1, g1, b1, _ := got.At(x, y).RGBA()
			r2, g2, b2, _ := want.At(x, y).RGBA()
			if dist(r1, r2) > 0x1000 || dist(g1, g2) > 0x1000 || dist(b1, b2) > 0x1000 {
				diff++
			}
		}
	}
	if frac := float64(diff) / float64(size.X*size.Y); frac > 0.004 {
		out := filepath.Join(os.TempDir(), name+".png")
		if f, err := os.Create(out); err == nil {
			png.Encode(f, got)
			f.Close()
		}
		t.Errorf("%.2f%% of pixels differ from %s; new rendering in %s", frac*100, path, out)
	}
}

func dist(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}
