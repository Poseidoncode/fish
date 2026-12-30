// SPDX-License-Identifier: Apache-2.0

/*
Package dock arranges a program's panels in a docking workspace, as
drawing and design programs do: groups of panels shown as tabs, in splits
that the user resizes, and panels that the user drags to another group,
to a group's side to split it, or along the tabs to reorder them.

	var ws dock.Workspace
	ws.Root = dock.Row(0.2, dock.Group("tools"),
		dock.Row(0.75, dock.Group("canvas"), dock.Column(0.5, dock.Group("layers", "history"), dock.Group("color"))))
	...
	dock.WorkspaceOf(th, &ws,
		dock.Panel{ID: "tools", Title: "Tools", Content: tools},
		dock.Panel{ID: "canvas", Title: "Canvas", Content: canvas},
		...
	).Layout(gtx)
	if ws.Changed() {
		data, _ := ws.Save() // JSON; ws.Load restores it
	}

Splits are fish.SplitOf, so dividers move with the pointer and the
keyboard. Dragging uses Gio's drag and drop, so it works the same with a
mouse, a pen and touch. Tabs take focus with Tab and switch with the
arrow keys.

# Stability

Experimental: this package may change in any v1.x release; Fish's v1
compatibility promise does not cover it. See
docs/rfc/creative-tools.md.
*/
package dock
