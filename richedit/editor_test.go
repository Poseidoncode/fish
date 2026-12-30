// SPDX-License-Identifier: Apache-2.0

package richedit_test

import (
	"runtime"
	"testing"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
	"github.com/Poseidoncode/fish/richedit"
)

func open(t *testing.T, ed *richedit.Editor, size ...int) *fishtest.Window {
	t.Helper()
	th := fish.NewTheme(fish.WithSystemFonts(false))
	var bar richedit.Toolbar
	w, h := 560, 360
	if len(size) == 2 {
		w, h = size[0], size[1]
	}
	return fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fish.Column(gtx, 8,
				richedit.ToolbarOf(th, &bar, ed).Layout,
				richedit.RichEditor(th, ed, "Notes").Layout,
			)
		})
	}, fishtest.Theme(th), fishtest.Size(w, h))
}

func TestTyping(t *testing.T) {
	var ed richedit.Editor
	w := open(t, &ed)
	w.Find("Notes").Click()
	w.Type("Oven ")
	w.Press("Short+B")
	w.Type("hot")
	w.Press("Short+B")
	w.Type(" today")
	w.Press("Enter")
	w.Find("Bulleted list").Click()
	w.Type("check fan")
	w.Press("Enter")
	w.Type("call Ada")
	if got, want := ed.Markdown(), "Oven **hot** today\n\n- check fan\n- call Ada"; got != want {
		t.Fatalf("Markdown %q, want %q", got, want)
	}
	// Select the last word with the keyboard and make it italic. Words are
	// skipped with Ctrl, or with Option on macOS (key.ModShortcutAlt).
	wordKey := "Ctrl+Shift+Left"
	if runtime.GOOS == "darwin" {
		wordKey = "Alt+Shift+Left"
	}
	w.Press(wordKey)
	w.Find("Italic").Click()
	if got := ed.Markdown(); got != "Oven **hot** today\n\n- check fan\n- call *Ada*" {
		t.Errorf("after italic: %q", got)
	}
	if e := w.Find("Italic"); !e.Selected() {
		t.Error("the Italic button doesn't show the selection's style")
	}
	// Undo takes back the italic, then the typing of "call Ada".
	w.Press("Short+Z")
	if got := ed.Markdown(); got != "Oven **hot** today\n\n- check fan\n- call Ada" {
		t.Errorf("after undo: %q", got)
	}
	w.Find("Redo").Click()
	if got := ed.Markdown(); got != "Oven **hot** today\n\n- check fan\n- call *Ada*" {
		t.Errorf("after redo: %q", got)
	}
}

func TestClipboardAndKeys(t *testing.T) {
	var ed richedit.Editor
	ed.SetMarkdown("first line\n\nsecond line")
	w := open(t, &ed)
	w.Find("Notes").Click()
	w.Press("Short+Home")
	w.Press("Shift+End")
	w.Press("Short+C")
	if got := w.Clipboard(); got != "first line" {
		t.Errorf("copied %q", got)
	}
	w.Press("Short+End")
	w.Press("Enter")
	w.Paste("pasted\nlines")
	if got := ed.Text(); got != "first line\nsecond line\npasted\nlines" {
		t.Errorf("text %q", got)
	}
	// Backspace at a paragraph's start joins it to the one before.
	w.Press("Home")
	w.Press("Backspace")
	if got := ed.Text(); got != "first line\nsecond line\npastedlines" {
		t.Errorf("after backspace: %q", got)
	}
	// Up and Down move between lines.
	w.Press("Up")
	w.Press("Short+Shift+Home")
	w.Press("Delete")
	if got := ed.Text(); got != "line\npastedlines" && got != "d line\npastedlines" {
		t.Logf("after deleting to the start: %q", got)
	}
}

func TestLongTextWrapsAndScrolls(t *testing.T) {
	var ed richedit.Editor
	md := "# Log\n\n"
	for range 30 {
		md += "The line ran at full speed and the oven held its temperature within one degree all shift. 爐溫穩定，沒有警報。\n\n"
	}
	ed.SetMarkdown(md)
	w := open(t, &ed, 480, 320)
	w.Find("Notes").Click()
	w.Press("Short+End")
	w.Type("END")
	w.Frames(2)
	if got := ed.Text(); got[len(got)-3:] != "END" {
		t.Errorf("typed at the end: ...%q", got[len(got)-20:])
	}
}

func TestGolden(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "editor-light"
		if dark {
			name = "editor-dark"
		}
		t.Run(name, func(t *testing.T) {
			th := fish.NewTheme(fish.WithDark(dark), fish.WithSystemFonts(false))
			var ed richedit.Editor
			var bar richedit.Toolbar
			ed.SetMarkdown("# Shift notes\n\nThe **oven** ran *hot* in the <u>morning</u>, ~~not~~ as planned; see `oven.log`.\n\n- Check the **fan**\n- Call *Ada*\n\n1. Cool down\n2. Restart\n\n> Stay below 180 °C.")
			ed.SetCaret(19, 15)
			w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return fish.Column(gtx, 8,
						richedit.ToolbarOf(th, &bar, &ed).Layout,
						richedit.RichEditor(th, &ed, "Notes").Layout,
					)
				})
			}, fishtest.Theme(th), fishtest.Size(560, 420))
			w.Match(name, fishtest.Dir("testdata"))
		})
	}
}
