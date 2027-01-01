// SPDX-License-Identifier: Apache-2.0

// Command desktop runs the samples of the desktop integration guide: one
// running copy, a tray icon with a menu, and light or dark as the
// system is set; or, with -files, files dragged in and out, the
// clipboard's formats and a second window.
//
//	go run ./desktop
//	go run ./desktop -zh     # the Chinese guide's menu
//	go run ./desktop -files
package main

import (
	"context"
	"flag"
	"image"
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishapp"
)

func main() {
	zh := flag.Bool("zh", false, "use the Chinese menu")
	files := flag.Bool("files", false, "show the samples for files and the clipboard")
	flag.Parse()
	if *files {
		go func() {
			w := new(app.Window)
			w.Option(app.Title("Files"), app.Size(unit.Dp(640), unit.Dp(420)))
			if err := runFiles(w); err != nil {
				log.Fatal(err)
			}
			os.Exit(0)
		}()
		app.Main()
		return
	}
	inst, first, err := fishapp.SingleInstance("com.example.monitor")
	if err == nil && !first {
		os.Exit(0) // the running copy was told to come forward
	}
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Monitor"), app.Size(unit.Dp(640), unit.Dp(420)))
		if err := run(w, inst, *zh); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

// newTray is the guide's tray icon.
func newTray(w *app.Window, icon image.Image) (*fishapp.Tray, error) {
	tray, err := fishapp.NewTray(fishapp.TrayOptions{
		ID: "com.example.monitor", Title: "Monitor", Icon: icon,
		OnActivate: func() { w.Perform(system.ActionRaise) },
		Menu: []fishapp.MenuItem{
			{Label: "Show", OnClick: func() { w.Perform(system.ActionRaise) }},
			{Label: "Quit", OnClick: func() { w.Perform(system.ActionClose) }},
		},
	})
	return tray, err
}

// newTrayZh is the Chinese guide's tray icon.
func newTrayZh(w *app.Window, icon image.Image) (*fishapp.Tray, error) {
	tray, err := fishapp.NewTray(fishapp.TrayOptions{
		ID: "com.example.monitor", Title: "Monitor", Icon: icon,
		OnActivate: func() { w.Perform(system.ActionRaise) },
		Menu: []fishapp.MenuItem{
			{Label: "顯示", OnClick: func() { w.Perform(system.ActionRaise) }},
			{Label: "結束", OnClick: func() { w.Perform(system.ActionClose) }},
		},
	})
	return tray, err
}

func run(w *app.Window, inst *fishapp.Instance, zh bool) error {
	th := fish.NewTheme()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if inst != nil {
		defer inst.Close()
		go func() {
			for range inst.Messages() {
				w.Perform(system.ActionRaise)
			}
		}()
	}
	icon := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for i := range icon.Pix {
		icon.Pix[i] = 0xff
	}
	newT := newTray
	if zh {
		newT = newTrayZh
	}
	if tray, err := newT(w, icon); err == nil {
		defer tray.Close()
	} else {
		log.Printf("no tray icon: %v", err)
	}

	appearance := make(chan bool, 1)
	go fishapp.WatchAppearance(ctx, func(dark bool) {
		appearance <- dark // the frame loop calls th.SetDark
		w.Invalidate()
	})

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			select {
			case dark := <-appearance:
				th.SetDark(dark)
			default:
			}
			th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Text(th, fish.Body, "Close this window or pick Quit in the tray menu.").Layout(gtx)
			})
			e.Frame(gtx.Ops)
		}
	}
}
