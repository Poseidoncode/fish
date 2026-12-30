// SPDX-License-Identifier: Apache-2.0

// Package files opens the operating system's own file dialogs from a Gio
// window, without blocking the UI. It wraps github.com/Poseidoncode/loaves/x/explorer.
//
//	dlg := files.New(w)
//	for {
//		e := w.Event()
//		dlg.ListenEvents(e)
//		...
//		if btn.Clicked(gtx) {
//			dlg.Open(".png", ".jpg")
//		}
//		if r, ok := dlg.Result(); ok && r.Err == nil {
//			// read r.File, then close it
//		}
//	}
package files

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/x/explorer"
)

// ErrCanceled is reported when the user closes a dialog without choosing.
var ErrCanceled = explorer.ErrUserDecline

// Kind says which dialog produced a Result.
type Kind uint8

const (
	// OpenFile is the open-file dialog.
	OpenFile Kind = iota
	// SaveFile is the save-file dialog.
	SaveFile
	// OpenFolder is the folder dialog.
	OpenFolder
)

// Result is the outcome of a dialog. Exactly one of File, Writer and
// Folder is set when Err is nil; the caller must close File or Writer.
type Result struct {
	Kind   Kind
	File   io.ReadCloser
	Writer io.WriteCloser
	Folder string
	// Name is the chosen file's base name, when the system reports it.
	Name string
	Err  error
}

// Canceled reports whether the user closed the dialog without choosing.
func (r Result) Canceled() bool { return errors.Is(r.Err, ErrCanceled) }

// Dialogs runs file dialogs for one window.
type Dialogs struct {
	w   *app.Window
	ex  *explorer.Explorer
	mu  sync.Mutex
	out []Result
	// busy is set while a dialog is open; further requests are ignored.
	busy bool
}

// New returns dialogs for w. Pass every window event to ListenEvents.
func New(w *app.Window) *Dialogs {
	return &Dialogs{w: w, ex: explorer.NewExplorer(w)}
}

// ListenEvents must be given every event of the window.
func (d *Dialogs) ListenEvents(e event.Event) { d.ex.ListenEvents(e) }

// Busy reports whether a dialog is open.
func (d *Dialogs) Busy() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.busy
}

func (d *Dialogs) run(f func() Result) bool {
	d.mu.Lock()
	if d.busy {
		d.mu.Unlock()
		return false
	}
	d.busy = true
	d.mu.Unlock()
	go func() {
		r := f()
		d.mu.Lock()
		d.busy = false
		d.out = append(d.out, r)
		d.mu.Unlock()
		d.w.Invalidate()
	}()
	return true
}

// Open shows the open-file dialog, limited to the given extensions such as
// ".png". It returns false if another dialog is already open.
func (d *Dialogs) Open(extensions ...string) bool {
	return d.run(func() Result {
		f, err := d.ex.ChooseFile(extensions...)
		return Result{Kind: OpenFile, File: f, Name: nameOf(f), Err: err}
	})
}

// Save shows the save-file dialog with a suggested name.
func (d *Dialogs) Save(name string) bool {
	return d.run(func() Result {
		w, err := d.ex.CreateFile(name)
		n := nameOf(w)
		if n == "" && err == nil {
			n = name
		}
		return Result{Kind: SaveFile, Writer: w, Name: n, Err: err}
	})
}

// Folder shows the folder dialog.
func (d *Dialogs) Folder() bool {
	return d.run(func() Result {
		p, err := d.ex.ChooseFolder()
		return folderResult(p, err)
	})
}

func folderResult(p string, err error) Result {
	r := Result{Kind: OpenFolder, Folder: p, Err: err}
	if p != "" {
		r.Name = filepath.Base(p)
	}
	return r
}

// Result returns the next finished dialog, if any. Call it every frame.
func (d *Dialogs) Result() (Result, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.out) == 0 {
		return Result{}, false
	}
	r := d.out[0]
	d.out = d.out[1:]
	return r, true
}

func nameOf(v any) string {
	if f, ok := v.(*os.File); ok {
		return filepath.Base(f.Name())
	}
	if n, ok := v.(interface{ Name() string }); ok {
		return filepath.Base(n.Name())
	}
	return ""
}
