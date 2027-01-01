// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
)

func TestLinkMarkdown(t *testing.T) {
	for _, md := range []string{
		"see [the manual](https://example.com/a?b=1) now",
		"[**bold** and *not*](https://example.com)",
		"**all [of](https://example.com/x) it**",
		"[one](https://a.example)[two](https://b.example)",
		`[a \[1\]](https://example.com/\(x\))`,
		"- [item](mailto:a@example.com)",
	} {
		var e Editor
		e.SetMarkdown(md)
		var r Editor
		r.SetMarkdown(e.Markdown())
		if r.Markdown() != e.Markdown() || r.Text() != e.Text() {
			t.Errorf("%q: %q then %q", md, e.Markdown(), r.Markdown())
		}
		if len(e.urls) == 0 {
			t.Errorf("%q: no link read", md)
		}
	}
	var e Editor
	e.SetMarkdown("see [the manual](https://example.com/a_(b)) now")
	if got := e.Text(); got != "see the manual now" {
		t.Fatalf("text %q", got)
	}
	e.SetCaret(6, 6)
	if got := e.LinkAt(); got != "https://example.com/a_(b)" {
		t.Errorf("LinkAt %q", got)
	}
	// Not links.
	for _, md := range []string{"[x] done", "[x](", "[x]()", "[](u)", "[a](b c)", "a[0](1", "`[a](b)`"} {
		e.SetMarkdown(md)
		if len(e.urls) != 0 {
			t.Errorf("%q read as a link to %q", md, e.urls[0])
		}
	}
}

func TestSetLink(t *testing.T) {
	var e Editor
	e.SetText("read the manual today")
	e.SetCaret(15, 5)
	e.SetLink(" https://example.com/the manual ")
	want := "read [the manual](https://example.com/the%20manual) today"
	if got := e.Markdown(); got != want {
		t.Fatalf("%q", got)
	}
	// The caret in the link changes or removes all of it.
	e.SetCaret(8, 8)
	e.SetLink("https://example.org")
	if got := e.Markdown(); got != "read [the manual](https://example.org) today" {
		t.Fatalf("%q", got)
	}
	e.SetLink("")
	if got := e.Markdown(); got != "read the manual today" {
		t.Fatalf("%q", got)
	}
	e.Undo()
	if got := e.Markdown(); got != "read [the manual](https://example.org) today" {
		t.Fatalf("after undo %q", got)
	}
	// Typing at a link's end is not part of it; inside it is.
	e.SetCaret(15, 15)
	e.Insert("!")
	e.SetCaret(8, 8)
	e.Insert("_")
	if got := e.Markdown(); got != "read [the_ manual](https://example.org)! today" {
		t.Fatalf("typed: %q", got)
	}
	// Without a selection or link, the address is inserted.
	e.SetText("see ")
	e.SetCaret(4, 4)
	e.SetLink("https://example.com")
	if got := e.Markdown(); got != "see [https://example.com](https://example.com)" {
		t.Fatalf("inserted: %q", got)
	}
}

func TestLinkHTML(t *testing.T) {
	var e Editor
	e.SetMarkdown("a [**b** c](https://example.com/?x=1&y=2) d [e](javascript:alert) f")
	got := e.htmlRange(0, e.Len())
	want := `<p>a <a href="https://example.com/?x=1&amp;y=2"><b>b</b> c</a> d e f</p>`
	if got != want {
		t.Errorf("%s", got)
	}
	var r Editor
	r.init()
	r.insertParas(r.parseHTML(`<p>go <a href="https://example.com"><i>there</i></a>, not <a href="file:///etc/passwd">here</a></p>`))
	if md := r.Markdown(); md != "go [*there*](https://example.com), not here" {
		t.Errorf("%q", md)
	}
}

func TestSafeURL(t *testing.T) {
	for u, want := range map[string]bool{
		"https://example.com": true, "HTTP://x": true, "mailto:a@b": true, "tel:1": true,
		"file:///etc/passwd": false, "javascript:alert(1)": false, "smb://host/x": false, "x": false, "": false,
	} {
		if safeURL(u) != want {
			t.Errorf("%q: %v", u, !want)
		}
	}
}

// Ctrl or Cmd with a click opens a link; a plain click edits the text.
func TestClickLink(t *testing.T) {
	var e Editor
	e.SetMarkdown("[a long link to click](https://example.com) and [no](file:///x)")
	w := newWindow(&e, image.Pt(600, 200))
	var opened []string
	w.open = func(u string) { opened = append(opened, u) }
	click := func(x float32, mods key.Modifiers) {
		w.wait(time.Second)
		for _, k := range []pointer.Kind{pointer.Press, pointer.Release} {
			ev := pointer.Event{Kind: k, Source: pointer.Mouse, Position: f32.Pt(x, 24), Modifiers: mods, Time: w.wait(16 * time.Millisecond)}
			if k == pointer.Press {
				ev.Buttons = pointer.ButtonPrimary
			}
			w.router.Queue(ev)
			w.frame()
		}
	}
	click(20, 0)
	if len(opened) != 0 || e.LinkAt() != "https://example.com" {
		t.Fatalf("plain click: opened %v, caret on %q", opened, e.LinkAt())
	}
	click(20, key.ModShortcut)
	if len(opened) != 1 || opened[0] != "https://example.com" {
		t.Fatalf("shortcut click: opened %v", opened)
	}
	click(580, key.ModShortcut) // beyond the text
	if len(opened) != 1 {
		t.Fatalf("click beside the text opened %v", opened)
	}
}
