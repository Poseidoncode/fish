// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// TestReplayKeepsSliderNode checks that a slider stays in the screen
// reader tree while its Boundary replays its drawing. Stock Gio drops the
// node of an area whose handler asked for no clicks that frame, and a
// replayed slider doesn't ask.
func TestReplayKeepsSliderNode(t *testing.T) {
	th := NewTheme()
	var f widget.Float
	var b Boundary
	var r input.Router
	var ops op.Ops
	now := time.Unix(1e6, 0)
	for fr := 0; fr < 8; fr++ {
		ops.Reset()
		now = now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(400, 300)), Source: r.Source()}
		th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			return b.Layout(gtx, th, Slider(th, &f).WithLabel("Volume").Layout)
		})
		r.Frame(&ops)
		found := false
		var walk func(ns []input.SemanticNode)
		walk = func(ns []input.SemanticNode) {
			for _, n := range ns {
				found = found || n.Desc.Label == "Volume"
				walk(n.Children)
			}
		}
		walk(r.AppendSemantics(nil)[:1])
		if !found {
			t.Fatalf("frame %d (replaying %v): the slider isn't in the tree", fr, b.Replaying())
		}
	}
	if !b.Replaying() {
		t.Fatal("the boundary never replayed")
	}
}

// TestLabelNodeFitsText checks that a label's screen reader node covers
// its text, not the whole height offered, which inside a list is about a
// million pixels.
func TestLabelNodeFitsText(t *testing.T) {
	th := NewTheme()
	var r input.Router
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Now: time.Unix(1e6, 0), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(400, 1e6)}, Source: r.Source()}
	dims := Text(th, Body, "Hello").Layout(gtx)
	r.Frame(&ops)
	var h int
	var walk func(ns []input.SemanticNode)
	walk = func(ns []input.SemanticNode) {
		for _, n := range ns {
			if n.Desc.Label == "Hello" {
				h = n.Desc.Bounds.Dy()
			}
			walk(n.Children)
		}
	}
	walk(r.AppendSemantics(nil)[:1])
	if h == 0 || h > dims.Size.Y+2 {
		t.Errorf("the label's node is %d pixels high; its text %d", h, dims.Size.Y)
	}
}
