// SPDX-License-Identifier: Apache-2.0

package dock

import (
	"sync"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
)

// FloatWindows shows each floating group of a workspace (Workspace.Float)
// in a window of its own, opening and closing the windows as panels float
// and dock. Closing such a window puts its panels back into the
// workspace.
//
// The windows share the program's state with the main window, and each
// runs on a goroutine of its own, so FloatWindows lays them out holding
// Lock: the main window's loop must hold it too while it handles a frame.
// Call Update in each frame of the main window, while holding Lock.
//
// Gio can't place a window, nor drag between windows, so floating
// windows open where the system puts them, and panels move back with
// their tab's button or by closing the window.
type FloatWindows struct {
	// Lock guards the program's state; see above.
	Lock sync.Locker
	// Title is put before each window's panel titles.
	Title string

	style WorkspaceStyle
	main  func()
	open  map[*Float]*floatWindow
	// poked is set when a floating window asked the main one for a frame,
	// so that frame doesn't ask them back.
	poked bool
}

type floatWindow struct {
	win    *app.Window
	f      *Float
	closed bool // closed by Update, not by the user
	poked  bool
}

// Update opens a window for each new floating group of style's workspace
// and closes the windows of groups docked back. style is the main
// window's WorkspaceStyle, with its theme and panels; invalidate asks the
// main window for a frame, as app.Window.Invalidate does.
func (fw *FloatWindows) Update(style WorkspaceStyle, invalidate func()) {
	fw.style, fw.main = style, invalidate
	if fw.open == nil {
		fw.open = make(map[*Float]*floatWindow)
	}
	ws := style.State
	for f, w := range fw.open {
		if !contains(ws.Floating, f) {
			w.closed = true
			w.win.Perform(system.ActionClose)
			delete(fw.open, f)
		}
	}
	for _, f := range ws.Floating {
		if _, ok := fw.open[f]; !ok {
			fw.start(f)
		}
	}
	// The main window may have changed what floating panels show.
	if fw.poked {
		fw.poked = false
		return
	}
	for _, w := range fw.open {
		w.poked = true
		w.win.Invalidate()
	}
}

func contains(fs []*Float, f *Float) bool {
	for _, o := range fs {
		if o == f {
			return true
		}
	}
	return false
}

// start opens the window of f.
func (fw *FloatWindows) start(f *Float) {
	w := &floatWindow{win: new(app.Window), f: f}
	fw.open[f] = w
	width, height := f.Width, f.Height
	if width == 0 || height == 0 {
		width, height = 320, 420
	}
	w.win.Option(app.Title(fw.title(f)), app.Size(width, height), app.MinSize(unit.Dp(160), unit.Dp(120)))
	go fw.run(w)
}

func (fw *FloatWindows) title(f *Float) string {
	t := ""
	for _, id := range f.Group.Panels {
		name := id
		if p := fw.style.panel(id); p != nil && p.Title != "" {
			name = p.Title
		}
		if t != "" {
			t += " · "
		}
		t += name
	}
	return fw.Title + t
}

// run is the event loop of a floating window.
func (fw *FloatWindows) run(w *floatWindow) {
	var ops op.Ops
	for {
		switch e := w.win.Event().(type) {
		case app.DestroyEvent:
			fw.Lock.Lock()
			if !w.closed {
				// The user closed the window: its panels go back.
				ws := fw.style.State
				for _, id := range append([]string(nil), w.f.Group.Panels...) {
					ws.Dock(id)
				}
				delete(fw.open, w.f)
			}
			main := fw.main
			fw.Lock.Unlock()
			if main != nil {
				main()
			}
			return
		case app.FrameEvent:
			fw.Lock.Lock()
			gtx := app.NewContext(&ops, e)
			s := fw.style
			f := w.f
			if wd, ht := unit.Dp(float32(e.Size.X)/gtx.Metric.PxPerDp), unit.Dp(float32(e.Size.Y)/gtx.Metric.PxPerDp); wd != f.Width || ht != f.Height {
				f.Width, f.Height = wd, ht
				s.State.changed = true
			}
			s.th.Root(gtx, func(gtx layout.Context) layout.Dimensions { return s.FloatLayout(gtx, f) })
			w.win.Option(app.Title(fw.title(f)))
			poked := w.poked
			w.poked = false
			if !poked {
				fw.poked = true
			}
			main := fw.main
			fw.Lock.Unlock()
			e.Frame(gtx.Ops)
			// What the user did here may change the main window.
			if !poked && main != nil {
				main()
			}
		}
	}
}
