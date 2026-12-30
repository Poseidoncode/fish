// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"

	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// TestSliderAccessibleName checks that screen readers get a slider's name
// and its value, and a range slider's.
func TestSliderAccessibleName(t *testing.T) {
	th := NewTheme()
	var f widget.Float
	f.Value = 0.65
	var rs RangeSlider
	rs.Low, rs.High = 0.2, 0.8
	var r input.Router
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(300, 200)), Source: r.Source()}
	Column(gtx, S4,
		Slider(th, &f).WithLabel("Volume").Layout,
		RangeSliderOf(th, &rs).WithLabel("Price").Layout,
	)
	r.Frame(&ops)
	found := map[string]string{}
	for _, n := range r.AppendSemantics(nil) {
		if n.Desc.Label != "" {
			found[n.Desc.Label] = n.Desc.Description
		}
	}
	if found["Volume"] != "65%" {
		t.Errorf("slider: label Volume has description %q, want 65%%", found["Volume"])
	}
	if found["Price"] != "20% – 80%" {
		t.Errorf("range slider: label Price has description %q, want 20%% – 80%%", found["Price"])
	}
}
