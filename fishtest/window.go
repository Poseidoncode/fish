// SPDX-License-Identifier: Apache-2.0

package fishtest

import (
	"image"
	"runtime"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// DefaultStart is the clock of a new window without a display: noon on
// 24 December 2026, UTC.
var DefaultStart = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

// Option changes how a Window is set up.
type Option func(*config)

type config struct {
	size    image.Point
	theme   *fish.Theme
	start   time.Time
	scale   float32
	step    time.Duration
	timeout time.Duration
}

// Size sets the window's size in dp. The default is 1024 by 768.
func Size(width, height int) Option {
	return func(c *config) { c.size = image.Pt(width, height) }
}

// Theme lays the widget out inside th.Root, as Fish programs do, so
// overlays, menus, toasts and tooltips work.
func Theme(th *fish.Theme) Option { return func(c *config) { c.theme = th } }

// Start sets the simulated clock of a window without a display.
func Start(t time.Time) Option { return func(c *config) { c.start = t } }

// Scale sets the pixels per dp; the default is 1.
func Scale(pxPerDp float32) Option { return func(c *config) { c.scale = pxPerDp } }

// FrameStep sets how far the simulated clock moves each frame; the default
// is 16 ms.
func FrameStep(d time.Duration) Option { return func(c *config) { c.step = d } }

// Timeout sets how long Find and the Wait methods wait, in the window's
// time, before they fail the test. The default is 5 seconds.
func Timeout(d time.Duration) Option { return func(c *config) { c.timeout = d } }

// Window runs frames of a widget through a real input router, so clicks,
// keys, focus and gestures behave as they do on the screen.
type Window struct {
	t      testing.TB
	cfg    config
	widget layout.Widget
	router input.Router
	ops    op.Ops
	now    time.Time
	frames int
	shots  *shooter
	live   *liveWindow
	rec    *recorder
	// pointer state
	pos     image.Point
	buttons int
	nodes   []input.SemanticNode
	stale   bool
	// treeGen counts rebuilds of nodes.
	treeGen uint64
	// clipFormats is what the window last copied, by format.
	clipFormats map[string]string
}

// New returns a window without a display that lays out w. It runs one
// frame, so controls can be found at once.
func New(t testing.TB, w layout.Widget, opts ...Option) *Window {
	t.Helper()
	if *liveFlag {
		return Live(t, w, opts...)
	}
	win := &Window{t: t, widget: w, cfg: newConfig(opts)}
	win.now = win.cfg.start
	t.Cleanup(win.release)
	win.Frame()
	return win
}

func newConfig(opts []Option) config {
	c := config{
		size:    image.Pt(1024, 768),
		start:   DefaultStart,
		scale:   1,
		step:    16 * time.Millisecond,
		timeout: 5 * time.Second,
	}
	for _, o := range opts {
		o(&c)
	}
	return c
}

func (w *Window) release() {
	if w.shots != nil {
		w.shots.release()
		w.shots = nil
	}
	if w.live != nil {
		w.live.close()
	}
}

// Size returns the window's size in pixels.
func (w *Window) Size() image.Point {
	if w.live != nil {
		return w.live.size
	}
	return image.Pt(int(float32(w.cfg.size.X)*w.cfg.scale+.5), int(float32(w.cfg.size.Y)*w.cfg.scale+.5))
}

// Metric returns the window's pixel density.
func (w *Window) Metric() unit.Metric {
	if w.live != nil {
		return w.live.metric
	}
	return unit.Metric{PxPerDp: w.cfg.scale, PxPerSp: w.cfg.scale}
}

// Now returns the window's clock: simulated without a display, the
// real time in a live window.
func (w *Window) Now() time.Time { return w.now }

// Router returns the input router, for what the Window methods don't
// cover. Events queued on it are delivered at the next frame.
func (w *Window) Router() *input.Router { return &w.router }

// Ops returns the operations of the last frame.
func (w *Window) Ops() *op.Ops { return &w.ops }

// FrameCount returns how many frames have run.
func (w *Window) FrameCount() int { return w.frames }

// Frame runs one frame: the clock moves on, the widget is laid out and
// the router takes the new handlers.
func (w *Window) Frame() {
	w.t.Helper()
	if w.live != nil {
		w.live.frame(w)
		return
	}
	w.now = w.now.Add(w.cfg.step)
	w.layout(w.Size(), w.Metric())
}

func (w *Window) layout(size image.Point, m unit.Metric) {
	w.ops.Reset()
	gtx := layout.Context{
		Ops:         &w.ops,
		Now:         w.now,
		Metric:      m,
		Constraints: layout.Exact(size),
		Source:      w.router.Source(),
	}
	if th := w.cfg.theme; th != nil {
		th.Root(gtx, w.widget)
	} else {
		w.widget(gtx)
	}
	w.router.Frame(&w.ops)
	w.frames++
	w.stale = true
}

// Frames runs n frames.
func (w *Window) Frames(n int) {
	w.t.Helper()
	for range n {
		w.Frame()
	}
}

// Advance runs frames until d has passed on the window's clock.
func (w *Window) Advance(d time.Duration) {
	w.t.Helper()
	end := w.now.Add(d)
	for w.now.Before(end) {
		w.Frame()
	}
}

// Settle runs frames until the window stops asking for new ones, such
// as when animations have ended, or for at most the timeout. It reports
// whether the window settled.
func (w *Window) Settle() bool {
	w.t.Helper()
	return w.poll(func() bool {
		_, ok := w.router.WakeupTime()
		return !ok
	})
}

// Wait runs frames until cond reports true. It fails the test, naming
// what, when the timeout passes first.
func (w *Window) Wait(what string, cond func() bool) {
	w.t.Helper()
	if !w.poll(cond) {
		w.t.Fatalf("fishtest: timed out after %v waiting for %s\n%s", w.cfg.timeout, what, w.Dump())
	}
}

// poll runs frames until cond is true or the timeout passes. Other
// goroutines get a chance to run between frames, so work that a widget
// waits for can finish.
func (w *Window) poll(cond func() bool) bool {
	if cond() {
		return true
	}
	startSim, startReal := w.now, time.Now()
	for i := 0; ; i++ {
		w.Frame()
		if cond() {
			return true
		}
		simDone := w.now.Sub(startSim) >= w.cfg.timeout
		realDone := time.Since(startReal) >= min(w.cfg.timeout, time.Second)
		if w.live != nil {
			simDone = realDone && time.Since(startReal) >= w.cfg.timeout
		}
		if simDone && realDone {
			return false
		}
		if i%8 == 7 {
			time.Sleep(time.Millisecond)
		} else {
			runtime.Gosched()
		}
	}
}
