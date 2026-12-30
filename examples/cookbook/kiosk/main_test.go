// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"
	"time"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// TestPanel works the thermostat with a finger on a 800×480 panel, a
// common size for embedded touch screens.
func TestPanel(t *testing.T) {
	th := fish.NewTheme(fish.WithDark(true), fish.WithSystemFonts(false))
	th.Density = fish.Touch
	now := time.Date(2027, 1, 4, 7, 30, 0, 0, time.UTC)
	p := newPanel(th, func() time.Time { return now })
	w := fishtest.New(t, p.Layout, fishtest.Theme(th), fishtest.Size(800, 480))

	w.WaitFor("21.0 °C")
	w.WaitFor("07:30")
	w.Find("Warmer").Tap()
	w.Find("Warmer").Tap()
	w.WaitFor("22.0 °C")
	w.Find("Cooler").Tap()
	w.WaitFor("21.5 °C")
	w.Find("Away").Tap()
	if p.modes.Selected != 1 {
		t.Errorf("mode %d, want Away", p.modes.Selected)
	}
	w.Find("Heating").Tap()
	if p.heating.Value {
		t.Error("a tap didn't turn heating off")
	}
	for _, name := range []string{"Cooler", "Warmer", "Home", "Eco", "Heating"} {
		if h := w.Find(name).Bounds().Dy(); h < int(fish.TouchTarget)-1 {
			t.Errorf("%s is %d px high, under the %v dp touch target", name, h, fish.TouchTarget)
		}
	}
	now = now.Add(time.Minute)
	w.Frame()
	w.WaitFor("07:31")
}
