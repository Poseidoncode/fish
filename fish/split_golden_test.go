// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
)

var updateGolden = flag.Bool("update", false, "rewrite the golden screenshots")

// TestSplitGolden renders nested splits, the outer divider focused from
// the keyboard, and compares them with testdata/golden. Refresh with
//
//	go test ./fish -run SplitGolden -update
func TestSplitGolden(t *testing.T) {
	size := image.Pt(640, 360)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	for _, dark := range []bool{false, true} {
		name := "split-light"
		if dark {
			name = "split-dark"
		}
		t.Run(name, func(t *testing.T) {
			th := NewTheme(WithDark(dark), WithSystemFonts(false))
			outer := Split{Ratio: 0.3}
			inner := Split{Ratio: 0.62}
			pane := func(title, body string) layout.Widget {
				return func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return Column(gtx, 6, Text(th, Subheading, title).Layout, Text(th, Body, body).Muted().Layout)
					})
				}
			}
			w := func(gtx layout.Context) layout.Dimensions {
				paint.Fill(gtx.Ops, th.Scheme.Surface)
				in := func(gtx layout.Context) layout.Dimensions {
					s := SplitOf(th, &inner, pane("Editor", "The main pane takes what the sidebar leaves."), pane("Console", "Drag the divider, or focus it and press the arrow keys."))
					s.Axis = layout.Vertical
					return s.Layout(gtx)
				}
				return SplitOf(th, &outer, pane("Files", "main.go\napp.go\nsplit.go"), in).Layout(gtx)
			}
			var r input.Router
			var ops op.Ops
			now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
			frame := func() {
				ops.Reset()
				now = now.Add(time.Second)
				gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size), Source: r.Source()}
				th.Root(gtx, w)
				r.Frame(&ops)
			}
			frame()
			// Tab to the outer divider: its focus ring shows.
			r.MoveFocus(key.FocusForward)
			for i := 0; i < 3; i++ {
				frame()
			}
			if err := win.Frame(&ops); err != nil {
				t.Fatal(err)
			}
			got := image.NewRGBA(image.Rectangle{Max: size})
			if err := win.Screenshot(got); err != nil {
				t.Fatal(err)
			}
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
					if d(r1, r2) > 0x1000 || d(g1, g2) > 0x1000 || d(b1, b2) > 0x1000 {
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
		})
	}
}

func d(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}
