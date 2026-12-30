// SPDX-License-Identifier: Apache-2.0

package fishtest

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/Poseidoncode/loaves/gpu/headless"
)

var updateFlag = flag.Bool("fishtest.update", false, "record the screenshots that fishtest compares with again")

// Update reports whether Match records screenshots instead of comparing:
// with -fishtest.update, with a test's own -update flag, or with
// FISHTEST_UPDATE=1 in the environment.
func Update() bool {
	if *updateFlag || os.Getenv("FISHTEST_UPDATE") == "1" {
		return true
	}
	if f := flag.Lookup("update"); f != nil {
		return f.Value.String() == "true"
	}
	return false
}

type shooter struct {
	win  *headless.Window
	size image.Point
}

func (s *shooter) release() { s.win.Release() }

// Screenshot draws the last frame with the GPU and returns it. Without
// a GPU it skips the test. A live window returns the same picture,
// drawn off the screen.
func (w *Window) Screenshot() *image.RGBA {
	w.t.Helper()
	size := w.Size()
	if w.shots != nil && w.shots.size != size {
		w.shots.release()
		w.shots = nil
	}
	if w.shots == nil {
		hw, err := headless.NewWindow(size.X, size.Y)
		if err != nil {
			w.t.Skipf("fishtest: no GPU without a display: %v", err)
		}
		w.shots = &shooter{win: hw, size: size}
	}
	if w.live != nil {
		// The live window's ops are drawn to the screen; draw a fresh
		// frame for the picture.
		w.layout(size, w.Metric())
	}
	if err := w.shots.win.Frame(&w.ops); err != nil {
		w.t.Fatalf("fishtest: drawing: %v", err)
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	if err := w.shots.win.Screenshot(img); err != nil {
		w.t.Fatalf("fishtest: screenshot: %v", err)
	}
	return img
}

// MatchOption changes how Match compares.
type MatchOption func(*matchConfig)

type matchConfig struct {
	share float64
	far   uint32
	dir   string
}

// Tolerance sets the share of pixels that may differ, 0.004 by default:
// enough for antialiasing on another GPU, not for a moved control.
func Tolerance(share float64) MatchOption { return func(c *matchConfig) { c.share = share } }

// Dir sets the folder of the recorded screenshots, "testdata" by default.
func Dir(dir string) MatchOption { return func(c *matchConfig) { c.dir = dir } }

// Match compares a screenshot of the window with the recorded
// testdata/<name>.png. A missing recording is written, as all are when
// Update reports true. On a difference it fails the test and saves the
// new picture and a picture of the differing pixels in a folder under
// the system's temporary folder.
func (w *Window) Match(name string, opts ...MatchOption) {
	w.t.Helper()
	c := matchConfig{share: 0.004, far: 24 << 8, dir: "testdata"}
	for _, o := range opts {
		o(&c)
	}
	got := w.Screenshot()
	path := filepath.Join(c.dir, name+".png")
	want, err := ReadPNG(path)
	if Update() || os.IsNotExist(err) {
		if err := WritePNG(path, got); err != nil {
			w.t.Fatal(err)
		}
		w.t.Logf("fishtest: recorded %s", path)
		return
	}
	if err != nil {
		w.t.Fatal(err)
	}
	share, diff := Compare(got, want, c.far)
	if share > c.share {
		dir := filepath.Join(os.TempDir(), "fishtest", strings.ReplaceAll(w.t.Name(), "/", "_"))
		out := filepath.Join(dir, name+".png")
		note := out
		if err := WritePNG(out, got); err != nil {
			note = "not saved: " + err.Error()
		} else if diff != nil {
			_ = WritePNG(filepath.Join(dir, name+"-diff.png"), diff)
		}
		w.t.Errorf("fishtest: %.2f%% of pixels differ from %s (new picture: %s); run with -fishtest.update if the change is intended", share*100, path, note)
	}
}

// Compare returns the share of pixels of a and b whose red, green, blue
// or opacity differ by more than far (out of 65535), and a picture
// marking them in red over a faded a. Colors are compared as they are
// stored in a PNG file, not premultiplied by opacity, so a transparent
// pixel equals any other transparent pixel. Pictures of different sizes
// differ entirely and have no marking picture.
func Compare(a, b image.Image, far uint32) (float64, *image.RGBA) {
	if a.Bounds().Size() != b.Bounds().Size() {
		return 1, nil
	}
	ra, rb := a.Bounds(), b.Bounds()
	diff := image.NewRGBA(image.Rectangle{Max: ra.Size()})
	f := far >> 8
	n := 0
	for y := 0; y < ra.Dy(); y++ {
		for x := 0; x < ra.Dx(); x++ {
			p := color.NRGBAModel.Convert(a.At(ra.Min.X+x, ra.Min.Y+y)).(color.NRGBA)
			q := color.NRGBAModel.Convert(b.At(rb.Min.X+x, rb.Min.Y+y)).(color.NRGBA)
			if p.A == 0 && q.A == 0 {
				diff.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
				continue
			}
			if differs(uint32(p.R), uint32(q.R), f) || differs(uint32(p.G), uint32(q.G), f) ||
				differs(uint32(p.B), uint32(q.B), f) || differs(uint32(p.A), uint32(q.A), f) {
				n++
				diff.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			} else {
				l := uint8((uint32(p.R) + uint32(p.G) + uint32(p.B)) / 3)
				l = 192 + l/4
				diff.SetRGBA(x, y, color.RGBA{l, l, l, 255})
			}
		}
	}
	return float64(n) / float64(ra.Dx()*ra.Dy()), diff
}

func differs(a, b, far uint32) bool { return max(a, b)-min(a, b) > far }

// ReadPNG reads a PNG file.
func ReadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return img, nil
}

// WritePNG writes img as a PNG file, making its folder if needed.
func WritePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
