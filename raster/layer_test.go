// SPDX-License-Identifier: Apache-2.0

package raster

import (
	"image"
	"image/color"
	"testing"
)

func fill(l *Layer, r image.Rectangle, c color.RGBA) {
	l.Edit(r, func(dst *image.RGBA) {
		part := r.Intersect(dst.Rect)
		for y := part.Min.Y; y < part.Max.Y; y++ {
			for x := part.Min.X; x < part.Max.X; x++ {
				dst.SetRGBA(x, y, c)
			}
		}
	})
}

var red = color.RGBA{255, 0, 0, 255}

// A snapshot shares tiles: painting after it copies only the tiles
// painted, and the snapshot keeps the old pixels.
func TestCopyOnWrite(t *testing.T) {
	l := NewLayer(1000, 600, nil)
	fill(l, image.Rect(0, 0, 1000, 600), red)
	s := l.Snapshot()
	before := l.tiles[0]
	fill(l, image.Rect(10, 10, 20, 20), color.RGBA{0, 0, 255, 255})
	if l.tiles[0] == before {
		t.Fatal("a shared tile must be copied before a change")
	}
	if l.tiles[5] != s.tiles[5] {
		t.Fatal("an unchanged tile must stay shared")
	}
	if p := l.At(15, 15); p != [4]byte{0, 0, 255, 255} {
		t.Fatalf("layer pixel %v", p)
	}
	l.Restore(s)
	if p := l.At(15, 15); p != [4]byte{255, 0, 0, 255} {
		t.Fatalf("restored pixel %v", p)
	}
	s.Release()
	l.Release()
}

// Steps cost the tiles they changed; undo and redo go between them; the
// limit forgets the oldest; tiles go back to the store.
func TestHistory(t *testing.T) {
	store := new(countingStore)
	l := NewLayer(2048, 2048, store) // 64 tiles
	fill(l, l.Bounds(), red)
	h := NewHistory(l)
	h.Limit = 10 * TileBytes
	for i := 0; i < 20; i++ {
		fill(l, image.Rect(i*50, 0, i*50+10, 10), color.RGBA{0, uint8(i), 0, 255})
		h.Commit("dab")
	}
	if b := h.Bytes(); b > h.Limit {
		t.Fatalf("history holds %d bytes over its limit %d", b, h.Limit)
	}
	names, at := h.Steps()
	if at != len(names)-1 || len(names) < 5 {
		t.Fatalf("steps %d, at %d", len(names), at)
	}
	if !h.Undo() || l.At(19*50, 0) != [4]byte{255, 0, 0, 255} {
		t.Fatalf("undo left %v", l.At(19*50, 0))
	}
	if !h.Redo() || l.At(19*50, 0) != [4]byte{0, 19, 0, 255} {
		t.Fatalf("redo left %v", l.At(19*50, 0))
	}
	h.Undo()
	fill(l, image.Rect(0, 1000, 10, 1010), red)
	h.Commit("other")
	if h.CanRedo() {
		t.Fatal("a commit forgets undone steps")
	}
	h.Release()
	l.Release()
	if store.live != 0 {
		t.Fatalf("%d tiles not given back", store.live)
	}
}

type countingStore struct {
	HeapStore
	live int
}

func (s *countingStore) Alloc() []byte { s.live++; return s.HeapStore.Alloc() }
func (s *countingStore) Free(b []byte) { s.live--; s.HeapStore.Free(b) }

func TestClearAndCopyTo(t *testing.T) {
	l := NewLayer(600, 300, nil)
	fill(l, l.Bounds(), red)
	l.Clear(image.Rect(0, 0, 256, 256)) // a whole tile: freed
	if l.tiles[0] != nil {
		t.Fatal("a cleared tile must be freed")
	}
	l.Clear(image.Rect(300, 0, 310, 10))
	dst := image.NewRGBA(image.Rect(0, 0, 600, 300))
	l.CopyTo(dst, dst.Rect)
	if c := dst.RGBAAt(5, 5); c != (color.RGBA{}) {
		t.Fatalf("cleared pixel %v", c)
	}
	if c := dst.RGBAAt(305, 5); c != (color.RGBA{}) {
		t.Fatalf("cleared pixel %v", c)
	}
	if c := dst.RGBAAt(599, 299); c != red {
		t.Fatalf("edge pixel %v", c)
	}
	if ch := l.Changed(); ch != l.Bounds() {
		t.Fatalf("changed %v", ch)
	}
}

func TestLayerBlendOver(t *testing.T) {
	l := NewLayer(300, 300, nil)
	fill(l, l.Bounds(), red)
	src := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for i := 0; i < len(src.Pix); i += 4 {
		src.Pix[i+2], src.Pix[i+3] = 128, 128 // half-transparent blue
	}
	l.BlendOver(image.Rect(200, 200, 400, 400), src, image.Point{})
	if p := l.At(250, 250); p != [4]byte{127, 0, 128, 255} {
		t.Fatalf("blended pixel %v", p)
	}
	if p := l.At(199, 199); p != [4]byte{255, 0, 0, 255} {
		t.Fatalf("outside pixel %v", p)
	}
}

func TestScratchStore(t *testing.T) {
	s, err := NewScratchStore(t.TempDir(), 3*TileBytes)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	l := NewLayer(512, 512, s)                // 4 tiles, one more than the limit
	fill(l, image.Rect(0, 0, 300, 100), red)  // 2 tiles
	fill(l, image.Rect(0, 300, 10, 310), red) // 1 more
	if s.Used() != 3*TileBytes {
		t.Fatalf("used %d", s.Used())
	}
	if p := l.At(299, 99); p != [4]byte{255, 0, 0, 255} {
		t.Fatalf("pixel %v", p)
	}
	if _, err := s.TryAlloc(); err != ErrScratchFull {
		t.Fatalf("a full store gives %v", err)
	}
	l.Release()
	if s.Used() != 0 {
		t.Fatalf("used %d after release", s.Used())
	}
}
