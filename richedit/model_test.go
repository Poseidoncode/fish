// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"strings"
	"testing"
)

const sample = `# Shift notes

The **oven** ran *hot* in the <u>morning</u>, ~~not~~ as planned; see ` + "`oven.log`" + `.

## Actions

- Check the **fan**
- Call *Ada* about ***both*** sensors

1. Cool down
2. Restart

> Stay below 180 °C.

Plain \*stars\*, # not a heading, 3. not a list, 爐溫正常。

\# Not a heading either`

func TestMarkdownRoundTrip(t *testing.T) {
	var e Editor
	e.SetMarkdown(sample)
	if got := e.Markdown(); got != sample {
		t.Errorf("Markdown read and written changed:\n%s\n----\n%s", sample, got)
	}
	want := []Block{Heading1, Paragraph, Heading2, Bullet, Bullet, Numbered, Numbered, Quote, Paragraph, Paragraph}
	if len(e.paras) != len(want) {
		t.Fatalf("%d paragraphs, want %d", len(e.paras), len(want))
	}
	for i, b := range want {
		if e.paras[i].block != b {
			t.Errorf("paragraph %d is %d, want %d", i, e.paras[i].block, b)
		}
	}
	p := e.paras[1]
	style := func(word string) Inline {
		i := strings.Index(string(p.text), word)
		return p.marks[len([]rune(string(p.text)[:i]))].inline()
	}
	for word, m := range map[string]Inline{"oven": Bold, "hot": Italic, "morning": Underline, "not": Strike, "oven.log": Code, "ran": 0} {
		if got := style(word); got != m {
			t.Errorf("%q has styles %b, want %b", word, got, m)
		}
	}
	if !strings.Contains(e.Text(), "Plain *stars*, # not a heading, 3. not a list") {
		t.Errorf("escaped text read wrong: %q", e.Text())
	}
}

func TestEdits(t *testing.T) {
	var e Editor
	e.SetText("hello world")
	e.SetCaret(5, 0)
	e.ToggleStyle(Bold)
	if e.Markdown() != "**hello** world" {
		t.Errorf("bold: %q", e.Markdown())
	}
	e.SetCaret(11, 11)
	e.Insert("!\nsecond")
	if e.Text() != "hello world!\nsecond" || e.Caret() != 19 {
		t.Errorf("insert: %q caret %d", e.Text(), e.Caret())
	}
	e.SetCaret(14, 14)
	e.SetBlock(Bullet)
	if e.Markdown() != "**hello** world!\n\n- second" {
		t.Errorf("block: %q", e.Markdown())
	}
	e.Undo()
	if e.Markdown() != "**hello** world!\n\nsecond" {
		t.Errorf("undo block: %q", e.Markdown())
	}
	e.Undo()
	if e.Text() != "hello world" {
		t.Errorf("undo insert: %q", e.Text())
	}
	e.Redo()
	if e.Text() != "hello world!\nsecond" {
		t.Errorf("redo: %q", e.Text())
	}
	// Deleting across paragraphs joins them.
	e.record("")
	e.replace(10, 14, "", 0)
	if e.Text() != "hello worlecond" {
		t.Errorf("join: %q", e.Text())
	}
	// Styles toggled with no selection apply to the next typed text.
	e.SetText("ab")
	e.SetCaret(1, 1)
	e.ToggleStyle(Italic)
	e.Insert("X")
	if e.Markdown() != "a*X*b" {
		t.Errorf("typing style: %q", e.Markdown())
	}
}

func TestEnter(t *testing.T) {
	var e Editor
	e.SetMarkdown("# Title")
	e.SetCaret(5, 5)
	e.enter()
	e.Insert("body")
	if e.Markdown() != "# Title\n\nbody" {
		t.Errorf("after a heading: %q", e.Markdown())
	}
	e.SetMarkdown("- one")
	e.SetCaret(5, 5)
	e.enter()
	e.Insert("two")
	e.enter()
	e.enter() // on the empty item: ends the list
	e.Insert("after")
	if e.Markdown() != "- one\n- two\n\nafter" {
		t.Errorf("list: %q", e.Markdown())
	}
}

// TestMarkdownEdgeCases covers two round trips the fuzzer found broken:
// empty paragraphs, and a style closed next to one that stays open.
func TestMarkdownEdgeCases(t *testing.T) {
	var e Editor
	e.SetText("a\n\nb\n")
	if e.Text() != "a\n\nb\n" {
		t.Fatalf("SetText gave %q", e.Text())
	}
	md := e.Markdown()
	var r Editor
	r.SetMarkdown(md)
	if r.Text() != e.Text() {
		t.Errorf("empty paragraphs: %q read back as %q (markdown %q)", e.Text(), r.Text(), md)
	}

	e.SetText("xyz")
	e.SetCaret(0, 2)
	e.ToggleStyle(Bold)
	e.SetCaret(0, 3)
	e.ToggleStyle(Italic)
	md = e.Markdown()
	r.SetMarkdown(md)
	for i, want := range []Inline{Bold | Italic, Bold | Italic, Italic} {
		if got := r.paras[0].marks[i].inline(); got != want {
			t.Errorf("rune %d: styles %b, want %b (markdown %q)", i, got, want, md)
		}
	}
}
