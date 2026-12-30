// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// TestSteadyFrameAllocations keeps a frame where nothing changes free of
// allocations, as Fish's other components are.
func TestSteadyFrameAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector adds allocations")
	}
	th := fish.NewTheme(fish.WithSystemFonts(false))
	var ed Editor
	var bar Toolbar
	ed.SetMarkdown("# Notes\n\nThe **oven** ran *hot*, ~~not~~ as planned; see `oven.log`.\n\n- one\n- two\n\n1. first\n\n> quoted")
	var ops op.Ops
	now := time.Unix(1e6, 0)
	frame := func() {
		ops.Reset()
		now = now.Add(time.Second)
		gtx := layout.Context{Ops: &ops, Now: now, Constraints: layout.Constraints{Max: image.Pt(800, 600)}, Metric: unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5}}
		fish.Column(gtx, 8, ToolbarOf(th, &bar, &ed).Layout, RichEditor(th, &ed, "Notes").Layout)
	}
	for range 5 {
		frame()
	}
	if n := testing.AllocsPerRun(20, frame); n > 0 {
		t.Errorf("a steady frame made %.0f allocations, want 0", n)
	}
}
