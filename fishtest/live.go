// SPDX-License-Identifier: Apache-2.0

package fishtest

import (
	"flag"
	"image"
	"math"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
)

var liveFlag = flag.Bool("fishtest.live", false, "run fishtest windows on the screen instead of without a display")

// Live returns a window on the screen that lays out w. The test drives
// it as it drives a window without a display; its clock is the real
// one, and what a person does in it reaches the widget too, so a test
// can be watched and a session recorded (Replay). It skips the test
// where no window can be opened: without a display on Linux, and on
// Apple systems, where windows need the main thread that tests don't
// have.
//
// The -fishtest.live flag makes New open live windows, to watch any
// test.
func Live(t testing.TB, w layout.Widget, opts ...Option) *Window {
	t.Helper()
	if why := noDisplay(); why != "" {
		t.Skipf("fishtest: no live window: %s", why)
	}
	win := &Window{t: t, widget: w, cfg: newConfig(opts)}
	win.cfg.start = time.Now()
	win.now = win.cfg.start
	lw := &liveWindow{
		frames: make(chan app.FrameEvent),
		done:   make(chan struct{}),
		closed: make(chan struct{}),
	}
	lw.win = new(app.Window)
	lw.win.Option(app.Title("fishtest: "+t.Name()), app.Size(unit.Dp(win.cfg.size.X), unit.Dp(win.cfg.size.Y)))
	go lw.run()
	win.live = lw
	t.Cleanup(win.release)
	win.Frame()
	return win
}

func noDisplay() string {
	switch runtime.GOOS {
	case "darwin", "ios":
		return "windows need the main thread on Apple systems"
	case "android", "js":
		return "not supported on " + runtime.GOOS
	case "windows":
		return ""
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return "neither DISPLAY nor WAYLAND_DISPLAY is set"
	}
	return ""
}

type liveWindow struct {
	win    *app.Window
	frames chan app.FrameEvent
	done   chan struct{}
	closed chan struct{}
	err    error
	size   image.Point
	metric unit.Metric
	// capture is the tag of the transparent area over the whole window
	// that sees the person's input, which is queued on the test's router.
	capture int
	focused bool
	// onInput, if set, sees the person's input; the recorder uses it.
	onInput func(w *Window, e event.Event) bool
}

func (lw *liveWindow) run() {
	for {
		switch e := lw.win.Event().(type) {
		case app.DestroyEvent:
			lw.err = e.Err
			close(lw.closed)
			return
		case app.FrameEvent:
			select {
			case lw.frames <- e:
				<-lw.done
			case <-lw.closed:
				return
			}
		}
	}
}

func (lw *liveWindow) close() {
	select {
	case <-lw.closed:
		return
	default:
	}
	// Perform waits for the window's event loop, which may be waiting
	// for a frame to be drawn; draw frames until the window is gone.
	go lw.win.Perform(system.ActionClose)
	timeout := time.After(5 * time.Second)
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			lw.win.Invalidate()
		case e := <-lw.frames:
			var ops op.Ops
			e.Frame(&ops)
			lw.done <- struct{}{}
		case <-lw.closed:
			return
		case <-timeout:
			return
		}
	}
}

// Closed reports whether a live window was closed, by the person or the
// system.
func (w *Window) Closed() bool {
	if w.live == nil {
		return false
	}
	select {
	case <-w.live.closed:
		return true
	default:
		return false
	}
}

func (lw *liveWindow) frame(w *Window) {
	w.t.Helper()
	lw.win.Invalidate()
	var e app.FrameEvent
	select {
	case e = <-lw.frames:
	case <-lw.closed:
		w.t.Fatalf("fishtest: the window was closed")
	}
	defer func() { lw.done <- struct{}{} }()
	w.now = e.Now
	lw.size, lw.metric = e.Size, e.Metric
	lw.forward(w, e.Source)
	w.layout(lw.size, lw.metric)
	lw.addCapture(&w.ops)
	e.Frame(&w.ops)
}

var anyScroll = pointer.ScrollRange{Min: math.MinInt32, Max: math.MaxInt32}

// forward moves the person's input from the window's router to the
// test's router.
func (lw *liveWindow) forward(w *Window, src input.Source) {
	tag := &lw.capture
	if !lw.focused {
		src.Execute(key.FocusCmd{Tag: tag})
		lw.focused = true
	}
	all := key.ModCtrl | key.ModShift | key.ModAlt | key.ModSuper | key.ModCommand
	filters := []event.Filter{
		pointer.Filter{Target: tag, Kinds: pointer.Press | pointer.Release | pointer.Move | pointer.Drag | pointer.Scroll | pointer.Cancel, ScrollX: anyScroll, ScrollY: anyScroll},
		key.FocusFilter{Target: tag},
		key.Filter{Focus: tag, Optional: all},
	}
	for _, n := range []key.Name{key.NameTab, key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow} {
		filters = append(filters, key.Filter{Focus: tag, Name: n, Optional: all})
	}
	for {
		ev, ok := src.Event(filters...)
		if !ok {
			break
		}
		switch e := ev.(type) {
		case pointer.Event:
			e.Time = w.eventTime()
			e.Priority = 0
			if e.Kind == pointer.Drag {
				// The router makes it a drag again.
				e.Kind = pointer.Move
			}
			if lw.onInput == nil || lw.onInput(w, e) {
				w.router.Queue(e)
			}
		case key.Event:
			if plainText(e) {
				// The text arrives as an EditEvent too.
				continue
			}
			if lw.onInput == nil || lw.onInput(w, e) {
				w.sendKey(e)
			}
		case key.EditEvent:
			sel := w.router.EditorState().Selection.Range
			te := key.EditEvent{Range: key.Range{Start: min(sel.Start, sel.End), End: max(sel.Start, sel.End)}, Text: e.Text}
			if lw.onInput == nil || lw.onInput(w, te) {
				w.router.Queue(te)
			}
			// Keep the capture area's own text empty, so the input
			// method's ranges stay small.
			src.Execute(key.SnippetCmd{Tag: tag, Snippet: key.Snippet{}})
			src.Execute(key.SelectionCmd{Tag: tag})
		case key.FocusEvent:
			if !e.Focus {
				lw.focused = false
			}
		}
	}
}

// plainText reports whether a key event is only a typed character.
func plainText(e key.Event) bool {
	if e.Modifiers&^key.ModShift != 0 {
		return false
	}
	r := []rune(string(e.Name))
	return len(r) == 1 || e.Name == key.NameSpace
}

func (lw *liveWindow) addCapture(ops *op.Ops) {
	defer clip.Rect{Max: lw.size}.Push(ops).Pop()
	defer pointer.PassOp{}.Push(ops).Pop()
	event.Op(ops, &lw.capture)
	key.InputHintOp{Tag: &lw.capture, Hint: key.HintAny}.Add(ops)
}

// pt converts a pixel position for the recorder.
func pt(p f32.Point) image.Point { return image.Pt(int(p.X+.5), int(p.Y+.5)) }
