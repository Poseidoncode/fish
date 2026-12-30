// SPDX-License-Identifier: Apache-2.0

// Package charts draws data with Fish's theme: line and area charts, bar
// charts, scatter charts and sparklines, with axes, a crosshair and a
// tooltip, panning and zooming with a mouse or touch, live data, marks
// such as thresholds and bands, and a second Y axis. Numbers and dates on
// the axes follow the theme's Strings.
//
// Experimental: the package may change between its own versions; Fish's
// v1 compatibility promise does not cover it (ADR-003). Its design is in
// docs/rfc/charts.md.
//
// Like Fish's components, a chart is a state value owned by the program,
// a *Chart, and a style built every frame:
//
//	var c charts.Chart
//	data := &charts.Points{X: xs, Y: ys}
//	...
//	charts.LineChart(th, &c, charts.Line{Name: "CPU", Data: data}).Layout(gtx)
//
// Drawing cost does not grow with the data: lines keep the first, lowest,
// highest and last point of each pixel column, so a million points draw
// as at most four points per column.
package charts
