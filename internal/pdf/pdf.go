// SPDX-License-Identifier: Apache-2.0

// Package pdf writes PDF documents of pictures, one per page, for the
// data and printing packages.
package pdf

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"io"
	"strings"
	"time"
)

// Options sets up Write.
type Options struct {
	// Width and Height are the page size in points (1/72 inch).
	Width, Height float64
	// Margin is the space around each picture, in points.
	Margin float64
	// Turn gives a landscape picture a landscape page.
	Turn bool
	// Title is stored in the document's information.
	Title string
	// Producer names the program that made the document.
	Producer string
	// Created is the creation date stored; zero means none.
	Created time.Time
}

// Write writes a PDF document with one picture per page, scaled to fit
// inside the margins and centered. Transparent pixels show as white
// paper.
func Write(w io.Writer, pages []image.Image, opt Options) error {
	if len(pages) == 0 {
		return fmt.Errorf("pdf: a document needs at least one page")
	}
	pw, ph := opt.Width, opt.Height
	margin := opt.Margin
	bw := bufio.NewWriter(w)
	cw := &countWriter{w: bw}
	var offsets []int64
	obj := func(body func()) int {
		offsets = append(offsets, cw.n)
		fmt.Fprintf(cw, "%d 0 obj\n", len(offsets))
		body()
		io.WriteString(cw, "\nendobj\n")
		return len(offsets)
	}
	io.WriteString(cw, "%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	// Objects 1 and 2 are the catalog and the page tree; their numbers
	// are fixed so pages can name their parent before it is written.
	nPages := len(pages)
	pageIDs := make([]int, nPages)
	for i := range pages {
		// catalog=1, pages=2, info=3, then per page: page, content, image.
		pageIDs[i] = 4 + 3*i
	}
	obj(func() { io.WriteString(cw, "<< /Type /Catalog /Pages 2 0 R >>") })
	obj(func() {
		var kids strings.Builder
		for i, id := range pageIDs {
			if i > 0 {
				kids.WriteByte(' ')
			}
			fmt.Fprintf(&kids, "%d 0 R", id)
		}
		fmt.Fprintf(cw, "<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), nPages)
	})
	obj(func() {
		fmt.Fprintf(cw, "<< /Producer %s", pdfString(opt.Producer))
		if opt.Title != "" {
			fmt.Fprintf(cw, " /Title %s", pdfString(opt.Title))
		}
		if !opt.Created.IsZero() {
			fmt.Fprintf(cw, " /CreationDate (D:%s)", opt.Created.UTC().Format("20060102150405Z"))
		}
		io.WriteString(cw, " >>")
	})
	for i, img := range pages {
		b := img.Bounds()
		w, h := pw, ph
		if opt.Turn && b.Dx() > b.Dy() && w < h {
			w, h = h, w
		}
		scale := min((w-2*margin)/float64(b.Dx()), (h-2*margin)/float64(b.Dy()))
		iw, ih := float64(b.Dx())*scale, float64(b.Dy())*scale
		x, y := (w-iw)/2, (h-ih)/2
		content := fmt.Sprintf("q %.3f 0 0 %.3f %.3f %.3f cm /Im0 Do Q", iw, ih, x, y)
		pageID := obj(func() {
			fmt.Fprintf(cw, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /XObject << /Im0 %d 0 R >> >> /Contents %d 0 R >>",
				w, h, pageIDs[i]+2, pageIDs[i]+1)
		})
		if pageID != pageIDs[i] {
			return fmt.Errorf("pdf: internal error numbering objects")
		}
		obj(func() {
			fmt.Fprintf(cw, "<< /Length %d >>\nstream\n%s\nendstream", len(content)+0, content)
		})
		pixels, err := deflateRGB(img)
		if err != nil {
			return err
		}
		obj(func() {
			fmt.Fprintf(cw, "<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n",
				b.Dx(), b.Dy(), len(pixels))
			cw.Write(pixels)
			io.WriteString(cw, "\nendstream")
		})
	}
	xref := cw.n
	fmt.Fprintf(cw, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, off := range offsets {
		fmt.Fprintf(cw, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(cw, "trailer\n<< /Size %d /Root 1 0 R /Info 3 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	if cw.err != nil {
		return cw.err
	}
	return bw.Flush()
}

// deflateRGB returns img's pixels as zlib-compressed RGB rows, composited
// over white.
func deflateRGB(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	z := zlib.NewWriter(&buf)
	b := img.Bounds()
	row := make([]byte, 3*b.Dx())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			// Premultiplied colour over white. GPU read-backs can leave
			// colour in transparent pixels; it can't exceed the opacity.
			r, g, bl = min(r, a), min(g, a), min(bl, a)
			wht := 0xffff - a
			row[3*(x-b.Min.X)] = uint8((r + wht) >> 8)
			row[3*(x-b.Min.X)+1] = uint8((g + wht) >> 8)
			row[3*(x-b.Min.X)+2] = uint8((bl + wht) >> 8)
		}
		if _, err := z.Write(row); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// pdfString returns s as a PDF text string: UTF-16 with a byte order
// mark, in hexadecimal, so any language works.
func pdfString(s string) string {
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, r := range s {
		if r > 0xffff {
			r -= 0x10000
			fmt.Fprintf(&b, "%04X%04X", 0xd800+(r>>10), 0xdc00+(r&0x3ff))
			continue
		}
		fmt.Fprintf(&b, "%04X", r)
	}
	b.WriteString(">")
	return b.String()
}

type countWriter struct {
	w   io.Writer
	n   int64
	err error
}

func (c *countWriter) Write(p []byte) (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	n, err := c.w.Write(p)
	c.n += int64(n)
	c.err = err
	return n, err
}
