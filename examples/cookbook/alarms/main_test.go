// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"

	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/examples/cookbook/internal/cooktest"
	"github.com/Poseidoncode/fish/fish"
)

func TestPlant(t *testing.T) {
	var p plant
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	p.raise(now, "TT-101", "hot", controls.High)
	p.raise(now, "PT-204", "low", controls.Low)
	p.clear("TT-101")
	if len(p.alarms) != 2 {
		t.Fatal("a cleared alarm vanished before it was acknowledged")
	}
	p.acknowledge([]uint64{1})
	if len(p.alarms) != 1 || p.alarms[0].Source != "PT-204" {
		t.Fatalf("cleared and acknowledged alarm kept: %+v", p.alarms)
	}
	p.acknowledge([]uint64{2})
	if len(p.alarms) != 1 || !p.alarms[0].Acked {
		t.Fatalf("an active acknowledged alarm should stay: %+v", p.alarms)
	}
	if p.unacknowledged() != 0 {
		t.Error("count of unacknowledged alarms is wrong")
	}
}

func TestAlarmsAcknowledge(t *testing.T) {
	th := fish.NewTheme()
	clock := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	u := newUI(th, func() time.Time { return clock })
	win := cooktest.New(1000, 640)
	win.Frames(2, th, u.Layout)
	if got := u.list.Shown(); got != 3 {
		t.Fatalf("list shows %d alarms, want 3", got)
	}
	// Click the first row of the list, whose rows start somewhere below
	// the toolbar, the filter buttons and the header.
	for y := float32(120); y < 300; y += 10 {
		pos := f32.Pt(500, y)
		win.Router.Queue(
			pointer.Event{Kind: pointer.Press, Position: pos, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary},
			pointer.Event{Kind: pointer.Release, Position: pos, Source: pointer.Mouse},
		)
		win.Frame(th, u.Layout)
		if _, ok := u.list.Selected(); ok {
			break
		}
	}
	sel, ok := u.list.Selected()
	if !ok {
		t.Fatal("clicking the list selected no alarm")
	}
	// Tab through the buttons and press Enter on each until something is
	// acknowledged. The toolbar's buttons come first and raise or clear
	// alarms; then come the filters, Acknowledge and Acknowledge all.
	acked := func() bool {
		for _, a := range u.plant.alarms {
			if a.Acked {
				return true
			}
		}
		return false
	}
	for i := 0; i < 12 && !acked(); i++ {
		win.Router.MoveFocus(key.FocusForward)
		win.Frame(th, u.Layout)
		win.Press(key.NameReturn)
		win.Frames(2, th, u.Layout)

	}
	if !acked() {
		t.Fatal("no acknowledgement reached the program")
	}
	for _, a := range u.plant.alarms {
		if a.ID == sel.ID && !a.Acked {
			t.Errorf("the selected alarm %q is not acknowledged", a.Source)
		}
	}
	win.Save(t, "alarms")
	// Clearing an acknowledged alarm removes it.
	u.plant.clear(sel.Source)
	win.Frames(2, th, u.Layout)
	for _, a := range u.list.Alarms() {
		if a.ID == sel.ID {
			t.Errorf("alarm %q is still listed after it was cleared and acknowledged", a.Source)
		}
	}
	// A new alarm shows up and turns the light on.
	u.raise.Click()
	win.Frames(2, th, u.Layout)
	if u.plant.unacknowledged() == 0 {
		t.Error("the new alarm is not counted")
	}
}
