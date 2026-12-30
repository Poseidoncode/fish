# RFC: tools for creative programs

- Status: accepted (plan from the evaluation "Fish 與 Gio 做專業創作軟體：建議評估")
- Date: 2026-12-28
- Stability: everything here is Experimental until a program built on it
  has shipped. Fish's v1 promise covers `fish`, `fish/files` and
  `fish/fonts`; new parts of `fish` that this RFC adds say Experimental in
  their documentation, and new packages are Experimental as a whole.

## Goal

The parts that drawing, photo and design programs need and Fish lacks,
in the order the evaluation recommends:

1. **Number fields and shortcuts** (v1.6, in `fish`). `NumberInput`, a
   field that the user drags sideways to change, clicks to type into,
   and steps from the keyboard; `Shortcuts`, the window's command keys
   and spring-loaded tool keys (hold Space for the hand tool, release to
   go back).
2. **A canvas view** (v1.7, new package `canvas`). Zoom about the
   pointer, pan, rotate, a checkerboard under transparent pixels, a pixel
   grid when zoomed in, and an image cut into tiles so a brush stroke
   uploads only the tiles it touched. Stock Gio is enough.
3. **Pen pressure and tilt** (v1.8). Gio reports neither. The fork gets
   them, Windows first; Fish reads them where they exist and falls back
   to pressure 1 everywhere else, so programs work on stock Gio.
4. **A docking workspace** (v1.9, new package `dock`), built on
   `fish.SplitOf`: panels in tab groups that the user drags between
   splits, with the layout saved and restored.
5. **A way to draw the canvas with the GPU directly** (v1.10). Gio keeps
   its GPU driver internal. This step is a design and a benchmark to run
   on real GPUs first, so the decision rests on numbers.

## Non-goals

Fish does not become a paint engine. Brushes, layers, blend modes, color
management, file formats and undo of image edits belong to the program.
`canvas` shows pixels and turns pointer input into image coordinates;
`dock` arranges panels. Neither knows what is drawn.

## 1. NumberInput and Shortcuts

### NumberInput

```go
var size fish.NumberField // Value float64
n := fish.NumberInput(th, &size, "Size")
n.Min, n.Max, n.Unit = 1, 500, "px"
n.Layout(gtx)
if size.Changed() { ... }
```

- Drag sideways: one `Step` per `DragDistance` (4 dp), Shift ten times
  faster, Alt ten times slower. The pointer's speed doesn't matter, so a
  slow hand gets exact values. Changing the modifier mid-drag continues
  from the current value, without a jump.
- A drag leaves the keyboard focus where it was, usually on the canvas,
  so the canvas keeps its shortcuts. A click without moving edits the
  value as text with all of it selected; typing a digit into a focused
  field does the same with that digit.
- Typed values may be sums (`1920/2`, `64+8`, `2*(3+4)`), use the
  theme's decimal mark, may have group marks and may end with the unit.
  Enter or leaving the field keeps a value that reads; Escape and text
  that doesn't read keep the old one.
- Arrow keys step it, Shift by ten steps; Home and End go to `Min` and
  `Max`. Space is left to shortcuts, Enter edits.
- `Min`/`Max` clamp and show the value's place in its range as a fill;
  a range around zero fills from zero. Values are rounded to `Decimals`.
- Screen readers hear the label and the value.

Not done: an endless drag that warps the pointer back, as Blender does.
Gio can neither hide-and-lock nor move the pointer. A long drag ends at
the window's edge; Shift covers large ranges.

### Shortcuts

```go
var keys fish.Shortcuts
keys.Add("undo", fish.Shortcut{key.ModShortcut, "Z"})
keys.Add("redo", fish.Shortcut{key.ModShortcut | key.ModShift, "Z"}, fish.Shortcut{key.ModShortcut, "Y"})
keys.AddSpring("hand", fish.Shortcut{Name: key.NameSpace})
...
th.Root(gtx, func(gtx C) D {
	d := content(gtx)
	for _, e := range keys.Update(gtx, th) { ... }
	return d
})
```

- Commands fire on each press, repeats included, with exactly the bound
  modifiers.
- Spring keys report `ShortcutHold` when they go down, then
  `ShortcutTap` when they come up within `TapTime` (250 ms: keep the
  tool) or `ShortcutRelease` after a longer hold (go back). Repeats are
  ignored, including X11's release-press pairs: a release counts only
  after 30 ms without a new press. Modifiers may come and go during a
  hold. `Reset` ends holds when the window loses focus, since the key's
  release then goes elsewhere.
- Order decides who gets a key: widgets that use a key while focused,
  such as a button and Space, take it first, because `Update` runs after
  the content. While a text field has focus, keys without Ctrl, Cmd,
  Alt or Super are typing; Fish's fields report it, and
  `Theme.TakesText` lets your own `widget.Editor` do the same.
- `Label` and `Shortcut.String` write keys for menus: `Ctrl+Shift+Z`, or
  `⇧⌘Z` where the command key is Cmd.

Not done: user-editable key maps and a command palette. They need a
place to save settings, which is the program's.

## 2. The canvas package

```go
img := canvas.NewImage(4096, 4096)
var view canvas.View
...
view.Navigate = canvas.Draw // or Pan, Rotate, Zoom, e.g. while Space is held
for {
	e, ok := view.Update(gtx)
	if !ok {
		break
	}
	// e.Pos in image pixels, e.Pressure, e.Kind; paint with img.Paint
}
canvas.ViewOf(th, &view, img).Layout(gtx)
```

- `Image`: tiles of 256 pixels, premultiplied RGBA. `Paint(r, func(dst))`
  hands out the tiles under r with image coordinates, so `draw.Draw` and
  per-pixel loops work unchanged; `Fill`, `Clear`, `RGBAAt`, `ToRGBA`,
  `FromImage`. `Snapshot` and `Restore` copy tiles for undo and return
  the redo copy.
- `View`: `Zoom`, `Rotation`, `Offset`; `ZoomAt`, `RotateAt`, `PanBy`,
  `SetZoom`, `SetRotation`, `Fit`, `ToImage`, `ToView`, `Transform`.
  Zoom from 1/64 to 256.
- Input: the middle button pans; the wheel scrolls, and zooms about the
  pointer with Ctrl or Cmd (`WheelZoom` makes it always zoom); two
  fingers pan, pinch and twist, and a stroke the first finger began is
  cancelled; `Navigate` makes the primary button pan, rotate (Shift snaps
  to 15°) or zoom. A press on the canvas takes keyboard focus, so text
  fields let go of the keys and shortcuts work.
- Drawing: checkerboard of constant screen size under transparent
  pixels, nearest-neighbor pixels from 2x (`Smooth` blends), a line
  around every pixel from 8x (`GridZoom`), the image's edge.
- `examples/paint` puts it together with v1.6: brush and eraser with
  pressure, spring keys (Space pans, R turns, Z zooms; a tap keeps the
  tool), number fields, undo through snapshots.

Design reasons and measurements: ADR-006.

### Presses on the canvas (v1.11)

With `Theme.Root`, any press refreshes every `fish.Boundary`, so a button
can change what another part shows. Painting presses all the time, so
`Theme.IsolatePresses` marks an area whose presses concern only itself:
Root matches the press it sees with the one the area saw (same pointer,
same time) and leaves the boundaries alone. `canvas.ViewStyle` isolates
its presses unless `SharePresses` is set.

## 3. Pens

Gio v0.10.3 has no pen: Windows sends pens as touches, Android styluses
as touches, and nothing reports pressure. The fork's branch `pen-input`
adds:

- `pointer.Pen`, a source that hovers like the mouse (the router sends it
  Enter, Move and Leave without a press; `Click`, `Editor`, `Selectable`
  and `Enum` treat it like the mouse).
- `Event.Pressure` (0 to 1, and 1 while touching for pens without
  pressure), `Event.Tilt` (degrees toward +X and +Y), `Event.Twist`
  (degrees) and `Event.Eraser`.
- Windows: `GetPointerPenInfo` for every pen message,
  `GetPointerPenInfoHistory` for the readings between messages, and the
  himetric position for fractions of a pixel, checked against the whole
  pixel. Android: pressure, `AXIS_TILT` with the orientation, the eraser
  tool, the stylus button, hovering.

Fish compiles against stock Gio, which lacks these fields, so it reads
them in a file built only with the tag `fishgio`:

- `canvas.Event` gains `Tilt`, `Twist`, `Pen` and `Eraser`; `Pressure`
  comes from the pen with the tag, and stays 1 while pressed without it.
- `canvas.PenPressure()` reports which build this is, so a program can
  say why pressure does nothing.
- `examples/paint`: pressure sets the size, the flow or both; pressure
  is blended between readings along the stroke; the eraser end erases.

Tests: the fork's `app/pen_test.go` and `io/input/pen_test.go`; Fish's
`canvas/pen_fishgio_test.go` and `examples/paint/studio/pen_fishgio_test.go`
run in the fork leg with the tag (`go test -tags fishgio`). The Windows
code is cross-compiled only and the Android code not compiled here; both
need a device with a pen. macOS (`NSEvent.pressure`, tilt), X11
(XInput2 valuators) and Wayland (`zwp_tablet_v2`) come next.

## 4. The dock package

```go
var ws dock.Workspace
ws.Root = dock.Row(0.26, dock.Column(0.68, dock.Group("brush"), dock.Group("view", "history")), dock.Group("canvas"))
...
dock.WorkspaceOf(th, &ws,
	dock.Panel{ID: "canvas", Title: "Canvas", Content: canvasView},
	dock.Panel{ID: "brush", Title: "Brush", Content: brushPanel},
	dock.Panel{ID: "history", Title: "History", Content: history, Closable: true},
	...
).Layout(gtx)
if ws.Changed() {
	data, _ := ws.Save() // JSON
}
```

- `Node` is the layout: a split (`Row`, `Column`, with `Ratio`) or a
  group of panels shown as tabs (`Group`, with `Active`). It marshals to
  JSON; `Load` drops unknown and repeated panels and empty groups, so a
  layout saved by an older version can't break a newer one.
- Splits are `fish.SplitOf`, so dividers move with the pointer and the
  keyboard and keep `MinPanel` (120 dp).
- Tabs: a press brings a panel to the front; Tab focuses a tab and the
  arrow keys move along the group; closable panels have a close button
  (`Closed` reports it, `Show` brings a panel back).
- Dragging a tab shows drop zones over every group: its middle (a tab of
  that group), its four sides (a new group there, taking 30% of the
  space) and its tabs (before that tab, or at the end). The place the
  panel would take is shaded. The move happens after the frame's layout,
  and empty groups and one-sided splits are removed.
- Dragging uses Gio's drag and drop (`io/transfer`), so mouse, pen and
  touch work alike. Gio starts a drag only while the pointer is over the
  source, so while a tab is pressed its area covers the whole workspace,
  passing the pointer through; a quick first move, or one that lands on
  the close button, still starts the drag. Drops are read in every frame,
  because the drop can arrive after the dragged tab has ended the drag.
- `examples/paint` uses it: Brush, View, History and Keys panels around
  the canvas, the layout kept in the user's configuration folder.

Floating panels (v1.16): a panel with `Floatable` has a button on its tab
that puts it in a window of its own, and dragging its tab out of the
workspace does the same; in that window the button puts it back, and so
does closing the window. `Workspace.Floating` keeps the floating groups
and their window sizes, and `Save` writes them (`Load` still reads the
older form). `dock.FloatWindows` opens and closes the windows: each runs
its own event loop on its own goroutine and lays out holding a lock that
the main window's loop holds too, since the panels share the program's
state; each window's frame asks the other windows for one, without
asking back. Gio can't place windows or drag between them, so windows
open where the system puts them and a panel goes back with its button.
Handle a panel's buttons inside its content (as `examples/paint` does),
since a button's clicks reach only the window that shows it.

Not done: a preview of the dragged tab under the pointer.

## 5. Drawing the canvas with the GPU

A design and a measuring tool, not code in `canvas`:
docs/rfc/gpu-canvas.md lists four ways (keep CPU tiles; a fork op that
updates part of a texture; a fork op that lets a program draw with the
GPU inside a frame; a program drawing the whole window itself), what each
costs, and which measurements choose between them. `cmd/canvasbench`
takes those measurements in a real window on the machine's own GPU: ten
scenarios from a still 4096 image to a filter changing every visible
pixel each frame, with frame intervals, layout and rendering times, and
the share of frames over 16.7 ms and 8.3 ms.

The numbers from this repository's machine come from a software renderer
and only show that a full-view filter is the costly case. The decision
waits for runs on real GPUs; until then pixels stay on the CPU.

## 6. A pixel engine (v1.14, module `raster`)

The evaluation left these to programs; they were built on request, in a
module of their own (ADR-007):

- `raster.Layer`: tiles of 256 by 256, premultiplied, copied on write.
  `Snapshot` shares tiles; painting after it copies only the tiles
  painted.
- `raster.History`: undo and redo of committed steps, which share tiles,
  with a memory limit that forgets the oldest steps.
- `raster.ScratchStore`: tile memory in a file mapped into memory (mmap,
  or `CreateFileMapping` on Windows), outside the Go heap, removed on
  close.
- `raster.BlendOver`: source-over blending with Go's experimental `simd`
  package under `GOEXPERIMENT=simd`, plain Go otherwise, same results.
  On this machine (AVX-512) a 256 by 256 tile blends in 18 µs with SIMD
  and 268 µs without.
- `raster/cblend`: the same blend in C, one call per tile; one call per
  pixel is five times slower (443 µs and 2.26 ms a tile).
