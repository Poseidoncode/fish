# RFC: drawing the canvas with the GPU

- Status: way B done in v1.12 and way C in v1.13, both in Fish's Gio
  fork (`-tags fishgio`); which a program needs rests on real GPUs
- Part of: docs/rfc/creative-tools.md, section 5
- Measuring tool: `cmd/canvasbench`

## The question

The `canvas` package (v1.7) keeps every pixel on the CPU, in tiles of
256 by 256, and sends a changed tile to the GPU as a new
`paint.ImageOp`. That is simple, works on stock Gio, and is enough for
brushes. It may not be enough for work that changes many pixels every
frame: a live filter or adjustment over the whole view, very large
brushes, smudging, or blending many layers.

Should Fish draw the canvas with the GPU directly, and if so, how? This
RFC lists the ways, what each costs, and the measurements that decide
between them. It does not change any code in Fish or the fork.

## How a frame costs today

For each changed tile, the canvas copies the tile with a one-pixel
border (258 by 258 pixels, 266 KB) and makes a new `ImageOp`. Gio's
renderer (`gpu/gpu.go`, `texHandle`) then makes a new texture for it,
uploads the whole tile, and builds its mipmaps, because a new `ImageOp`
has a new handle. The old texture is freed at the end of the frame.

So a frame costs roughly:

- CPU: painting, plus copying each changed tile (in `canvas`);
- upload: 266 KB per changed tile, plus texture creation and mipmaps;
- drawing: one textured quad per visible tile (a 4096 image at 1:1 in a
  1600 by 1000 window shows up to 40 tiles).

A small dab changes one tile, so it is cheap. A filter over the visible
area changes every visible tile in every frame: about 10 MB of copies and
uploads per frame in a 1600 by 1000 window, more on a 4K display.

## What we measured, and what is still missing

`cmd/canvasbench` opens a real window and runs ten scenarios, from a
still image to a filter changing every visible pixel, on images of 4096
and 8192 pixels. For each it reports the frame interval (p50, p95, p99),
the time to lay out and record the frame, the time to render and present
it, and the share of frames over 16.7 ms (60 Hz) and 8.3 ms (120 Hz).

This machine has no GPU. With Mesa's software renderer (llvmpipe) in an
X11 window, `bench/results/v1.10-canvasbench-llvmpipe.txt`:

| Scenario | Frame p50 | Laying out | Rendering |
| --- | --- | --- | --- |
| Still 4096 image | 15.1 ms | 0.03 ms | 15.0 ms |
| 24 px dab each frame | 15.5 ms | 0.25 ms | 15.2 ms |
| 300 px dab each frame | 20.0 ms | 0.72 ms | 19.2 ms |
| Live filter, all visible pixels | 51.9 ms | 9.2 ms | 42.4 ms |
| Panning, turned 17° | 20.6 ms | 0.02 ms | 20.6 ms |

On the software renderer, even a still image takes 15 ms to draw, so
these numbers say little about the cost of uploads. What they do show:

- Laying out stays small, except for the filter (9 ms, mostly copying
  tiles), so the CPU side is not where a brush program will be slow.
- The filter is where the current design costs most, in both copying and
  uploading. That is the case a GPU path would help.

What is missing is the same table on real GPUs: one integrated (Intel or
Apple), one discrete, on Windows and macOS, and on a 120 Hz display if
possible. That decides the questions below.

## The ways

### A. Keep CPU tiles and `ImageOp` (today)

No change. Cheaper steps first, all inside Fish, if measurements ask
for them:

- smaller tiles for dabs (128), so a dab uploads a quarter as much;
- skip the border copy for tiles whose neighbors did not change;
- a filter that runs on the image's lower levels while the user drags
  a slider, and on full size when they let go.

Cost: small. Works on stock Gio. Does not help a filter at full size.

### B. Fork: update part of a texture

Add to the fork an image op whose pixels can change in place: the
program says which rectangle changed, and the renderer uploads only
that rectangle into the existing texture (`driver.Texture.Upload` already
takes an offset and a size) instead of making a new one. Mipmaps are
rebuilt for that texture, or the op asks for none.

- Fish keeps its tiles and its CPU painting; one tile becomes one
  texture that lives as long as the tile.
- A dab uploads a few kilobytes instead of 266 KB, and no texture is
  created or freed in a frame.
- On stock Gio, `canvas` keeps using `ImageOp` (build tag `fishgio`, as
  for pens), so stock stays enough.
- The fork change is small (an op, a field in the texture cache, a
  branch in `texHandle`) and could be offered upstream to Gio.

Cost: a small fork change and tests on every driver (OpenGL, Direct3D 11,
Metal, Vulkan). Helps dabs and big brushes. A full-view filter still
uploads every pixel each frame, only without the extra copies.

**Done in v1.12.** The fork's `paint.DynamicImage` (branch
`dynamic-image`) keeps its pixels and a record of the edited parts; its
texture stays across frames and each frame uploads the bounding box of
what changed. With `-tags fishgio`, `canvas` keeps one per tile and
copies only the dirty part of the tile and the border strips whose
neighbors changed; `canvas.DynamicTiles` reports it. On the software
renderer here, laying out a frame with a dab takes half as long (no
tile copies) and drawing is the same, since uploads there are memory
copies (`bench/results/v1.12-dynamic-tiles-llvmpipe.txt`). What it saves
on a real GPU (no texture created and freed per dab, kilobytes instead
of 266 KB) is for `canvasbench` to show.

### C. Fork: let a program draw with the GPU inside a frame

Add to the fork an op that runs program code with Gio's GPU device in the
middle of rendering: the program gets a render target, a viewport and the
transform, and draws with shaders of its own. The canvas would keep its
tiles in GPU textures and run brushes and filters as shaders.

- A filter becomes a shader pass: no CPU copies, no uploads.
- Blending layers, smudging and blur become possible at full size.
- It exposes Gio's internal driver API (`gpu/internal/driver`), which
  changes between Gio releases, and needs shaders for each backend (Gio
  compiles its own with `gioui.org/shader`).
- Undo, saving and reading pixels need the pixels back from the GPU.

Cost: large, in the fork and in Fish, and it ties Fish to the fork for
creative programs. Only worth it if measurements show B is not enough
for filters that matter.

**Done in v1.13.** The fork's `paint.CustomImage` (branch
`custom-image`) is an image whose draw function Gio calls during
rendering, when the image is first drawn and after `Invalidate`, with the
texture as the API in use sees it (`paint.CustomTarget`): an OpenGL
framebuffer with the context current, a Direct3D 11 render target view, a
Metal texture with the frame's command buffer, or a Vulkan image in the
color attachment layout with the frame's command buffer. Gio puts its own
state back afterwards. This is narrower than exposing Gio's driver:
programs bring their own shaders for the API they target, and Gio's
internal API stays internal, so the fork's change stays small (an op, an
interface each backend implements, about 300 lines).

`examples/gpushader` draws a picture with an OpenGL ES shader of its own
inside a Fish window, with number fields that redraw it. It was tested
headless with Mesa (OpenGL) and with lavapipe (Vulkan, drawing nothing);
the Direct3D 11 part was only cross-compiled and the Metal part was not
compiled here.

Still open: the canvas's tiles are not exposed to custom images, so a
filter over the canvas has to keep its own textures, and a shader written
once for every API needs a tool such as Gio's shader converter.

### D. Draw the whole window with a program's own GPU code

Gio already lets a program own rendering: `app.CustomRenderer(true)`,
with the program making its own GPU context and calling `gpu.New` and
`GPU.Frame` to draw Gio's ops into it. A program could draw its canvas
first with its own OpenGL or Vulkan code, then let Gio draw the
interface on top.

- No fork change.
- The program handles contexts, swap chains and resizing for each
  platform itself, which is most of what Gio's `app` package does.
- The canvas could only sit under the interface, not inside a dock
  panel that scrolls or clips.

Cost: large, and outside what Fish can offer as a package. Mentioned so
the choice is complete.

## How to decide

Run `go run ./cmd/canvasbench` (stock Gio) and
`go run -tags fishgio ./cmd/canvasbench` (with the fork) on each test
machine, with the window in front, and add the files to
`bench/results/` with the GPU and the display's refresh rate noted.

Then:

1. If `4k-dab` and `4k-big-brush` stay under the frame time (16.7 ms at
   60 Hz, 8.3 ms at 120 Hz) on an integrated GPU, keep **A**. Brush work
   is fine as it is.
2. If dabs or big brushes go over, and the rendering time grows with the
   number of changed tiles, do **B** in the fork, then measure again.
3. If `4k-filter` matters for the programs being built and stays over
   the frame time with B, consider **C**, starting with one filter as a
   shader behind an Experimental API, and write an ADR before starting.
4. **D** stays a program's own choice, not a Fish feature.

Until then, ADR-006's decision 4 holds: pixels stay on the CPU, and
`canvas` uses `paint.ImageOp`.

## Not in this RFC

- Colour management (wide gamut, HDR).
- Layers and blend modes as an API; they come with the first program
  that needs them, and their cost depends on the choice above.
