// SPDX-License-Identifier: Apache-2.0

package canvas

import (
	"image"
	"image/color"
	"image/draw"
	"time"

	"github.com/Poseidoncode/loaves/op/paint"
)

// TileSize is the width and height of a tile, in pixels.
const TileSize = 256

// Image is a picture held in tiles of TileSize pixels, so that a change
// to a few pixels sends only the tiles that hold them to the GPU. Tiles
// that were never painted take no memory and show as transparent.
//
// Pixels are premultiplied RGBA in sRGB, as image.RGBA holds them. An
// Image belongs to the window's frame loop: paint it, and let a View
// draw it, from the goroutine that lays the window out.
type Image struct {
	size image.Point
	// levels[0] holds the pixels; each next level half the resolution,
	// for drawing the image small. The last level fits in one tile.
	levels []level
	// gen counts changes, for Generation.
	gen uint64
	// uploads counts tile ops made, for tests.
	uploads int
	// frame counts drawn frames, now is the current frame's time, and
	// drawn lists the tiles with a GPU copy.
	frame uint64
	now   time.Time
	drawn []tileRef
}

type tileRef struct{ lv, tx, ty int }

type level struct {
	cols, rows int
	tiles      []tile
}

type tile struct {
	rgba *image.RGBA // nil: transparent
	ver  uint32      // counts changes to rgba
	// sides count changes to the pixels along the tile's sides and
	// corners, which the neighbors copy; sides[sy*3+sx] is the left (sx
	// 0), right (sx 2), top (sy 0) or bottom (sy 2) side, or a corner.
	sides [9]uint32
	// stale, for levels above 0: the tile is to be rebuilt from the
	// level below; changed is the part that changed, in level pixels.
	stale   bool
	changed image.Rectangle
	// dirty is the part of rgba changed since the GPU copy was last
	// updated, in level pixels.
	dirty image.Rectangle
	// gpu is rgba with a border of one pixel copied from the
	// neighbors, so the GPU's smoothing reads across tile edges; vers
	// are the versions of the tile and its neighbors it was made from.
	gpu    gpuCopy
	op     paint.ImageOp
	vers   [9]uint32
	opOK   bool
	opaque bool
	drawn  uint64 // frame in which the tile was last drawn
}

// NewImage returns a transparent image of w by h pixels.
func NewImage(w, h int) *Image {
	m := &Image{size: image.Pt(max(1, w), max(1, h))}
	cw, ch := m.size.X, m.size.Y
	for {
		cols := (cw + TileSize - 1) / TileSize
		rows := (ch + TileSize - 1) / TileSize
		m.levels = append(m.levels, level{cols: cols, rows: rows, tiles: make([]tile, cols*rows)})
		if cols == 1 && rows == 1 {
			break
		}
		cw, ch = (cw+1)/2, (ch+1)/2
	}
	return m
}

// FromImage returns an Image holding a copy of src, with src's top left
// pixel at (0, 0).
func FromImage(src image.Image) *Image {
	b := src.Bounds()
	m := NewImage(b.Dx(), b.Dy())
	m.Paint(m.Bounds(), func(dst *image.RGBA) {
		draw.Draw(dst, dst.Rect, src, b.Min.Add(dst.Rect.Min), draw.Src)
	})
	return m
}

// Bounds returns the image's rectangle, (0, 0) to its size.
func (m *Image) Bounds() image.Rectangle { return image.Rectangle{Max: m.size} }

// Size returns the width and height in pixels.
func (m *Image) Size() image.Point { return m.size }

// Paint calls draw for each tile that r touches, with the part of the
// tile inside r. dst.Rect is in the image's coordinates, so drawing at
// (x, y) in dst sets the image's pixel (x, y); draw must stay inside
// dst.Rect. Tiles drawn into are sent to the GPU again in the next
// frame, and nothing else is.
func (m *Image) Paint(r image.Rectangle, draw func(dst *image.RGBA)) {
	r = r.Intersect(m.Bounds())
	if r.Empty() {
		return
	}
	l := &m.levels[0]
	for ty := r.Min.Y / TileSize; ty <= (r.Max.Y-1)/TileSize; ty++ {
		for tx := r.Min.X / TileSize; tx <= (r.Max.X-1)/TileSize; tx++ {
			t := &l.tiles[ty*l.cols+tx]
			if t.rgba == nil {
				t.rgba = image.NewRGBA(m.tileRect(0, tx, ty))
			}
			draw(t.rgba.SubImage(r).(*image.RGBA))
			m.touched(tx, ty, r)
		}
	}
	m.gen++
}

// Fill sets every pixel in r to c.
func (m *Image) Fill(r image.Rectangle, c color.Color) {
	u := image.NewUniform(c)
	m.Paint(r, func(dst *image.RGBA) { draw.Draw(dst, dst.Rect, u, image.Point{}, draw.Src) })
}

// Clear makes r transparent. Tiles wholly inside r free their memory.
func (m *Image) Clear(r image.Rectangle) {
	r = r.Intersect(m.Bounds())
	if r.Empty() {
		return
	}
	l := &m.levels[0]
	for ty := r.Min.Y / TileSize; ty <= (r.Max.Y-1)/TileSize; ty++ {
		for tx := r.Min.X / TileSize; tx <= (r.Max.X-1)/TileSize; tx++ {
			t := &l.tiles[ty*l.cols+tx]
			if t.rgba == nil {
				continue
			}
			if tr := t.rgba.Rect; tr.Intersect(r) == tr {
				t.rgba = nil
			} else {
				sub := t.rgba.SubImage(r).(*image.RGBA)
				draw.Draw(sub, sub.Rect, image.Transparent, image.Point{}, draw.Src)
			}
			m.touched(tx, ty, r)
		}
	}
	m.gen++
}

// RGBAAt returns the pixel at (x, y), transparent outside the image.
func (m *Image) RGBAAt(x, y int) color.RGBA {
	if !(image.Point{x, y}).In(m.Bounds()) {
		return color.RGBA{}
	}
	l := &m.levels[0]
	t := &l.tiles[(y/TileSize)*l.cols+x/TileSize]
	if t.rgba == nil {
		return color.RGBA{}
	}
	return t.rgba.RGBAAt(x, y)
}

// ToRGBA copies the whole image into one image.RGBA, for saving it.
func (m *Image) ToRGBA() *image.RGBA {
	out := image.NewRGBA(m.Bounds())
	for _, t := range m.levels[0].tiles {
		if t.rgba != nil {
			draw.Draw(out, t.rgba.Rect, t.rgba, t.rgba.Rect.Min, draw.Src)
		}
	}
	return out
}

// Generation counts the changes made with Paint, Fill, Clear and
// Restore, so a program can tell whether there is something to save.
func (m *Image) Generation() uint64 { return m.gen }

// Tiles returns how many tiles hold pixels, and how many the image has.
func (m *Image) Tiles() (used, total int) {
	for _, t := range m.levels[0].tiles {
		if t.rgba != nil {
			used++
		}
	}
	return used, len(m.levels[0].tiles)
}

// Snapshot is a copy of the tiles under a rectangle, for undo.
type Snapshot struct {
	tiles []snapTile
}

type snapTile struct {
	tx, ty int
	rgba   *image.RGBA // nil: the tile was transparent
}

// Snapshot copies the tiles that r touches. Take one before painting a
// stroke and Restore it to undo the stroke; it costs 256 KiB per tile
// that holds pixels.
func (m *Image) Snapshot(r image.Rectangle) *Snapshot {
	r = r.Intersect(m.Bounds())
	s := new(Snapshot)
	if r.Empty() {
		return s
	}
	l := &m.levels[0]
	for ty := r.Min.Y / TileSize; ty <= (r.Max.Y-1)/TileSize; ty++ {
		for tx := r.Min.X / TileSize; tx <= (r.Max.X-1)/TileSize; tx++ {
			st := snapTile{tx: tx, ty: ty}
			if t := l.tiles[ty*l.cols+tx].rgba; t != nil {
				st.rgba = image.NewRGBA(t.Rect)
				copy(st.rgba.Pix, t.Pix)
			}
			s.tiles = append(s.tiles, st)
		}
	}
	return s
}

// Restore puts back the tiles of s, taken from this image. It returns a
// snapshot of what it replaced, for redo.
func (m *Image) Restore(s *Snapshot) *Snapshot {
	prev := new(Snapshot)
	l := &m.levels[0]
	for _, st := range s.tiles {
		t := &l.tiles[st.ty*l.cols+st.tx]
		prev.tiles = append(prev.tiles, snapTile{tx: st.tx, ty: st.ty, rgba: t.rgba})
		t.rgba = nil
		if st.rgba != nil {
			t.rgba = image.NewRGBA(st.rgba.Rect)
			copy(t.rgba.Pix, st.rgba.Pix)
		}
		m.touched(st.tx, st.ty, m.tileRect(0, st.tx, st.ty))
	}
	m.gen++
	return prev
}

// Bytes returns the memory the snapshot holds.
func (s *Snapshot) Bytes() int {
	n := 0
	for _, t := range s.tiles {
		if t.rgba != nil {
			n += len(t.rgba.Pix)
		}
	}
	return n
}

// tileRect returns the rectangle of a tile, in the pixels of its level.
func (m *Image) tileRect(lv, tx, ty int) image.Rectangle {
	r := image.Rect(tx*TileSize, ty*TileSize, (tx+1)*TileSize, (ty+1)*TileSize)
	return r.Intersect(m.levelRect(lv))
}

// levelRect returns the rectangle of a level: the image's, halved lv
// times, rounding up.
func (m *Image) levelRect(lv int) image.Rectangle {
	w, h := m.size.X, m.size.Y
	for i := 0; i < lv; i++ {
		w, h = (w+1)/2, (h+1)/2
	}
	return image.Rect(0, 0, w, h)
}

// touched marks a level-0 tile as changed, and the tiles above it as
// stale.
func (m *Image) touched(tx, ty int, r image.Rectangle) {
	t := &m.levels[0].tiles[ty*m.levels[0].cols+tx]
	t.ver++
	tr := m.tileRect(0, tx, ty)
	r = r.Intersect(tr)
	t.touchSides(r, tr)
	for lv := 1; lv < len(m.levels); lv++ {
		tx, ty = tx/2, ty/2
		// Halve r, rounding out.
		r = image.Rect(r.Min.X>>1, r.Min.Y>>1, (r.Max.X+1)>>1, (r.Max.Y+1)>>1)
		l := &m.levels[lv]
		t := &l.tiles[ty*l.cols+tx]
		t.stale = true
		t.changed = t.changed.Union(r)
	}
}

// touchSides counts a change to r in the tile's sides and corners
// that r reaches; tr is the tile's rectangle.
func (t *tile) touchSides(r, tr image.Rectangle) {
	if r.Empty() {
		return
	}
	t.dirty = t.dirty.Union(r)
	col := [3]bool{r.Min.X <= tr.Min.X, true, r.Max.X >= tr.Max.X}
	row := [3]bool{r.Min.Y <= tr.Min.Y, true, r.Max.Y >= tr.Max.Y}
	for sy := 0; sy < 3; sy++ {
		for sx := 0; sx < 3; sx++ {
			if (sx != 1 || sy != 1) && col[sx] && row[sy] {
				t.sides[sy*3+sx]++
			}
		}
	}
}

// tileOp returns the paint op of a tile, made again if the tile or a
// neighbor changed. The op's image has a one-pixel border: draw it one
// pixel up and left of the tile. opaque reports that the tile has no
// transparent pixels; ok is false for a transparent tile.
func (m *Image) tileOp(lv, tx, ty int) (op paint.ImageOp, opaque, ok bool) {
	l := &m.levels[lv]
	t := &l.tiles[ty*l.cols+tx]
	var vers [9]uint32
	var near [9]*image.RGBA
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			x, y := tx+i, ty+j
			if x < 0 || y < 0 || x >= l.cols || y >= l.rows {
				continue
			}
			n := &l.tiles[y*l.cols+x]
			if n.stale {
				m.rebuild(lv, x, y)
			}
			k := (j+1)*3 + i + 1
			near[k] = n.rgba
			if k == 4 {
				vers[k] = n.ver
			} else {
				// The neighbor's side that faces this tile.
				vers[k] = n.sides[(1-j)*3+1-i]
			}
		}
	}
	if t.rgba == nil {
		// Made again in full when the tile holds pixels again.
		t.gpu, t.opOK = gpuCopy{}, false
		return paint.ImageOp{}, false, false
	}
	if t.drawn != m.frame {
		t.drawn = m.frame
		m.drawn = append(m.drawn, tileRef{lv, tx, ty})
	}
	if t.opOK && t.vers == vers {
		return t.op, t.opaque, true
	}
	m.uploads++
	var sides borderSides
	for k := range vers {
		if k == 4 || (t.opOK && vers[k] == t.vers[k]) {
			continue
		}
		switch k % 3 {
		case 0:
			sides |= leftSide
		case 2:
			sides |= rightSide
		}
		switch k / 3 {
		case 0:
			sides |= topSide
		case 2:
			sides |= bottomSide
		}
	}
	// At the image's edge the border repeats the tile's own edge pixels.
	if d := t.dirty.Intersect(t.rgba.Rect); !d.Empty() {
		if d.Min.X == t.rgba.Rect.Min.X {
			sides |= leftSide
		}
		if d.Max.X == t.rgba.Rect.Max.X {
			sides |= rightSide
		}
		if d.Min.Y == t.rgba.Rect.Min.Y {
			sides |= topSide
		}
		if d.Max.Y == t.rgba.Rect.Max.Y {
			sides |= bottomSide
		}
	}
	t.op = t.gpu.update(near, m.levelRect(lv), t.dirty, sides)
	t.dirty = image.Rectangle{}
	t.vers, t.opOK = vers, true
	t.opaque = isOpaque(t.rgba)
	return t.op, t.opaque, true
}

func isOpaque(m *image.RGBA) bool {
	w := m.Rect.Dx() * 4
	for y := m.Rect.Min.Y; y < m.Rect.Max.Y; y++ {
		row := m.Pix[m.PixOffset(m.Rect.Min.X, y):][:w]
		for i := 3; i < w; i += 4 {
			if row[i] != 0xff {
				return false
			}
		}
	}
	return true
}

// bordered returns the middle tile of near with a one-pixel border
// from its neighbors, in a new image (Gio may still be sending the old
// one). bounds is the level's rectangle: outside it the image's edge
// repeats; a transparent neighbor gives transparent pixels.
func bordered(near [9]*image.RGBA, bounds image.Rectangle) *image.RGBA {
	r := near[4].Rect
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx()+2, r.Dy()+2))
	copyInside(dst, near[4], r)
	writeBorder(dst, near, bounds, allSides)
	return dst
}

// borderSides says which sides of a tile's border to write.
type borderSides uint8

const (
	leftSide borderSides = 1 << iota
	rightSide
	topSide
	bottomSide
	allSides = leftSide | rightSide | topSide | bottomSide
)

// copyInside copies the part part of tile c into dst, a copy of c with a
// one-pixel border.
func copyInside(dst, c *image.RGBA, part image.Rectangle) {
	r := c.Rect
	part = part.Intersect(r)
	w := part.Dx() * 4
	for y := part.Min.Y; y < part.Max.Y; y++ {
		o := dst.PixOffset(part.Min.X-r.Min.X+1, y-r.Min.Y+1)
		copy(dst.Pix[o:o+w], c.Pix[c.PixOffset(part.Min.X, y):])
	}
}

// writeBorder fills sides of the one-pixel border of dst, a copy of
// near[4], from the neighbors in near.
func writeBorder(dst *image.RGBA, near [9]*image.RGBA, bounds image.Rectangle, sides borderSides) {
	c := near[4]
	r := c.Rect
	w, h := r.Dx(), r.Dy()
	at := func(x, y int) []uint8 {
		x = max(bounds.Min.X, min(bounds.Max.X-1, x))
		y = max(bounds.Min.Y, min(bounds.Max.Y-1, y))
		i, j := 1, 1
		if x < r.Min.X {
			i = 0
		} else if x >= r.Max.X {
			i = 2
		}
		if y < r.Min.Y {
			j = 0
		} else if y >= r.Max.Y {
			j = 2
		}
		src := near[j*3+i]
		if src == nil {
			return nil
		}
		o := src.PixOffset(x, y)
		return src.Pix[o : o+4]
	}
	set := func(dx, dy int, p []uint8) {
		o := dst.PixOffset(dx, dy)
		if p == nil {
			p = transparent[:]
		}
		copy(dst.Pix[o:o+4], p)
	}
	// A corner is written with either side it joins.
	corner := func(x int) borderSides {
		switch x {
		case -1:
			return leftSide
		case w:
			return rightSide
		}
		return 0
	}
	for x := -1; x <= w; x++ {
		if sides&(topSide|corner(x)) != 0 {
			set(x+1, 0, at(r.Min.X+x, r.Min.Y-1))
		}
		if sides&(bottomSide|corner(x)) != 0 {
			set(x+1, h+1, at(r.Min.X+x, r.Max.Y))
		}
	}
	for y := 0; y < h; y++ {
		if sides&leftSide != 0 {
			set(0, y+1, at(r.Min.X-1, r.Min.Y+y))
		}
		if sides&rightSide != 0 {
			set(w+1, y+1, at(r.Max.X, r.Min.Y+y))
		}
	}
}

var transparent [4]uint8

// beginFrame starts the frame at now, unless it has begun: it drops the
// GPU copies of tiles that the last frame did not draw. Gio frees their
// textures as well, and they are made again when the tiles come back
// into view. Views of the same image in one frame share the frame.
func (m *Image) beginFrame(now time.Time) {
	if now.Equal(m.now) && m.frame != 0 {
		return
	}
	kept := m.drawn[:0]
	for _, r := range m.drawn {
		l := &m.levels[r.lv]
		t := &l.tiles[r.ty*l.cols+r.tx]
		if t.drawn == m.frame {
			kept = append(kept, r)
			continue
		}
		t.gpu, t.op, t.opOK = gpuCopy{}, paint.ImageOp{}, false
	}
	m.drawn = kept
	m.frame++
	m.now = now
}

// rebuild makes a tile of a level above 0 from the four tiles below,
// each pixel the average of four.
func (m *Image) rebuild(lv, tx, ty int) {
	l := &m.levels[lv]
	t := &l.tiles[ty*l.cols+tx]
	t.stale = false
	t.ver++
	t.touchSides(t.changed.Intersect(m.tileRect(lv, tx, ty)), m.tileRect(lv, tx, ty))
	t.changed = image.Rectangle{}
	below := &m.levels[lv-1]
	any := false
	for j := 0; j < 2; j++ {
		for i := 0; i < 2; i++ {
			cx, cy := tx*2+i, ty*2+j
			if cx >= below.cols || cy >= below.rows {
				continue
			}
			c := &below.tiles[cy*below.cols+cx]
			if c.stale {
				m.rebuild(lv-1, cx, cy)
			}
			if c.rgba != nil {
				any = true
			}
		}
	}
	if !any {
		t.rgba = nil
		return
	}
	if t.rgba == nil {
		t.rgba = image.NewRGBA(m.tileRect(lv, tx, ty))
	}
	dst := t.rgba
	for j := 0; j < 2; j++ {
		for i := 0; i < 2; i++ {
			cx, cy := tx*2+i, ty*2+j
			// The quarter of dst that this child fills.
			q := image.Rect(
				dst.Rect.Min.X+i*TileSize/2, dst.Rect.Min.Y+j*TileSize/2,
				dst.Rect.Min.X+(i+1)*TileSize/2, dst.Rect.Min.Y+(j+1)*TileSize/2,
			).Intersect(dst.Rect)
			if q.Empty() {
				continue
			}
			var src *image.RGBA
			if cx < below.cols && cy < below.rows {
				src = below.tiles[cy*below.cols+cx].rgba
			}
			if src == nil {
				sub := dst.SubImage(q).(*image.RGBA)
				draw.Draw(sub, q, image.Transparent, image.Point{}, draw.Src)
				continue
			}
			halve(dst, q, src)
		}
	}
}

// halve fills q in dst with src at half size: each pixel the average of
// a 2x2 block, with the last row or column repeated where src is odd.
func halve(dst *image.RGBA, q image.Rectangle, src *image.RGBA) {
	sb := src.Rect
	for y := q.Min.Y; y < q.Max.Y; y++ {
		sy0 := sb.Min.Y + (y-q.Min.Y)*2
		if sy0 >= sb.Max.Y {
			break
		}
		sy1 := min(sy0+1, sb.Max.Y-1)
		r0 := src.Pix[src.PixOffset(sb.Min.X, sy0):]
		r1 := src.Pix[src.PixOffset(sb.Min.X, sy1):]
		d := dst.Pix[dst.PixOffset(q.Min.X, y):]
		for x := 0; x < q.Dx(); x++ {
			sx0 := x * 2
			if sb.Min.X+sx0 >= sb.Max.X {
				break
			}
			sx1 := min(sx0+1, sb.Dx()-1)
			a, b := sx0*4, sx1*4
			for c := 0; c < 4; c++ {
				sum := uint32(r0[a+c]) + uint32(r0[b+c]) + uint32(r1[a+c]) + uint32(r1[b+c])
				d[x*4+c] = uint8((sum + 2) / 4)
			}
		}
	}
}
