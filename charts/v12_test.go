// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"math"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
)

func touch(kind pointer.Kind, id pointer.ID, x, y float32) pointer.Event {
	return pointer.Event{Kind: kind, Source: pointer.Touch, PointerID: id, Position: f32.Pt(x, y), Buttons: pointer.ButtonPrimary}
}

// halfView shows the first half of p, so there is data to pan to.
func halfView(t *testing.T, c *Chart, p *Points, f *frames, w layout.Widget) {
	t.Helper()
	f.frame(w)
	c.SetView(View{X0: p.X[0], X1: p.X[500]})
	f.frame(w)
}

func TestTouchPan(t *testing.T) {
	th := fish.NewTheme()
	p := wave(1000)
	var c Chart
	f := newFrames(600, 300)
	w := LineChart(th, &c, Line{Data: p}).Layout
	halfView(t, &c, p, f, w)
	x0 := c.View.X0
	f.r.Queue(
		touch(pointer.Press, 1, 300, 150),
		touch(pointer.Move, 1, 250, 150),
		touch(pointer.Move, 1, 200, 150),
		touch(pointer.Release, 1, 200, 150),
	)
	f.frame(w)
	if !(c.View.X0 > x0) {
		t.Fatalf("a finger moving left did not pan right: X0 %v, was %v", c.View.X0, x0)
	}
	if c.hovering {
		t.Error("a touch pan showed the crosshair")
	}
}

func TestTouchPinchZoom(t *testing.T) {
	th := fish.NewTheme()
	p := wave(1000)
	var c Chart
	f := newFrames(600, 300)
	w := LineChart(th, &c, Line{Data: p}).Layout
	halfView(t, &c, p, f, w)
	width := c.View.X1 - c.View.X0
	// Spread two fingers apart around the middle: zoom in.
	f.r.Queue(
		touch(pointer.Press, 1, 250, 150),
		touch(pointer.Press, 2, 350, 150),
		touch(pointer.Move, 1, 200, 150),
		touch(pointer.Move, 2, 400, 150),
	)
	f.frame(w)
	got := c.View.X1 - c.View.X0
	if math.Abs(got-width/2) > width*0.01 {
		t.Fatalf("spreading the fingers to twice the distance: view width %v, want about %v", got, width/2)
	}
	// Pinch them together again: zoom back out.
	f.r.Queue(
		touch(pointer.Move, 1, 250, 150),
		touch(pointer.Move, 2, 350, 150),
		touch(pointer.Release, 1, 250, 150),
		touch(pointer.Release, 2, 350, 150),
	)
	f.frame(w)
	if got := c.View.X1 - c.View.X0; math.Abs(got-width) > width*0.01 {
		t.Errorf("pinching back: view width %v, want about %v", got, width)
	}
	// Two quick fingers are not a double tap.
	if c.View.X0 == p.X[0] && c.View.X1 == p.X[len(p.X)-1] {
		t.Error("the second finger fitted the chart as a double tap")
	}
}

func TestTouchLongPressTooltip(t *testing.T) {
	th := fish.NewTheme()
	p := wave(1000)
	var c Chart
	f := newFrames(600, 300)
	w := LineChart(th, &c, Line{Name: "a", Data: p}).Layout
	f.frame(w)
	f.r.Queue(touch(pointer.Press, 1, 300, 150))
	f.frame(w)
	if c.hovering {
		t.Fatal("the tooltip showed before the press was long")
	}
	f.now = f.now.Add(longPress)
	f.frame(w)
	if !c.hovering || len(c.axes.tip.rows) != 1 {
		t.Fatalf("no tooltip after a long press: hovering %v, rows %d", c.hovering, len(c.axes.tip.rows))
	}
	// The finger moves the crosshair, not the view.
	v := c.View
	f.r.Queue(touch(pointer.Move, 1, 200, 150))
	f.frame(w)
	if c.View != v || c.hover.X != 200 {
		t.Errorf("after a long press, dragging moved the view or left the crosshair: view %v, crosshair %v", c.View, c.hover)
	}
	f.r.Queue(touch(pointer.Release, 1, 200, 150))
	f.frame(w)
	if c.hovering {
		t.Error("the tooltip stayed after the finger lifted")
	}
}

func TestTouchMovedIsNotLongPress(t *testing.T) {
	th := fish.NewTheme()
	p := wave(1000)
	var c Chart
	f := newFrames(600, 300)
	w := LineChart(th, &c, Line{Data: p}).Layout
	f.frame(w)
	f.r.Queue(touch(pointer.Press, 1, 300, 150), touch(pointer.Move, 1, 260, 150))
	f.frame(w)
	f.now = f.now.Add(time.Second)
	f.frame(w)
	if c.hovering {
		t.Error("a finger that moved still opened the tooltip")
	}
}

func TestTouchDoubleTapFits(t *testing.T) {
	th := fish.NewTheme()
	p := wave(1000)
	var c Chart
	f := newFrames(600, 300)
	w := LineChart(th, &c, Line{Data: p}).Layout
	halfView(t, &c, p, f, w)
	f.r.Queue(
		touch(pointer.Press, 1, 300, 150), touch(pointer.Release, 1, 300, 150),
		touch(pointer.Press, 2, 300, 150), touch(pointer.Release, 2, 300, 150),
	)
	f.frame(w)
	f.frame(w)
	if c.View.X0 != p.X[0] {
		t.Errorf("a double tap did not fit: X0 %v, want %v", c.View.X0, p.X[0])
	}
}

func TestThresholdKeepsInView(t *testing.T) {
	th := fish.NewTheme()
	p := &Points{X: []float64{0, 1, 2, 3}, Y: []float64{10, 20, 15, 30}}
	var c Chart
	f := newFrames(600, 300)
	w := func(gtx layout.Context) layout.Dimensions {
		return LineChart(th, &c, Line{Data: p}).Marks(Threshold(80, "Limit"), HLine(200, "Far")).Layout(gtx)
	}
	f.frame(w)
	if !(c.View.Y1 >= 80) {
		t.Errorf("Y range %v..%v leaves out the threshold at 80", c.View.Y0, c.View.Y1)
	}
	if c.View.Y1 >= 200 {
		t.Errorf("Y range %v..%v widened for a mark without Fit", c.View.Y0, c.View.Y1)
	}
}

func TestMarksRedrawWhenChanged(t *testing.T) {
	th := fish.NewTheme()
	p := wave(1000)
	var c Chart
	limit := 80.0
	f := newFrames(600, 300)
	w := func(gtx layout.Context) layout.Dimensions {
		return LineChart(th, &c, Line{Data: p}).Marks(Threshold(limit, "Limit")).Layout(gtx)
	}
	for i := 0; i < 4; i++ {
		f.frame(w)
	}
	misses := c.boundary.Misses()
	f.frame(w)
	if c.boundary.Misses() != misses {
		t.Fatal("a steady chart with marks drew again")
	}
	limit = 70
	f.frame(w)
	if c.boundary.Misses() == misses {
		t.Error("changing a mark did not draw the chart again")
	}
}

func TestDualAxisFit(t *testing.T) {
	th := fish.NewTheme()
	temp := &Points{X: []float64{0, 1, 2}, Y: []float64{20, 25, 30}}
	pres := &Points{X: []float64{0, 1, 2}, Y: []float64{1000, 1010, 1020}}
	var c Chart
	f := newFrames(600, 300)
	w := LineChart(th, &c, Line{Name: "Temperature", Data: temp}, Line{Name: "Pressure", Data: pres, Axis: Right}).Layout
	f.frame(w)
	f.frame(w)
	if !(c.View.Y0 <= 20 && c.View.Y1 >= 30 && c.View.Y1 < 100) {
		t.Errorf("left axis %v..%v, want about 20..30", c.View.Y0, c.View.Y1)
	}
	if !(c.View.R0 <= 1000 && c.View.R1 >= 1020 && c.View.R0 > 900) {
		t.Errorf("right axis %v..%v, want about 1000..1020", c.View.R0, c.View.R1)
	}
	if len(c.axes.rl) == 0 || c.axes.rl[len(c.axes.rl)-1] == "" {
		t.Errorf("no right axis labels: %q", c.axes.rl)
	}
	// Both lines span the plot's height.
	top := c.pyOn(30, Left)
	rtop := c.pyOn(1020, Right)
	if math.Abs(float64(top-rtop)) > 2 {
		t.Errorf("the top of each line maps to %v and %v; each axis should fit its own line", top, rtop)
	}
}

func TestAxisLabelsFollowLanguage(t *testing.T) {
	p := &Points{X: []float64{0, 50000, 100000}, Y: []float64{0.5, 12000.5, 24000.25}}
	for _, l := range []struct {
		s    fish.Strings
		want string // a Y label
	}{{fish.EnglishStrings, "10,000"}, {fish.GermanStrings, "10.000"}} {
		th := fish.NewTheme(fish.WithStrings(l.s))
		var c Chart
		f := newFrames(600, 300)
		w := LineChart(th, &c, Line{Data: p}).Layout
		f.frame(w)
		found := false
		for _, s := range c.axes.yl {
			found = found || s == l.want
		}
		if !found {
			t.Errorf("Y labels %q lack %q", c.axes.yl, l.want)
		}
	}
	// Switching the language of a theme relabels the axes.
	th := fish.NewTheme()
	var c Chart
	day := float64(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).Unix())
	d := &Points{X: []float64{day, day + 10*86400}, Y: []float64{1, 2}}
	c.XTime = true
	f := newFrames(600, 300)
	w := LineChart(th, &c, Line{Data: d}).Layout
	f.frame(w)
	if c.axes.xl[0] != "Dec 1" {
		t.Fatalf("English X labels %q", c.axes.xl)
	}
	th.Strings = fish.ChineseStrings
	f.frame(w)
	if c.axes.xl[0] != "12 月 1 日" {
		t.Errorf("Chinese X labels %q", c.axes.xl)
	}
}

// TestScreenReaderSummary checks what a screen reader hears for a line
// chart and a bar chart.
func TestScreenReaderSummary(t *testing.T) {
	th := fish.NewTheme(fish.WithStrings(fish.GermanStrings))
	p := &Points{X: []float64{0, 3600, 7200}, Y: []float64{61.25, 88, 72.5}}
	var c Chart
	c.XTime = true
	f := newFrames(600, 300)
	f.frame(LineChart(th, &c, Line{Name: "Temperatur", Data: p}).Layout)
	if want := "Temperatur 72,5 (61,2–88,0); 1. Jan. 00:00:00–1. Jan. 02:00:00"; c.summary != want {
		t.Errorf("line summary %q, want %q", c.summary, want)
	}
	var bc Chart
	labels := []string{"Mo", "Di", "Mi"}
	f.frame(BarChart(th, &bc, labels, Bars{Name: "Umsatz", Values: []float64{3, 9, 4}}).Layout)
	if want := "Umsatz Di 9,0"; bc.summary != want {
		t.Errorf("bar summary %q, want %q", bc.summary, want)
	}
}
