// SPDX-License-Identifier: Apache-2.0

package dock_test

import (
	"fmt"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/dock"
	"github.com/Poseidoncode/fish/fish"
)

func panel(gtx layout.Context) layout.Dimensions {
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

// A workspace with tools on the left, the canvas in the middle and two
// tabbed groups on the right. Save the layout when it changes.
func ExampleWorkspaceOf() {
	th := fish.NewTheme()
	var ws dock.Workspace
	ws.Root = dock.Row(0.2, dock.Group("tools"),
		dock.Row(0.75, dock.Group("canvas"),
			dock.Column(0.5, dock.Group("layers", "history"), dock.Group("color"))))
	_ = func(gtx layout.Context) layout.Dimensions {
		dims := dock.WorkspaceOf(th, &ws,
			dock.Panel{ID: "tools", Title: "Tools", Content: panel},
			dock.Panel{ID: "canvas", Title: "Canvas", Content: panel},
			dock.Panel{ID: "layers", Title: "Layers", Content: panel, Floatable: true},
			dock.Panel{ID: "history", Title: "History", Content: panel, Closable: true},
			dock.Panel{ID: "color", Title: "Color", Content: panel, Floatable: true},
		).Layout(gtx)
		if ws.Changed() {
			if data, err := ws.Save(); err == nil {
				_ = data // write it to the program's settings
			}
		}
		return dims
	}
}

// Load restores a saved layout and drops panels the program no longer
// has, here "brushes".
func ExampleWorkspace_Load() {
	var old dock.Workspace
	old.Root = dock.Row(0.3, dock.Group("brushes", "layers"), dock.Group("canvas"))
	data, _ := old.Save()

	var ws dock.Workspace
	if err := ws.Load(data, "layers", "canvas"); err != nil {
		fmt.Println(err)
	}
	fmt.Println(ws.Has("layers"), ws.Has("canvas"), ws.Has("brushes"))
	// Output: true true false
}
