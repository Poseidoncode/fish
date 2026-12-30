// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"testing"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
)

// drawPiecesTransformedClip is how shadowImage.draw clipped each piece
// before 2026-12-29: the clip rectangle in the image's space, under the
// stretching transform. Gio turned that clip into a path and stenciled
// it in every frame; the result must look the same as clipping to the
// destination rectangle.
func (s *shadowImage) drawPiecesTransformedClip(gtx layout.Context, r image.Rectangle) {
	o := r.Inset(-s.ext)
	c := s.corner
	xs := [4]int{o.Min.X, o.Min.X + c, o.Max.X - c, o.Max.X}
	ys := [4]int{o.Min.Y, o.Min.Y + c, o.Max.Y - c, o.Max.Y}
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
			if dst.Empty() {
				continue
			}
			src := s.pieces[row*3+col]
			sx := float32(dst.Dx()) / float32(src.Dx())
			sy := float32(dst.Dy()) / float32(src.Dy())
			tr := f32.Affine2D{}.Offset(f32.Pt(-float32(src.Min.X), -float32(src.Min.Y))).
				Scale(f32.Pt(0, 0), f32.Pt(sx, sy)).
				Offset(f32.Pt(float32(dst.Min.X), float32(dst.Min.Y)))
			st := op.Affine(tr).Push(gtx.Ops)
			cl := clip.Rect(src).Push(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			cl.Pop()
			st.Pop()
		}
	}
}

// TestShadowClipInDestination checks that shadows clipped to their
// destination rectangles draw the same pixels as the old clip under the
// transform, for small, wide, tall and collapsed rectangles.
func TestShadowClipInDestination(t *testing.T) {
	size := image.Pt(420, 300)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	render := func(draw func(gtx layout.Context)) *image.RGBA {
		t.Helper()
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Exact(size), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		paint.Fill(gtx.Ops, color.NRGBA{R: 0xf4, G: 0xf4, B: 0xf6, A: 0xff})
		draw(gtx)
		win.Frame(&ops)
		img := image.NewRGBA(image.Rectangle{Max: size})
		if err := win.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img
	}
	th := NewTheme(WithSystemFonts(false))
	for _, tc := range []struct {
		r            image.Rectangle
		radius, blur int
	}{
		{image.Rect(40, 40, 380, 260), 12, 6},
		{image.Rect(30, 120, 390, 150), 8, 3},
		{image.Rect(190, 20, 230, 280), 16, 9},
		{image.Rect(200, 140, 206, 146), 12, 4}, // smaller than the corners
		{image.Rect(57, 33, 301, 87), 0, 1},
	} {
		img := th.shadows.get(tc.radius, tc.blur, color.NRGBA{A: 0x60})
		want := render(func(gtx layout.Context) { img.drawPiecesTransformedClip(gtx, tc.r) })
		got := render(func(gtx layout.Context) { img.draw(gtx, tc.r) })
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
		// The two clips cover the same pixels; allow rounding of one
		// level in the sampled colors.
		if worst > 1 {
			t.Errorf("shadow around %v, radius %d, blur %d: %d channel values differ, by up to %d", tc.r, tc.radius, tc.blur, diff, worst)
		}
	}
}
