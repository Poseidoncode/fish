// SPDX-License-Identifier: Apache-2.0

// Package raster is a pixel engine for painting programs: the part the
// evaluation of Fish for creative software left to programs rather than to
// Fish itself. It is a module of its own, so Fish's packages stay small
// and free of operating-system code.
//
//   - Layer keeps an image in tiles of 256 by 256 pixels, premultiplied
//     RGBA, transparent until painted. Tiles are copied on write: a
//     Snapshot shares them, and only the tiles painted after it are
//     copied.
//   - History is undo and redo over snapshots, with a memory limit; a
//     stroke that touched three tiles costs three tiles, whatever the
//     image's size.
//   - Store decides where tile pixels live: on the Go heap, or in a
//     scratch file mapped into memory (NewScratchStore), outside the
//     heap, the way paint programs use a scratch disk.
//   - BlendOver composites premultiplied pixels, with SIMD where the Go
//     toolchain offers it (GOEXPERIMENT=simd) and plain Go otherwise.
//     Without the experiment BlendOver is the plain Go loop: build with
//     GOEXPERIMENT=simd (Go 1.26 or newer) to get the SIMD one. On an
//     Apple M1 a 256 by 256 tile takes 253 µs without it and 68 µs with
//     it, against 56 µs for cblend.Over called once per tile.
//   - Package cblend calls C once per tile rather than once per pixel,
//     for programs that bring C libraries.
//
// To show a layer, copy its changed part into a canvas.Image (package
// github.com/Poseidoncode/fish/canvas) with Layer.CopyTo inside
// canvas.Image.Paint.
//
// Experimental: the module is versioned on its own (raster/v0.x) and may
// change in any release; see ADR-007 and docs/rfc/creative-tools.md.
package raster
