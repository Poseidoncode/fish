// SPDX-License-Identifier: Apache-2.0

package printing

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/internal/pdf"
)

// Paper is a sheet size, in points (1/72 inch).
type Paper struct {
	Name          string
	Width, Height float64
}

// Common paper sizes.
var (
	A3     = Paper{"A3", 842, 1191}
	A4     = Paper{"A4", 595, 842}
	A5     = Paper{"A5", 420, 595}
	Letter = Paper{"Letter", 612, 792}
	Legal  = Paper{"Legal", 612, 1008}
)

// Papers lists the paper sizes above, for a choice in a dialog.
var Papers = []Paper{A4, Letter, A3, A5, Legal}

// Margins are the space around a page's content, in points.
type Margins struct {
	Top, Right, Bottom, Left float64
}

// UniformMargins returns margins of pt points on every side.
func UniformMargins(pt float64) Margins { return Margins{pt, pt, pt, pt} }

// Page is a page setup.
type Page struct {
	// Paper is the sheet; zero means A4.
	Paper Paper
	// Landscape turns the paper.
	Landscape bool
	// Margins surround the content; zero means 36 points (half an inch)
	// on every side.
	Margins Margins
}

// Size returns the sheet's size in points, turned if Landscape.
func (p Page) Size() (w, h float64) {
	pp := p.Paper
	if pp.Width <= 0 || pp.Height <= 0 {
		pp = A4
	}
	w, h = pp.Width, pp.Height
	if p.Landscape {
		w, h = h, w
	}
	return w, h
}

func (p Page) margins() Margins {
	if p.Margins == (Margins{}) {
		return UniformMargins(36)
	}
	return p.Margins
}

// PageFunc draws page number page, from 0, into gtx, whose constraints
// are the area inside the margins, and reports whether more pages
// follow.
type PageFunc func(gtx layout.Context, page int) (more bool)

// Document is something to print: a page setup and its pages.
type Document struct {
	Page  Page
	Pages PageFunc
	// DPI is the resolution pages are drawn at; zero means 200.
	DPI float64
	// Theme gives the paper's color, its Surface; nil means white.
	Theme *fish.Theme
	// MaxPages stops a document that keeps reporting more pages; zero
	// means 1000.
	MaxPages int
}

// pointsPerDp: a dp on paper is 1/96 inch, as a CSS pixel, so widgets
// keep the size they have on a typical screen.
const pointsPerDp = 72.0 / 96.0

// metric returns the metric pages are drawn at, for px pixels per point.
func metric(pxPerPt float64) unit.Metric {
	d := float32(pxPerPt * pointsPerDp)
	return unit.Metric{PxPerDp: d, PxPerSp: d}
}

func (d Document) dpi() float64 {
	if d.DPI > 0 {
		return d.DPI
	}
	return 200
}

func (d Document) maxPages() int {
	if d.MaxPages > 0 {
		return d.MaxPages
	}
	return 1000
}

// drawPage draws one page at pxPerPt pixels per point: paper, then the
// content inside the margins. It returns whether more pages follow.
func (d Document) drawPage(gtx layout.Context, page int, pxPerPt float64) bool {
	w, h := d.Page.Size()
	m := d.Page.margins()
	px := func(v float64) int { return int(math.Round(v * pxPerPt)) }
	paper := image.Pt(px(w), px(h))
	bg := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	if d.Theme != nil {
		bg = d.Theme.Scheme.Surface
	}
	paint.FillShape(gtx.Ops, bg, clip.Rect{Max: paper}.Op())
	area := image.Rect(px(m.Left), px(m.Top), paper.X-px(m.Right), paper.Y-px(m.Bottom))
	if area.Empty() {
		return false
	}
	defer op.Offset(area.Min).Push(gtx.Ops).Pop()
	defer clip.Rect{Max: area.Size()}.Push(gtx.Ops).Pop()
	cg := gtx
	cg.Metric = metric(pxPerPt)
	cg.Constraints = layout.Exact(area.Size())
	return d.Pages(cg, page)
}

// ErrNoPages is returned for a Document without a page function.
var ErrNoPages = errors.New("printing: the document has no Pages function")

// Render draws every page and returns them as pictures. It needs a GPU
// without a display (on Linux, Mesa with EGL_PLATFORM=surfaceless).
func (d Document) Render() ([]image.Image, error) {
	if d.Pages == nil {
		return nil, ErrNoPages
	}
	pxPerPt := d.dpi() / 72
	w, h := d.Page.Size()
	size := image.Pt(int(math.Round(w*pxPerPt)), int(math.Round(h*pxPerPt)))
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		return nil, fmt.Errorf("printing: drawing pages without a window: %w", err)
	}
	defer win.Release()
	var pages []image.Image
	var ops op.Ops
	var router input.Router
	for page := 0; page < d.maxPages(); page++ {
		more := false
		// Two frames, so text and cached layouts settle.
		for range 2 {
			ops.Reset()
			gtx := layout.Context{Ops: &ops, Metric: metric(pxPerPt), Constraints: layout.Exact(size), Source: router.Source()}
			more = d.drawPage(gtx, page, pxPerPt)
			router.Frame(&ops)
		}
		if err := win.Frame(&ops); err != nil {
			return nil, err
		}
		img := image.NewRGBA(image.Rectangle{Max: size})
		if err := win.Screenshot(img); err != nil {
			return nil, err
		}
		pages = append(pages, img)
		if !more {
			break
		}
	}
	return pages, nil
}

// WritePDF draws the pages as Render does and writes them as a PDF, each
// picture filling its sheet.
func (d Document) WritePDF(w io.Writer, title string) error {
	pages, err := d.Render()
	if err != nil {
		return err
	}
	return d.writePDF(w, pages, title)
}

func (d Document) writePDF(w io.Writer, pages []image.Image, title string) error {
	pw, ph := d.Page.Size()
	return pdf.Write(w, pages, pdf.Options{Width: pw, Height: ph, Title: title, Producer: "Fish printing package"})
}

// Paginate returns a PageFunc that stacks blocks down the page, gap dp
// apart, and starts a new page when the next block doesn't fit. A block
// taller than a page gets a page of its own and is cut at its bottom.
// Blocks are measured again when the page area changes size.
func Paginate(gap unit.Dp, blocks ...layout.Widget) PageFunc {
	p := &paginator{gap: gap, blocks: blocks}
	return p.page
}

type paginator struct {
	gap     unit.Dp
	blocks  []layout.Widget
	size    image.Point
	starts  []int // index of each page's first block
	scratch op.Ops
}

func (p *paginator) measure(gtx layout.Context) {
	size := gtx.Constraints.Max
	if size == p.size && p.starts != nil {
		return
	}
	p.size = size
	p.starts = p.starts[:0]
	gap := gtx.Dp(p.gap)
	y := 0
	for i, b := range p.blocks {
		p.scratch.Reset()
		mg := gtx
		mg.Ops = &p.scratch
		mg.Constraints = layout.Constraints{Max: image.Pt(size.X, 1<<24)}
		mg.Constraints.Min.X = size.X
		h := b(mg).Size.Y
		if i == 0 || y > 0 && y+gap+h > size.Y {
			p.starts = append(p.starts, i)
			y = h
			continue
		}
		if y > 0 {
			y += gap
		}
		y += h
	}
	if len(p.starts) == 0 {
		p.starts = append(p.starts, 0)
	}
}

func (p *paginator) page(gtx layout.Context, page int) bool {
	p.measure(gtx)
	if page >= len(p.starts) {
		return false
	}
	end := len(p.blocks)
	if page+1 < len(p.starts) {
		end = p.starts[page+1]
	}
	gap := gtx.Dp(p.gap)
	y := 0
	for _, b := range p.blocks[p.starts[page]:end] {
		off := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
		bg := gtx
		bg.Constraints = layout.Constraints{Min: image.Pt(gtx.Constraints.Max.X, 0), Max: image.Pt(gtx.Constraints.Max.X, 1<<24)}
		d := b(bg)
		off.Pop()
		y += d.Size.Y + gap
	}
	return page+1 < len(p.starts)
}

// PageCount reports how many pages a document has when drawn at a
// size, without a GPU, by asking its page function for pages until it
// reports no more.
func (d Document) PageCount(gtx layout.Context) int {
	if d.Pages == nil {
		return 0
	}
	var ops op.Ops
	n := 0
	for n < d.maxPages() {
		ops.Reset()
		g := gtx
		g.Ops = &ops
		more := d.drawPage(g, n, d.dpi()/72)
		n++
		if !more {
			break
		}
	}
	return n
}
