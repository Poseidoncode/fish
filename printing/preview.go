// SPDX-License-Identifier: Apache-2.0

package printing

import (
	"image"
	"strconv"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// Preview is the state of a print preview.
type Preview struct {
	// Page is the page shown, from 0.
	Page int

	prev, next widget.Clickable
	count      int
	countFor   image.Point
	label      string
	labelFor   [2]int
}

// Refresh makes the preview count the pages again, after the document
// changed.
func (p *Preview) Refresh() { p.count = 0 }

// Pages returns the number of pages the preview counted.
func (p *Preview) Pages() int { return p.count }

// PreviewStyle draws a document's pages one at a time on a grey
// background, with buttons to go to the previous and next page.
type PreviewStyle struct {
	State *Preview
	Doc   Document
	// PageLabel formats the page counter; nil writes "Page 2 of 5".
	PageLabel func(page, pages int) string
	th        *fish.Theme
}

// PreviewOf returns a preview of doc.
func PreviewOf(th *fish.Theme, p *Preview, doc Document) PreviewStyle {
	return PreviewStyle{State: p, Doc: doc, th: th}
}

// Layout draws the preview in the available space.
func (s PreviewStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	p := s.State
	if p.prev.Clicked(gtx) && p.Page > 0 {
		p.Page--
	}
	if p.next.Clicked(gtx) && p.Page+1 < p.count {
		p.Page++
	}
	size := gtx.Constraints.Max
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Row(gtx, layout.Middle, 8,
					func(gtx layout.Context) layout.Dimensions {
						if p.Page == 0 {
							gtx = gtx.Disabled()
						}
						return fish.GhostButton(th, &p.prev, th.Strings.Previous).Layout(gtx)
					},
					func(gtx layout.Context) layout.Dimensions {
						if p.Page+1 >= p.count {
							gtx = gtx.Disabled()
						}
						return fish.GhostButton(th, &p.next, th.Strings.Next).Layout(gtx)
					},
					fish.Text(th, fish.Body, s.label(p.Page, p.count)).Muted().Layout,
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			area := gtx.Constraints.Max
			paint.FillShape(gtx.Ops, th.Scheme.SurfaceSunken, clip.Rect{Max: area}.Op())
			pad := gtx.Dp(16)
			pw, ph := s.Doc.Page.Size()
			scale := min(float64(area.X-2*pad)/pw, float64(area.Y-2*pad)/ph)
			if scale <= 0 || s.Doc.Pages == nil {
				return layout.Dimensions{Size: area}
			}
			if p.count == 0 || p.countFor != size {
				p.count, p.countFor = max(1, s.Doc.PageCount(gtx)), size
				p.Page = min(p.Page, p.count-1)
			}
			paper := image.Pt(int(pw*scale), int(ph*scale))
			at := image.Pt((area.X-paper.X)/2, (area.Y-paper.Y)/2)
			defer op.Offset(at).Push(gtx.Ops).Pop()
			fish.Shadow(gtx, th, image.Rectangle{Max: paper}, 0, fish.Mid)
			defer clip.Rect{Max: paper}.Push(gtx.Ops).Pop()
			s.Doc.drawPage(gtx, p.Page, scale)
			return layout.Dimensions{Size: area}
		}),
	)
}

func (s PreviewStyle) label(page, pages int) string {
	p := s.State
	if p.label != "" && p.labelFor == [2]int{page, pages} {
		return p.label
	}
	p.labelFor = [2]int{page, pages}
	if s.PageLabel != nil {
		p.label = s.PageLabel(page+1, pages)
	} else {
		p.label = "Page " + strconv.Itoa(page+1) + " of " + strconv.Itoa(pages)
	}
	return p.label
}
