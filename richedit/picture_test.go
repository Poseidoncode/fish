// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/Poseidoncode/loaves/io/key"
)

func TestPictureMarkdown(t *testing.T) {
	for _, md := range []string{
		"a ![cat](cat.png) here",
		"![](https://example.com/p.png)",
		"**bold ![in](x.png)**",
		"[![logo](logo.png)](https://example.com)",
		"[see ![logo](logo.png) here](https://example.com)",
		`![a \[1\] \\](dir/\(x\).png)`,
		`wow\![link](https://example.com)`,
	} {
		var e Editor
		e.SetMarkdown(md)
		if got := e.Markdown(); got != md {
			t.Errorf("%q read and written as %q", md, got)
		}
	}
	var e Editor
	e.SetMarkdown("a ![cat](cat.png) ![dog](dog.png)")
	want := []Picture{{"cat.png", "cat"}, {"dog.png", "dog"}}
	if got := e.Pictures(); !slices.Equal(got, want) {
		t.Errorf("pictures %v", got)
	}
	if got := e.plain(0, e.Len(), true); got != "a cat dog" {
		t.Errorf("plain text %q", got)
	}
}

func TestInsertPicture(t *testing.T) {
	var e Editor
	e.SetText("ab")
	e.SetCaret(1, 1)
	e.InsertPicture("p.png", "P")
	e.Insert("c")
	if got := e.Markdown(); got != "a![P](p.png)cb" {
		t.Fatalf("markdown %q", got)
	}
	if e.Len() != 4 {
		t.Fatalf("length %d", e.Len())
	}
	e.Undo()
	e.Undo()
	if got := e.Markdown(); got != "ab" {
		t.Fatalf("after undo %q", got)
	}
	e.InsertPicture("", "nothing")
	if got := e.Markdown(); got != "ab" {
		t.Fatalf("empty name gave %q", got)
	}
}

func TestPictureHTML(t *testing.T) {
	var e Editor
	e.SetMarkdown("x ![web](https://example.com/a.png) ![mine](secret/b.png)")
	h := e.htmlRange(0, e.Len())
	if strings.Contains(h, `src="secret`) {
		t.Errorf("a file name as an address: %s", h)
	}
	// The editor reads its own copy back.
	var out []string
	for _, p := range e.parseHTML(h) {
		for _, m := range p.marks {
			if m.pic() != 0 {
				out = append(out, e.picture(m).Src)
			}
		}
	}
	if !slices.Equal(out, []string{"https://example.com/a.png", "secret/b.png"}) {
		t.Errorf("pasted back %v from %s", out, h)
	}
	// Another page can't name a file.
	var f Editor
	ps := f.parseHTML(`<p><img src="file:///etc/passwd" alt="one"> <img data-richedit="secret/b.png" alt="two"> <img src="../c.png"></p>`)
	if len(f.pics) != 0 {
		t.Errorf("pictures %v", f.pics)
	}
	if len(ps) != 1 || string(ps[0].text) != "one two" {
		t.Errorf("text %q", string(ps[0].text))
	}
}

func TestPictureLayout(t *testing.T) {
	var ed Editor
	ed.SetMarkdown("before\n\n![a wide one](wide.png)\n\nafter")
	w := newWindow(&ed, image.Pt(300, 600))
	height := func() (int, int) {
		l := ed.view.paras[1].lay
		return l.runs[0].box.X, ed.view.paras[1].height
	}
	boxW, boxH := height()
	if boxW <= 0 || boxH > 60 {
		t.Fatalf("box without pixels %d wide, paragraph %d high", boxW, boxH)
	}
	ed.SetPicture("wide.png", image.NewRGBA(image.Rect(0, 0, 1000, 500)))
	w.frame()
	width := ed.view.key.width
	if boxW, boxH = height(); boxW != width || boxH != width/2 {
		t.Fatalf("picture %d by %d in %d", boxW, boxH, width)
	}
	// It is one step for the caret, and text goes before and after it.
	ed.SetCaret(7, 7)
	w.frame()
	w.press(key.NameRightArrow)
	if ed.Caret() != 8 {
		t.Fatalf("caret %d", ed.Caret())
	}
	w.press(key.NameDeleteBackward)
	if got := ed.Text(); got != "before\n\nafter" {
		t.Fatalf("text %q", got)
	}
	ed.SetPicture("wide.png", nil)
	ed.Undo()
	w.frame()
	if _, h := height(); h > 60 {
		t.Fatalf("pixels gone, paragraph %d high", h)
	}
}
