// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"testing"

	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/text"
)

// TestTableKeyFollowsSelection filters a table and checks that the
// selection stays on the same record when TableStyle.Key is set.
func TestTableKeyFollowsSelection(t *testing.T) {
	h := newHarness(false)
	ids := []int{10, 11, 12, 13, 14, 15}
	rows := ids
	var tb Table
	cols := []TableColumn{{Title: "ID"}}
	w := func(gtx layout.Context) layout.Dimensions {
		ts := DataTable(h.th, &tb, cols, len(rows), func(gtx layout.Context, row, col int) layout.Dimensions {
			return TableText(h.th, "row", text.Start)(gtx)
		})
		ts.Key = func(row int) any { return rows[row] }
		return ts.Layout(gtx)
	}
	h.frame(w)
	tb.Selected = 4 // id 14
	h.frame(w)
	rows = []int{11, 13, 14} // a filter keeps 14 at index 2
	h.frame(w)
	if tb.Selected != 2 {
		t.Fatalf("selection %d after filtering, want 2 (id 14)", tb.Selected)
	}
	rows = []int{11, 13} // 14 is filtered out
	h.frame(w)
	if tb.Selected != -1 {
		t.Errorf("selection %d after its row was filtered out, want -1", tb.Selected)
	}
}

func TestSearchChanged(t *testing.T) {
	h := newHarness(false)
	var s Search
	w := SearchBar(h.th, &s, "Search").Layout
	h.frame(w)
	if s.Changed() {
		t.Fatal("changed before typing")
	}
	h.router.Source().Execute(key.FocusCmd{Tag: &s.Editor})
	h.frame(w)
	h.router.Queue(key.EditEvent{Text: "tai"})
	h.frame(w)
	if !s.Changed() {
		t.Fatal("typing did not report a change")
	}
	if s.Changed() {
		t.Error("Changed did not reset")
	}
	if _, ok := s.Submitted(); ok {
		t.Error("typing reported a submitted query")
	}
}

func TestWithSystemFonts(t *testing.T) {
	th := NewTheme(WithSystemFonts(false))
	if !th.noSystem {
		t.Fatal("WithSystemFonts(false) did not take effect")
	}
	th.AddFallbackFonts()
	if !th.noSystem {
		t.Error("AddFallbackFonts brought back the system fonts")
	}
	h := newHarness(false)
	h.th = th
	if d := h.frame(Text(th, Body, "Hello").Layout); d.Size.X == 0 {
		t.Error("no text laid out without system fonts")
	}
}
