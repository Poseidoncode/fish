// SPDX-License-Identifier: Apache-2.0

package data

import (
	"image"
	"io"
	"time"

	"github.com/Poseidoncode/fish/internal/pdf"
)

// PDFOptions sets up WritePDF.
type PDFOptions struct {
	// Width and Height are the page size in points (1/72 inch); zero
	// means A4 (595 by 842). A landscape picture turns its page.
	Width, Height float64
	// Margin is the space around each picture, in points; 36 if zero.
	Margin float64
	// Title is stored in the document's information.
	Title string
	// Created is the creation date stored; zero means none, so the same
	// pages give the same file.
	Created time.Time
}

// WritePDF writes a PDF document with one picture per page, scaled to fit
// inside the margins and centered. Pictures keep their pixels: text in
// them is not searchable. Transparent pixels show as white paper.
func WritePDF(w io.Writer, pages []image.Image, opt PDFOptions) error {
	pw, ph := opt.Width, opt.Height
	if pw <= 0 || ph <= 0 {
		pw, ph = 595, 842
	}
	margin := opt.Margin
	if margin == 0 {
		margin = 36
	}
	return pdf.Write(w, pages, pdf.Options{Width: pw, Height: ph, Margin: margin, Turn: true,
		Title: opt.Title, Producer: "Fish data package", Created: opt.Created})
}
