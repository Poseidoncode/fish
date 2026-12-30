// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"image"
	"image/color"
	"math"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"

	"github.com/Poseidoncode/fish/fish"
)

// Bars is one group of values of a bar chart, one value per category.
type Bars struct {
	Name   string
	Values []float64
	// Color is the bar color; zero picks one from Palette.
	Color color.NRGBA
}

// BarChartStyle draws a bar chart.
type BarChartStyle struct {
	State *Chart
	th    *fish.Theme
}

// BarChart returns a chart of vertical bars, one cluster per category
// with one bar per group; labels name the categories. The Y axis starts
// at zero. The groups are copied into c, so the call does not allocate;
// keep labels and the values in variables that live across frames.
func BarChart(th *fish.Theme, c *Chart, labels []string, bars ...Bars) BarChartStyle {
	c.barLabels = labels
	c.bars = append(c.bars[:0], bars...)
	c.marks = c.marks[:0]
	return BarChartStyle{State: c, th: th}
}

// Layout fills the space offered by gtx with the chart.
func (s BarChartStyle) Layout(gtx layout.Context) layout.Dimensions {
	c := s.State
	c.kind = kindBar
	c.Static = true
	c.deps = c.deps[:0]
	// Bar values are plain slices with no version, so the chart is drawn
	// every frame; bar charts are small.
	c.boundary.Invalidate()
	lo, hi := 0.0, 0.0
	for i := range c.bars {
		for _, v := range c.bars[i].Values {
			if !math.IsNaN(v) {
				lo, hi = math.Min(lo, v), math.Max(hi, v)
			}
		}
	}
	c.dual = false
	ys := [2]yRange{{lo, hi}, {lo, hi}}
	c.fitMarks(&ys)
	lo, hi = ys[Left].lo, ys[Left].hi
	if hi == lo {
		hi = lo + 1
	}
	c.View = View{X0: 0, X1: float64(max(1, len(c.barLabels))), Y0: lo, Y1: hi + (hi-lo)*0.05}
	c.fitted = true
	c.th = s.th
	if c.drawFn == nil {
		c.drawFn = c.draw
	}
	return c.boundary.Layout(gtx, s.th, c.drawFn)
}

func (c *Chart) drawBars(gtx layout.Context) {
	th := c.th
	c.axes.update(c)
	c.axes.draw(gtx, th, c)
	n := len(c.barLabels)
	if n == 0 || len(c.bars) == 0 {
		return
	}
	p := c.plot
	cl := clip.Rect(p).Push(gtx.Ops)
	c.drawMarks(gtx, true)
	cl.Pop()
	slot := float32(p.Dx()) / float32(n)
	groups := len(c.bars)
	inner := slot * 0.72
	bw := inner / float32(groups)
	gap := max(0, min(float32(gtx.Dp(2)), bw*0.15))
	base := c.py(math.Max(c.View.Y0, math.Min(0, c.View.Y1)))
	r := gtx.Dp(3)
	for i := 0; i < n; i++ {
		x0 := float32(p.Min.X) + slot*float32(i) + (slot-inner)/2
		for g := range c.bars {
			b := &c.bars[g]
			if i >= len(b.Values) || math.IsNaN(b.Values[i]) {
				continue
			}
			top := c.py(b.Values[i])
			y0, y1 := min(top, base), max(top, base)
			rect := image.Rect(int(x0+bw*float32(g)+gap/2), int(y0), int(x0+bw*float32(g+1)-gap/2), int(y1))
			if rect.Dx() < 1 {
				rect.Max.X = rect.Min.X + 1
			}
			col := seriesColor(th, b.Color, g)
			rr := clip.RRect{Rect: rect, NE: r, NW: r}
			if b.Values[i] < 0 {
				rr = clip.RRect{Rect: rect, SE: r, SW: r}
			}
			paint.FillShape(gtx.Ops, col, rr.Op(gtx.Ops))
		}
		// Category label, skipped when it is wider than its slot.
		lbl := c.barLabels[i]
		if w := c.axes.measure(gtx, th, lbl); float32(w) <= slot {
			c.axes.label(gtx, th, lbl, image.Pt(int(float32(p.Min.X)+slot*(float32(i)+0.5)), p.Max.Y+gtx.Dp(gapX)), layout.N)
		}
	}
	cl = clip.Rect(p).Push(gtx.Ops)
	c.drawMarks(gtx, false)
	cl.Pop()
}
