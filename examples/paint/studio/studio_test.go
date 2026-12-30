// SPDX-License-Identifier: Apache-2.0

package studio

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
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/canvas"
	"github.com/Poseidoncode/fish/fish"
)

var updateGolden = flag.Bool("update", false, "rewrite the golden screenshot")

type harness struct {
	s    *Studio
	r    input.Router
	ops  op.Ops
	now  time.Time
	size image.Point
}

func newHarness(dark bool) *harness {
	th := fish.NewTheme(fish.WithDark(dark), fish.WithSystemFonts(false))
	return &harness{s: New(th, 1200, 800), now: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC), size: image.Pt(1000, 640)}
}

func (h *harness) frame() {
	h.ops.Reset()
	h.now = h.now.Add(16 * time.Millisecond)
	gtx := layout.Context{Ops: &h.ops, Now: h.now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(h.size), Source: h.r.Source()}
	h.s.Layout(gtx)
	h.r.Frame(&h.ops)
}

func (h *harness) frames(n int) {
	for i := 0; i < n; i++ {
		h.frame()
	}
}

func (h *harness) key(name key.Name, mods key.Modifiers, st key.State) {
	h.r.Queue(key.Event{Name: name, Modifiers: mods, State: st})
	h.frame()
}

// drag moves the primary button from a to b in view pixels of the
// canvas, which starts at the split's divider.
func (h *harness) drag(a, b f32.Point) {
	h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: a})
	h.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: a})
	h.frame()
	for i := 1; i <= 10; i++ {
		p := a.Add(b.Sub(a).Mul(float32(i) / 10))
		h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p})
		h.frame()
	}
	h.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: b})
	h.frame()
}

// canvasAt returns the window point over image point p. The canvas
// panel is on the right of the first split, under its tab strip.
func (h *harness) canvasAt(p f32.Point) f32.Point {
	avail := h.size.X - 1
	first := int(float32(avail)*h.s.Dock.Root.Ratio + 0.5)
	return h.s.View.ToView(p).Add(f32.Pt(float32(first+1), 32))
}

func TestPaintAndUndo(t *testing.T) {
	h := newHarness(false)
	h.frames(3)
	white := color.RGBA{255, 255, 255, 255}
	if c := h.s.Image.RGBAAt(600, 400); c != white {
		t.Fatalf("start pixel %v", c)
	}
	h.drag(h.canvasAt(f32.Pt(400, 400)), h.canvasAt(f32.Pt(800, 400)))
	if c := h.s.Image.RGBAAt(600, 400); c == white {
		t.Fatal("the stroke left no paint")
	}
	if !h.s.CanUndo() {
		t.Fatal("nothing to undo after a stroke")
	}
	h.key("Z", key.ModShortcut, key.Press)
	if c := h.s.Image.RGBAAt(600, 400); c != white {
		t.Fatalf("after undo %v", c)
	}
	h.key("Y", key.ModShortcut, key.Press)
	if c := h.s.Image.RGBAAt(600, 400); c == white {
		t.Fatal("redo did not put the stroke back")
	}
	// The eraser makes pixels transparent.
	h.key("E", 0, key.Press)
	if h.s.Tool != EraserTool {
		t.Fatal("E did not choose the eraser")
	}
	h.s.flow.Value = 100
	h.s.hard.Value = 100
	h.frame()
	h.drag(h.canvasAt(f32.Pt(300, 200)), h.canvasAt(f32.Pt(310, 200)))
	if c := h.s.Image.RGBAAt(305, 200); c.A != 0 {
		t.Fatalf("erased pixel %v", c)
	}
}

func TestSpringKeys(t *testing.T) {
	h := newHarness(false)
	h.frames(3)
	off := h.s.View.Offset
	before := h.s.Image.RGBAAt(600, 300)
	// Holding Space pans with the primary button instead of painting.
	h.key(key.NameSpace, 0, key.Press)
	h.frames(20)
	h.drag(h.canvasAt(f32.Pt(600, 300)), h.canvasAt(f32.Pt(600, 300)).Add(f32.Pt(80, 40)))
	if h.s.View.Offset == off || h.s.Image.RGBAAt(600, 300) != before {
		t.Fatalf("Space+drag: offset %v (was %v), pixel %v", h.s.View.Offset, off, h.s.Image.RGBAAt(600, 300))
	}
	h.key(key.NameSpace, 0, key.Release)
	h.frames(4)
	if h.s.View.Navigate != canvas.Draw || h.s.Tool != BrushTool {
		t.Fatal("releasing Space did not go back to the brush")
	}
	// Tapping R keeps the rotate tool.
	h.key("R", 0, key.Press)
	h.key("R", 0, key.Release)
	h.frames(4)
	if h.s.Tool != RotateTool || h.s.tools.Value != toolNames[RotateTool] {
		t.Fatalf("after tapping R the tool is %v", h.s.Tool)
	}
	h.key("B", 0, key.Press)
	// Brush size keys and fit.
	h.key("]", 0, key.Press)
	if h.s.size.Value != 29 {
		t.Fatalf("] made the brush %v", h.s.size.Value)
	}
	h.s.View.SetZoom(3)
	h.key("0", key.ModShortcut, key.Press)
	h.frame()
	if z := h.s.View.Zoom; z > 1 {
		t.Fatalf("Ctrl+0 left zoom %v", z)
	}
}

// TestStudioGolden renders the window after two strokes. Refresh with
//
//	go test ./examples/paint/studio -run Golden -update
func TestStudioGolden(t *testing.T) {
	win, err := headless.NewWindow(1000, 640)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	h := newHarness(false)
	h.s.noPenNote = true
	h.frames(3)
	h.drag(h.canvasAt(f32.Pt(200, 300)), h.canvasAt(f32.Pt(900, 500)))
	h.s.color.Picker.SetColor(color.NRGBA{0xd6, 0x33, 0x3a, 0xff})
	h.s.size.Value = 60
	h.frame()
	h.drag(h.canvasAt(f32.Pt(300, 600)), h.canvasAt(f32.Pt(1000, 150)))
	h.s.View.SetRotation(0.2)
	h.frames(2)
	if err := win.Frame(&h.ops); err != nil {
		t.Fatal(err)
	}
	got := image.NewRGBA(image.Rect(0, 0, 1000, 640))
	if err := win.Screenshot(got); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("testdata", "studio-light.png")
	if *updateGolden {
		os.MkdirAll("testdata", 0o755)
		f, _ := os.Create(path)
		png.Encode(f, got)
		f.Close()
		return
	}
	f, err := os.Open(path)
	if err != nil {
		t.Skip("no golden; run with -update")
	}
	defer f.Close()
	want, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	diff := 0
	for y := 0; y < 640; y++ {
		for x := 0; x < 1000; x++ {
			r1, g1, b1, _ := got.At(x, y).RGBA()
			r2, g2, b2, _ := want.At(x, y).RGBA()
			if far(r1, r2) || far(g1, g2) || far(b1, b2) {
				diff++
			}
		}
	}
	if frac := float64(diff) / (1000 * 640); frac > 0.006 {
		out := filepath.Join(os.TempDir(), "studio-light.png")
		if f, err := os.Create(out); err == nil {
			png.Encode(f, got)
			f.Close()
		}
		t.Errorf("%.2f%% of pixels differ; new rendering in %s", frac*100, out)
	}
}

func far(a, b uint32) bool {
	if a > b {
		return a-b > 0x1000
	}
	return b-a > 0x1000
}
