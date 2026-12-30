// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
)

// TestRRectSplitPixels checks that rounded rectangles drawn in pieces
// (fillRRectSplit) cover the same pixels as the single path they
// replace, for uniform and mixed corners, square corners, pills and
// translucent colors.
func TestRRectSplitPixels(t *testing.T) {
	size := image.Pt(360, 240)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	render := func(draw func(gtx layout.Context)) *image.RGBA {
		t.Helper()
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Exact(size), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		paint.Fill(gtx.Ops, color.NRGBA{R: 0x20, G: 0x40, B: 0x60, A: 0xff})
		draw(gtx)
		if err := win.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rectangle{Max: size})
		if err := win.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img
	}
	compare := func(name string, want, got *image.RGBA) {
		t.Helper()
		diff, worst := 0, 0
		for i := range got.Pix {
			d := int(got.Pix[i]) - int(want.Pix[i])
			if d < 0 {
				d = -d
			}
			if d > 0 {
				diff++
			}
			worst = max(worst, d)
		}
		if worst > 1 {
			t.Errorf("%s: %d channel values differ, by up to %d", name, diff, worst)
		}
	}
	rects := []image.Rectangle{
		image.Rect(20, 20, 340, 220),
		image.Rect(13, 31, 251, 75),
		image.Rect(100, 50, 140, 210),
		image.Rect(40, 100, 300, 132), // pill with the largest radius
	}
	cornerSets := []corners{uniform(12), uniform(4), {16, 16, 0, 0}, {0, 8, 0, 20}, uniform(999), uniform(1), uniform(2)}
	colors := []color.NRGBA{{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, {R: 0xf0, G: 0x80, B: 0x20, A: 0x80}}
	for _, r := range rects {
		for _, c := range cornerSets {
			for _, col := range colors {
				rr := c.rrect(r)
				name := fmt.Sprintf("%v %+v alpha %d", r, c, col.A)
				compare("fill "+name,
					render(func(gtx layout.Context) { paint.FillShape(gtx.Ops, col, rr.Op(gtx.Ops)) }),
					render(func(gtx layout.Context) { fillRRectSplit(gtx, rr, col) }))
			}
		}
	}
}
