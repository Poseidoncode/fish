// SPDX-License-Identifier: Apache-2.0

package controls

import (
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

var update = flag.Bool("update", false, "rewrite the golden screenshots")

type frames struct {
	r    input.Router
	ops  op.Ops
	now  time.Time
	size image.Point
}

func newFrames(w, h int) *frames {
	return &frames{now: time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC), size: image.Pt(w, h)}
}

func (f *frames) frame(th *fish.Theme, w layout.Widget) {
	f.layout(th, w)
	f.r.Frame(&f.ops)
}

// layout lays the frame out without handing it to the router. Stock Gio's
// router sorts the focusable areas of every frame, which allocates; the
// Gio fork does not. Allocation tests measure Fish's own work.
func (f *frames) layout(th *fish.Theme, w layout.Widget) {
	f.ops.Reset()
	f.now = f.now.Add(16 * time.Millisecond)
	gtx := layout.Context{
		Ops:         &f.ops,
		Now:         f.now,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(f.size),
		Source:      f.r.Source(),
	}
	th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
		paint.Fill(gtx.Ops, th.Scheme.Background)
		return layout.UniformInset(16).Layout(gtx, w)
	})
}

// sampleAlarms returns n alarms, one a minute back from 12:00 on
// 2026-12-24 UTC, with every priority and state.
func sampleAlarms(n int) []Alarm {
	sources := []string{"TT-101", "PT-204", "FT-310", "LT-402", "PMP-2", "VLV-17"}
	msgs := []string{"High temperature", "Pressure above limit", "Flow below minimum", "Tank level low", "Motor overload", "Valve did not close"}
	t0 := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	out := make([]Alarm, n)
	for i := range out {
		out[i] = Alarm{
			ID:       uint64(i + 1),
			Time:     t0.Add(-time.Duration(i) * time.Minute),
			Source:   sources[i%len(sources)],
			Message:  msgs[(i/2)%len(msgs)],
			Priority: Priority(i % 4),
			Active:   i%3 != 2,
			Acked:    i%5 == 4,
		}
	}
	return out
}

var gaugeZones = []Zone{{From: 80, To: 95, Intent: fish.Caution}, {From: 95, To: 120, Intent: fish.Critical}}

func TestGaugeDescribesValue(t *testing.T) {
	th := fish.NewTheme()
	var g Gauge
	f := newFrames(400, 300)
	v := 72.5
	w := func(gtx layout.Context) layout.Dimensions {
		gs := GaugeOf(th, &g, v)
		gs.Max, gs.Unit, gs.Label, gs.Decimals, gs.Zones = 120, "°C", "Boiler", 1, gaugeZones
		return gs.Layout(gtx)
	}
	f.frame(th, w)
	if g.desc != "72.5 °C" {
		t.Errorf("description %q, want %q", g.desc, "72.5 °C")
	}
	v = 88
	f.frame(th, w)
	if g.desc != "88.0 °C, Warning" {
		t.Errorf("description in the warning zone %q", g.desc)
	}
	v = 130
	f.frame(th, w)
	if g.desc != "130.0 °C, out of range" {
		t.Errorf("description out of range %q", g.desc)
	}
	th.Strings = fish.GermanStrings
	v = 12345.25
	f.frame(th, w)
	if g.text.s != "12.345,2" && g.text.s != "12.345,3" {
		t.Errorf("German value text %q", g.text.s)
	}
}

func TestTrendOf(t *testing.T) {
	for _, c := range []struct {
		prev, cur, db float64
		want          Trend
	}{{1, 2, 0.5, Up}, {2, 1, 0.5, Down}, {1, 1.2, 0.5, Flat}, {1, 1.2, 0, Up}} {
		if got := TrendOf(c.prev, c.cur, c.db); got != c.want {
			t.Errorf("TrendOf(%v, %v, %v) = %v, want %v", c.prev, c.cur, c.db, got, c.want)
		}
	}
}

// semantics returns the label and description of every semantic node.
func semantics(r *input.Router) []string {
	var out []string
	var walk func(nodes []input.SemanticNode)
	walk = func(nodes []input.SemanticNode) {
		for _, n := range nodes {
			if n.Desc.Label != "" || n.Desc.Description != "" {
				out = append(out, n.Desc.Label+" | "+n.Desc.Description)
			}
			walk(n.Children)
		}
	}
	walk(r.AppendSemantics(nil))
	return out
}

func TestScreenReaderLabels(t *testing.T) {
	th := fish.NewTheme()
	var (
		g Gauge
		r Readout
		a AlarmList
	)
	a.Set(sampleAlarms(3))
	f := newFrames(900, 700)
	w := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gs := GaugeOf(th, &g, 90)
				gs.Max, gs.Unit, gs.Label, gs.Zones = 120, "°C", "Boiler", gaugeZones
				return gs.Layout(gtx)
			}),
			layout.Rigid(IndicatorOf(th, Fault, "Pump 2").Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				rs := ReadoutOf(th, &r, 4.25)
				rs.Label, rs.Unit, rs.Decimals, rs.Trend = "Flow", "m³/h", 2, Down
				return rs.Layout(gtx)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				// Times are shown in the machine's time zone unless told
				// otherwise; the expected text is in UTC.
				s := AlarmListOf(th, &a)
				s.Location = time.UTC
				return s.Layout(gtx)
			}),
		)
	}
	f.frame(th, w)
	f.frame(th, w)
	got := strings.Join(semantics(&f.r), "\n")
	for _, want := range []string{
		"Boiler | 90 °C, Warning",
		"Pump 2 | Fault",
		"Flow | 4.25 m³/h, falling",
		"Critical, TT-101, High temperature, Active · Unacknowledged, Dec 24 12:00:00",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no screen reader text %q in:\n%s", want, got)
		}
	}
}

// TestDisplaysTakeNoFocus moves focus through a row of displays and a
// button: only the button takes it.
func TestDisplaysTakeNoFocus(t *testing.T) {
	th := fish.NewTheme()
	var (
		g   Gauge
		r   Readout
		btn widget.Clickable
	)
	f := newFrames(900, 400)
	focused := false
	w := func(gtx layout.Context) layout.Dimensions {
		focused = gtx.Focused(&btn)
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(GaugeOf(th, &g, 40).Layout),
			layout.Rigid(IndicatorOf(th, Warning, "Fan").Layout),
			layout.Rigid(ReadoutOf(th, &r, 3).Layout),
			layout.Rigid(fish.Button(th, &btn, "Reset").Layout),
		)
	}
	f.frame(th, w)
	for i := 0; i < 3; i++ {
		f.r.MoveFocus(key.FocusForward)
		f.frame(th, w)
		if !focused {
			t.Fatalf("focus step %d left the only focusable control", i+1)
		}
	}
}

func TestFaultBlinks(t *testing.T) {
	th := fish.NewTheme()
	f := newFrames(300, 60)
	f.now = time.Date(2026, 12, 24, 12, 0, 0, 100e6, time.UTC)
	w := IndicatorOf(th, Fault, "Pump").Layout
	f.frame(th, w)
	at, ok := f.r.WakeupTime()
	if !ok {
		t.Fatal("a blinking fault asked for no frame")
	}
	if want := time.Date(2026, 12, 24, 12, 0, 0, 500e6, time.UTC); !at.Equal(want) {
		t.Errorf("next frame at %v, want the next half second %v", at, want)
	}
	f2 := newFrames(300, 60)
	f2.frame(th, IndicatorOf(th, Warning, "Fan").Layout)
	if _, ok := f2.r.WakeupTime(); ok {
		t.Error("a warning light asked for frames")
	}
}

func TestAlarmOrderAndFilter(t *testing.T) {
	var a AlarmList
	a.Set(sampleAlarms(40))
	a.refresh()
	for i := 1; i < len(a.view); i++ {
		x, y := a.alarms[a.view[i-1]], a.alarms[a.view[i]]
		if x.Priority > y.Priority || x.Priority == y.Priority && x.Time.Before(y.Time) {
			t.Fatalf("rows %d and %d out of order: %+v, %+v", i-1, i, x, y)
		}
	}
	a.Filter = ShowUnacknowledged
	for _, i := range a.view[:a.Shown()] {
		if a.alarms[i].Acked {
			t.Fatal("an acknowledged alarm passed the Unacknowledged filter")
		}
	}
	a.Filter = ShowActive
	if n := a.Shown(); n != 27 {
		t.Errorf("%d active alarms shown, want 27", n)
	}
}

func TestAlarmKeyboard(t *testing.T) {
	th := fish.NewTheme()
	var a AlarmList
	a.Set(sampleAlarms(10))
	f := newFrames(900, 600)
	w := AlarmListOf(th, &a).Layout
	f.frame(th, w)
	// Click the first row: it takes the selection and the focus.
	row := f32.Pt(400, 16+38+8+40+22)
	f.r.Queue(
		pointer.Event{Kind: pointer.Press, Position: row, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Position: row, Source: pointer.Mouse},
	)
	f.frame(th, w)
	first, ok := a.Selected()
	if !ok {
		t.Fatal("clicking a row selected nothing")
	}
	// The down arrow moves on, here to the first unacknowledged alarm
	// after the first row.
	second := first
	for i := 0; i < 5 && (second.ID == first.ID || second.Acked); i++ {
		f.r.Queue(key.Event{Name: key.NameDownArrow, State: key.Press})
		f.frame(th, w)
		second, _ = a.Selected()
	}
	if second.ID == first.ID || second.Acked {
		t.Fatalf("the down arrow did not move the selection to an unacknowledged alarm: %+v", second)
	}
	// Tab to the Acknowledge button and press Enter.
	for i := 0; i < 8 && len(a.pending) == 0; i++ {
		f.r.MoveFocus(key.FocusForward)
		f.frame(th, w)
		if !f.r.Source().Focused(&a.ack) {
			continue
		}
		f.r.Queue(key.Event{Name: key.NameReturn, State: key.Press}, key.Event{Name: key.NameReturn, State: key.Release})
		f.frame(th, w)
	}
	got := a.Acknowledged()
	if len(got) != 1 || got[0] != second.ID {
		t.Fatalf("acknowledged %v, want [%d]", got, second.ID)
	}
	if al, _ := a.Selected(); !al.Acked {
		t.Error("the acknowledged alarm is not marked in the list")
	}
}

func TestAlarmAcknowledgeAll(t *testing.T) {
	th := fish.NewTheme()
	var a AlarmList
	a.Set(sampleAlarms(20))
	a.Filter = ShowActive
	f := newFrames(900, 600)
	w := AlarmListOf(th, &a).Layout
	f.frame(th, w)
	want := 0
	for _, al := range a.alarms {
		if al.Active && !al.Acked {
			want++
		}
	}
	a.ackAll.Click()
	f.frame(th, w)
	if got := len(a.Acknowledged()); got != want {
		t.Errorf("Acknowledge all reported %d alarms, want the %d unacknowledged active ones", got, want)
	}
	for _, al := range a.alarms {
		if al.Active && !al.Acked {
			t.Fatal("an active alarm stayed unacknowledged")
		}
	}
}

// TestSteadyFrameAllocations keeps every control free of allocations in
// frames where nothing changes.
func TestSteadyFrameAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector adds allocations")
	}
	th := fish.NewTheme()
	var (
		g Gauge
		r Readout
		a AlarmList
	)
	a.Set(sampleAlarms(1000))
	f := newFrames(1000, 800)
	w := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gs := GaugeOf(th, &g, 88.5)
						gs.Max, gs.Unit, gs.Label, gs.Decimals, gs.Zones = 120, "°C", "Boiler", 1, gaugeZones
						return gs.Layout(gtx)
					}),
					layout.Rigid(IndicatorOf(th, Warning, "Fan").Layout),
					layout.Rigid(IndicatorOf(th, Offline, "Line 3").Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						rs := ReadoutOf(th, &r, 1234.5)
						rs.Label, rs.Unit, rs.Decimals, rs.Trend, rs.Status = "Flow", "m³/h", 1, Up, Warning
						return rs.Layout(gtx)
					}),
				)
			}),
			layout.Flexed(1, AlarmListOf(th, &a).Layout),
		)
	}
	for i := 0; i < 10; i++ {
		f.frame(th, w)
	}
	if out := os.Getenv("FISH_PROF"); out != "" {
		runtime.MemProfileRate = 1
		for i := 0; i < 100; i++ {
			f.layout(th, w)
		}
		runtime.GC()
		pf, _ := os.Create(out)
		pprof.Lookup("allocs").WriteTo(pf, 0)
		pf.Close()
	}
	if n := testing.AllocsPerRun(50, func() { f.layout(th, w) }); n != 0 {
		t.Errorf("a steady frame of controls made %v allocations", n)
	}
}

// TestGolden renders each control and compares it with the screenshots
// in testdata/golden. Refresh them after an intended change with
//
//	go test ./controls -run Golden -update
func TestGolden(t *testing.T) {
	size := image.Pt(720, 420)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	shots := []struct {
		name string
		dark bool
		w    func(th *fish.Theme) layout.Widget
	}{
		{"gauges", false, gaugesShot},
		{"gauges", true, gaugesShot},
		{"indicators", false, indicatorsShot},
		{"indicators", true, indicatorsShot},
		{"readouts", false, readoutsShot},
		{"readouts", true, readoutsShot},
		{"alarms", false, alarmsShot},
		{"alarms", true, alarmsShot},
	}
	for _, s := range shots {
		name := s.name + "-light"
		if s.dark {
			name = s.name + "-dark"
		}
		t.Run(name, func(t *testing.T) {
			th := fish.NewTheme(fish.WithDark(s.dark), fish.WithSystemFonts(false))
			w := s.w(th)
			f := newFrames(size.X, size.Y)
			for i := 0; i < 4; i++ {
				f.frame(th, w)
			}
			if err := win.Frame(&f.ops); err != nil {
				t.Fatal(err)
			}
			got := image.NewRGBA(image.Rectangle{Max: size})
			if err := win.Screenshot(got); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("testdata", "golden", name+".png")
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
				dir := filepath.Join(os.TempDir(), "fish-controls-golden")
				out := filepath.Join(dir, name+".png")
				if os.MkdirAll(dir, 0o755) == nil {
					writePNG(out, got)
				}
				t.Errorf("%.2f%% of pixels differ from %s; new rendering saved to %s", diff*100, path, out)
			}
		})
	}
}

func gaugesShot(th *fish.Theme) layout.Widget {
	var gs [3]Gauge
	vals := [3]float64{42, 87.5, 108}
	names := [3]string{"Supply", "Boiler", "Exhaust"}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Spacing: layout.SpaceAround}.Layout(gtx,
			gaugeChild(th, &gs[0], vals[0], names[0]),
			gaugeChild(th, &gs[1], vals[1], names[1]),
			gaugeChild(th, &gs[2], vals[2], names[2]),
		)
	}
}

func gaugeChild(th *fish.Theme, g *Gauge, v float64, name string) layout.FlexChild {
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		s := GaugeOf(th, g, v)
		s.Max, s.Unit, s.Label, s.Decimals, s.Zones, s.Size = 120, "°C", name, 1, gaugeZones, 200
		return s.Layout(gtx)
	})
}

func indicatorsShot(th *fish.Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, 16,
			IndicatorOf(th, Normal, "Pump 1").Layout,
			IndicatorOf(th, Warning, "Pump 2").Layout,
			func(gtx layout.Context) layout.Dimensions {
				// Blinking depends on the clock; the screenshot shows the
				// steady light.
				s := IndicatorOf(th, Fault, "Pump 3")
				s.Blink = false
				return s.Layout(gtx)
			},
			IndicatorOf(th, Offline, "Pump 4").Layout,
		)
	}
}

func readoutsShot(th *fish.Theme) layout.Widget {
	var rs [3]Readout
	return func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, 20,
			func(gtx layout.Context) layout.Dimensions {
				s := ReadoutOf(th, &rs[0], 1234.5)
				s.Label, s.Unit, s.Decimals, s.Trend = "Flow", "m³/h", 1, Up
				return s.Layout(gtx)
			},
			func(gtx layout.Context) layout.Dimensions {
				s := ReadoutOf(th, &rs[1], 96.2)
				s.Label, s.Unit, s.Decimals, s.Trend, s.Status = "Boiler temperature", "°C", 1, Flat, Fault
				return s.Layout(gtx)
			},
			func(gtx layout.Context) layout.Dimensions {
				s := ReadoutOf(th, &rs[2], 3.04)
				s.Label, s.Unit, s.Decimals, s.Trend, s.Status = "Line pressure", "bar", 2, Down, Offline
				return s.Layout(gtx)
			},
		)
	}
}

func alarmsShot(th *fish.Theme) layout.Widget {
	var a AlarmList
	a.Set(sampleAlarms(12))
	return func(gtx layout.Context) layout.Dimensions {
		s := AlarmListOf(th, &a)
		s.Location = time.UTC
		if a.table.Selected < 0 {
			a.table.Selected = 1
		}
		return s.Layout(gtx)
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
			if absDiff(r1, r2) > 0x1000 || absDiff(g1, g2) > 0x1000 || absDiff(b1, b2) > 0x1000 {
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
	defer f.Close()
	return png.Encode(f, img)
}

func readPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}
