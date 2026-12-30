# ADR-007: a pixel engine beside Fish, in a module of its own

- Status: accepted (v1.14)
- Date: 2026-12-28

## Context

The evaluation of Fish for creative software listed parts of a painting
program's engine: tiles copied on write for undo, pixel memory outside
the Go heap, SIMD for blending and calling C libraries in batches. It
judged them the program's business rather than Fish's, since a UI kit
that carries a paint engine grows heavy, and the off-heap memory needs
code for each operating system, which ADR-001 keeps out of Fish's
packages. The user asked for them to be built anyway.

## Decision

1. They live in `github.com/Poseidoncode/fish/raster`, a module of its
   own in the `raster` folder, joined to Fish by `go.work`. Fish's
   packages don't import it, and `internal/depcheck` doesn't cover it, so
   it may use `syscall`, `unsafe`, `golang.org/x/sys` and cgo.
2. Everything in it is Experimental, like `canvas` and `dock`.
3. SIMD uses Go's experimental `simd` package only when built with
   `GOEXPERIMENT=simd`; every other build uses plain Go with the same
   results, which a test checks. A change of the `simd` API in a later Go
   breaks only that build.
4. Calling C is shown in `raster/cblend`, built only with cgo, rather than
   wired into the engine: which C library a program needs is its own
   choice.
5. It knows nothing of Gio. A program copies what changed into a
   `canvas.Image` (`Layer.Changed`, `Layer.CopyTo`).

## Consequences

- A program can keep an 8000 by 6000 image with undo in a scratch file,
  and pay for undo by the tiles a stroke touched.
- CI vets, checks and tests the module with the rest, and once more with
  `GOEXPERIMENT=simd`.
- The scratch file on Windows uses `CreateFileMapping`; it was only
  cross-compiled, not run.
