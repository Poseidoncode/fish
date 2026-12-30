// SPDX-License-Identifier: Apache-2.0

// Command readme runs the samples of Fish's README together: a settings
// form, a line chart, a gauge, keyboard shortcuts and restyled areas.
//
//	go run ./readme          # in English
//	go run ./readme -zh      # the Chinese README's form
package main

import (
	"flag"
	"log"
	"math"
	"os"
	"time"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/Poseidoncode/fish/charts"
	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
)

// Restyled areas: the README's "Restyling one area".
var danger = fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(0))
var panel = fish.Tweaks(fish.DarkMode(true), fish.Dense(), fish.Rounded(6))

func main() {
	zh := flag.Bool("zh", false, "show the Chinese README's form")
	flag.Parse()
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Fish README"), app.Size(unit.Dp(960), unit.Dp(720)))
		var err error
		if *zh {
			err = settingsZh(w)
		} else {
			err = run(w)
		}
		if err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	var (
		email         widget.Editor
		notifications widget.Bool
		save, del     widget.Clickable
		keys          fish.Shortcuts
		hand          bool
	)
	email.SingleLine = true
	saveIcon, _ := widget.NewIcon(icons.ContentSave)
	th := fish.NewTheme()

	// A typeface for Chinese, as in "Chinese, Japanese and Korean text".
	if p := fonts.FindCJK(); p != "" {
		th = cjkTheme(p)
	}
	keys.AddSpring("hand", fish.Shortcut{Name: key.NameSpace})

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			for _, e := range keys.Update(gtx, th) {
				switch {
				case e.ID == "hand" && e.Kind == fish.ShortcutHold:
					// Hand tool for now; back on ShortcutRelease.
					hand = true
				case e.ID == "hand" && e.Kind == fish.ShortcutRelease:
					hand = false
				}
			}
			_ = hand
			sidebar := func(gtx layout.Context) layout.Dimensions {
				return fish.Text(th, fish.Body, "Sidebar").Layout(gtx)
			}
			// in your frame handler:
			th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Column(gtx, fish.S4,
					fish.Text(th, fish.Heading, "Settings").Layout,
					fish.TextField(th, &email, "Email", "you@example.com").Layout,
					fish.Switch(th, &notifications, "Email notifications").Layout,
					fish.Button(th, &save, "Save").WithIcon(saveIcon).Layout,
					func(gtx layout.Context) layout.Dimensions {
						return th.Override(gtx, fish.Button(th, &del, "Delete").Layout, danger) // one button
					},
					func(gtx layout.Context) layout.Dimensions {
						return th.Override(gtx, sidebar, panel) // a whole section
					},
					func(gtx layout.Context) layout.Dimensions { return chart(gtx, th) },
					func(gtx layout.Context) layout.Dimensions { return gauge(gtx, th, 92) },
				)
			})
			e.Frame(gtx.Ops)
		}
	}
}

var c charts.Chart
var g controls.Gauge
var zones = []controls.Zone{{From: 85, To: 100, Intent: fish.Caution}, {From: 100, To: 120, Intent: fish.Critical}}

// chart is the README's line chart of requests over the last hour.
func chart(gtx layout.Context, th *fish.Theme) layout.Dimensions {
	times, values := requests()
	data := &charts.Points{X: times, Y: values}
	c.XTime = true
	gtx.Constraints.Max.Y = gtx.Dp(200)
	return charts.LineChart(th, &c, charts.Line{Name: "Requests", Data: data, Fill: true}).Layout(gtx)
}

// gauge is the README's boiler temperature.
func gauge(gtx layout.Context, th *fish.Theme, temperature float64) layout.Dimensions {
	gs := controls.GaugeOf(th, &g, temperature)
	gs.Max, gs.Unit, gs.Label = 120, "°C", "Boiler"
	gs.Zones = zones // []controls.Zone, kept in a variable
	return gs.Layout(gtx)
}

func requests() (times, values []float64) {
	now := time.Now()
	for i := range 60 {
		t := now.Add(time.Duration(i-60) * time.Minute)
		times = append(times, float64(t.Unix()))
		values = append(values, 120+40*math.Sin(float64(i)/8))
	}
	return times, values
}

// cjkTheme is the README's "Chinese, Japanese and Korean text".
func cjkTheme(path string) *fish.Theme {
	// On Windows, Microsoft JhengHei; elsewhere the font FindCJK found.
	faces, err := fonts.LoadOne(`C:\Windows\Fonts\msjh.ttc`, "CJK") // or fonts.FindCJK()
	if err != nil {
		faces, _ = fonts.LoadOne(path, "CJK")
	}
	th := fish.NewTheme(fish.WithFallbackFonts(faces...))
	return th
}

// settingsZh is the Chinese README's form.
func settingsZh(w *app.Window) error {
	var (
		email  widget.Editor
		notify widget.Bool
		save   widget.Clickable
	)
	th := fish.NewTheme()
	if p := fonts.FindCJK(); p != "" {
		th = cjkTheme(p)
	}
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Column(gtx, fish.S4,
					fish.Text(th, fish.Heading, "設定").Layout,
					fish.TextField(th, &email, "電子郵件", "you@example.com").Layout,
					fish.Switch(th, &notify, "電子郵件通知").Layout,
					fish.Button(th, &save, "儲存").Layout,
				)
			})
			e.Frame(gtx.Ops)
		}
	}
}
