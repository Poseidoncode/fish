# ADR-006: packages for creative programs

- Status: accepted (v1.7); revisit when a program built on them ships
- Date: 2026-12-28

## Context

The creative-tools plan (docs/rfc/creative-tools.md) adds a canvas view
(v1.7), pen input (v1.8), a docking workspace (v1.9) and a study of
drawing with the GPU directly (v1.10). ADR-001 keeps the `fish` package's
API small and stable; ADR-003 decided where new packages live.

## Decision

1. **New packages sit beside `fish`, in the root module, Experimental.**
   `canvas` (v1.7) and `dock` (v1.9) import `fish` and Gio only;
   `internal/depcheck` holds them to that. Like `controls`, they need no
   module of their own until their API settles.
2. **What goes into `fish` itself** is what any program uses: the number
   field and shortcuts of v1.6. They are additions, marked Experimental
   in their documentation, so v1's promise is kept.
3. **Stock Gio stays enough.** Every package works on stock Gio v0.10.3.
   Features only the fork has, such as pen pressure (v1.8), are read
   where they exist; everywhere else the value that stock Gio implies is
   used (pressure 1 while pressed). Tests run on both.
4. **The canvas keeps pixels on the CPU** in 256-pixel tiles and sends
   only changed tiles to the GPU, through `paint.ImageOp`. Drawing with
   the GPU directly needs Gio's internal driver; v1.10 decides it from
   measurements on real GPUs
   (docs/rfc/gpu-canvas.md, `cmd/canvasbench`).
   Since v1.12, with the fork, tiles are `paint.DynamicImage`s updated in
   place; stock Gio keeps the `ImageOp` path.
   Since v1.13 the fork also has `paint.CustomImage`, for programs that
   draw with their own shaders; Fish adds no API for it, only
   `examples/gpushader`.

## How the canvas draws, and why

- Tiles of 256 by 256, transparent until painted. A dab sends its tile,
  and a neighbor's only when the dab reaches the shared edge.
- Each tile goes to the GPU with a one-pixel border copied from its
  neighbors, so smoothing reads across tile edges and no seam shows when
  zoomed. Upright, tiles are clipped to whole screen pixels shared with
  their neighbors. Turned, opaque inner tiles are drawn unclipped with
  their border, which covers their neighbors' smoothed edges; other
  tiles are clipped and reach one screen pixel into their right and
  bottom neighbors.
- Smaller copies (levels) halve the image until it fits in one tile, and
  are rebuilt for the tiles a change touched when they are next drawn.
  Zoomed out, the view draws the level that is at least as large as the
  screen needs, so an 8192-pixel image in view is 64 tiles, not 1,024.
- Tile copies for the GPU exist only for tiles drawn in the last frame.
- The checkerboard is drawn only under tiles with transparent pixels,
  and the background only around the image when upright: on a software
  renderer every layer over the whole view costs several milliseconds.

## The dock package (v1.9)

`dock` builds on `fish.SplitOf` rather than drawing its own splits, so
dividers behave the same everywhere. Moving panels uses Gio's drag and
drop (`io/transfer`), which needs no window coordinates: each group's
drop zones are transfer targets that hear the pointer enter and leave.
Two limits of Gio's drag and drop shaped it: a drag starts only while the
pointer is over the source (so a pressed tab's area grows to the whole
workspace), and the source hears no start (so the workspace notices the
drag from the pointer's own movement).

## Consequences

- Measured on a software renderer (bench/results/v1.7-canvas-*.txt): a
  4096-pixel image at 1:1 takes 11 ms a frame at rest and 13 ms with a
  brush dab each frame; turned, 21 ms. Real GPUs need measuring (v1.10's
  benchmark program).
- Translucent pixels at the seams of a turned view are drawn twice
  across about one screen pixel: a faint line can show in half-
  transparent paint while the view is turned.
- Gio cannot hide and lock the pointer, so drags end at the window's
  edge (number fields, zoom drags).
