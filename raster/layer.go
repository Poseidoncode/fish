// SPDX-License-Identifier: Apache-2.0

package raster

import (
	"image"
	"sync/atomic"
)

// tile is the pixels of one tile, shared by the layer and its snapshots.
// refs counts them; a tile with more than one owner is copied before a
// change.
type tile struct {
	pix   []byte
	refs  atomic.Int32
	store Store
}

func (t *tile) retain() *tile {
	if t != nil {
		t.refs.Add(1)
	}
	return t
}

func (t *tile) release() {
	if t != nil && t.refs.Add(-1) == 0 {
		t.store.Free(t.pix)
		t.pix = nil
	}
}

// Layer is an image in tiles of TileSize, premultiplied RGBA, transparent
// until painted. It is not safe for use by several goroutines at once.
type Layer struct {
	size       image.Point
	cols, rows int
	tiles      []*tile
	store      Store
	changed    image.Rectangle
}

// NewLayer returns a transparent layer of w by h pixels whose tiles come
// from store; a nil store keeps them on the Go heap.
func NewLayer(w, h int, store Store) *Layer {
	if store == nil {
		store = defaultStore
	}
	w, h = max(1, w), max(1, h)
	l := &Layer{size: image.Pt(w, h), store: store}
	l.cols = (w + TileSize - 1) / TileSize
	l.rows = (h + TileSize - 1) / TileSize
	l.tiles = make([]*tile, l.cols*l.rows)
	return l
}

// Bounds returns the layer's rectangle.
func (l *Layer) Bounds() image.Rectangle { return image.Rectangle{Max: l.size} }

// tileRect returns the rectangle of tile i, in layer pixels.
func (l *Layer) tileRect(i int) image.Rectangle {
	tx, ty := i%l.cols, i/l.cols
	return image.Rect(tx*TileSize, ty*TileSize, (tx+1)*TileSize, (ty+1)*TileSize).Intersect(l.Bounds())
}

// view returns the pixels of t as an image of tile i's rectangle. Edge
// tiles are full size in memory; the image covers only the layer's part.
func (l *Layer) view(i int, t *tile) *image.RGBA {
	r := l.tileRect(i)
	tx, ty := i%l.cols, i/l.cols
	full := &image.RGBA{Pix: t.pix, Stride: TileSize * 4, Rect: image.Rect(tx*TileSize, ty*TileSize, (tx+1)*TileSize, (ty+1)*TileSize)}
	return full.SubImage(r).(*image.RGBA)
}

// Edit calls f with each tile that r touches, as an image whose bounds are
// the tile's rectangle in layer pixels; f may change the pixels inside r.
// Tiles shared with a snapshot are copied first, and transparent tiles
// get memory.
func (l *Layer) Edit(r image.Rectangle, f func(dst *image.RGBA)) {
	r = r.Intersect(l.Bounds())
	if r.Empty() {
		return
	}
	for ty := r.Min.Y / TileSize; ty <= (r.Max.Y-1)/TileSize; ty++ {
		for tx := r.Min.X / TileSize; tx <= (r.Max.X-1)/TileSize; tx++ {
			i := ty*l.cols + tx
			f(l.view(i, l.own(i)))
		}
	}
	l.changed = l.changed.Union(r)
}

// own makes tile i the layer's alone, copying or allocating it.
func (l *Layer) own(i int) *tile {
	t := l.tiles[i]
	switch {
	case t == nil:
		t = &tile{pix: l.store.Alloc(), store: l.store}
		t.refs.Store(1)
		l.tiles[i] = t
	case t.refs.Load() > 1:
		c := &tile{pix: l.store.Alloc(), store: l.store}
		c.refs.Store(1)
		copy(c.pix, t.pix)
		t.release()
		l.tiles[i] = c
		t = c
	}
	return t
}

// BlendOver composites src over the layer, src's point sp at the
// layer's r.Min, both premultiplied.
func (l *Layer) BlendOver(r image.Rectangle, src *image.RGBA, sp image.Point) {
	r = r.Intersect(l.Bounds()).Intersect(src.Bounds().Add(r.Min.Sub(sp)))
	l.Edit(r, func(dst *image.RGBA) {
		part := r.Intersect(dst.Rect)
		n := part.Dx() * 4
		for y := part.Min.Y; y < part.Max.Y; y++ {
			s := src.PixOffset(part.Min.X-r.Min.X+sp.X, y-r.Min.Y+sp.Y)
			BlendOver(dst.Pix[dst.PixOffset(part.Min.X, y):][:n], src.Pix[s:s+n])
		}
	})
}

// Clear makes r transparent; tiles left wholly transparent give their
// memory back.
func (l *Layer) Clear(r image.Rectangle) {
	r = r.Intersect(l.Bounds())
	if r.Empty() {
		return
	}
	for ty := r.Min.Y / TileSize; ty <= (r.Max.Y-1)/TileSize; ty++ {
		for tx := r.Min.X / TileSize; tx <= (r.Max.X-1)/TileSize; tx++ {
			i := ty*l.cols + tx
			if l.tiles[i] == nil {
				continue
			}
			if tr := l.tileRect(i); r.Intersect(tr) == tr {
				l.tiles[i].release()
				l.tiles[i] = nil
				continue
			}
			dst := l.view(i, l.own(i))
			part := r.Intersect(dst.Rect)
			for y := part.Min.Y; y < part.Max.Y; y++ {
				clear(dst.Pix[dst.PixOffset(part.Min.X, y):][:part.Dx()*4])
			}
		}
	}
	l.changed = l.changed.Union(r)
}

// At returns the premultiplied pixel at (x, y), transparent outside.
func (l *Layer) At(x, y int) [4]byte {
	if !(image.Point{x, y}).In(l.Bounds()) {
		return [4]byte{}
	}
	i := (y/TileSize)*l.cols + x/TileSize
	t := l.tiles[i]
	if t == nil {
		return [4]byte{}
	}
	o := l.view(i, t).PixOffset(x, y)
	return [4]byte(t.pix[o : o+4])
}

// CopyTo copies the layer's pixels in r into dst at the same coordinates,
// for showing them, such as inside canvas.Image.Paint.
func (l *Layer) CopyTo(dst *image.RGBA, r image.Rectangle) {
	r = r.Intersect(l.Bounds()).Intersect(dst.Rect)
	if r.Empty() {
		return
	}
	for ty := r.Min.Y / TileSize; ty <= (r.Max.Y-1)/TileSize; ty++ {
		for tx := r.Min.X / TileSize; tx <= (r.Max.X-1)/TileSize; tx++ {
			i := ty*l.cols + tx
			part := r.Intersect(l.tileRect(i))
			n := part.Dx() * 4
			t := l.tiles[i]
			for y := part.Min.Y; y < part.Max.Y; y++ {
				d := dst.Pix[dst.PixOffset(part.Min.X, y):][:n]
				if t == nil {
					clear(d)
					continue
				}
				v := l.view(i, t)
				copy(d, v.Pix[v.PixOffset(part.Min.X, y):])
			}
		}
	}
}

// Changed returns the part changed since the last call, by edits,
// clears and restores, and starts over.
func (l *Layer) Changed() image.Rectangle {
	c := l.changed
	l.changed = image.Rectangle{}
	return c
}

// Bytes returns the memory of the layer's tiles, shared ones included.
func (l *Layer) Bytes() int64 {
	n := int64(0)
	for _, t := range l.tiles {
		if t != nil {
			n += TileBytes
		}
	}
	return n
}

// Release gives the layer's tiles back to its store. The layer is empty
// afterwards.
func (l *Layer) Release() {
	for i, t := range l.tiles {
		t.release()
		l.tiles[i] = nil
	}
}

// Snapshot is the state of a layer at one moment. It shares the layer's
// tiles, which the layer copies before changing them again, so taking one
// costs a pointer per tile.
type Snapshot struct {
	size  image.Point
	tiles []*tile
}

// Snapshot returns the layer as it is now. Release it when done.
func (l *Layer) Snapshot() *Snapshot {
	s := &Snapshot{size: l.size, tiles: make([]*tile, len(l.tiles))}
	for i, t := range l.tiles {
		s.tiles[i] = t.retain()
	}
	return s
}

// Restore makes the layer what it was in s, which must come from a layer
// of the same size. s stays valid.
func (l *Layer) Restore(s *Snapshot) {
	if s.size != l.size {
		panic("raster: snapshot of another size")
	}
	for i, t := range s.tiles {
		if l.tiles[i] == t {
			continue
		}
		l.tiles[i].release()
		l.tiles[i] = t.retain()
		l.changed = l.changed.Union(l.tileRect(i))
	}
}

// Release gives up the snapshot's tiles.
func (s *Snapshot) Release() {
	for i, t := range s.tiles {
		t.release()
		s.tiles[i] = nil
	}
}
