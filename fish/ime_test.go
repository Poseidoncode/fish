// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/widget"
)

// imeField is one kind of text input checked by the input method tests.
type imeField struct {
	name   string
	editor func() *widget.Editor
	layout func(th *Theme) layout.Widget
}

func imeFields() []imeField {
	var (
		single, multi widget.Editor
		search        Search
		auto          Autocomplete
		field         Field
	)
	single.SingleLine = true
	return []imeField{
		{"TextField", func() *widget.Editor { return &single }, func(th *Theme) layout.Widget {
			return TextField(th, &single, "Name", "").Layout
		}},
		{"TextField multi-line", func() *widget.Editor { return &multi }, func(th *Theme) layout.Widget {
			return TextField(th, &multi, "Notes", "").Layout
		}},
		{"SearchBar", func() *widget.Editor { return &search.Editor }, func(th *Theme) layout.Widget {
			return SearchBar(th, &search, "Search", "你好", "你們", "日本", "한국").Layout
		}},
		{"AutocompleteField", func() *widget.Editor { return &auto.Editor }, func(th *Theme) layout.Widget {
			return AutocompleteField(th, &auto, "City", "", "臺北", "臺中", "東京").Layout
		}},
		{"FormField", func() *widget.Editor { return &field.Editor }, func(th *Theme) layout.Widget {
			return FormField(th, &field, "Name", "").Layout
		}},
	}
}

// at lays w out at offset off, inside a Boundary and a theme override,
// as a field in a real window usually is.
func at(th *Theme, b *Boundary, off image.Point, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		defer op.Offset(off).Push(gtx.Ops).Pop()
		gtx.Constraints = layout.Constraints{Max: image.Pt(400, 300)}
		return b.Layout(gtx, th, func(gtx layout.Context) layout.Dimensions {
			return th.Override(gtx, w, Dense())
		})
	}
}

// TestIMEComposition plays the events an input method sends while the
// user types 你好 with Zhuyin: composing text that is replaced, a
// Backspace inside the composition, and the final commit. It checks the
// text and that the caret and the composing text are reported where the
// field is on screen, which is where the input method puts its candidate
// window.
func TestIMEComposition(t *testing.T) {
	for _, f := range imeFields() {
		t.Run(f.name, func(t *testing.T) {
			h := newHarness(false)
			var b Boundary
			off := image.Pt(120, 200)
			w := at(h.th, &b, off, f.layout(h.th))
			e := f.editor()
			h.frame(w)
			h.router.Source().Execute(key.FocusCmd{Tag: e})
			h.frame(w)
			if !h.router.Source().Focused(e) {
				t.Fatal("the editor did not take focus")
			}
			steps := []struct {
				edit key.EditEvent
				comp key.Range
				want string
			}{
				{key.EditEvent{Range: key.Range{Start: 0, End: 0}, Text: "ㄋ"}, key.Range{Start: 0, End: 1}, "ㄋ"},
				{key.EditEvent{Range: key.Range{Start: 1, End: 1}, Text: "ㄧ"}, key.Range{Start: 0, End: 2}, "ㄋㄧ"},
				{key.EditEvent{Range: key.Range{Start: 1, End: 2}, Text: ""}, key.Range{Start: 0, End: 1}, "ㄋ"}, // Backspace
				{key.EditEvent{Range: key.Range{Start: 1, End: 1}, Text: "ㄧˇ"}, key.Range{Start: 0, End: 3}, "ㄋㄧˇ"},
				{key.EditEvent{Range: key.Range{Start: 0, End: 3}, Text: "你"}, key.Range{Start: -1, End: -1}, "你"}, // pick
				{key.EditEvent{Range: key.Range{Start: 1, End: 1}, Text: "ㄏㄠˇ"}, key.Range{Start: 1, End: 4}, "你ㄏㄠˇ"},
				{key.EditEvent{Range: key.Range{Start: 1, End: 4}, Text: "好"}, key.Range{Start: -1, End: -1}, "你好"},
			}
			for i, s := range steps {
				h.router.Queue(s.edit, key.CompositionEvent(s.comp))
				h.frame(w)
				h.frame(w)
				if got := e.Text(); got != s.want {
					t.Fatalf("step %d: text %q, want %q", i, got, s.want)
				}
				st := h.router.EditorState()
				caret := st.Selection.Transform.Transform(st.Selection.Caret.Pos)
				field := image.Rectangle{Min: off, Max: off.Add(image.Pt(400, 300))}
				if !image.Pt(int(caret.X), int(caret.Y)).In(field) {
					t.Errorf("step %d: caret at %v, outside the field at %v", i, caret, field)
				}
				if s.comp.Start >= 0 {
					cb := st.Selection.CompositionBounds
					if cb.Empty() {
						t.Errorf("step %d: no composition bounds while composing", i)
						continue
					}
					min := st.Selection.Transform.Transform(f32.Pt(float32(cb.Min.X), float32(cb.Min.Y)))
					if !image.Pt(int(min.X), int(min.Y)).In(field) {
						t.Errorf("step %d: composing text at %v, outside the field at %v", i, min, field)
					}
				}
			}
		})
	}
}

// TestIMEFocusLossWhileComposing moves the focus away in the middle of a
// composition, as a click elsewhere or Tab does, and checks that the
// composing text stays as typed and the field still works afterwards.
func TestIMEFocusLossWhileComposing(t *testing.T) {
	for _, f := range imeFields() {
		t.Run(f.name, func(t *testing.T) {
			h := newHarness(false)
			var b Boundary
			var other widget.Editor
			field := at(h.th, &b, image.Pt(10, 10), f.layout(h.th))
			w := func(gtx layout.Context) layout.Dimensions {
				field(gtx)
				defer op.Offset(image.Pt(10, 400)).Push(gtx.Ops).Pop()
				return TextField(h.th, &other, "Other", "").Layout(gtx)
			}
			e := f.editor()
			h.frame(w)
			h.router.Source().Execute(key.FocusCmd{Tag: e})
			h.frame(w)
			h.router.Queue(key.EditEvent{Range: key.Range{}, Text: "にほ"}, key.CompositionEvent{Start: 0, End: 2})
			h.frame(w)
			h.router.Source().Execute(key.FocusCmd{Tag: &other})
			h.frame(w)
			h.frame(w)
			if got := e.Text(); got != "にほ" {
				t.Fatalf("text after focus loss: %q", got)
			}
			// Back to the field: a new composition starts cleanly.
			h.router.Source().Execute(key.FocusCmd{Tag: e})
			h.frame(w)
			end := len([]rune(e.Text()))
			h.router.Queue(key.EditEvent{Range: key.Range{Start: end, End: end}, Text: "ん"})
			h.frame(w)
			if got := e.Text(); got != "にほん" {
				t.Errorf("text after typing again: %q", got)
			}
		})
	}
}

// TestIMEHangul composes a Korean syllable, where each key changes the
// last character instead of adding one.
func TestIMEHangul(t *testing.T) {
	h := newHarness(false)
	var e widget.Editor
	e.SingleLine = true
	w := func(gtx layout.Context) layout.Dimensions { return TextField(h.th, &e, "", "").Layout(gtx) }
	h.frame(w)
	h.router.Source().Execute(key.FocusCmd{Tag: &e})
	h.frame(w)
	for _, s := range []struct {
		edit key.EditEvent
		want string
	}{
		{key.EditEvent{Range: key.Range{Start: 0, End: 0}, Text: "ㅎ"}, "ㅎ"},
		{key.EditEvent{Range: key.Range{Start: 0, End: 1}, Text: "하"}, "하"},
		{key.EditEvent{Range: key.Range{Start: 0, End: 1}, Text: "한"}, "한"},
		{key.EditEvent{Range: key.Range{Start: 1, End: 1}, Text: "ㄱ"}, "한ㄱ"},
		{key.EditEvent{Range: key.Range{Start: 1, End: 2}, Text: "글"}, "한글"},
	} {
		h.router.Queue(s.edit)
		h.frame(w)
		if got := e.Text(); got != s.want {
			t.Fatalf("text %q, want %q", got, s.want)
		}
	}
}
