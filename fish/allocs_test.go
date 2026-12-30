// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"os"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// TestSteadyFrameAllocations keeps common components free of
// allocations in frames where nothing changes, as go-gui gates its hot
// paths: a frame that allocates feeds the garbage collector, which then
// costs pauses while animating.
func TestSteadyFrameAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector adds allocations")
	}
	th := NewTheme()
	var (
		ops     op.Ops
		clicks  [8]widget.Clickable
		enum    widget.Enum
		group   ButtonGroup
		picker  ColorPicker
		menuBar MenuBar
		date    DatePicker
		tree    Tree
		ttable  Tree
		val     = NewValue(3)
		bound   Boundary
	)
	roots := []*TreeNode{{Label: "src", Children: []*TreeNode{{Label: "main.go"}, {Label: "app.go"}}}}
	roots[0].Open = true
	troots := []*TreeNode{{Label: "src", Value: "2 files", Children: []*TreeNode{{Label: "main.go", Value: "4 KB"}}}}
	troots[0].Open = true
	tcols := []TableColumn{{Title: "Name"}, {Title: "Size", Align: text.End}}
	tcell := func(gtx layout.Context, n *TreeNode, col int) layout.Dimensions {
		return Text(th, Body, n.Value.(string)).Layout(gtx)
	}
	menus := []MenuGroup{{Title: "File", Items: []MenuNode{{MenuItem: MenuItem{Label: "Open"}}}}, {Title: "Edit"}}
	swatches := []color.NRGBA{{R: 200, A: 255}, {G: 200, A: 255}, {B: 200, A: 255}}
	now := time.Unix(1e6, 0)
	frame := func() {
		ops.Reset()
		now = now.Add(time.Second) // past every animation
		gtx := layout.Context{Ops: &ops, Now: now, Constraints: layout.Constraints{Max: image.Pt(1200, 2000)}, Metric: unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5}}
		Column(gtx, 8,
			func(gtx layout.Context) layout.Dimensions {
				return Row(gtx, layout.Middle, 8,
					Button(th, &clicks[0], "Save").Layout,
					func(gtx layout.Context) layout.Dimensions {
						return Tooltip(th, &clicks[1], "Help").Layout(gtx, IconButton(th, &clicks[1], nil, "Help").Layout)
					},
					Badge(th, Info, "New").Layout,
					Avatar(th, "Ada Lovelace").Layout,
				)
			},
			Divider(th),
			func(gtx layout.Context) layout.Dimensions {
				return Wrap(gtx, 8, Label(th, "one").Layout, Label(th, "two").Layout, Label(th, "three").Layout)
			},
			func(gtx layout.Context) layout.Dimensions {
				return Grid(gtx, 3, 8, Label(th, "a").Layout, Label(th, "b").Layout, Label(th, "c").Layout, Label(th, "d").Layout)
			},
			func(gtx layout.Context) layout.Dimensions {
				return Row(gtx, layout.Middle, 8,
					Radio(th, &enum, "a", "A").Layout,
					Radio(th, &enum, "b", "B").Layout,
				)
			},
			func(gtx layout.Context) layout.Dimensions {
				li := ListItem(th, &clicks[2], "Title", "Subtitle")
				return li.Layout(gtx)
			},
			ButtonGroupOf(th, &group, groupLabels...).Layout,
			Stepper(th, &clicks[3], 1, stepLabels...).Layout,
			ColorPickerOf(th, &picker, swatches...).Layout,
			MenuBarOf(th, &menuBar, menus...).Layout,
			Calendar(th, &date).Layout,
			TopAppBar(th, "Inbox").Layout,
			func(gtx layout.Context) layout.Dimensions {
				return TreeView(th, &tree, roots...).Layout(gtx)
			},
			func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.Y = 200
				return TreeTable(th, &ttable, tcols, tcell, troots...).Layout(gtx)
			},
			func(gtx layout.Context) layout.Dimensions {
				return bound.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
					return TableText(th, "cached", text.Start)(gtx)
				}, val)
			},
		)
	}
	for i := 0; i < 10; i++ {
		frame()
	}
	if out := os.Getenv("FISH_PROF"); out != "" {
		runtime.MemProfileRate = 1
		for i := 0; i < 100; i++ {
			frame()
		}
		runtime.GC()
		runtime.GC()
		f, _ := os.Create(out)
		pprof.Lookup("allocs").WriteTo(f, 0)
		f.Close()
	}
	if n := testing.AllocsPerRun(20, frame); n > 0 {
		t.Errorf("a steady frame of common components made %.0f allocations, want 0", n)
	}
}

// Labels kept in variables: a list written out in the call would be a new
// slice in every frame.
var (
	groupLabels = []string{"Day", "Week", "Month"}
	stepLabels  = []string{"Cart", "Address", "Pay"}
)
