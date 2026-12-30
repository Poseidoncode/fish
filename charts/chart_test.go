// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"flag"
	"image"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
)

var update = flag.Bool("update", false, "rewrite the golden screenshots")

// cjkFont is the font of the Chinese screenshot, from Debian and Ubuntu's
// fonts-wqy-zenhei package. Without it that screenshot is skipped.
const cjkFont = "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc"

type frames struct {
	r    input.Router
	ops  op.Ops
	now  time.Time
	size image.Point
}

func newFrames(w, h int) *frames {
	return &frames{now: time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC), size: image.Pt(w, h)}
}

func (f *frames) frame(w layout.Widget) {
	f.ops.Reset()
	f.now = f.now.Add(16 * time.Millisecond)
	gtx := layout.Context{
		Ops:         &f.ops,
		Now:         f.now,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(f.size),
		Source:      f.r.Source(),
	}
	w(gtx)
	f.r.Frame(&f.ops)
}

// wave returns n points of a noisy sine, one per second from a fixed
// start.
func wave(n int) *Points {
	rnd := rand.New(rand.NewPCG(5, 6))
	p := &Points{X: make([]float64, n), Y: make([]float64, n)}
	t0 := float64(time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC).Unix())
	for i := range p.X {
		p.X[i] = t0 + float64(i)
		p.Y[i] = 50 + 30*math.Sin(float64(i)/float64(n)*12) + rnd.NormFloat64()*4
	}
	return p
}

func TestFitAndAutoY(t *testing.T) {
	th := fish.NewTheme()
	p := &Points{X: []float64{0, 10, 20}, Y: []float64{5, 15, 10}}
	var c Chart
	f := newFrames(400, 300)
	f.frame(LineChart(th, &c, Line{Data: p}).Layout)
	if c.View.X0 != 0 || c.View.X1 != 20 {
		t.Errorf("X range %v..%v, want 0..20", c.View.X0, c.View.X1)
	}
	if !(c.View.Y0 <= 5 && c.View.Y1 >= 15) {
		t.Errorf("Y range %v..%v does not hold the data", c.View.Y0, c.View.Y1)
	}
	c.SetView(View{X0: 0, X1: 5, Y0: -100, Y1: 100})
	f.frame(LineChart(th, &c, Line{Data: p}).Layout)
	if c.View.Y1 > 20 {
		t.Errorf("Y was not fitted to the visible data: %v..%v", c.View.Y0, c.View.Y1)
	}
}

// TestPanStaysOverData drags a line chart far past the end of its data
// and zooms out past all of it.
func TestPanStaysOverData(t *testing.T) {
	var c Chart
	c.kind = kindLine
	c.lines = []Line{{Data: &Points{X: []float64{0, 50, 100}, Y: []float64{1, 2, 3}}}}
	c.plot = image.Rect(0, 0, 100, 100)
	c.View = View{X0: 20, X1: 40}
	c.View.X0, c.View.X1 = 150, 170
	c.clampX()
	if c.View.X0 != 80 || c.View.X1 != 100 {
		t.Errorf("view after panning past the end: %v..%v, want 80..100", c.View.X0, c.View.X1)
	}
	c.View = View{X0: 20, X1: 40}
	c.zoom(50, 20) // zoom out far
	if c.View.X0 != 0 || c.View.X1 != 100 {
		t.Errorf("view after zooming out: %v..%v, want 0..100", c.View.X0, c.View.X1)
	}
}

func TestZoomAroundPointer(t *testing.T) {
	var c Chart
	c.plot = image.Rect(0, 0, 100, 100)
	c.View = View{X0: 0, X1: 100}
	c.zoom(25, 0.5) // zoom in around x = 25
	if math.Abs(c.View.X0-12.5) > 1e-9 || math.Abs(c.View.X1-62.5) > 1e-9 {
		t.Errorf("view after zooming in: %v..%v, want 12.5..62.5", c.View.X0, c.View.X1)
	}
}

func TestPanAndDoubleClick(t *testing.T) {
	th := fish.NewTheme()
	p := wave(1000)
	var c Chart
	f := newFrames(600, 300)
	w := LineChart(th, &c, Line{Data: p}).Layout
	f.frame(w)
	// Show the first half, so there is data to pan to.
	c.SetView(View{X0: p.X[0], X1: p.X[500]})
	f.frame(w)
	x0 := c.View.X0
	mid := f32.Pt(300, 150)
	f.r.Queue(
		pointer.Event{Kind: pointer.Move, Position: mid, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Press, Position: mid, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Move, Position: mid.Add(f32.Pt(-100, 0)), Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Position: mid.Add(f32.Pt(-100, 0)), Source: pointer.Mouse},
	)
	f.frame(w)
	if !(c.View.X0 > x0) {
		t.Fatalf("dragging left did not pan right: X0 %v, was %v", c.View.X0, x0)
	}
	// A double click fits all data again.
	f.now = f.now.Add(time.Second)
	f.r.Queue(
		pointer.Event{Kind: pointer.Press, Position: mid, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Position: mid, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Press, Position: mid, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Position: mid, Source: pointer.Mouse},
	)
	f.frame(w)
	f.frame(w)
	if c.View.X0 != p.X[0] {
		t.Errorf("double click did not fit: X0 %v, want %v", c.View.X0, p.X[0])
	}
}

func TestFollow(t *testing.T) {
	th := fish.NewTheme()
	r := NewRing(100)
	for i := 0; i < 50; i++ {
		r.Push(float64(i), float64(i))
	}
	c := Chart{Follow: true}
	f := newFrames(400, 200)
	w := LineChart(th, &c, Line{Data: r}).Layout
	f.frame(w)
	width := c.View.X1 - c.View.X0
	for i := 50; i < 80; i++ {
		r.Push(float64(i), float64(i))
	}
	f.frame(w)
	if c.View.X1 != 79 || math.Abs(c.View.X1-c.View.X0-width) > 1e-9 {
		t.Errorf("view %v..%v, want the last point at the right with width %v", c.View.X0, c.View.X1, width)
	}
}

// TestSteadyFrameAllocations keeps charts free of allocations in frames
// where nothing changes, and in live frames that only push data.
func TestSteadyFrameAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector adds allocations")
	}
	th := fish.NewTheme()
	data := wave(100_000)
	ring := NewRing(10_000)
	for i := 0; i < 10_000; i++ {
		ring.Push(float64(i), math.Sin(float64(i)/100))
	}
	var lc, ac, sc, spc, bc, livec, mc, dc Chart
	livec.Follow = true
	pressure := &Points{X: data.X, Y: make([]float64, len(data.Y))}
	for i, y := range data.Y {
		pressure.Y[i] = 1000 + y/10
	}
	labels := []string{"Mon", "Tue", "Wed", "Thu", "Fri"}
	bars := []Bars{{Name: "A", Values: []float64{3, 5, 2, 6, 4}}, {Name: "B", Values: []float64{2, 4, 3, 5, 6}}}
	cases := []struct {
		name string
		w    layout.Widget
		push bool
	}{
		{"line", func(gtx layout.Context) layout.Dimensions {
			return LineChart(th, &lc, Line{Name: "a", Data: data}).Layout(gtx)
		}, false},
		{"area", func(gtx layout.Context) layout.Dimensions {
			return LineChart(th, &ac, Line{Name: "a", Data: data, Fill: true}).Layout(gtx)
		}, false},
		{"scatter", func(gtx layout.Context) layout.Dimensions {
			return ScatterChart(th, &sc, Scatter{Name: "a", Data: data}).Layout(gtx)
		}, false},
		{"sparkline", func(gtx layout.Context) layout.Dimensions { return Sparkline(th, &spc, data).Layout(gtx) }, false},
		{"bar", func(gtx layout.Context) layout.Dimensions { return BarChart(th, &bc, labels, bars...).Layout(gtx) }, false},
		{"live", func(gtx layout.Context) layout.Dimensions {
			return LineChart(th, &livec, Line{Name: "a", Data: ring}).Layout(gtx)
		}, true},
		{"marks", func(gtx layout.Context) layout.Dimensions {
			return LineChart(th, &mc, Line{Name: "a", Data: data}).Marks(
				Threshold(80, "Limit 80"), HBand(40, 60, "Normal"), VLine(data.X[500], "Restart"), Note(data.X[900], 50, "Check"),
			).Layout(gtx)
		}, false},
		{"dual", func(gtx layout.Context) layout.Dimensions {
			return LineChart(th, &dc, Line{Name: "a", Data: data}, Line{Name: "b", Data: pressure, Axis: Right}).Layout(gtx)
		}, false},
	}
	for _, c := range cases {
		f := newFrames(800, 400)
		x := 10_000.0
		frame := func() {
			if c.push {
				ring.Push(x, math.Sin(x/100))
				x++
			}
			f.frame(c.w)
		}
		for i := 0; i < 10; i++ {
			frame()
		}
		if n := testing.AllocsPerRun(50, frame); n != 0 {
			t.Errorf("%s: %v allocations per frame", c.name, n)
		}
	}
}

// TestGolden renders each chart type and compares it with the screenshots
// in testdata/golden. Refresh them after an intended change with
//
//	go test ./charts -run Golden -update
func TestGolden(t *testing.T) {
	size := image.Pt(640, 360)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	data := wave(20_000)
	second := &Points{X: data.X, Y: make([]float64, len(data.Y))}
	for i, y := range data.Y {
		second.Y[i] = 100 - y
	}
	rnd := rand.New(rand.NewPCG(7, 8))
	sp := &Points{}
	for i := 0; i < 5000; i++ {
		x := rnd.NormFloat64()
		sp.X = append(sp.X, x)
		sp.Y = append(sp.Y, x*0.8+rnd.NormFloat64()*0.5)
	}
	pressure := &Points{X: data.X, Y: make([]float64, len(data.Y))}
	for i, y := range data.Y {
		pressure.Y[i] = 101300 - y*40
	}
	labels := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	bars := []Bars{{Name: "This week", Values: []float64{12, 18, 9, 22, 17, 6, 4}}, {Name: "Last week", Values: []float64{10, 14, 11, 19, 20, 8, 3}}}
	// Sixty days of values in the ten thousands, with fractions, for the
	// language screenshots.
	// On the right axis, a rate with two decimals.
	daily, rate := &Points{}, &Points{}
	day0 := float64(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC).Unix())
	for i := 0; i < 60; i++ {
		x := day0 + float64(i)*86400
		daily.X = append(daily.X, x)
		daily.Y = append(daily.Y, 12000+2500*math.Sin(float64(i)/7))
		rate.X = append(rate.X, x)
		rate.Y = append(rate.Y, 2+0.4*math.Cos(float64(i)/9))
	}
	locale := func(th *fish.Theme, c *Chart) layout.Widget {
		c.XTime = true
		return func(gtx layout.Context) layout.Dimensions {
			return LineChart(th, c, Line{Name: "Revenue", Data: daily}, Line{Name: "Rate", Data: rate, Axis: Right}).Marks(Threshold(15500, "Limit")).Layout(gtx)
		}
	}
	shots := []struct {
		name  string
		dark  bool
		w     func(th *fish.Theme, c *Chart) layout.Widget
		lang  fish.Strings
		hover bool
	}{
		{name: "line-light", dark: false, w: func(th *fish.Theme, c *Chart) layout.Widget {
			c.XTime = true
			return LineChart(th, c, Line{Name: "Inbound", Data: data}, Line{Name: "Outbound", Data: second}).Layout
		}},
		{name: "area-dark", dark: true, w: func(th *fish.Theme, c *Chart) layout.Widget {
			c.XTime = true
			return LineChart(th, c, Line{Name: "Load", Data: data, Fill: true}).Layout
		}},
		{name: "scatter-light", dark: false, w: func(th *fish.Theme, c *Chart) layout.Widget {
			return ScatterChart(th, c, Scatter{Name: "Samples", Data: sp}).Layout
		}},
		{name: "bar-dark", dark: true, w: func(th *fish.Theme, c *Chart) layout.Widget {
			return BarChart(th, c, labels, bars...).Layout
		}},
		{name: "hover-light", dark: false, w: func(th *fish.Theme, c *Chart) layout.Widget {
			c.XTime = true
			return LineChart(th, c, Line{Name: "Inbound", Data: data}, Line{Name: "Outbound", Data: second}).Layout
		}},
		{name: "marks-light", dark: false, w: func(th *fish.Theme, c *Chart) layout.Widget {
			c.XTime = true
			return func(gtx layout.Context) layout.Dimensions {
				return LineChart(th, c, Line{Name: "Temperature", Data: data}).Marks(
					HBand(40, 60, "Normal range"),
					Threshold(90, "Limit 90"),
					Mark{Kind: MarkVLine, X0: data.X[8000], Label: "Restart", Intent: fish.Info},
					Mark{Kind: MarkVBand, X0: data.X[14000], X1: data.X[16000], Label: "Maintenance", Intent: fish.Caution},
					Note(data.X[11500], data.Y[11500], "Peak"),
				).Layout(gtx)
			}
		}},
		{name: "dual-dark", dark: true, w: func(th *fish.Theme, c *Chart) layout.Widget {
			c.XTime = true
			return LineChart(th, c, Line{Name: "Temperature", Data: data}, Line{Name: "Pressure", Data: pressure, Axis: Right}).Layout
		}},
		{name: "locale-en", w: locale, lang: fish.EnglishStrings, hover: true},
		{name: "locale-de", w: locale, lang: fish.GermanStrings, hover: true},
		{name: "locale-zh", w: locale, lang: fish.ChineseStrings, hover: true},
	}
	for _, s := range shots {
		t.Run(s.name, func(t *testing.T) {
			opts := []fish.Option{fish.WithDark(s.dark), fish.WithSystemFonts(false)}
			if s.lang.Dates.Day != nil {
				opts = append(opts, fish.WithStrings(s.lang))
			}
			if s.name == "locale-zh" {
				// The same CJK font on every machine, or no screenshot.
				faces, err := fonts.LoadOne(cjkFont, "CJK")
				if err != nil {
					t.Skipf("no %s for the Chinese screenshot: %v", cjkFont, err)
				}
				opts = append(opts, fish.WithFallbackFonts(faces...))
			}
			th := fish.NewTheme(opts...)
			var c Chart
			w := s.w(th, &c)
			f := newFrames(size.X, size.Y)
			for i := 0; i < 4; i++ {
				if i == 2 && (s.name == "hover-light" || s.hover) {
					f.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(412, 162), Source: pointer.Mouse})
				}
				f.ops.Reset()
				gtx := layout.Context{Ops: &f.ops, Now: f.now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size), Source: f.r.Source()}
				th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
					paintBackground(gtx, th)
					return layout.UniformInset(12).Layout(gtx, w)
				})
				f.r.Frame(&f.ops)
			}
			if err := win.Frame(&f.ops); err != nil {
				t.Fatal(err)
			}
			got := image.NewRGBA(image.Rectangle{Max: size})
			if err := win.Screenshot(got); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("testdata", "golden", s.name+".png")
			if *update {
				if err := writePNG(path, got); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := readPNG(path)
			if err != nil {
				t.Skipf("no golden screenshot (%v); run with -update to create it", err)
			}
			if diff := compare(got, want); diff > 0.004 {
				dir := filepath.Join(os.TempDir(), "fish-charts-golden")
				out := filepath.Join(dir, s.name+".png")
				if os.MkdirAll(dir, 0o755) == nil {
					writePNG(out, got)
				}
				t.Errorf("%.2f%% of pixels differ from %s; new rendering saved to %s", diff*100, path, out)
			}
		})
	}
}

func compare(a *image.RGBA, b image.Image) float64 {
	if a.Bounds() != b.Bounds() {
		return 1
	}
	diff := 0
	r := a.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			if absDiff(r1, r2) > 24<<8 || absDiff(g1, g2) > 24<<8 || absDiff(b1, b2) > 24<<8 {
				diff++
			}
		}
	}
	return float64(diff) / float64(r.Dx()*r.Dy())
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func readPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}
