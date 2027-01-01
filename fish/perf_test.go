// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"runtime"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

func TestPerfOverlay(t *testing.T) {
	th := NewTheme()
	th.PerfOverlay = true
	var ops op.Ops
	var c widget.Clickable
	var b Boundary
	now := time.Unix(1e6, 0)
	frame := func() {
		ops.Reset()
		now = now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Now: now, Constraints: layout.Exact(image.Pt(800, 600)), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			return Column(gtx, 8,
				func(gtx layout.Context) layout.Dimensions {
					return b.Layout(gtx, th, Label(th, "cached").Layout)
				},
				Button(th, &c, "Save").Layout,
			)
		})
	}
	for i := 0; i < 70; i++ {
		frame()
	}
	p := th.Perf()
	if p.FPS < 55 || p.FPS > 65 {
		t.Errorf("FPS %d at 16 ms per frame, want about 62", p.FPS)
	}
	if p.Boundaries != 1 || p.BoundaryHits != 1 {
		t.Errorf("boundaries %d/%d, want 1/1", p.BoundaryHits, p.Boundaries)
	}
	if p.Labels == 0 {
		t.Error("no labels counted")
	}
	// Go's clock moves in steps on Windows, of half a millisecond or more,
	// and all of these small layouts can fall within one.
	if p.Layout <= 0 && runtime.GOOS != "windows" {
		t.Errorf("layout %v, want it measured", p.Layout)
	}
	if !raceEnabled {
		// The overlay formats its text twice a second; other frames
		// allocate nothing.
		// AllocsPerRun counts every goroutine, and goroutines left by
		// earlier tests can allocate meanwhile, so take the best of three.
		n := testing.AllocsPerRun(100, frame)
		for i := 0; i < 2 && n > 1; i++ {
			n = min(n, testing.AllocsPerRun(100, frame))
		}
		if n > 1 {
			t.Errorf("frames with the overlay made %v allocations on average, want at most 1", n)
		}
	}
}
