// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"

	"github.com/Poseidoncode/loaves/io/key"

	"github.com/Poseidoncode/fish/examples/cookbook/internal/cooktest"
	"github.com/Poseidoncode/fish/fish"
)

func TestLargeTable(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th, makeOrders(100_000))
	win := cooktest.New(1000, 720)
	win.Frames(2, th, u.Layout)
	if len(u.view) != 100_000 {
		t.Fatalf("view has %d rows", len(u.view))
	}

	// Select a record, then type in the search box: the selection stays
	// on the record while it matches.
	u.table.Selected = 10
	win.Frame(th, u.Layout)
	id := u.orders[u.selected()].ID
	want := u.orders[u.selected()].City
	win.Focus(&u.search.Editor)
	win.Frame(th, u.Layout)
	win.Router.Queue(key.EditEvent{Text: strings.ToLower(want)})
	win.Frames(2, th, u.Layout)
	if len(u.view) == 0 || len(u.view) >= 100_000 {
		t.Fatalf("searching %q left %d rows", want, len(u.view))
	}
	for _, i := range u.view {
		if !strings.EqualFold(u.orders[i].City, want) && !strings.Contains(u.orders[i].search, strings.ToLower(want)) {
			t.Fatalf("order %d does not match %q", u.orders[i].ID, want)
		}
	}
	if i := u.selected(); i < 0 || u.orders[i].ID != id {
		t.Errorf("the selection did not follow order %d", id)
	}

	win.Save(t, "large-table")
	// Sort by total, largest first.
	u.table.SortColumn, u.table.SortDescending = 3, true
	u.table.Resort()
	win.Frame(th, u.Layout)
	if i := u.selected(); i < 0 || u.orders[i].ID != id {
		t.Errorf("sorting lost the selection of order %d", id)
	}
}

// Filtering again reuses the view, so typing in the search box does not
// allocate a new slice of 100,000 indices every time.
func TestRefilterReusesMemory(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th, makeOrders(100_000))
	win := cooktest.New(1000, 720)
	win.Frames(3, th, u.Layout)
	allocs := testing.AllocsPerRun(20, func() { u.filter(u.query) })
	if allocs > 0 {
		t.Errorf("filtering again allocates %v times", allocs)
	}
}
