// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/Poseidoncode/fish/examples/cookbook/internal/cooktest"
	"github.com/Poseidoncode/fish/fish"
)

func TestFormValidation(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th)
	win := cooktest.New(560, 720)
	win.Frame(th, u.Layout)

	// An empty form is refused and the first field gets the focus.
	u.submit.Click()
	win.Frames(2, th, u.Layout)
	if len(u.sent) != 0 {
		t.Fatal("an empty form was sent")
	}
	if !win.Router.Source().Focused(&u.name.Editor) {
		t.Error("the first wrong field is not focused")
	}
	win.Save(t, "form-validation")
	if u.name.Error() == "" || u.email.Error() == "" {
		t.Error("required fields report no error")
	}

	// Typing fixes a field as you go.
	win.Focus(&u.email.Editor)
	win.Frame(th, u.Layout)
	u.email.Editor.SetText("ada@")
	win.Frame(th, u.Layout)
	if u.email.Error() == "" {
		t.Error("a half address is accepted")
	}

	// A good form is sent once, then cleared.
	u.name.Editor.SetText("Ada")
	u.email.Editor.SetText("ada@example.com")
	u.team.Editor.SetText("Analytics")
	u.terms.Value = true
	u.submit.Click()
	win.Frames(2, th, u.Layout)
	if len(u.sent) != 0 {
		t.Fatal("a team name with capitals was accepted")
	}
	u.team.Editor.SetText("analytics")
	u.submit.Click()
	win.Frames(2, th, u.Layout)
	if len(u.sent) != 1 || u.sent[0] != (signup{"Ada", "ada@example.com", "analytics"}) {
		t.Fatalf("sent %+v", u.sent)
	}
	if u.name.Editor.Text() != "" || u.terms.Value {
		t.Error("the form is not cleared after sending")
	}
}

func TestTermsRequired(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th)
	win := cooktest.New(560, 720)
	u.name.Editor.SetText("Ada")
	u.email.Editor.SetText("ada@example.com")
	u.submit.Click()
	win.Frames(2, th, u.Layout)
	if len(u.sent) != 0 || !u.termsErr {
		t.Fatal("the form was sent without accepting the terms")
	}
}
