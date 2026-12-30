// SPDX-License-Identifier: Apache-2.0

package mon

import (
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/fish"
)

var update = flag.Bool("update", false, "rewrite the golden screenshots")

// t0 is the start of every test's simulated data.
var t0 = time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)

// frames drives the screen the way a window does.
type frames struct {
	r    input.Router
	ops  op.Ops
	now  time.Time
	size image.Point
}

func newFrames(w, h int) *frames {
	return &frames{now: t0, size: image.Pt(w, h)}
}

func (f *frames) frame(a *App) {
	f.ops.Reset()
	f.now = f.now.Add(16 * time.Millisecond)
	gtx := layout.Context{
		Ops:         &f.ops,
		Now:         f.now,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(f.size),
		Source:      f.r.Source(),
	}
	a.Layout(gtx)
	f.r.Frame(&f.ops)
}

// feed runs the simulator from start for d at one reading a second,
// straight into a.
func feed(a *App, sim *Sim, start time.Time, d time.Duration) time.Time {
	t := start
	for ; t.Before(start.Add(d)); t = t.Add(time.Second) {
		for _, s := range sim.Step(t) {
			a.Ingest(s)
		}
		a.checkOffline() // as each frame does
	}
	return t
}

func newTestApp(dark bool) *App {
	th := fish.NewTheme(fish.WithDark(dark), fish.WithSystemFonts(false))
	a := New(th, nil)
	a.Location = time.UTC
	return a
}

func TestStatusesAndAlarms(t *testing.T) {
	a := newTestApp(false)
	sim := NewSim(a.sensors, 1)
	// 8:00 to 8:30: the heat exchanger runs hot in minutes 7, 8, 17, 18,
	// 27 and 28, the feed pump spikes in minutes 11 and 26, and the
	// agitator is silent from minute 20 to 23. The deadband keeps noise
	// near a limit from raising more alarms.
	feed(a, sim, t0, 30*time.Minute)
	f := newFrames(1280, 820)
	f.frame(a)
	want := map[string][]controls.Priority{
		"TT-103": {controls.High, controls.High, controls.High},
		"PT-202": {controls.Critical, controls.Critical},
		"VT-504": {controls.Low},
	}
	got := map[string][]controls.Priority{}
	for _, al := range a.Alarms() {
		got[al.Source] = append(got[al.Source], al.Priority)
	}
	for src, ps := range want {
		if len(got[src]) != len(ps) {
			t.Errorf("%s raised %v, want %v", src, got[src], ps)
		}
	}
	for src := range got {
		if _, ok := want[src]; !ok {
			t.Errorf("unexpected alarms from %s: %v", src, got[src])
		}
	}
	for _, al := range a.Alarms() {
		if al.Active {
			t.Errorf("alarm %+v still active after its condition cleared", al)
		}
	}
	// Acknowledge everything through the list, as the button does.
	if n := a.alarmList.Shown(); n != len(a.Alarms()) {
		t.Fatalf("list shows %d of %d alarms", n, len(a.Alarms()))
	}
}

func TestOfflineAfterSilence(t *testing.T) {
	a := newTestApp(false)
	sim := NewSim(a.sensors, 1)
	at := feed(a, sim, t0.Add(19*time.Minute), 2*time.Minute) // into the agitator's silence
	f := newFrames(1280, 820)
	f.frame(a)
	if s := a.Status(19); s != controls.Offline {
		t.Errorf("silent VT-504 is %v at %v, want Offline", s, at)
	}
	if s := a.Status(0); s == controls.Offline {
		t.Error("TT-101 is offline while it sends data")
	}
}

// TestIdleNoFrames is the "no events, no redraw" rule: once data stops
// and nothing blinks, the screen asks for no frames.
func TestIdleNoFrames(t *testing.T) {
	a := newTestApp(false)
	sim := NewSim(a.sensors, 1)
	feed(a, sim, t0, 3*time.Minute) // everything normal
	f := newFrames(1280, 820)
	for i := 0; i < 40; i++ {
		f.frame(a)
	}
	if at, ok := f.r.WakeupTime(); ok {
		t.Errorf("an idle screen asked for a frame at %v", at)
	}
	// With a fault, only the blink asks for frames, twice a second.
	feed(a, sim, t0.Add(11*time.Minute), 30*time.Second) // the feed pump's spike
	if a.Status(7) != controls.Fault {
		t.Fatalf("PT-202 is %v, want Fault", a.Status(7))
	}
	for i := 0; i < 5; i++ {
		f.frame(a)
	}
	at, ok := f.r.WakeupTime()
	if !ok || at.Sub(f.now) > 500*time.Millisecond || !at.After(f.now) {
		t.Errorf("a blinking fault asks for a frame at %v (ok %v); now %v", at, ok, f.now)
	}
}

func TestLanguages(t *testing.T) {
	a := newTestApp(false)
	sim := NewSim(a.sensors, 1)
	feed(a, sim, t0, 12*time.Minute)
	f := newFrames(1280, 820)
	f.frame(a)
	en := a.Alarms()[0].Message
	a.SetLanguage(German)
	f.frame(a)
	if de := a.Alarms()[0].Message; de == en || a.Theme.Strings.Numbers.Decimal != ',' {
		t.Errorf("German alarm message %q (English %q), decimal mark %q", de, en, a.Theme.Strings.Numbers.Decimal)
	}
	if got := a.valueText(6); got != "" && !containsRune(got, ',') {
		t.Errorf("German pressure %q has no decimal comma", got)
	}
}

func containsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}

func TestNarrowWindow(t *testing.T) {
	a := newTestApp(false)
	sim := NewSim(a.sensors, 1)
	feed(a, sim, t0, 5*time.Minute)
	f := newFrames(420, 860)
	for i := 0; i < 3; i++ {
		f.frame(a)
	}
}

// TestGolden renders the screen after 28 minutes of simulated data and
// compares it with the screenshots in testdata/golden. Refresh them after
// an intended change with
//
//	go test ./examples/monitoring/mon -run Golden -update
func TestGolden(t *testing.T) {
	size := image.Pt(1280, 820)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	for _, dark := range []bool{false, true} {
		name := "monitoring-light"
		if dark {
			name = "monitoring-dark"
		}
		t.Run(name, func(t *testing.T) {
			a := newTestApp(dark)
			sim := NewSim(a.sensors, 1)
			// 8:00 to 8:31:30: the feed pump's pressure spike has passed,
			// the agitator is offline and the heat exchanger is hot again
			// at 8:27; stop in the middle of TT-103's second warning.
			feed(a, sim, t0, 27*time.Minute+30*time.Second)
			a.Select(2)
			f := newFrames(size.X, size.Y)
			for i := 0; i < 4; i++ {
				f.frame(a)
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
				dir := filepath.Join(os.TempDir(), "fish-monitoring-golden")
				out := filepath.Join(dir, name+".png")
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

func TestPruneDropsOldAcknowledged(t *testing.T) {
	a := newTestApp(false)
	for i := 0; i < MaxAlarms+50; i++ {
		a.nextID++
		a.alarms = append(a.alarms, controls.Alarm{ID: a.nextID, Acked: i%2 == 0, Active: i >= MaxAlarms})
		a.kinds = append(a.kinds, msgNoData)
	}
	a.prune()
	if len(a.alarms) != MaxAlarms {
		t.Fatalf("%d alarms after pruning, want %d", len(a.alarms), MaxAlarms)
	}
	for _, al := range a.alarms[:25] {
		if al.Acked && !al.Active && al.ID <= 100 {
			t.Fatalf("old acknowledged alarm %d kept while others were dropped", al.ID)
		}
	}
	if a.alarms[len(a.alarms)-1].ID != uint64(MaxAlarms+50) {
		t.Error("the newest alarm was dropped")
	}
}
