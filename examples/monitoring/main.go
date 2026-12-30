// SPDX-License-Identifier: Apache-2.0

// Command monitoring is a plant monitoring screen built from Fish's
// fish, charts and controls packages: 20 simulated sensors with a live
// trend, limits drawn as thresholds, gauges, status lights and an alarm
// list. A simulator stands in for the plant; it pushes readings into a
// Store, the one place where data enters the UI.
//
//	go run ./examples/monitoring
//	go run ./examples/monitoring -dark -lang zh
//	go run ./examples/monitoring -paused   # no data: for idle measurements
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"time"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/examples/monitoring/mon"
	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
)

func main() {
	dark := flag.Bool("dark", false, "start in dark mode")
	lang := flag.String("lang", "en", "language: en, zh or de")
	cjk := flag.String("cjk", "", "path of a font for Chinese text (default: search the system)")
	rate := flag.Duration("rate", time.Second, "time between readings")
	paused := flag.Bool("paused", false, "send no readings, to measure an idle window")
	flag.Parse()

	go func() {
		w := new(app.Window)
		w.Option(app.Title("Fish Monitoring"), app.Size(unit.Dp(1320), unit.Dp(860)), app.MinSize(unit.Dp(400), unit.Dp(560)))
		if err := run(w, *dark, *lang, *cjk, *rate, *paused); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, dark bool, lang, cjkPath string, rate time.Duration, paused bool) error {
	th := fish.NewTheme(fish.WithDark(dark))
	store := &mon.Store{Notify: w.Invalidate}
	m := mon.New(th, store)
	switch lang {
	case "zh":
		m.SetLanguage(mon.Chinese)
	case "de":
		m.SetLanguage(mon.German)
	}
	sim := mon.NewSim(mon.Sensors(), uint64(time.Now().UnixNano()))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if !paused {
		// A few minutes of history, so the trend is not empty at start.
		now := time.Now()
		for t := now.Add(-10 * time.Minute); t.Before(now); t = t.Add(rate) {
			store.Push(sim.Step(t))
		}
		go mon.Feed(ctx, sim, store, rate)
	}
	cjk := make(chan []font.FontFace, 1)
	if lang == "zh" {
		go func() {
			if cjkPath == "" {
				cjkPath = fonts.FindCJK()
			}
			if cjkPath == "" {
				return
			}
			faces, err := fonts.LoadOne(cjkPath, "CJK")
			if err != nil {
				log.Printf("monitoring: %v", err)
				return
			}
			cjk <- faces
			w.Invalidate()
		}()
	}
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			select {
			case faces := <-cjk:
				th.AddFallbackFonts(faces...)
			default:
			}
			gtx := app.NewContext(&ops, e)
			m.Layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}
