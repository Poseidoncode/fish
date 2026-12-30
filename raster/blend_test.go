// SPDX-License-Identifier: Apache-2.0

package raster

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

// premultiplied returns n random premultiplied pixels.
func premultiplied(rng *rand.Rand, n int) []byte {
	b := make([]byte, n*4)
	for i := 0; i < len(b); i += 4 {
		a := uint32(rng.IntN(256))
		switch rng.IntN(4) {
		case 0:
			a = 0
		case 1:
			a = 255
		}
		for c := 0; c < 3; c++ {
			b[i+c] = byte(rng.Uint32N(a + 1))
		}
		b[i+3] = byte(a)
	}
	return b
}

// BlendOver matches the exact formula, with or without SIMD, at every
// length (so the plain Go tail is covered too).
func TestBlendOver(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for _, n := range []int{0, 1, 3, 7, 16, 17, 63, 64, 1000} {
		src, dst := premultiplied(rng, n), premultiplied(rng, n)
		want := make([]byte, len(dst))
		for i := 0; i < len(dst); i += 4 {
			ia := 255 - float64(src[i+3])
			for c := 0; c < 4; c++ {
				v := float64(src[i+c]) + float64(dst[i+c])*ia/255
				want[i+c] = byte(min(255, int(v+0.5)))
			}
		}
		got := bytes.Clone(dst)
		BlendOver(got, src)
		for i := range got {
			if d := int(got[i]) - int(want[i]); d < -1 || d > 1 {
				t.Fatalf("n %d, byte %d: got %d, want %d (src %v dst %v)", n, i, got[i], want[i], src[i&^3:i&^3+4], dst[i&^3:i&^3+4])
			}
		}
		plain := bytes.Clone(dst)
		blendOverGo(plain, src)
		if !bytes.Equal(got, plain) {
			t.Fatalf("n %d: SIMD and plain Go differ", n)
		}
	}
	t.Logf("SIMD: %v", SIMD())
}

func BenchmarkBlendOverTile(b *testing.B) {
	rng := rand.New(rand.NewPCG(5, 6))
	src, dst := premultiplied(rng, TileSize*TileSize), premultiplied(rng, TileSize*TileSize)
	b.SetBytes(TileBytes)
	b.Run("BlendOver", func(b *testing.B) {
		for range b.N {
			BlendOver(dst, src)
		}
	})
	b.Run("PlainGo", func(b *testing.B) {
		for range b.N {
			blendOverGo(dst, src)
		}
	})
}
