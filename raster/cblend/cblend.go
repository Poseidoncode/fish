// SPDX-License-Identifier: Apache-2.0

//go:build cgo

// Package cblend shows how a painting program calls C code, such as a
// color management or raw decoding library, without paying for the call
// at every pixel: each call into C costs tens of nanoseconds, so it
// should carry a whole tile or row, never one pixel.
//
// Over does in C what raster.BlendOver does in Go, one call per slice;
// OverPixelByPixel makes one call per pixel, to measure the difference
// (BenchmarkOver). It needs cgo.
//
// Experimental: part of the creative-tools plan (docs/rfc/creative-tools.md).
package cblend

/*
#include <stdint.h>
#include <stddef.h>

static inline uint8_t mul255(uint32_t x, uint32_t y) {
	uint32_t t = x * y + 128;
	return (uint8_t)((t + (t >> 8)) >> 8);
}

static inline uint8_t addsat(uint32_t a, uint32_t b) {
	uint32_t s = a + b;
	return (uint8_t)(s > 255 ? 255 : s);
}

static void over(uint8_t *dst, const uint8_t *src, size_t n) {
	for (size_t i = 0; i + 3 < n; i += 4) {
		uint32_t ia = 255 - src[i + 3];
		dst[i + 0] = addsat(src[i + 0], mul255(dst[i + 0], ia));
		dst[i + 1] = addsat(src[i + 1], mul255(dst[i + 1], ia));
		dst[i + 2] = addsat(src[i + 2], mul255(dst[i + 2], ia));
		dst[i + 3] = addsat(src[i + 3], mul255(dst[i + 3], ia));
	}
}
*/
import "C"

import "unsafe"

// Over composites premultiplied src over dst in one call into C, with
// the same result as raster.BlendOver.
func Over(dst, src []byte) {
	n := min(len(dst), len(src)) &^ 3
	if n == 0 {
		return
	}
	C.over((*C.uint8_t)(unsafe.Pointer(&dst[0])), (*C.uint8_t)(unsafe.Pointer(&src[0])), C.size_t(n))
}

// OverPixelByPixel does the same with one call into C per pixel: the
// pattern to avoid.
func OverPixelByPixel(dst, src []byte) {
	n := min(len(dst), len(src)) &^ 3
	for i := 0; i < n; i += 4 {
		C.over((*C.uint8_t)(unsafe.Pointer(&dst[i])), (*C.uint8_t)(unsafe.Pointer(&src[i])), 4)
	}
}
