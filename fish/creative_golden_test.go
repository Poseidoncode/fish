// SPDX-License-Identifier: Apache-2.0

package fish

import (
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

// TestNumberInputGolden renders number inputs: plain, bounded with
// their range shown, one being typed into and one focused from the
// keyboard. Refresh with
//
//	go test ./fish -run NumberInputGolden -update
func TestNumberInputGolden(t *testing.T) {
	size := image.Pt(480, 120)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	for _, dark := range []bool{false, true} {
		name := "number-light"
		if dark {
			name = "number-dark"
		}
		t.Run(name, func(t *testing.T) {
			th := NewTheme(WithDark(dark), WithSystemFonts(false))
			fields := []NumberField{{Value: 1920}, {Value: 1080}, {Value: 85}, {Value: -12.5}}
			styles := []NumberInputStyle{
				NumberInput(th, &fields[0], "W"),
				NumberInput(th, &fields[1], "H"),
				NumberInput(th, &fields[2], "Opacity"),
				NumberInput(th, &fields[3], "Angle"),
			}
			styles[0].Unit, styles[1].Unit = "px", "px"
			styles[2].Min, styles[2].Max, styles[2].Unit = 0, 100, "%"
			styles[3].Min, styles[3].Max, styles[3].Decimals, styles[3].Unit = -180, 180, 1, "°"
			w := func(gtx layout.Context) layout.Dimensions {
				paint.Fill(gtx.Ops, th.Scheme.Surface)
				return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return Grid(gtx, 2, S4, styles[0].Layout, styles[1].Layout, styles[2].Layout, styles[3].Layout)
				})
			}
			var r input.Router
			var ops op.Ops
			now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
			frame := func() {
				ops.Reset()
				now = now.Add(time.Second)
				gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size), Source: r.Source()}
				th.Root(gtx, w)
				r.Frame(&ops)
			}
			frame()
			// H is being typed into; Angle has keyboard focus.
			styles[1].startEditing(layout.Context{Source: r.Source()}, "1080/2", false)
			frame()
			frame()
			r.Source().Execute(key.FocusCmd{Tag: &fields[3].focusKey})
			fields[1].editing = true // keep the editor showing, unfocused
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
			checkGolden(t, name, got)
		})
	}
}

// checkGolden compares got with testdata/golden/name.png, or writes it
// there with -update.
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
}
