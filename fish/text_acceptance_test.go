// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// The same table as richedit's text acceptance tests: a character the
// user sees as one is one step for Backspace, Delete and the arrows.
var oneCharacter = []struct{ name, char string }{
	{"letter with combining accent", "e\u0301"},
	{"Hangul syllable from jamo", "\u1112\u1161\u11ab"},
	{"emoji with skin tone", "👍🏽"},
	{"family, joined by ZWJ", "👨\u200d👩\u200d👧"},
	{"flag, two regional indicators", "🇹🇼"},
	{"keycap", "1\ufe0f\u20e3"},
	{"emoji with variation selector", "❤\ufe0f"},
	{"CJK", "字"},
	{"Arabic letter with mark", "بَ"},
}

// field opens a TextField with text in it and the caret at the start.
func field(t *testing.T, text string) (*fishtest.Window, *widget.Editor) {
	t.Helper()
	th := fish.NewTheme(fish.WithSystemFonts(false))
	ed := &widget.Editor{SingleLine: true}
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		return fish.TextField(th, ed, "Name", "").Layout(gtx)
	}, fishtest.Theme(th), fishtest.Size(400, 120))
	w.MoveFocus(true) // Tab into the field; Find("Name") is its label
	w.Type(text)
	w.Press("Short+Home")
	return w, ed
}

func TestTextFieldOneCharacterPerStep(t *testing.T) {
	for _, c := range oneCharacter {
		t.Run(c.name, func(t *testing.T) {
			w, ed := field(t, "a"+c.char+"z")
			w.Press("Right")
			w.Press("Right")
			w.Type("|")
			if got, want := ed.Text(), "a"+c.char+"|z"; got != want {
				t.Errorf("Right, Right, type: %q, want %q", got, want)
			}
			w.Press("Backspace") // removes "|"
			w.Press("Backspace") // removes the character
			if got := ed.Text(); got != "az" {
				t.Errorf("then two Backspaces: %q, want %q", got, "az")
			}
			w.Press("Short+Home")
			w.Press("Right")
			w.Press("Delete")
			if got := ed.Text(); got != "a" {
				t.Errorf("then Right, Delete: %q, want %q", got, "a")
			}
		})
	}
}
