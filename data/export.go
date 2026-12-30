// SPDX-License-Identifier: Apache-2.0

package data

import (
	"context"
	"encoding/csv"
	"fmt"
	"image"
	"image/png"
	"io"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// WriteCSV writes the rows of m as CSV, with the column names first and
// the cells as the grid shows them. For a View it writes every row that
// passes the filter, in the view's order, closed groups included; for
// Paged it loads every page from the source, in the source's order; for
// other models it writes the data rows as they are.
func WriteCSV(ctx context.Context, w io.Writer, m Model) error {
	cw := csv.NewWriter(w)
	cols := m.Columns()
	rec := make([]string, len(cols))
	for i, c := range cols {
		rec[i] = c.Name
	}
	if err := cw.Write(rec); err != nil {
		return err
	}
	var buf []byte
	switch m := m.(type) {
	case *View:
		res := m.cur.Load()
		n := res.snap.Len()
		if res.rows != nil {
			n = len(res.rows)
		}
		for i := range n {
			if i&0xfff == 0 && ctx.Err() != nil {
				return ctx.Err()
			}
			fr := i
			if res.rows != nil {
				fr = int(res.rows[i])
			}
			for c := range cols {
				buf = res.snap.AppendText(buf[:0], fr, c)
				rec[c] = string(buf)
			}
			if err := cw.Write(rec); err != nil {
				return err
			}
		}
	case *Paged:
		n, err := m.src.Len(ctx)
		if err != nil {
			return err
		}
		col, desc := m.Sort()
		ps := m.pageSize()
		for off := 0; off < n; off += ps {
			var rows [][]string
			if s, ok := m.src.(SortedSource); ok && col >= 0 {
				rows, err = s.LoadSorted(ctx, off, ps, col, desc)
			} else {
				rows, err = m.src.Load(ctx, off, ps)
			}
			if err != nil {
				return err
			}
			for _, r := range rows {
				if err := cw.Write(r); err != nil {
					return err
				}
			}
		}
	default:
		if sy, ok := m.(Syncer); ok {
			sy.Sync()
		}
		for i := range m.Len() {
			if m.Row(i).Kind != DataRow {
				continue
			}
			for c := range cols {
				buf = m.AppendText(buf[:0], i, c)
				rec[c] = string(buf)
			}
			if err := cw.Write(rec); err != nil {
				return err
			}
		}
	}
	cw.Flush()
	return cw.Error()
}

// Picture draws a widget, such as a chart, without a window, size dp by
// dp at pxPerDp pixels per dp, and returns the picture. It needs a GPU
// without a display (on Linux, Mesa with EGL_PLATFORM=surfaceless).
func Picture(size image.Point, pxPerDp float32, w layout.Widget) (*image.RGBA, error) {
	if pxPerDp <= 0 {
		pxPerDp = 1
	}
	px := image.Pt(int(float32(size.X)*pxPerDp+.5), int(float32(size.Y)*pxPerDp+.5))
	win, err := headless.NewWindow(px.X, px.Y)
	if err != nil {
		return nil, fmt.Errorf("data: drawing without a window: %w", err)
	}
	defer win.Release()
	var ops op.Ops
	var router input.Router
	// A few frames, so animations and cached layouts settle.
	for range 3 {
		ops.Reset()
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: pxPerDp, PxPerSp: pxPerDp},
			Constraints: layout.Exact(px), Source: router.Source()}
		w(gtx)
		router.Frame(&ops)
	}
	if err := win.Frame(&ops); err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rectangle{Max: px})
	if err := win.Screenshot(img); err != nil {
		return nil, err
	}
	return img, nil
}

// WritePNG draws a widget as Picture does and writes it as PNG.
func WritePNG(w io.Writer, size image.Point, pxPerDp float32, lay layout.Widget) error {
	img, err := Picture(size, pxPerDp, lay)
	if err != nil {
		return err
	}
	return png.Encode(w, img)
}

// GridPages draws the rows of m as pages for printing or a PDF: each
// page is width by height dp, with the header on every page, drawn at
// pxPerDp. It draws at most maxPages pages; 0 means 100.
func GridPages(th *fish.Theme, m Model, width, height int, pxPerDp float32, maxPages int) ([]image.Image, error) {
	if maxPages <= 0 {
		maxPages = 100
	}
	if sy, ok := m.(Syncer); ok {
		sy.Sync()
	}
	var g Grid
	n := m.Len()
	var pages []image.Image
	for first := 0; first < max(n, 1) && len(pages) < maxPages; {
		var shown int
		img, err := Picture(image.Pt(width, height), pxPerDp, func(gtx layout.Context) layout.Dimensions {
			th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				// Paper is white whatever the window's theme.
				fill(gtx.Ops, image.Rectangle{Max: gtx.Constraints.Max}, th.Scheme.Surface)
				g.List.Position = layout.Position{First: first}
				d := GridView(th, &g, m).Layout(gtx)
				shown = g.List.Position.Count
				return d
			})
			return layout.Dimensions{Size: gtx.Constraints.Max}
		})
		if err != nil {
			return nil, err
		}
		pages = append(pages, img)
		// The last row in view may be cut off; it starts the next page.
		step := max(1, shown-1)
		if first+shown >= n {
			break
		}
		first += step
	}
	return pages, nil
}
