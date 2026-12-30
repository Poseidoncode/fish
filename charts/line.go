// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"image/color"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// Line is one series of a line chart.
type Line struct {
	Name string
	// Data must have X in ascending order. A NaN Y breaks the line.
	Data Series
	// Color is the line color; zero picks one from Palette.
	Color color.NRGBA
	// Width is the line width; zero means 1.5 dp.
	Width unit.Dp
	// Fill shades the area under the line, making an area chart.
	Fill bool
	// Axis is the Y axis the line is measured on. When any line is on
	// the Right axis, the chart shows a second Y axis on the right.
	Axis Axis
}

// LineChartStyle draws a line chart.
type LineChartStyle struct {
	State *Chart
	th    *fish.Theme
}

// LineChart returns a chart of lines that share one X and one Y axis. The
// lines are copied into c, so the call does not allocate.
func LineChart(th *fish.Theme, c *Chart, lines ...Line) LineChartStyle {
	c.kind = kindLine
	c.lines = append(c.lines[:0], lines...)
	c.marks = c.marks[:0]
	return LineChartStyle{State: c, th: th}
}

// Layout fills the space offered by gtx with the chart.
func (s LineChartStyle) Layout(gtx layout.Context) layout.Dimensions {
	c := s.State
	c.kind = kindLine
	if len(c.lines) == 0 {
		return layout.Dimensions{Size: gtx.Constraints.Min}
	}
	return c.layout(gtx, s.th)
}

// SparklineStyle draws a small line without axes, for a card or a table
// cell.
type SparklineStyle struct {
	State *Chart
	Line  Line
	th    *fish.Theme
}

// Sparkline returns a sparkline of data. It fills the space offered by
// gtx, so give it a size; it does not react to the pointer.
func Sparkline(th *fish.Theme, c *Chart, data Series) SparklineStyle {
	return SparklineStyle{State: c, Line: Line{Data: data}, th: th}
}

// Layout draws the sparkline.
func (s SparklineStyle) Layout(gtx layout.Context) layout.Dimensions {
	c := s.State
	c.kind = kindSpark
	c.Static = true
	c.lines = append(c.lines[:0], s.Line)
	c.lines[0].Axis = Left
	c.marks = c.marks[:0]
	return c.layout(gtx, s.th)
}
