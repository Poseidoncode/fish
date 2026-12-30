// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

func TestNotes(t *testing.T) {
	th := fish.NewTheme(fish.WithSystemFonts(false))
	u := newUI(th, func() {})
	w := fishtest.New(t, u.Layout, fishtest.Theme(th), fishtest.Size(1000, 680))
	w.WaitFor("Shift notes")
	// Open another note from the tree table, edit it, and come back.
	w.Find("Maintenance").Click()
	if !strings.HasPrefix(u.editor.Markdown(), "# Maintenance") {
		t.Fatalf("editor shows %q", u.editor.Markdown())
	}
	w.Find("Note").Click()
	w.Press("Short+End")
	w.Press("Enter")
	w.Type("Order new belts")
	w.Find("Shift notes").Click()
	w.Find("Maintenance").Click()
	if !strings.HasSuffix(u.editor.Markdown(), "3. Test the alarms\n4. Order new belts") {
		t.Errorf("the edit wasn't kept: %q", u.editor.Markdown())
	}
	// The print preview, and back.
	w.Find("Print…").Click()
	w.WaitFor("Page 1 of 1")
	w.Find("Back").Click()
	w.WaitFor("Notebook")
}
