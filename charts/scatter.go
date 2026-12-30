// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"image/color"
	"math"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// Scatter is one set of points of a scatter chart.
type Scatter struct {
	Name string
	// Data may be in any order.
	Data Series
	// Color is the marker color; zero picks one from Palette.
	Color color.NRGBA
	// Radius is the marker radius; zero means 3 dp.
	Radius unit.Dp
}

// ScatterChartStyle draws a scatter chart.
type ScatterChartStyle struct {
	State *Chart
	th    *fish.Theme
}

// ScatterChart returns a chart of points. The sets are copied into c, so
// the call does not allocate.
func ScatterChart(th *fish.Theme, c *Chart, sets ...Scatter) ScatterChartStyle {
	c.scatters = append(c.scatters[:0], sets...)
	c.marks = c.marks[:0]
	return ScatterChartStyle{State: c, th: th}
}

// Layout fills the space offered by gtx with the chart.
func (s ScatterChartStyle) Layout(gtx layout.Context) layout.Dimensions {
	c := s.State
	c.kind = kindScatter
	c.FixedY = true
	if len(c.scatters) == 0 {
		return layout.Dimensions{Size: gtx.Constraints.Min}
	}
	return c.layout(gtx, s.th)
}

// drawScatter draws one marker per occupied cell of a grid the size of a
// marker, so overlapping points cost nothing.
func (c *Chart) drawScatter(gtx layout.Context) {
	th := c.th
	for i := range c.scatters {
		set := &c.scatters[i]
		rad := set.Radius
		if rad == 0 {
			rad = 3
		}
		r := max(1, gtx.Dp(rad))
		cell := max(1, r)
		gw := c.plot.Dx()/cell + 1
		gh := c.plot.Dy()/cell + 1
		words := (gw*gh + 63) / 64
		if cap(c.cells) < words {
			c.cells = make([]uint64, words)
		}
		cells := c.cells[:words]
		clear(cells)
		col := seriesColor(th, set.Color, i)
		var p clip.Path
		p.Begin(gtx.Ops)
		n := set.Data.Len()
		pts, fast := set.Data.(*Points)
		for j := 0; j < n; j++ {
			var x, y float64
			if fast {
				x, y = pts.X[j], pts.Y[j]
			} else {
				x, y = set.Data.At(j)
			}
			if math.IsNaN(x) || math.IsNaN(y) || x < c.View.X0 || x > c.View.X1 || y < c.View.Y0 || y > c.View.Y1 {
				continue
			}
			px, py := int(c.px(x)), int(c.py(y))
			gx, gy := (px-c.plot.Min.X)/cell, (py-c.plot.Min.Y)/cell
			if gx < 0 || gy < 0 || gx >= gw || gy >= gh {
				continue
			}
			k := gy*gw + gx
			if cells[k/64]&(1<<(k%64)) != 0 {
				continue
			}
			cells[k/64] |= 1 << (k % 64)
			addCircle(&p, float32(px), float32(py), float32(r))
		}
		paint.FillShape(gtx.Ops, fish.WithAlpha(col, 0.8), clip.Outline{Path: p.End()}.Op())
	}
}

// addCircle adds a circle of radius r around (x, y) to p, as four cubic
// curves.
func addCircle(p *clip.Path, x, y, r float32) {
	const k = 0.5523 // control point distance for a quarter circle
	kr := k * r
	p.MoveTo(f32Pt(x+r, y))
	p.CubeTo(f32Pt(x+r, y+kr), f32Pt(x+kr, y+r), f32Pt(x, y+r))
	p.CubeTo(f32Pt(x-kr, y+r), f32Pt(x-r, y+kr), f32Pt(x-r, y))
	p.CubeTo(f32Pt(x-r, y-kr), f32Pt(x-kr, y-r), f32Pt(x, y-r))
	p.CubeTo(f32Pt(x+kr, y-r), f32Pt(x+r, y-kr), f32Pt(x+r, y))
	p.Close()
}

func f32Pt(x, y float32) f32.Point { return f32.Point{X: x, Y: y} }
