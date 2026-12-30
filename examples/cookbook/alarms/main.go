// SPDX-License-Identifier: Apache-2.0

// Command alarms is the cookbook recipe for an alarm list: the program
// owns the alarms, the list shows them sorted by priority and time,
// operators acknowledge one or all, and acknowledgements go back to the
// program, which removes alarms that are both cleared and acknowledged.
// See docs/cookbook/alarms.md.
//
//	go run ./examples/cookbook/alarms
package main

import (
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

	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/fish"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Alarms"), app.Size(unit.Dp(1000), unit.Dp(640)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	ui := newUI(th, time.Now)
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

// plant is the program's side: it raises and clears alarms and records
// acknowledgements. In a real program it is fed by the equipment.
type plant struct {
	alarms []controls.Alarm
	nextID uint64
	// changed is set when alarms changes, so the list is given the
	// new state only then.
	changed bool
}

// raise adds an active alarm.
func (p *plant) raise(now time.Time, source, msg string, prio controls.Priority) {
	p.nextID++
	p.alarms = append(p.alarms, controls.Alarm{ID: p.nextID, Time: now, Source: source, Message: msg, Priority: prio, Active: true})
	p.changed = true
}

// clear marks source's alarms inactive. Unacknowledged ones stay until
// an operator has seen them.
func (p *plant) clear(source string) {
	for i := range p.alarms {
		if p.alarms[i].Source == source && p.alarms[i].Active {
			p.alarms[i].Active = false
			p.changed = true
		}
	}
	p.prune()
}

// acknowledge records the operator's acknowledgements.
func (p *plant) acknowledge(ids []uint64) {
	for _, id := range ids {
		for i := range p.alarms {
			if p.alarms[i].ID == id {
				p.alarms[i].Acked = true
				p.changed = true
			}
		}
	}
	p.prune()
}

// prune removes alarms that are cleared and acknowledged.
func (p *plant) prune() {
	kept := p.alarms[:0]
	for _, a := range p.alarms {
		if a.Active || !a.Acked {
			kept = append(kept, a)
		}
	}
	if len(kept) != len(p.alarms) {
		p.changed = true
	}
	p.alarms = kept
}

func (p *plant) unacknowledged() int {
	n := 0
	for _, a := range p.alarms {
		if !a.Acked {
			n++
		}
	}
	return n
}

type ui struct {
	th          *fish.Theme
	now         func() time.Time
	plant       plant
	list        controls.AlarmList
	raise, calm widget.Clickable
	sim         int
}

var events = []struct {
	source, msg string
	prio        controls.Priority
}{
	{"TT-101", "Oven temperature high", controls.High},
	{"PT-204", "Line pressure low", controls.Medium},
	{"LS-310", "Tank level high high", controls.Critical},
	{"FT-115", "Coolant flow low", controls.Low},
}

func newUI(th *fish.Theme, now func() time.Time) *ui {
	u := &ui{th: th, now: now}
	u.list.Filter = controls.ShowAll
	for _, e := range events[:3] {
		u.plant.raise(now(), e.source, e.msg, e.prio)
	}
	return u
}

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	// Gio leaves the window clear; paint the theme's background first.
	paint.Fill(gtx.Ops, u.th.Scheme.Background)
	// Acknowledgements made in the last frame go to the program first.
	if ids := u.list.Acknowledged(); len(ids) > 0 {
		u.plant.acknowledge(ids)
	}
	if u.raise.Clicked(gtx) {
		e := events[u.sim%len(events)]
		u.sim++
		u.plant.raise(u.now(), e.source, fmt.Sprintf("%s (%d)", e.msg, u.sim), e.prio)
	}
	if u.calm.Clicked(gtx) {
		for _, a := range u.plant.alarms {
			if a.Active {
				u.plant.clear(a.Source)
				break
			}
		}
	}
	if u.plant.changed {
		u.list.Set(u.plant.alarms) // the list keeps its own copy
		u.plant.changed = false
	}
	th := u.th
	return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return fish.Row(gtx, layout.Middle, fish.S4,
					u.light,
					fish.SecondaryButton(th, &u.raise, "Raise an alarm").Layout,
					fish.OutlineButton(th, &u.calm, "Clear the oldest").Layout,
				)
			}),
			layout.Rigid(fish.Gap(fish.S4)),
			layout.Flexed(1, controls.AlarmListOf(th, &u.list).Layout),
		)
	})
}

// light sums up the alarms: red and blinking while any is
// unacknowledged.
func (u *ui) light(gtx layout.Context) layout.Dimensions {
	n := u.plant.unacknowledged()
	s, label := controls.Normal, "No alarms to acknowledge"
	if n > 0 {
		s, label = controls.Fault, fmt.Sprintf("%d to acknowledge", n)
	}
	return controls.IndicatorOf(u.th, s, label).Layout(gtx)
}
