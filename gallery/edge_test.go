// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// TestPagesAtOddSizes lays every page out in tiny, narrow, huge and
// zero-sized windows, at several densities and in both directions, and
// fails on a panic.
func TestPagesAtOddSizes(t *testing.T) {
	sizes := []image.Point{{0, 0}, {1, 1}, {40, 900}, {900, 40}, {320, 480}, {5000, 300}, {8000, 8000}}
	scales := []float32{0.5, 1, 3}
	for _, rtl := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			th := fish.NewTheme(fish.WithDark(dark))
			th.RTL = rtl
			a := New(th)
			var r input.Router
			var ops op.Ops
			now := time.Unix(1e6, 0)
			for _, p := range []Page{Overview, Buttons, Forms, Pickers, Navigation, Structure, Data, Content, Feedback, Foundations} {
				a.Page = p
				for _, sz := range sizes {
					for _, sc := range scales {
						for i := 0; i < 5; i++ {
							ops.Reset()
							now = now.Add(16 * time.Millisecond)
							gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: sc, PxPerSp: sc},
								Constraints: layout.Exact(sz), Source: r.Source()}
							func() {
								defer func() {
									if e := recover(); e != nil {
										t.Fatalf("page %s at %v, scale %v, rtl %v, dark %v: panic: %v", pageInfo[p].title, sz, sc, rtl, dark, e)
									}
								}()
								a.Layout(gtx)
							}()
							r.Frame(&ops)
						}
					}
				}
			}
		}
	}
}
