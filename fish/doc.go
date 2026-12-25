// SPDX-License-Identifier: Apache-2.0

/*
Package fish is a modern widget and theme library for Gio.

It builds on Gio's core packages (layout, op, io, widget state) and replaces
the look of widget/material with a contemporary design system:

  - design tokens for color, typography, spacing, radius, elevation and motion
  - light and dark color schemes generated from a single accent color
  - components with hover, press, focus and disabled states and smooth,
    eased transitions

Usage follows Gio's conventions. Widget state (widget.Clickable, widget.Bool,
widget.Editor, ...) is owned by your program, and fish styles are constructed
for each frame:

	th := fish.NewTheme()
	...
	fish.Button(th, &save, "Save").Layout(gtx)
	fish.OutlineButton(th, &cancel, "Cancel").Layout(gtx)
	fish.Switch(th, &wifi, "Wi-Fi").Layout(gtx)

Animations need no extra state: the Theme remembers the in-flight
transitions of each widget, keyed by its state pointer. Use one Theme per
window, and lay out the window's content inside Theme.Root so popups stay
in the window, focus rings appear only for keyboard focus and Theme.RTL
takes effect:

	th.Root(gtx, content)

Theme.Strings, Theme.Density, Theme.RTL and Theme.SetHighContrast adapt
every component to a language, a density and a contrast level. Value and
Binding connect widgets to data that may change on other goroutines.

Boundary replays the drawing of a part of the window while nothing it
depends on changes, and lays it out live while a Value it reads changes,
the pointer is over it, or a widget inside has focus or is animating:

	var section fish.Boundary
	...
	section.Layout(gtx, th, content, count, name) // count, name are Values
*/
package fish
