// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"fmt"
	"math"
	"testing"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
)

// BenchmarkLinePan pans a line chart by 1% of its range every frame, so
// every frame downsamples and draws again. The RFC's targets are 2 ms for
// 100,000 points and 8 ms for 1,000,000.
func BenchmarkLinePan(b *testing.B) {
	for _, n := range []int{100_000, 1_000_000} {
		b.Run(fmt.Sprintf("points=%d", n), func(b *testing.B) {
			th := fish.NewTheme()
			data := wave(n)
			var c Chart
			w := func(gtx layout.Context) layout.Dimensions {
				return LineChart(th, &c, Line{Name: "a", Data: data}).Layout(gtx)
			}
			f := newFrames(1600, 600)
			f.frame(w)
			full := c.View
			span := (full.X1 - full.X0) / 2
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				x0 := full.X0 + math.Mod(float64(i)*span/100, span)
				c.SetView(View{X0: x0, X1: x0 + span})
				f.frame(w)
			}
			b.ReportMetric(float64(len(c.ds[0].out)), "points/frame")
		})
	}
}

// BenchmarkLinePanMarks is BenchmarkLinePan with a threshold, a band, a
// vertical line and a note, the marks of a monitoring screen. v1.2's
// target is the same 8 ms for 1,000,000 points.
func BenchmarkLinePanMarks(b *testing.B) {
	th := fish.NewTheme()
	data := wave(1_000_000)
	var c Chart
	w := func(gtx layout.Context) layout.Dimensions {
		return LineChart(th, &c, Line{Name: "a", Data: data}).Marks(
			Threshold(85, "Limit 85"), HBand(40, 60, "Normal"), VLine(data.X[400_000], "Restart"), Note(data.X[600_000], 50, "Check"),
		).Layout(gtx)
	}
	f := newFrames(1600, 600)
	f.frame(w)
	full := c.View
	span := (full.X1 - full.X0) / 2
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		x0 := full.X0 + math.Mod(float64(i)*span/100, span)
		c.SetView(View{X0: x0, X1: x0 + span})
		f.frame(w)
	}
}

// BenchmarkLinePanDual pans two lines on two Y axes, 1,000,000 points
// each.
func BenchmarkLinePanDual(b *testing.B) {
	th := fish.NewTheme()
	data := wave(1_000_000)
	other := &Points{X: data.X, Y: make([]float64, len(data.Y))}
	for i, y := range data.Y {
		other.Y[i] = 1000 + y*3
	}
	var c Chart
	w := func(gtx layout.Context) layout.Dimensions {
		return LineChart(th, &c, Line{Name: "a", Data: data}, Line{Name: "b", Data: other, Axis: Right}).Layout(gtx)
	}
	f := newFrames(1600, 600)
	f.frame(w)
	full := c.View
	span := (full.X1 - full.X0) / 2
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		x0 := full.X0 + math.Mod(float64(i)*span/100, span)
		c.SetView(View{X0: x0, X1: x0 + span})
		f.frame(w)
	}
}

// BenchmarkLineFull draws all points of a series, zoomed out, every frame.
func BenchmarkLineFull(b *testing.B) {
	th := fish.NewTheme()
	data := wave(1_000_000)
	var c Chart
	w := func(gtx layout.Context) layout.Dimensions {
		return LineChart(th, &c, Line{Name: "a", Data: data}).Layout(gtx)
	}
	f := newFrames(1600, 600)
	f.frame(w)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data.Changed()
		f.frame(w)
	}
}

// BenchmarkLineLive pushes one point per frame into a 10,000-point ring
// that the chart follows.
func BenchmarkLineLive(b *testing.B) {
	th := fish.NewTheme()
	r := NewRing(10_000)
	for i := 0; i < 10_000; i++ {
		r.Push(float64(i), math.Sin(float64(i)/100))
	}
	c := Chart{Follow: true}
	w := func(gtx layout.Context) layout.Dimensions {
		return LineChart(th, &c, Line{Name: "a", Data: r}).Layout(gtx)
	}
	f := newFrames(1600, 600)
	f.frame(w)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		x := float64(10_000 + i)
		r.Push(x, math.Sin(x/100))
		f.frame(w)
	}
}

// BenchmarkLineSteady is a frame where nothing changed: the drawing is
// replayed.
func BenchmarkLineSteady(b *testing.B) {
	th := fish.NewTheme()
	data := wave(1_000_000)
	var c Chart
	w := func(gtx layout.Context) layout.Dimensions {
		return LineChart(th, &c, Line{Name: "a", Data: data}).Layout(gtx)
	}
	f := newFrames(1600, 600)
	for i := 0; i < 10; i++ {
		f.frame(w)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f.frame(w)
	}
}
