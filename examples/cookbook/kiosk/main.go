// SPDX-License-Identifier: Apache-2.0

// Command kiosk is the cookbook recipe for a full-screen app on an
// embedded Linux device with a touch screen: a thermostat panel that
// fills the screen, with targets big enough for a finger. On the device
// it runs under a kiosk Wayland compositor such as cage, because Gio
// draws through Wayland or X11, not straight to the screen. See
// docs/embedded-linux.md.
//
//	go run ./examples/cookbook/kiosk -window   # on a desktop, in a window
//	cage -- ./kiosk                            # on the device
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

func main() {
	window := flag.Bool("window", false, "open a window with a title bar, for a desktop")
	fullscreen := flag.Bool("fullscreen", false, "ask for full screen, for a compositor that isn't a kiosk one")
	flag.Parse()
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Thermostat"), app.Size(unit.Dp(800), unit.Dp(480)))
		switch {
		case *window:
		case *fullscreen:
			w.Option(app.Fullscreen.Option(), app.Decorated(false))
		default:
			// A kiosk compositor such as cage gives the window the whole
			// screen by itself; the app only drops its title bar. Asking
			// for full screen there trips a Gio v0.10.3 bug on Wayland
			// (a panic on a zero-sized frame), see docs/embedded-linux.md.
			w.Option(app.Decorated(false))
		}
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme(fish.WithDark(true))
	th.Density = fish.Touch
	ui := newPanel(th, time.Now)
	// The clock on the panel changes once a minute.
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	go func() {
		for range tick.C {
			w.Invalidate()
		}
	}()
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, ui.Layout)
			e.Frame(gtx.Ops)
		}
	}
}

// panel is the thermostat screen.
type panel struct {
	th           *fish.Theme
	now          func() time.Time
	target       int // tenths of a degree
	down, up     widget.Clickable
	heating, eco widget.Bool
	modes        fish.Tabs
	clock        string
	clockFor     time.Time
	label        string
	labelFor     int
}

func newPanel(th *fish.Theme, now func() time.Time) *panel {
	p := &panel{th: th, now: now, target: 210, labelFor: -1}
	p.heating.Value = true
	return p
}

// Layout draws the panel across the whole window.
func (p *panel) Layout(gtx layout.Context) layout.Dimensions {
	th := p.th
	for p.down.Clicked(gtx) {
		p.target = max(p.target-5, 50)
	}
	for p.up.Clicked(gtx) {
		p.target = min(p.target+5, 300)
	}
	if t := p.now().Truncate(time.Minute); !t.Equal(p.clockFor) {
		p.clock, p.clockFor = t.Format("15:04"), t
	}
	if p.target != p.labelFor {
		p.label, p.labelFor = fmt.Sprintf("%d.%d °C", p.target/10, p.target%10), p.target
	}
	paint.Fill(gtx.Ops, th.Scheme.Background)
	return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, fish.Text(th, fish.Heading, "Living room").Layout),
					layout.Rigid(fish.Text(th, fish.Heading, p.clock).Layout),
				)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return fish.Row(gtx, layout.Middle, 32,
						p.big(&p.down, "Cooler"),
						fish.Text(th, fish.Display, p.label).Layout,
						p.big(&p.up, "Warmer"),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(fish.SegmentedControl(th, &p.modes, "Home", "Away", "Night").Layout),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(fish.Switch(th, &p.eco, "Eco").Layout),
					layout.Rigid(layout.Spacer{Width: 24}.Layout),
					layout.Rigid(fish.Switch(th, &p.heating, "Heating").Layout),
				)
			}),
		)
	})
}

// big is a large button for the setpoint.
func (p *panel) big(c *widget.Clickable, text string) layout.Widget {
	return fish.Button(p.th, c, text).WithSize(fish.Large).Layout
}
