// SPDX-License-Identifier: Apache-2.0

//go:build cgo

package cblend

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/Poseidoncode/fish/raster"
)

func pixels(rng *rand.Rand, n int) []byte {
	b := make([]byte, n*4)
	for i := 0; i < len(b); i += 4 {
		a := uint32(rng.IntN(256))
		for c := 0; c < 3; c++ {
			b[i+c] = byte(rng.Uint32N(a + 1))
		}
		b[i+3] = byte(a)
	}
	return b
}

func TestOverMatchesGo(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	src, dst := pixels(rng, 4099), pixels(rng, 4099)
	a, b, c := bytes.Clone(dst), bytes.Clone(dst), bytes.Clone(dst)
	Over(a, src)
	OverPixelByPixel(b, src)
	raster.BlendOver(c, src)
	if !bytes.Equal(a, c) || !bytes.Equal(b, c) {
		t.Fatal("C and Go blends differ")
	}
}

// BenchmarkOver compares one call per tile with one call per pixel.
func BenchmarkOver(b *testing.B) {
	rng := rand.New(rand.NewPCG(9, 10))
	src, dst := pixels(rng, raster.TileSize*raster.TileSize), pixels(rng, raster.TileSize*raster.TileSize)
	b.SetBytes(raster.TileBytes)
	b.Run("OneCallPerTile", func(b *testing.B) {
		for range b.N {
			Over(dst, src)
		}
	})
	b.Run("OneCallPerPixel", func(b *testing.B) {
		for range b.N {
			OverPixelByPixel(dst, src)
		}
	})
}
