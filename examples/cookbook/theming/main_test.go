// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/Poseidoncode/loaves/io/key"

	"github.com/Poseidoncode/fish/examples/cookbook/internal/cooktest"
	"github.com/Poseidoncode/fish/fish"
)

func TestTheming(t *testing.T) {
	th := newTheme()
	u := newUI(th)
	win := cooktest.New(720, 720)
	win.Frames(2, th, u.Layout)
	primary := th.Scheme.Primary.Base

	// The dark mode switch is the first control: Tab to it and press
	// Space, as a keyboard user would.
	win.Router.MoveFocus(key.FocusForward)
	win.Frame(th, u.Layout)
	win.Press(key.NameSpace)
	win.Frames(2, th, u.Layout)
	if !th.Dark() {
		t.Fatal("the dark mode switch did not darken the theme")
	}

	// Picking another accent changes the primary color; the chips stay a
	// single choice.
	other := (u.accent + 1) % len(u.accents)
	for i := 0; i < 12 && u.accent != other; i++ {
		win.Router.MoveFocus(key.FocusForward)
		win.Frame(th, u.Layout)
		win.Press(key.NameSpace)
		win.Frames(2, th, u.Layout)
	}
	if u.accent != other || th.Scheme.Primary.Base == primary {
		t.Fatalf("accent %d picked, theme primary %v", u.accent, th.Scheme.Primary.Base)
	}
	n := 0
	for i := range u.accents {
		if u.accents[i].Value {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d accent chips are on", n)
	}

	win.Save(t, "theming")
	// Override restyles only the danger zone.
	before := th.Scheme.Primary.Base
	win.Frame(th, u.Layout)
	if th.Scheme.Primary.Base != before {
		t.Error("the danger zone's colors leaked into the theme")
	}
}

func TestEditorTheme(t *testing.T) {
	th := newTheme()
	if th.Radius.Md != 12 || th.Dark() {
		t.Errorf("newTheme is not the editor's theme: radius %v, dark %v", th.Radius.Md, th.Dark())
	}
	if base := fish.NewTheme(); th.Type[fish.Body].Size <= base.Type[fish.Body].Size {
		t.Error("the type scale was not applied")
	}
}
