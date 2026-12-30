// SPDX-License-Identifier: Apache-2.0

package canvas

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"
)

var (
	red  = color.RGBA{255, 0, 0, 255}
	blue = color.RGBA{0, 0, 255, 255}
)

func TestImageTiles(t *testing.T) {
	m := NewImage(1000, 600) // 4 x 3 tiles
	if used, total := m.Tiles(); used != 0 || total != 12 {
		t.Fatalf("new image: %d of %d tiles used", used, total)
	}
	if len(m.levels) != 3 {
		t.Fatalf("%d levels, want 3 (1000, 500, 250 wide)", len(m.levels))
	}
	m.Fill(image.Rect(250, 250, 260, 260), red) // touches 4 tiles
	if used, _ := m.Tiles(); used != 4 {
		t.Fatalf("a 10 px square over a corner used %d tiles, want 4", used)
	}
	if c := m.RGBAAt(255, 255); c != red {
		t.Fatalf("pixel (255, 255) = %v", c)
	}
	if c := m.RGBAAt(249, 255); c != (color.RGBA{}) {
		t.Fatalf("pixel outside the fill = %v", c)
	}
	g := m.Generation()
	m.Clear(image.Rect(0, 0, 256, 256))
	if used, _ := m.Tiles(); used != 3 || m.Generation() == g {
		t.Fatalf("clearing a whole tile left %d tiles", used)
	}
	if c := m.RGBAAt(255, 255); c != (color.RGBA{}) {
		t.Fatalf("cleared pixel = %v", c)
	}
	// Painting outside does nothing.
	m.Fill(image.Rect(2000, 0, 2100, 10), red)
	if used, _ := m.Tiles(); used != 3 {
		t.Fatal("painting outside the image used tiles")
	}
}

func TestImageLevels(t *testing.T) {
	m := NewImage(600, 300)
	// Red left half, blue right half of the first two columns.
	m.Paint(m.Bounds(), func(dst *image.RGBA) {
		for y := dst.Rect.Min.Y; y < dst.Rect.Max.Y; y++ {
			for x := dst.Rect.Min.X; x < dst.Rect.Max.X; x++ {
				if x%2 == 0 {
					dst.SetRGBA(x, y, red)
				} else {
					dst.SetRGBA(x, y, blue)
				}
			}
		}
	})
	// Level 1 is 300 x 150: every pixel averages a red and a blue one.
	if _, _, ok := m.tileOp(1, 0, 0); !ok {
		t.Fatal("level 1 tile is empty")
	}
	l1 := m.levels[1].tiles[0].rgba
	if l1.Rect != image.Rect(0, 0, 256, 150) {
		t.Fatalf("level 1 tile %v", l1.Rect)
	}
	if c := l1.RGBAAt(10, 10); c != (color.RGBA{128, 0, 128, 255}) {
		t.Fatalf("level 1 pixel = %v, want purple", c)
	}
	m.tileOp(1, 1, 0)
	if c := m.levels[1].tiles[1].rgba; c == nil || c.Rect != image.Rect(256, 0, 300, 150) {
		t.Fatalf("level 1 edge tile %v", c)
	}
	// A change at the bottom right reaches the top level.
	m.Fill(image.Rect(590, 290, 600, 300), color.RGBA{0, 255, 0, 255})
	if !m.levels[2].tiles[0].stale {
		t.Fatal("top level not stale after a change")
	}
	m.tileOp(2, 0, 0)
	top := m.levels[2].tiles[0].rgba
	if top.Rect != image.Rect(0, 0, 150, 75) {
		t.Fatalf("top tile %v", top.Rect)
	}
	if c := top.RGBAAt(149, 74); c.G < 200 {
		t.Fatalf("top level corner = %v, want green", c)
	}
}

func TestImageUndo(t *testing.T) {
	m := NewImage(512, 512)
	m.Fill(image.Rect(0, 0, 10, 10), red)
	r := image.Rect(5, 5, 300, 20)
	s := m.Snapshot(r)
	if s.Bytes() != 256*256*4 {
		t.Fatalf("snapshot holds %d bytes, want one tile's", s.Bytes())
	}
	m.Fill(r, blue)
	redo := m.Restore(s)
	if c := m.RGBAAt(7, 7); c != red {
		t.Fatalf("after undo (7,7) = %v", c)
	}
	if c := m.RGBAAt(280, 10); c != (color.RGBA{}) {
		t.Fatalf("after undo (280,10) = %v", c)
	}
	if used, _ := m.Tiles(); used != 1 {
		t.Fatalf("after undo %d tiles used, want 1", used)
	}
	m.Restore(redo)
	if c := m.RGBAAt(280, 10); c != blue {
		t.Fatalf("after redo (280,10) = %v", c)
	}
}

func TestImageRoundTrip(t *testing.T) {
	src := image.NewNRGBA(image.Rect(10, 20, 310, 220))
	for y := 20; y < 220; y++ {
		for x := 10; x < 310; x++ {
			src.SetNRGBA(x, y, color.NRGBA{uint8(x), uint8(y), 7, 255})
		}
	}
	m := FromImage(src)
	if m.Size() != image.Pt(300, 200) {
		t.Fatalf("size %v", m.Size())
	}
	out := m.ToRGBA()
	if c := out.RGBAAt(299, 199); c != (color.RGBA{309 - 256, 219, 7, 255}) {
		t.Fatalf("corner %v", c)
	}
}

// The GPU copy of a tile has its neighbors' pixels around it, and the
// tile's own edge where the image ends.
func TestTileBorder(t *testing.T) {
	m := NewImage(300, 300)
	m.Fill(image.Rect(0, 0, 256, 256), red)
	m.Fill(image.Rect(256, 0, 300, 256), blue)
	if _, _, ok := m.tileOp(0, 0, 0); !ok {
		t.Fatal("no op")
	}
	g := m.levels[0].tiles[0].gpu.pixels()
	if g.Rect.Size() != image.Pt(258, 258) {
		t.Fatalf("GPU copy %v", g.Rect)
	}
	for _, c := range []struct {
		x, y int
		want color.RGBA
	}{
		{0, 0, red},              // outside the image: the edge repeats
		{1, 1, red},              // the tile's first pixel
		{257, 100, blue},         // the right neighbor
		{100, 257, color.RGBA{}}, // the bottom neighbor is transparent
		{257, 257, color.RGBA{}}, // and the corner one
		{257, 0, blue},           // above the image: the neighbor's edge repeats
	} {
		if got := g.RGBAAt(c.x, c.y); got != c.want {
			t.Errorf("GPU copy (%d, %d) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

// However the GPU copies are kept (in place with the fork's dynamic
// images, or made anew on Gio), after any series of changes they
// hold what a fresh bordered copy would.
func TestGPUCopiesFollowChanges(t *testing.T) {
	m := NewImage(600, 520) // 3 by 3 tiles, the last ones partial
	rng := rand.New(rand.NewPCG(1, 2))
	check := func(step int) {
		t.Helper()
		for lv := range m.levels {
			l := &m.levels[lv]
			for ty := 0; ty < l.rows; ty++ {
				for tx := 0; tx < l.cols; tx++ {
					if _, _, ok := m.tileOp(lv, tx, ty); !ok {
						continue
					}
					var near [9]*image.RGBA
					for j := -1; j <= 1; j++ {
						for i := -1; i <= 1; i++ {
							x, y := tx+i, ty+j
							if x >= 0 && y >= 0 && x < l.cols && y < l.rows {
								near[(j+1)*3+i+1] = l.tiles[y*l.cols+x].rgba
							}
						}
					}
					want := bordered(near, m.levelRect(lv))
					got := l.tiles[ty*l.cols+tx].gpu.pixels()
					if !bytes.Equal(got.Pix, want.Pix) {
						t.Fatalf("step %d: level %d tile (%d, %d): GPU copy differs from a fresh one", step, lv, tx, ty)
					}
				}
			}
		}
	}
	for step := 0; step < 300; step++ {
		x, y := rng.IntN(600), rng.IntN(520)
		r := image.Rect(x, y, x+1+rng.IntN(80), y+1+rng.IntN(80))
		switch rng.IntN(5) {
		case 0:
			m.Clear(r)
		case 1:
			m.Clear(m.Bounds())
		default:
			m.Fill(r, color.RGBA{uint8(rng.IntN(256)), uint8(step), 0x40, 0xff})
		}
		check(step)
	}
}
