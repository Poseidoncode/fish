// SPDX-License-Identifier: Apache-2.0

package richedit_test

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Poseidoncode/fish/richedit"
)

// Text acceptance: what a user expects of an editor in any script. Each
// case is a string a user perceives as one character, which Backspace,
// Delete and the arrow keys must treat as one, as Qt and the system's own
// editors do. fish.TextField is held to the same table.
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

func TestBackspaceRemovesOneCharacter(t *testing.T) {
	for _, c := range oneCharacter {
		t.Run(c.name, func(t *testing.T) {
			var ed richedit.Editor
			ed.SetText("a" + c.char)
			w := open(t, &ed)
			w.Find("Notes").Click()
			w.Press("Short+End")
			w.Press("Backspace")
			if got := ed.Text(); got != "a" {
				t.Errorf("after Backspace: %q, want %q", got, "a")
			}
		})
	}
}

func TestDeleteRemovesOneCharacter(t *testing.T) {
	for _, c := range oneCharacter {
		t.Run(c.name, func(t *testing.T) {
			var ed richedit.Editor
			ed.SetText(c.char + "z")
			w := open(t, &ed)
			w.Find("Notes").Click()
			w.Press("Short+Home")
			w.Press("Delete")
			if got := ed.Text(); got != "z" {
				t.Errorf("after Delete: %q, want %q", got, "z")
			}
		})
	}
}

func TestArrowsMoveOverOneCharacter(t *testing.T) {
	for _, c := range oneCharacter {
		t.Run(c.name, func(t *testing.T) {
			var ed richedit.Editor
			ed.SetText("a" + c.char + "z")
			w := open(t, &ed)
			w.Find("Notes").Click()
			w.Press("Short+Home")
			w.Press("Right")
			w.Press("Right")
			w.Type("|") // between the character and z
			if got, want := ed.Text(), "a"+c.char+"|z"; got != want {
				t.Errorf("Right, Right, type: %q, want %q", got, want)
			}
			w.Press("Left")
			w.Press("Left")
			w.Type("|") // between a and the character
			if got, want := ed.Text(), "a|"+c.char+"|z"; got != want {
				t.Errorf("then Left, Left, type: %q, want %q", got, want)
			}
		})
	}
}

// Backspace and the arrows cross a line break as one step.
func TestParagraphBreakIsOneStep(t *testing.T) {
	var ed richedit.Editor
	ed.SetText("🇹🇼\n👍🏽")
	w := open(t, &ed)
	w.Find("Notes").Click()
	w.Press("Short+End")
	w.Press("Left") // before 👍🏽
	w.Press("Left") // before the break
	w.Type("|")
	if got, want := ed.Text(), "🇹🇼|\n👍🏽"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Chinese and Latin text in one line: the caret moves one Chinese
// character or one Latin letter per press.
func TestMixedCJKAndLatin(t *testing.T) {
	var ed richedit.Editor
	ed.SetText("abc中文def")
	w := open(t, &ed)
	w.Find("Notes").Click()
	w.Press("Short+Home")
	for range 4 {
		w.Press("Right")
	}
	w.Type("|")
	if got, want := ed.Text(), "abc中|文def"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	w.Press("Short+End")
	for range 3 {
		w.Press("Backspace")
	}
	if got, want := ed.Text(), "abc中|文"; got != want {
		t.Errorf("after three Backspaces: %q, want %q", got, want)
	}
}

// Text in both directions in one paragraph is stored and edited in the
// order it was typed.
func TestBidiEditsInTypedOrder(t *testing.T) {
	var ed richedit.Editor
	w := open(t, &ed)
	w.Find("Notes").Click()
	w.Type("abc שלום مرحبا def")
	if got, want := ed.Text(), "abc שלום مرحبا def"; got != want {
		t.Fatalf("typed: %q, want %q", got, want)
	}
	// Remove "def", the space, and the Arabic word with one Backspace per
	// letter.
	for range utf8.RuneCountInString(" def مرحبا") - 1 {
		w.Press("Backspace")
	}
	if got, want := ed.Text(), "abc שלום "; got != want {
		t.Errorf("after Backspaces: %q, want %q", got, want)
	}
	w.Press("Short+Z")
	w.Press("Short+Z")
	if ed.Text() == "abc שלום " {
		t.Error("undo changed nothing")
	}
}

// A long document stays usable: opening it, jumping to either end and
// typing there. The limits are loose, for slow machines and race
// detectors; they catch work that grows with the whole document on each
// key, not a slow frame.
func TestLargeDocument(t *testing.T) {
	if testing.Short() {
		t.Skip("large document")
	}
	var sb strings.Builder
	for i := range 100_000 {
		fmt.Fprintf(&sb, "Line %d: the quick brown fox 狐狸跳過了懶狗。\n\n", i)
	}
	var ed richedit.Editor
	ed.SetMarkdown(sb.String())

	t0 := time.Now()
	w := open(t, &ed)
	if d := time.Since(t0); d > 30*time.Second {
		t.Errorf("first frame of 100,000 paragraphs took %v", d)
	}
	w.Find("Notes").Click()

	for _, jump := range []string{"Short+End", "Short+Home"} {
		w.Press(jump)
		t0 = time.Now()
		for range 20 {
			w.Type("x")
		}
		if per := time.Since(t0) / 20; per > 250*time.Millisecond {
			t.Errorf("after %s, typing took %v per character", jump, per)
		}
	}
}
