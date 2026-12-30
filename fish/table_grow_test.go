// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"math/rand/v2"
	"slices"
	"sort"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
)

// TestTableGrowsSorted checks that a sorted table that gains rows ends in
// the order a full stable sort gives, also when old rows changed.
func TestTableGrowsSorted(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for trial := 0; trial < 300; trial++ {
		vals := make([]int, 1+r.IntN(40))
		for i := range vals {
			vals[i] = r.IntN(10)
		}
		var tb Table
		tb.SortColumn, tb.Selected = 0, -1
		tb.SortDescending = trial%2 == 1
		style := func() TableStyle {
			s := DataTable(NewTheme(), &tb, []TableColumn{{Title: "V", Sortable: true}}, len(vals), nil)
			s.Less = func(a, b, col int) bool { return vals[a] < vals[b] }
			return s
		}
		gtx := layout.Context{Ops: new(op.Ops)}
		style().update(gtx)
		for step := 0; step < 3; step++ {
			if trial%3 == 0 {
				vals[r.IntN(len(vals))] = r.IntN(10) // an old row changes too
			}
			for k := 1 + r.IntN(5); k > 0; k-- {
				vals = append(vals, r.IntN(10))
			}
			s := style()
			s.update(gtx)
			want := make([]int, len(vals))
			for i := range want {
				want[i] = i
			}
			sort.SliceStable(want, func(i, j int) bool { return s.less(want[i], want[j]) })
			if !slices.Equal(tb.order, want) {
				t.Fatalf("trial %d step %d: order %v, want %v (values %v)", trial, step, tb.order, want, vals)
			}
		}
	}
}
