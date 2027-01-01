// SPDX-License-Identifier: Apache-2.0

//go:build goexperiment.simd && go1.27

package raster

import "simd"

func simdOn() bool { return !simd.Emulated() }

// blendOver works on as many pixels at a time as a vector holds. Each
// 16-bit lane holds one channel: the even bytes (red, blue) and the odd
// ones (green, alpha) are done in turn, and each pixel's alpha is spread
// over both lanes of its pair.
func blendOver(dst, src []byte) {
	if simd.Emulated() {
		blendOverGo(dst, src)
		return
	}
	width := simd.VectorBitSize() / 8
	low := simd.BroadcastUint16s(0x00ff)
	half := simd.BroadcastUint16s(128)
	full := simd.BroadcastUint32s(255)
	i := 0
	for ; i+width <= len(dst); i += width {
		s := simd.LoadUint8s(src[i:])
		d := simd.LoadUint8s(dst[i:])
		ia := full.Sub(s.ReshapeToUint32s().ShiftAllRight(24))
		ia16 := ia.Or(ia.ShiftAllLeft(16)).ReshapeToUint16s()
		d16 := d.ReshapeToUint16s()
		even := scale(d16.And(low), ia16, half)
		odd := scale(d16.ShiftAllRight(8), ia16, half)
		r := even.Or(odd.ShiftAllLeft(8)).ReshapeToUint8s()
		s.AddSaturated(r).Store(dst[i:])
	}
	blendOverGo(dst[i:], src[i:])
}

// scale returns x × y / 255, rounded, lane by lane.
func scale(x, y, half simd.Uint16s) simd.Uint16s {
	t := x.Mul(y).Add(half)
	return t.Add(t.ShiftAllRight(8)).ShiftAllRight(8)
}
