// SPDX-License-Identifier: Apache-2.0

// Command live-chart is the cookbook recipe for a chart of live data with
// limits: a sensor goroutine hands samples to the window through a small
// mailbox, the window moves them into a Ring once per frame, and the
// chart follows the newest point with a warning band and an alarm line.
// See docs/cookbook/live-chart.md.
//
//	go run ./examples/cookbook/live-chart
package main

import (
	"log"
	"math"
	"math/rand/v2"
	"os"
	"sync"
	"time"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/charts"
	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/fish"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Live chart"), app.Size(unit.Dp(1000), unit.Dp(640)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	ui := newUI(th)
	ui.box.notify = w.Invalidate
	stop := make(chan struct{})
	go sensor(&ui.box, 10, stop)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			close(stop)
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, ui.Layout)
			e.Frame(gtx.Ops)
		}
	}
}

// Limits of the temperature.
const (
	warnAt  = 75.0
	alarmAt = 85.0
	span    = 120.0 // seconds of data in view
)

type sample struct{ t, v float64 }

// mailbox hands samples from the sensor's goroutine to the window's.
// The sensor puts, the window takes once a frame; the lock is held only
// to swap slices.
type mailbox struct {
	notify func() // redraws the window; set before the sensor starts

	mu            sync.Mutex
	pending, back []sample
}

func (m *mailbox) put(s sample) {
	m.mu.Lock()
	m.pending = append(m.pending, s)
	m.mu.Unlock()
	if m.notify != nil {
		m.notify()
	}
}

// take calls f for each sample since the last call, on the caller's
// goroutine.
func (m *mailbox) take(f func(sample)) {
	m.mu.Lock()
	batch := m.pending
	m.pending = m.back[:0]
	m.mu.Unlock()
	for _, s := range batch {
		f(s)
	}
	m.back = batch
}

// sensor makes rate samples a second until stop is closed: a slow wave
// with noise that crosses the limits now and then.
func sensor(m *mailbox, rate int, stop <-chan struct{}) {
	tick := time.NewTicker(time.Second / time.Duration(rate))
	defer tick.Stop()
	r := rand.New(rand.NewPCG(3, 4))
	for {
		select {
		case <-stop:
			return
		case now := <-tick.C:
			t := float64(now.UnixMilli()) / 1000
			v := 70 + 12*math.Sin(t/20) + 3*math.Sin(t/3.1) + r.NormFloat64()
			m.put(sample{t, v})
		}
	}
}

type ui struct {
	th    *fish.Theme
	box   mailbox
	temp  *charts.Ring
	chart charts.Chart
	last  float64
	read  controls.Readout
	pause widget.Bool
}

func newUI(th *fish.Theme) *ui {
	u := &ui{th: th, temp: charts.NewRing(3600)}
	u.chart.XTime = true
	u.chart.Follow = true
	u.chart.Location = time.Local
	return u
}

func (u *ui) status() controls.Status {
	switch {
	case u.temp.Len() == 0:
		return controls.Offline
	case u.last >= alarmAt:
		return controls.Fault
	case u.last >= warnAt:
		return controls.Warning
	}
	return controls.Normal
}

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	// Gio leaves the window clear; paint the theme's background first.
	paint.Fill(gtx.Ops, u.th.Scheme.Background)
	// Move new samples into the ring. While paused they still arrive,
	// but the chart stops following so it can be studied.
	u.box.take(func(s sample) {
		if u.temp.Len() == 0 {
			// Show the last two minutes; Follow keeps that width.
			u.chart.SetView(charts.View{X0: s.t - span, X1: s.t})
		}
		u.temp.Push(s.t, s.v)
		u.last = s.v
	})
	u.chart.Follow = !u.pause.Value
	th := u.th
	return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fish.Row(gtx, layout.Middle, fish.S6,
					func(gtx layout.Context) layout.Dimensions {
						r := controls.ReadoutOf(th, &u.read, u.last)
						r.Label, r.Unit, r.Decimals, r.Status = "Oven temperature", "°C", 1, u.status()
						return r.Layout(gtx)
					},
					fish.Switch(th, &u.pause, "Pause").Layout,
				)
			}),
			layout.Rigid(fish.Gap(fish.S4)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return charts.LineChart(th, &u.chart, charts.Line{Name: "Temperature", Data: u.temp}).Marks(
					charts.HBand(warnAt, alarmAt, "Warning"),
					charts.Threshold(alarmAt, "Alarm 85 °C"),
				).Layout(gtx)
			}),
		)
	})
}
