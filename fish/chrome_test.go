// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// TestChromeReplayMatchesFresh checks that controls whose surfaces are
// replayed from earlier frames look as when drawn by a new theme, also
// after their state and the theme's colors change.
func TestChromeReplayMatchesFresh(t *testing.T) {
	size := image.Pt(420, 360)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	var (
		name  widget.Editor
		dark  widget.Bool
		click widget.Clickable
	)
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	render := func(th *Theme) *image.RGBA {
		t.Helper()
		var ops op.Ops
		now = now.Add(100 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Now: now, Constraints: layout.Exact(size), Metric: unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5}}
		th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return Card(th).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return Column(gtx, S4,
						TextField(th, &name, "Name", "Your name").Layout,
						Switch(th, &dark, "Dark").Layout,
						Button(th, &click, "Greet").Layout,
						OutlineButton(th, &click, "Cancel").Layout,
					)
				})
			})
		})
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
		n := 0
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[i] {
				n++
			}
		}
		if n > 0 {
			t.Errorf("%s: %d channel values differ from a fresh drawing", name, n)
		}
	}
	th := NewTheme()
	render(th)
	render(th)
	before := len(th.chromes.cur) + len(th.chromes.prev)
	compare("replayed", render(NewTheme()), render(th))
	if after := len(th.chromes.cur) + len(th.chromes.prev); after != before {
		t.Errorf("a frame that looks the same drew %d surfaces anew", after-before)
	}
	// settle lets animations finish.
	settle := func(th *Theme) *image.RGBA {
		for range 10 {
			render(th)
		}
		return render(th)
	}
	dark.Value = true
	compare("switch on", render(NewTheme()), settle(th))
	th.SetDark(true)
	fresh := NewTheme()
	fresh.SetDark(true)
	compare("dark", render(fresh), settle(th))
	// A change of the scheme that no control color shows, only the
	// shadows. The reference is a theme that never drew before.
	th.Scheme.Shadow = RGB(0xc02020)
	fresh = NewTheme()
	fresh.SetDark(true)
	fresh.Scheme.Shadow = th.Scheme.Shadow
	compare("shadow color", render(fresh), settle(th))
}
