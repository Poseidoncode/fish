// SPDX-License-Identifier: Apache-2.0

package printing

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// TestPreviewSteadyFrame keeps a print preview that doesn't change free
// of allocations.
func TestPreviewSteadyFrame(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector adds allocations")
	}
	th := fish.NewTheme(fish.WithSystemFonts(false))
	doc := Document{Pages: Paginate(8, report(th, 40)...)}
	var p Preview
	var ops op.Ops
	now := time.Unix(1e6, 0)
	frame := func() {
		ops.Reset()
		now = now.Add(time.Second)
		gtx := layout.Context{Ops: &ops, Now: now, Constraints: layout.Constraints{Max: image.Pt(600, 800)}, Metric: unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5}}
		PreviewOf(th, &p, doc).Layout(gtx)
	}
	for range 5 {
		frame()
	}
	if n := testing.AllocsPerRun(20, frame); n > 0 {
		t.Errorf("a steady frame made %.0f allocations, want 0", n)
	}
}
