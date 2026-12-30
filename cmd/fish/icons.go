// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
)

// loadIcon reads a PNG icon. A square of 1024 × 1024 pixels gives the
// sharpest result on every platform; smaller ones are scaled up.
func loadIcon(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if b := img.Bounds(); b.Dx() != b.Dy() {
		return nil, fmt.Errorf("%s is %d × %d pixels; an icon must be square", path, b.Dx(), b.Dy())
	}
	return img, nil
}

// scaleIcon returns src resized to size × size. Shrinking averages the
// source pixels each output pixel covers, in premultiplied alpha, so
// thin lines stay smooth; growing samples bilinearly.
func scaleIcon(src image.Image, size int) *image.NRGBA {
	b := src.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), src, b.Min, draw.Src) // premultiplied
	n := b.Dx()
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := float64(n) / float64(size)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, bl, a, w float64
			if scale >= 1 {
				x0, x1 := float64(x)*scale, float64(x+1)*scale
				y0, y1 := float64(y)*scale, float64(y+1)*scale
				for sy := int(y0); sy < n && float64(sy) < y1; sy++ {
					wy := min(y1, float64(sy+1)) - max(y0, float64(sy))
					for sx := int(x0); sx < n && float64(sx) < x1; sx++ {
						wx := min(x1, float64(sx+1)) - max(x0, float64(sx))
						c := rgba.RGBAAt(sx, sy)
						k := wx * wy
						r += k * float64(c.R)
						g += k * float64(c.G)
						bl += k * float64(c.B)
						a += k * float64(c.A)
						w += k
					}
				}
			} else {
				fx := (float64(x)+0.5)*scale - 0.5
				fy := (float64(y)+0.5)*scale - 0.5
				ix, iy := int(fx), int(fy)
				tx, ty := fx-float64(ix), fy-float64(iy)
				for _, s := range [4]struct {
					dx, dy int
					k      float64
				}{{0, 0, (1 - tx) * (1 - ty)}, {1, 0, tx * (1 - ty)}, {0, 1, (1 - tx) * ty}, {1, 1, tx * ty}} {
					c := rgba.RGBAAt(min(max(ix+s.dx, 0), n-1), min(max(iy+s.dy, 0), n-1))
					r += s.k * float64(c.R)
					g += s.k * float64(c.G)
					bl += s.k * float64(c.B)
					a += s.k * float64(c.A)
					w += s.k
				}
			}
			r, g, bl, a = r/w, g/w, bl/w, a/w
			if a > 0 {
				out.SetNRGBA(x, y, color.NRGBA{clamp8(r * 255 / a), clamp8(g * 255 / a), clamp8(bl * 255 / a), clamp8(a)})
			}
		}
	}
	return out
}

func clamp8(v float64) uint8 { return uint8(min(255, max(0, v+0.5))) }

func encodePNG(img image.Image) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err) // only fails on writer errors
	}
	return b.Bytes()
}

// icoSizes are the sizes in a Windows icon file.
var icoSizes = []int{16, 20, 24, 32, 40, 48, 64, 128, 256}

// iconImage is one size of an icon.
type iconImage struct {
	size int
	png  []byte
}

func iconSet(src image.Image, sizes []int) []iconImage {
	out := make([]iconImage, len(sizes))
	for i, s := range sizes {
		out[i] = iconImage{s, encodePNG(scaleIcon(src, s))}
	}
	return out
}

// makeICO returns a Windows .ico file holding PNG images, which
// Windows Vista and later read.
func makeICO(imgs []iconImage) []byte {
	var b bytes.Buffer
	le := binary.LittleEndian
	binary.Write(&b, le, [3]uint16{0, 1, uint16(len(imgs))})
	off := 6 + 16*len(imgs)
	for _, im := range imgs {
		d := byte(im.size)
		if im.size >= 256 {
			d = 0
		}
		b.Write([]byte{d, d, 0, 0})
		binary.Write(&b, le, [2]uint16{1, 32})
		binary.Write(&b, le, [2]uint32{uint32(len(im.png)), uint32(off)})
		off += len(im.png)
	}
	for _, im := range imgs {
		b.Write(im.png)
	}
	return b.Bytes()
}

// makeICNS returns a macOS .icns file with PNG images for every size
// Finder and the Dock use, including the double-size ones.
func makeICNS(src image.Image) []byte {
	types := []struct {
		kind string
		size int
	}{
		{"icp4", 16}, {"icp5", 32}, {"icp6", 64}, {"ic07", 128}, {"ic08", 256}, {"ic09", 512},
		{"ic10", 1024}, {"ic11", 32}, {"ic12", 64}, {"ic13", 256}, {"ic14", 512},
	}
	cache := map[int][]byte{}
	var body bytes.Buffer
	for _, t := range types {
		p, ok := cache[t.size]
		if !ok {
			p = encodePNG(scaleIcon(src, t.size))
			cache[t.size] = p
		}
		body.WriteString(t.kind)
		binary.Write(&body, binary.BigEndian, uint32(8+len(p)))
		body.Write(p)
	}
	var b bytes.Buffer
	b.WriteString("icns")
	binary.Write(&b, binary.BigEndian, uint32(8+body.Len()))
	b.Write(body.Bytes())
	return b.Bytes()
}
