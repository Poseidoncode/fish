// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/Poseidoncode/loaves/io/key"

	"github.com/Poseidoncode/fish/examples/cookbook/internal/cooktest"
	"github.com/Poseidoncode/fish/fish"
)

func TestNavigation(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th)
	win := cooktest.New(1000, 700)
	win.Frame(th, u.Layout)

	win.Save(t, "navigation")
	u.rows[2].Click()
	win.Frames(2, th, u.Layout)
	if r := u.nav.Current(); r.Name != routeDetail || r.Arg != 2 {
		t.Fatalf("a click on the third row opened %+v", r)
	}
	u.back.Click()
	win.Frames(2, th, u.Layout)
	if r := u.nav.Current(); r.Name != routeList {
		t.Fatalf("Back left %+v", r)
	}

	// Alt+Left goes back too.
	u.rows[0].Click()
	win.Frames(2, th, u.Layout)
	win.Router.Queue(key.Event{Name: key.NameLeftArrow, Modifiers: key.ModAlt, State: key.Press})
	win.Frames(2, th, u.Layout)
	if r := u.nav.Current(); r.Name != routeList {
		t.Errorf("Alt+Left left %+v", r)
	}

	// The other destination keeps the stack of the first.
	u.rows[5].Click()
	win.Frames(2, th, u.Layout)
	u.tabs.Selected = pageSettings
	win.Frames(2, th, u.Layout)
	u.tabs.Selected = pageProjects
	win.Frames(2, th, u.Layout)
	if r := u.nav.Current(); r.Name != routeDetail || r.Arg != 5 {
		t.Errorf("coming back to Projects showed %+v", r)
	}
}

// The scaffold fits phones as well as desktops.
func TestNavigationNarrow(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th)
	win := cooktest.New(380, 700)
	win.Frames(2, th, u.Layout)
	u.rows[1].Click()
	win.Frames(2, th, u.Layout)
	if r := u.nav.Current(); r.Name != routeDetail {
		t.Fatalf("a click on a row in a narrow window opened %+v", r)
	}
}
