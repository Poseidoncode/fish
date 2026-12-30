// SPDX-License-Identifier: Apache-2.0

package raster

import (
	"errors"
	"os"
	"sync"
)

// chunkTiles is how many tiles the scratch file grows by at a time.
const chunkTiles = 64

// ScratchStore keeps tile pixels in a file mapped into memory, outside the
// Go heap: the garbage collector neither scans nor counts them, the
// operating system pages them out to the file when memory is short, and
// closing the store gives all of it back at once. Where files can't be
// mapped (js/wasm, plan9) it keeps them on the heap.
type ScratchStore struct {
	mu     sync.Mutex
	f      *os.File
	limit  int64
	size   int64
	chunks []mapping
	free   [][]byte
	used   int
	closed bool
}

// ErrScratchFull is returned when a scratch store reached its limit.
var ErrScratchFull = errors.New("raster: scratch store is full")

// NewScratchStore makes a scratch file in dir (the system's temporary
// folder when empty) of at most limit bytes (unlimited when zero). The
// file is removed when the store is closed, and on most systems at once,
// so nothing is left behind after a crash.
func NewScratchStore(dir string, limit int64) (*ScratchStore, error) {
	f, err := os.CreateTemp(dir, "raster-scratch-*")
	if err != nil {
		return nil, err
	}
	removeEarly(f)
	return &ScratchStore{f: f, limit: limit}, nil
}

// Alloc returns a zeroed tile from the file. It panics when the store is
// full or closed, or the file can't grow; TryAlloc returns the error
// instead.
func (s *ScratchStore) Alloc() []byte {
	b, err := s.TryAlloc()
	if err != nil {
		panic(err)
	}
	return b
}

// TryAlloc returns a zeroed tile from the file, or ErrScratchFull when the
// store is full or closed.
func (s *ScratchStore) TryAlloc() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, ErrScratchFull
	}
	if len(s.free) == 0 {
		if err := s.grow(); err != nil {
			return nil, err
		}
	}
	b := s.free[len(s.free)-1]
	s.free = s.free[:len(s.free)-1]
	s.used++
	clear(b)
	return b, nil
}

// grow maps another chunk of the file.
func (s *ScratchStore) grow() error {
	n := int64(chunkTiles * TileBytes)
	if s.limit > 0 && s.size+n > s.limit {
		n = (s.limit - s.size) / TileBytes * TileBytes
		if n <= 0 {
			return ErrScratchFull
		}
	}
	if err := s.f.Truncate(s.size + n); err != nil {
		return err
	}
	m, err := mapFile(s.f, s.size, int(n))
	if err != nil {
		return err
	}
	s.size += n
	s.chunks = append(s.chunks, m)
	for off := 0; off+TileBytes <= len(m.mem); off += TileBytes {
		s.free = append(s.free, m.mem[off:off+TileBytes:off+TileBytes])
	}
	return nil
}

// Free takes a tile back.
func (s *ScratchStore) Free(b []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.used--
	s.free = append(s.free, b)
}

// Used returns the bytes of tiles given out and not freed.
func (s *ScratchStore) Used() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return int64(s.used) * TileBytes
}

// Close unmaps and removes the file. Tiles from the store must not be
// used afterwards.
func (s *ScratchStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	var first error
	for _, m := range s.chunks {
		if err := unmap(m); err != nil && first == nil {
			first = err
		}
	}
	s.chunks, s.free = nil, nil
	name := s.f.Name()
	if err := s.f.Close(); err != nil && first == nil {
		first = err
	}
	os.Remove(name)
	return first
}
