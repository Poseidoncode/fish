// SPDX-License-Identifier: Apache-2.0

package richedit_test

import (
	"testing"

	"github.com/Poseidoncode/fish/richedit"
)

// copyAll selects everything and copies it, returning the clipboard's
// plain text and HTML.
func copyAll(t *testing.T, ed *richedit.Editor) (text, html string) {
	t.Helper()
	w := open(t, ed)
	w.Find("Notes").Click()
	w.Press("Short+A")
	w.Press("Short+C")
	html, ok := w.ClipboardFormat("text/html")
	if !ok {
		t.Fatal("copy left no text/html on the clipboard")
	}
	return w.Clipboard(), html
}

func TestCopyOffersHTMLAndText(t *testing.T) {
	var ed richedit.Editor
	ed.SetMarkdown("# Title\n\nPlain **bold** *it* <u>under</u> ~~gone~~ `code` & <tag>\n\n- one\n- two\n\n1. first\n\n> quoted")
	text, html := copyAll(t, &ed)
	wantHTML := "<h1>Title</h1>" +
		"<p>Plain <b>bold</b> <i>it</i> <u>under</u> <s>gone</s> <code>code</code> &amp; &lt;tag&gt;</p>" +
		"<ul><li>one</li><li>two</li></ul><ol><li>first</li></ol><blockquote>quoted</blockquote>"
	if html != wantHTML {
		t.Errorf("html:\n got %s\nwant %s", html, wantHTML)
	}
	if want := "Title\nPlain bold it under gone code & <tag>\none\ntwo\nfirst\nquoted"; text != want {
		t.Errorf("text %q, want %q", text, want)
	}
}

func TestCopyPartOfStyledText(t *testing.T) {
	var ed richedit.Editor
	ed.SetMarkdown("a **bc** d")
	w := open(t, &ed)
	w.Find("Notes").Click()
	ed.SetCaret(4, 2) // the runes "bc", between "a " and " d"
	if start, end := ed.Selection(); start != 2 || end != 4 {
		t.Fatalf("selection %d-%d, want 2-4", start, end)
	}
	w.Press("Short+C")
	if html, _ := w.ClipboardFormat("text/html"); html != "<p><b>bc</b></p>" {
		t.Errorf("html %q", html)
	}
	if got := w.Clipboard(); got != "bc" {
		t.Errorf("text %q", got)
	}
}

func TestPasteHTMLKeepsStyles(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"tags", "<p>Hi <b>there</b> and <em>you</em></p>", "Hi **there** and *you*"},
		{"headings and lists", "<h2>Plan</h2><ul><li>one</li><li>two</li></ul><ol><li>x</li></ol>", "## Plan\n\n- one\n- two\n\n1. x"},
		{"quote", "<blockquote>wise</blockquote><p>after</p>", "> wise\n\nafter"},
		{"browser wrapper", "<html><body><!--StartFragment--><span style=\"font-weight: 700\">Bold</span> text<!--EndFragment--></body></html>", "**Bold** text"},
		{"word processor spans", "<p><span style=\"font-style:italic;text-decoration:underline\">a</span></p>", "*<u>a</u>*"},
		{"whitespace collapses", "<p>  a \n  b   </p>", "a b"},
		{"line break", "<p>one<br>two</p>", "one\n\ntwo"},
		{"script and style dropped", "<style>p{}</style><script>x()</script><p>kept</p>", "kept"},
		{"entities and CJK", "<p>你好 &amp; &lt;3 &#128512;</p>", "你好 & \\<3 😀"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ed richedit.Editor
			w := open(t, &ed)
			w.Find("Notes").Click()
			w.PasteHTML(tc.in, "PLAIN")
			if got := ed.Markdown(); got != tc.want {
				t.Errorf("Markdown %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPasteHTMLJoinsOneParagraph(t *testing.T) {
	var ed richedit.Editor
	ed.SetMarkdown("before after")
	w := open(t, &ed)
	w.Find("Notes").Click()
	ed.SetCaret(7, 7)
	w.PasteHTML("<p><b>mid</b></p>", "mid")
	if got, want := ed.Markdown(), "before **mid**after"; got != want {
		t.Errorf("Markdown %q, want %q", got, want)
	}
	// One undo takes the whole paste back.
	w.Press("Short+Z")
	if got, want := ed.Markdown(), "before after"; got != want {
		t.Errorf("after undo %q, want %q", got, want)
	}
}

func TestPasteFallsBackToPlainText(t *testing.T) {
	var ed richedit.Editor
	w := open(t, &ed)
	w.Find("Notes").Click()
	// Nothing styled on the clipboard: the text is pasted, as before.
	w.PasteFormats(map[string]string{"application/text": "just text\nlines"})
	if got, want := ed.Markdown(), "just text\n\nlines"; got != want {
		t.Errorf("Markdown %q, want %q", got, want)
	}
	// HTML with no text in it (an image tag) also falls back.
	var ed2 richedit.Editor
	w2 := open(t, &ed2)
	w2.Find("Notes").Click()
	w2.PasteFormats(map[string]string{"text/html": "<img src=x>", "application/text": "alt text"})
	if got := ed2.Markdown(); got != "alt text" {
		t.Errorf("Markdown %q, want the plain text", got)
	}
}

func TestCopyThenPasteRoundTrip(t *testing.T) {
	var a richedit.Editor
	a.SetMarkdown("# H\n\nsome **bold** and *it* `c`\n\n- x\n- y\n\n> q")
	_, html := copyAll(t, &a)
	var b richedit.Editor
	w := open(t, &b)
	w.Find("Notes").Click()
	w.PasteHTML(html, "ignored")
	if got, want := b.Markdown(), a.Markdown(); got != want {
		t.Errorf("round trip:\n got %q\nwant %q", got, want)
	}
}
