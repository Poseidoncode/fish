// SPDX-License-Identifier: Apache-2.0

//go:build !goexperiment.simd

package raster

func blendOver(dst, src []byte) { blendOverGo(dst, src) }

func simdOn() bool { return false }
