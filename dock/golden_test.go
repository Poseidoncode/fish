// SPDX-License-Identifier: Apache-2.0

package dock

import (
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/pointer"
)

var updateGolden = flag.Bool("update", false, "rewrite the golden screenshots")

// TestWorkspaceGolden renders a workspace while a panel is dragged over
// the right side of another group. Refresh with
//
//	go test ./dock -run WorkspaceGolden -update
func TestWorkspaceGolden(t *testing.T) {
	win, err := headless.NewWindow(801, 400)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	h := newHarness()
	h.w.Root = Row(0.3, Group("tools"), Column(0.6, Group("layers", "history", "color"), Group("history2")))
	h.w.Root.Second.Second.Panels = []string{"color"}
	h.w.Root.Second.First.Panels = []string{"layers", "history"}
	h.frames(2)
	// Press on Tools, move into the layers group's right zone, and stop.
	from := f32.Pt(20, 16)
	h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: from})
	h.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from.Add(f32.Pt(6, 2))})
	h.frame()
	for _, p := range []f32.Point{f32.Pt(300, 100), f32.Pt(600, 120), f32.Pt(760, 130)} {
		h.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p})
		h.frame()
	}
	h.frame()
	if h.w.hover.side != Right {
		t.Fatalf("hover %+v, want the right side", h.w.hover)
	}
	if err := win.Frame(&h.ops); err != nil {
		t.Fatal(err)
	}
	got := image.NewRGBA(image.Rect(0, 0, 801, 400))
	if err := win.Screenshot(got); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("testdata", "golden", "workspace-light.png")
	if *updateGolden {
		os.MkdirAll(filepath.Dir(path), 0o755)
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
	for y := 0; y < 400; y++ {
		for x := 0; x < 801; x++ {
			r1, g1, b1, _ := got.At(x, y).RGBA()
			r2, g2, b2, _ := want.At(x, y).RGBA()
			if far(r1, r2) || far(g1, g2) || far(b1, b2) {
				diff++
			}
		}
	}
	if frac := float64(diff) / (801 * 400); frac > 0.004 {
		out := filepath.Join(os.TempDir(), "workspace-light.png")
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
