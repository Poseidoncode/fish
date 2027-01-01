// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/widget"
)

// holdAt keeps a finger on p until the press is taken for a hold.
func holdAt(w *fishtest.Window, p image.Point) {
	finger := pointer.Event{Source: pointer.Touch, PointerID: 1, Position: f32.Pt(float32(p.X), float32(p.Y))}
	finger.Kind = pointer.Press
	w.Router().Queue(finger)
	w.Frame()
	w.Advance(600 * time.Millisecond)
	finger.Kind = pointer.Release
	w.Router().Queue(finger)
	w.Frame()
	w.Frame()
}

// shows reports whether something of that name is on screen now, where
// Find would wait for it.
func shows(w *fishtest.Window, label string) bool {
	for _, n := range w.Router().AppendSemantics(nil) {
		if n.Desc.Label == label {
			return true
		}
	}
	return false
}

// editorAt returns the middle of the i'th text field from the top. Its
// label has the same name as the field.
func editorAt(t *testing.T, w *fishtest.Window, i int) image.Point {
	t.Helper()
	for _, n := range w.Router().AppendSemantics(nil) {
		if n.Desc.Class != semantic.Editor {
			continue
		}
		if i == 0 {
			b := n.Desc.Bounds
			return b.Min.Add(b.Max).Div(2)
		}
		i--
	}
	t.Fatal("no such editor")
	return image.Point{}
}

func TestHoldInATextField(t *testing.T) {
	var field fish.Field
	var password fish.Field
	password.Editor.Mask = '•'
	th := fish.NewTheme(fish.WithSystemFonts(false))
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		return th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(40).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Column(gtx, 80,
					fish.FormField(th, &field, "Name", "").Layout,
					fish.FormField(th, &password, "Password", "").Layout,
				)
			})
		})
	}, fishtest.Theme(th), fishtest.Size(400, 400))
	field.Editor.SetText("alpha")
	password.Editor.SetText("secret word")
	w.Frame()

	has := func(label string) bool { return shows(w, label) }
	if has("Copy") {
		t.Fatal("a bar with nothing held")
	}
	holdAt(w, editorAt(t, w, 0))
	if got := field.Editor.SelectedText(); got != "alpha" {
		t.Fatalf("held on the field: selected %q, want alpha", got)
	}
	for _, label := range []string{"Cut", "Copy", "Paste", "Select all"} {
		if !has(label) {
			t.Errorf("the bar has no %q", label)
		}
	}
	// The handle of the end hangs below the caret, to its right; a finger
	// there drags that end back.
	carets := &field.Editor
	origin := editorAt(t, w, 0)
	for _, n := range w.Router().AppendSemantics(nil) {
		if n.Desc.Class == semantic.Editor {
			origin = n.Desc.Bounds.Min
			break
		}
	}
	end, to := carets.CaretBounds(5).Add(origin), carets.CaretBounds(2).Add(origin)
	grip := f32.Pt(float32(end.Max.X+9), float32(end.Max.Y+9))
	for _, e := range []pointer.Event{
		{Kind: pointer.Press, Position: grip},
		{Kind: pointer.Move, Position: grip.Add(f32.Pt(float32(to.Min.X-end.Min.X), 0))},
		{Kind: pointer.Release, Position: grip.Add(f32.Pt(float32(to.Min.X-end.Min.X), 0))},
	} {
		e.Source, e.PointerID = pointer.Touch, 1
		w.Router().Queue(e)
		w.Frame()
	}
	w.Frame()
	if got := field.Editor.SelectedText(); got != "al" {
		t.Fatalf("the end dragged back: selected %q, want al", got)
	}
	inside := func(when string) {
		t.Helper()
		for _, n := range w.Router().AppendSemantics(nil) {
			if n.Desc.Class == semantic.Button && (n.Desc.Bounds.Min.X < 0 || n.Desc.Bounds.Max.X > 400) {
				t.Errorf("%s: button %q at %v is outside the window", when, n.Desc.Label, n.Desc.Bounds)
			}
		}
	}
	inside("after a handle was dragged")
	w.Find("Select all").Tap()
	inside("after Select all")
	w.Find("Cut").Tap()
	if got := field.Editor.Text(); got != "" {
		t.Errorf("after Cut: %q", got)
	}
	if got := w.Clipboard(); got != "alpha" {
		t.Errorf("Cut put %q on the clipboard", got)
	}

	// A password gives nothing away: no word ends, no copy, no cut.
	holdAt(w, editorAt(t, w, 1))
	if got := password.Editor.SelectedText(); got != "secret word" {
		t.Errorf("held on the password: selected %q", got)
	}
	if has("Copy") || has("Cut") {
		t.Error("a password offers Copy or Cut")
	}
	if !has("Paste") {
		t.Error("a password offers no Paste")
	}
}

func TestHoldOnSelectableText(t *testing.T) {
	var s widget.Selectable
	th := fish.NewTheme(fish.WithSystemFonts(false))
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		return th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(60).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				l := fish.Text(th, fish.Body, "alpha beta")
				l.Selectable = &s
				return l.Layout(gtx)
			})
		})
	}, fishtest.Theme(th), fishtest.Size(400, 300))
	holdAt(w, image.Pt(70, 70))
	if got := s.SelectedText(); got != "alpha" {
		t.Fatalf("held on the text: selected %q, want alpha", got)
	}
	if shows(w, "Cut") || shows(w, "Paste") {
		t.Error("text that can't be edited offers Cut or Paste")
	}
	w.Find("Copy").Tap()
	if got := w.Clipboard(); got != "alpha" {
		t.Errorf("Copy put %q on the clipboard", got)
	}
}
