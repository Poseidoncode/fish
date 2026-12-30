// SPDX-License-Identifier: Apache-2.0

package canvas

import (
	"image"

	"github.com/Poseidoncode/loaves/op/paint"
)

// gpuCopy is a tile's copy for the GPU: a paint.DynamicImage of Fish's
// Gio fork, whose texture stays and takes only the changed pixels.
type gpuCopy struct {
	img paint.DynamicImage
	ok  bool
}

// update brings the copy up to date with near[4] and returns its op;
// dirty is the part of the tile that changed, and sides the parts of the
// border whose neighbors did.
func (g *gpuCopy) update(near [9]*image.RGBA, bounds, dirty image.Rectangle, sides borderSides) paint.ImageOp {
	c := near[4]
	size := c.Rect.Size().Add(image.Pt(2, 2))
	if !g.ok || g.img.Size() != size {
		g.img, g.ok = paint.NewDynamicImage(size), true
		dirty, sides = c.Rect, allSides
	}
	if dirty = dirty.Intersect(c.Rect); !dirty.Empty() {
		edit := dirty.Sub(c.Rect.Min).Add(image.Pt(1, 1))
		g.img.Edit(edit, func(dst *image.RGBA) { copyInside(dst, c, dirty) })
	}
	// One edit writes the sides; each is recorded as a change of its own
	// so the upload covers the strips, not the whole tile.
	for i, r := range sides.rects(size) {
		g.img.Edit(r, func(dst *image.RGBA) {
			if i == 0 {
				writeBorder(dst, near, bounds, sides)
			}
		})
	}
	return g.img.Op()
}

// pixels returns a copy of the pixels, for tests.
func (g *gpuCopy) pixels() *image.RGBA {
	var out *image.RGBA
	g.img.Edit(image.Rectangle{}, func(pix *image.RGBA) {
		out = image.NewRGBA(pix.Rect)
		copy(out.Pix, pix.Pix)
	})
	return out
}

// DynamicTiles reports whether tiles are updated in place on the GPU,
// uploading only what changed, which Loaves always does. It is kept for
// programs written when Fish also ran on Gio, where it could be false.
func DynamicTiles() bool { return true }

// rects returns the parts of a bordered copy of size the sides cover.
func (s borderSides) rects(size image.Point) []image.Rectangle {
	var out []image.Rectangle
	if s&leftSide != 0 {
		out = append(out, image.Rect(0, 0, 1, size.Y))
	}
	if s&rightSide != 0 {
		out = append(out, image.Rect(size.X-1, 0, size.X, size.Y))
	}
	if s&topSide != 0 {
		out = append(out, image.Rect(0, 0, size.X, 1))
	}
	if s&bottomSide != 0 {
		out = append(out, image.Rect(0, size.Y-1, size.X, size.Y))
	}
	return out
}
