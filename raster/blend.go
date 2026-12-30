// SPDX-License-Identifier: Apache-2.0

package raster

// BlendOver composites src over dst, both premultiplied RGBA pixels of
// the same length: dst = src + dst × (255 − src alpha) / 255, rounded.
// It uses SIMD instructions when built with GOEXPERIMENT=simd on hardware
// that has them, and gives the same result either way.
func BlendOver(dst, src []byte) {
	n := min(len(dst), len(src)) &^ 3
	blendOver(dst[:n], src[:n])
}

// SIMD reports whether BlendOver uses SIMD instructions in this build.
func SIMD() bool { return simdOn() }

// mul255 returns x × y / 255, rounded, for x, y ≤ 255.
func mul255(x, y uint32) uint32 {
	t := x*y + 128
	return (t + t>>8) >> 8
}

// blendOverGo is the plain Go version, used for the tail SIMD leaves.
func blendOverGo(dst, src []byte) {
	for i := 0; i+3 < len(dst); i += 4 {
		ia := 255 - uint32(src[i+3])
		dst[i+0] = byte(min(255, uint32(src[i+0])+mul255(uint32(dst[i+0]), ia)))
		dst[i+1] = byte(min(255, uint32(src[i+1])+mul255(uint32(dst[i+1]), ia)))
		dst[i+2] = byte(min(255, uint32(src[i+2])+mul255(uint32(dst[i+2]), ia)))
		dst[i+3] = byte(min(255, uint32(src[i+3])+mul255(uint32(dst[i+3]), ia)))
	}
}
