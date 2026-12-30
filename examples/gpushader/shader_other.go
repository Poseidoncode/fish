// SPDX-License-Identifier: Apache-2.0

//go:build !((linux || android) && cgo)

package main

import "github.com/Poseidoncode/loaves/op/paint"

// drawShader draws nothing: the shader is written for OpenGL ES, and here
// Gio uses Direct3D, Metal or WebGL without cgo.
func drawShader(paint.CustomTarget, params) {}
