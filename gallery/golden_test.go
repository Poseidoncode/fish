// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/Poseidoncode/fish/fish"
)

var update = flag.Bool("update", false, "rewrite the golden screenshots")

// TestGolden renders gallery pages with the GPU and compares them with the
// screenshots in testdata/golden, so visual changes are noticed. It is
// skipped where no headless GPU is available; on Linux without a display
// run it with EGL_PLATFORM=surfaceless. After an intended change, refresh
// the screenshots with
//
//	go test ./gallery -run Golden -update
//
// Text is drawn with the embedded Inter font only, so results don't
// depend on the fonts installed on the machine.
func TestGolden(t *testing.T) {
	size := image.Pt(1100, 760)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	shots := []struct {
		name  string
		page  Page
		dark  bool
		setup func(*App)
	}{
		{"overview-light", Overview, false, nil},
		{"buttons-dark", Buttons, true, nil},
		{"data-light", Data, false, nil},
		{"content-dark", Content, true, nil},
		{"menubar-light", Content, false, func(a *App) { a.Demo("menubar") }},
		{"validation-light", Forms, false, func(a *App) { a.Demo("validate") }},
	}
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	for _, s := range shots {
		t.Run(s.name, func(t *testing.T) {
			th := fish.NewTheme(fish.WithDark(s.dark))
			a := New(th)
			a.Page = s.page
			if s.setup != nil {
				s.setup(a)
			}
			var router input.Router
			var ops op.Ops
			for i := 0; i < 3; i++ {
				ops.Reset()
				gtx := layout.Context{
					Ops:         &ops,
					Now:         now.Add(time.Duration(i) * time.Second),
					Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
					Constraints: layout.Exact(size),
					Source:      router.Source(),
				}
				a.Layout(gtx)
				router.Frame(&ops)
			}
			if err := win.Frame(&ops); err != nil {
				t.Fatal(err)
			}
			got := image.NewRGBA(image.Rectangle{Max: size})
			if err := win.Screenshot(got); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("testdata", "golden", s.name+".png")
			if *update {
				if err := writePNG(path, got); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := readPNG(path)
			if err != nil {
				t.Skipf("no golden screenshot (%v); run with -update to create it", err)
			}
			if diff := compare(got, want); diff > 0.004 {
				// Not t.TempDir, which is deleted when the test ends.
				dir := filepath.Join(os.TempDir(), "fish-golden")
				out := filepath.Join(dir, s.name+".png")
				err := os.MkdirAll(dir, 0o755)
				if err == nil {
					err = writePNG(out, got)
				}
				if err != nil {
					t.Errorf("%.2f%% of pixels differ from %s; saving the new rendering failed: %v", diff*100, path, err)
					return
				}
				t.Errorf("%.2f%% of pixels differ from %s; new rendering saved to %s", diff*100, path, out)
			}
		})
	}
}

// compare returns the fraction of pixels whose color differs noticeably.
// Small differences, such as antialiasing on another GPU, are ignored.
func compare(a *image.RGBA, b image.Image) float64 {
	if a.Bounds() != b.Bounds() {
		return 1
	}
	diff := 0
	r := a.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			if absDiff(r1, r2) > 24<<8 || absDiff(g1, g2) > 24<<8 || absDiff(b1, b2) > 24<<8 {
				diff++
			}
		}
	}
	return float64(diff) / float64(r.Dx()*r.Dy())
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

func readPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return f.Close()
}
