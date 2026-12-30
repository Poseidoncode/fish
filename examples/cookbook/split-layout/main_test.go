// SPDX-License-Identifier: Apache-2.0

package main

import (
	"path/filepath"
	"testing"

	"github.com/Poseidoncode/loaves/io/key"

	"github.com/Poseidoncode/fish/examples/cookbook/internal/cooktest"
	"github.com/Poseidoncode/fish/fish"
)

func TestSplitRemembers(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th, prefs{List: 0.3, Notes: 0.7})
	var saved []prefs
	u.save = func(p prefs) { saved = append(saved, p) }
	win := cooktest.New(1100, 720)
	win.Frames(2, th, u.Layout)

	// Tab to the divider, which takes the arrow keys once focused.
	for i := 0; i < 40 && u.outer.Ratio <= 0.3; i++ {
		win.Router.MoveFocus(key.FocusForward)
		win.Frame(th, u.Layout)
		win.Press(key.NameRightArrow)
		win.Frames(2, th, u.Layout)
	}
	if u.outer.Ratio <= 0.3 {
		t.Fatalf("Right did not widen the list: ratio %v", u.outer.Ratio)
	}
	win.Save(t, "split-layout")
	if len(saved) == 0 || saved[len(saved)-1].List != u.outer.Ratio {
		t.Fatalf("the new width was not saved: %v", saved)
	}
}

func TestSplitNarrow(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th, prefs{})
	win := cooktest.New(400, 720)
	win.Frames(2, th, u.Layout)
	u.rows[4].Click()
	win.Frames(2, th, u.Layout)
	if !u.detail || u.selected != 4 {
		t.Fatalf("a click on a row in a narrow window did not open it: detail %v, selected %d", u.detail, u.selected)
	}
	u.back.Click()
	win.Frames(2, th, u.Layout)
	if u.detail {
		t.Error("Back did not return to the list")
	}
}

func TestPrefsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "split.json")
	if p := loadPrefs(path); p.List == 0 {
		t.Fatal("no defaults without a file")
	}
	savePrefs(path, prefs{List: 0.4, Notes: 0.6})
	if p := loadPrefs(path); p != (prefs{List: 0.4, Notes: 0.6}) {
		t.Fatalf("read back %+v", p)
	}
}
