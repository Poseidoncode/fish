// SPDX-License-Identifier: Apache-2.0

// Command gpushader shows a picture drawn by a shader of the program's
// own, inside a Fish window, through Loaves' paint.CustomImage:
// the way out for filters and effects too slow to run on the CPU. Number
// fields set the shader's zoom and hue, and each change redraws it.
//
// Its shader is written for OpenGL ES, which Loaves uses on Linux and
// Android:
//
//	go run ./examples/gpushader
//
// On Windows
// (Direct3D 11) and macOS (Metal) the window opens and the picture stays
// empty, since a shader for those APIs is not written.
package main
