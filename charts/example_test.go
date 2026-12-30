// SPDX-License-Identifier: Apache-2.0

package charts_test

import (
	"math"
	"time"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/charts"
	"github.com/Poseidoncode/fish/fish"
)

// A line chart of a day of values, with a time axis. Drag to pan, scroll
// to zoom, double-click to fit.
func ExampleLineChart() {
	th := fish.NewTheme()
	start := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	data := &charts.Points{}
	for i := 0; i < 86400; i += 60 {
		data.X = append(data.X, float64(start.Unix()+int64(i)))
		data.Y = append(data.Y, 50+20*math.Sin(float64(i)/7200))
	}
	var c charts.Chart
	c.XTime = true
	_ = func(gtx layout.Context) layout.Dimensions {
		return charts.LineChart(th, &c, charts.Line{Name: "Load", Data: data, Fill: true}).Layout(gtx)
	}
}

// Live data goes into a Ring; Follow keeps the newest point in view.
func ExampleRing() {
	th := fish.NewTheme()
	r := charts.NewRing(10_000)
	c := charts.Chart{Follow: true, XTime: true}
	// From the frame loop, or from another goroutine through a fish.Value,
	// push new samples:
	r.Push(float64(time.Now().Unix()), 42)
	_ = func(gtx layout.Context) layout.Dimensions {
		return charts.LineChart(th, &c, charts.Line{Name: "Temperature", Data: r}).Layout(gtx)
	}
}

// A bar chart compares groups across categories.
func ExampleBarChart() {
	th := fish.NewTheme()
	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri"}
	thisWeek := charts.Bars{Name: "This week", Values: []float64{12, 18, 9, 22, 17}}
	lastWeek := charts.Bars{Name: "Last week", Values: []float64{10, 14, 11, 19, 20}}
	var c charts.Chart
	_ = func(gtx layout.Context) layout.Dimensions {
		return charts.BarChart(th, &c, days, thisWeek, lastWeek).Layout(gtx)
	}
}

// A threshold and a normal band on a temperature chart, with pressure on
// a second Y axis.
func ExampleThreshold() {
	th := fish.NewTheme()
	temp := &charts.Points{X: []float64{0, 1, 2, 3}, Y: []float64{62, 71, 68, 75}}
	pressure := &charts.Points{X: []float64{0, 1, 2, 3}, Y: []float64{1012, 1009, 1011, 1004}}
	var c charts.Chart
	_ = func(gtx layout.Context) layout.Dimensions {
		return charts.LineChart(th, &c,
			charts.Line{Name: "Temperature", Data: temp},
			charts.Line{Name: "Pressure", Data: pressure, Axis: charts.Right},
		).Marks(
			charts.Threshold(80, "Limit 80 °C"),
			charts.HBand(55, 75, "Normal"),
			charts.Mark{Kind: charts.MarkVLine, X0: 2, Label: "Valve opened", Intent: fish.Info},
		).Layout(gtx)
	}
}
