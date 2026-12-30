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

# Goroutines

A window's frame loop owns its Theme and all widget state: lay out,
read state and call Theme methods (SetDark, SetAccent, AddFallbackFonts,
Override, ...) only from the goroutine that handles that window's
events. A Theme must not be shared by two windows or used by two
goroutines at once.

To show data produced elsewhere, such as a network reply or a sensor
reading, store it in a Value from any goroutine and call the window's
Invalidate; widgets and Boundaries that read the Value update in the next
frame. Binding and EditorBinding connect a Value to a widget's state in
both directions. Everything else in this package is for the frame loop
only.

# Stability

Fish follows semantic versioning from v1.0.0: the exported API of this
package, fish/files and fish/fonts will not change incompatibly within
v1. Removals wait for v2.

Anything whose documentation starts with or says Experimental is not
covered, and may change or be removed in any minor release: in this
package NumberField, NumberInput, Shortcuts and their types,
Theme.TakesText, Theme.KeyFocused, FocusRing and Theme.IsolatePresses.
The controls, canvas and dock packages are Experimental as a whole;
charts and raster are modules of their own, versioned at v0.x. See
docs/adr/001-scope-and-rules.md.
*/
package fish
