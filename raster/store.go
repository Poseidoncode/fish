// SPDX-License-Identifier: Apache-2.0

package raster

import "sync"

const (
	// TileSize is the width and height of a tile in pixels.
	TileSize = 256
	// TileBytes is the memory of one tile's pixels.
	TileBytes = TileSize * TileSize * 4
)

// Store gives out and takes back the memory of tiles' pixels, TileBytes
// at a time. It is safe for use by several goroutines.
type Store interface {
	// Alloc returns TileBytes of zeroed memory.
	Alloc() []byte
	// Free takes back memory from Alloc.
	Free([]byte)
}

// HeapStore keeps tile pixels on the Go heap, reusing freed tiles.
type HeapStore struct {
	mu   sync.Mutex
	free [][]byte
	// Keep is how many freed tiles are kept for reuse; zero means 64.
	Keep int
}

// Alloc returns a zeroed tile.
func (s *HeapStore) Alloc() []byte {
	s.mu.Lock()
	if n := len(s.free); n > 0 {
		b := s.free[n-1]
		s.free = s.free[:n-1]
		s.mu.Unlock()
		clear(b)
		return b
	}
	s.mu.Unlock()
	return make([]byte, TileBytes)
}

// Free takes a tile back.
func (s *HeapStore) Free(b []byte) {
	keep := s.Keep
	if keep == 0 {
		keep = 64
	}
	s.mu.Lock()
	if len(s.free) < keep {
		s.free = append(s.free, b)
	}
	s.mu.Unlock()
}

// defaultStore is used by layers made without a store.
var defaultStore = new(HeapStore)
