// SPDX-License-Identifier: Apache-2.0

package dock

import (
	"image"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// FuzzLoad checks that no layout file, however damaged, makes Load
// panic, and that a loaded layout lays out.
func FuzzLoad(f *testing.F) {
	f.Add([]byte(`{"root":{"panels":["a","b"]}}`))
	f.Add([]byte(`{"root":{"axis":1,"first":{"panels":["a"]},"second":{"panels":["b"]}},"floating":[{"group":{"panels":["c"]}}]}`))
	f.Add([]byte(`{"panels":["a"],"active":3}`))
	f.Add([]byte(`{"root":null,"floating":[{"group":{"panels":["x"],"active":-5}}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		h := &harness{th: fish.NewTheme()}
		if err := h.w.Load(data); err != nil {
			return
		}
		if _, err := h.w.Save(); err != nil {
			t.Fatalf("Save after Load: %v", err)
		}
		h.frames(2)
		for _, fl := range h.w.Floating {
			h.ops.Reset()
			gtx := layout.Context{Ops: &h.ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(300, 200)), Source: h.r.Source()}
			WorkspaceOf(h.th, &h.w, h.panels()...).FloatLayout(gtx, fl)
		}
	})
}
