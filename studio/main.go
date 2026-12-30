// SPDX-License-Identifier: Apache-2.0

// Command studio is Fish Studio, a layout tool for Fish screens. It
// writes readable Go code, and reads that code back after a person
// edited it, so a screen can be changed in Studio and in an editor in
// any order.
//
//	go run ./studio [screen.go]    (in a clone of Fish)
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/files"
	studio "github.com/Poseidoncode/fish/studio/app"
)

// version is set by "fish build" and "fish package".
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println("Fish Studio", version)
		return
	}
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Fish Studio"), app.Size(unit.Dp(1280), unit.Dp(800)), app.MinSize(unit.Dp(900), unit.Dp(560)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

// host opens the system's file dialogs for Studio.
type host struct {
	dlg     *files.Dialogs
	pending []byte
}

func (h *host) Open() { h.dlg.Open(".go") }

func (h *host) SaveAs(name string, src []byte) {
	h.pending = src
	h.dlg.Save(name)
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	s := studio.New(th)
	h := &host{dlg: files.New(w)}
	s.Host = h
	if len(os.Args) > 1 {
		path, err := filepath.Abs(os.Args[1])
		if err != nil {
			return err
		}
		src, err := os.ReadFile(path)
		switch {
		case os.IsNotExist(err):
			// A new file: start an empty screen that saves there.
			s.Path = path
		case err != nil:
			return err
		default:
			if err := s.Load(path, src); err != nil {
				return err
			}
		}
	}
	var ops op.Ops
	for {
		e := w.Event()
		h.dlg.ListenEvents(e)
		switch e := e.(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			if r, ok := h.dlg.Result(); ok {
				h.result(s, r)
			}
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, s.Layout)
			e.Frame(gtx.Ops)
		}
	}
}

// result finishes a file dialog.
func (h *host) result(s *studio.Studio, r files.Result) {
	if r.Err != nil {
		if !r.Canceled() {
			s.Problem("The file dialog failed", r.Err)
		}
		return
	}
	switch r.Kind {
	case files.OpenFile:
		defer r.File.Close()
		src, err := io.ReadAll(r.File)
		if err != nil {
			s.Problem("Couldn't read the file", err)
			return
		}
		path := ""
		if f, ok := r.File.(*os.File); ok {
			path = f.Name()
		}
		if err := s.Load(path, src); err != nil {
			s.Problem("Couldn't open the screen", err)
		}
	case files.SaveFile:
		_, err := r.Writer.Write(h.pending)
		if cerr := r.Writer.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			s.Problem("Not saved", err)
			return
		}
		// Without a path, the next save asks again.
		path := ""
		if f, ok := r.Writer.(*os.File); ok {
			path = f.Name()
		}
		s.Saved(path, h.pending)
	}
}
