// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

func TestSave(t *testing.T) {
	th := fish.NewTheme()
	s := NewSettings(th)
	w := fishtest.New(t, s.update, fishtest.Theme(th), fishtest.Size(720, 860))
	w.WaitFor("All changes saved")
	w.Find("Display name").SetText("Ada")
	w.Find("Save").Click()
	w.WaitFor("Saved Ada")
	w.Find("Revert").Click()
	w.WaitFor("Reverted")
	if got := s.displayName.Editor.Text(); got != "" {
		t.Errorf("display name %q after Revert", got)
	}
}
