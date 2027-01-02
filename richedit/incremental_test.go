// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// randomEdit makes one edit as a person would: typing, deleting, a new
// paragraph, a style, a kind of paragraph, undo or redo.
func randomEdit(r *rand.Rand, e *Editor) {
	n := e.Len()
	a, b := r.IntN(n+1), r.IntN(n+1)
	switch r.IntN(8) {
	case 0, 1:
		e.SetCaret(a, a)
		e.Insert([]string{"x", "word ", "\n", "多語", "a\nb"}[r.IntN(5)])
	case 2:
		e.SetCaret(a, b)
		e.Insert("")
	case 3:
		e.SetCaret(a, b)
		e.ToggleStyle([]Inline{Bold, Italic, Code, Underline}[r.IntN(4)])
	case 4:
		e.SetCaret(a, b)
		e.SetBlock([]Block{Heading1, Heading3, Bullet, Numbered, Quote, Paragraph}[r.IntN(6)])
	case 5:
		e.Undo()
	case 6:
		e.Redo()
	case 7:
		e.SetCaret(a, a)
		e.enter()
	}
}

// TestIncrementalLayout checks that after random edits the layout kept
// from frame to frame is the one made from scratch.
func TestIncrementalLayout(t *testing.T) {
	th := fish.NewTheme(fish.WithSystemFonts(false))
	gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5}}
	r := rand.New(rand.NewPCG(3, 4))
	for trial := 0; trial < 60; trial++ {
		var e Editor
		e.SetMarkdown(reDocSmall(5 + r.IntN(30)))
		e.layout(gtx, th, 400)
		for step := 0; step < 60; step++ {
			randomEdit(r, &e)
			width := 400
			if step%17 == 16 {
				width = 300 // a new width lays everything out again
			}
			e.layout(gtx, th, width)
			var fresh Editor
			fresh.paras = slices.Clone(e.paras)
			fresh.version = 1
			fresh.layout(gtx, th, width)
			if msg := sameLayout(&e.view, &fresh.view); msg != "" {
				t.Fatalf("trial %d step %d: %s\n%s", trial, step, msg, e.Markdown())
			}
		}
	}
}

func reDocSmall(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		switch i % 6 {
		case 0:
			b.WriteString("## Heading\n\n")
		case 1:
			b.WriteString("- item **bold** and *italic*\n\n")
		case 2:
			b.WriteString("1. first\n\n")
		case 3:
			b.WriteString("> quoted `code` text\n\n")
		default:
			b.WriteString("A paragraph with **bold** words and a tail long enough to wrap onto a second line in a narrow editor.\n\n")
		}
	}
	return b.String()
}

func sameLayout(a, b *view) string {
	if a.height != b.height || len(a.paras) != len(b.paras) {
		return "heights or paragraph counts differ"
	}
	for i := range a.paras {
		x, y := &a.paras[i], &b.paras[i]
		if x.top != y.top || x.num != y.num || x.src != y.src {
			return fmt.Sprintf("paragraph %d: placement differs", i)
		}
		if msg := samePara(x, y); msg != "" {
			return fmt.Sprintf("paragraph %d: %s", i, msg)
		}
	}
	return ""
}

// samePara compares two layouts of a paragraph.
func samePara(a, b *paraView) string {
	if a.lay == nil || b.lay == nil {
		return "not laid out"
	}
	x, y := a.lay, b.lay
	if a.height != b.height || x.indent != y.indent || !slices.Equal(x.adv, y.adv) || len(x.runs) != len(y.runs) || len(x.lines) != len(y.lines) {
		return fmt.Sprintf("shaping differs: height %d/%d adv %v/%v runs %d/%d lines %d/%d", a.height, b.height, x.adv, y.adv, len(x.runs), len(y.runs), len(x.lines), len(y.lines))
	}
	for j := range x.runs {
		p, q := x.runs[j], y.runs[j]
		if p.start != q.start || p.end != q.end || p.marks != q.marks || len(p.glyphs) != len(q.glyphs) || p.slant != q.slant {
			return "runs differ"
		}
	}
	for j := range x.lines {
		p, q := x.lines[j], y.lines[j]
		if p.start != q.start || p.end != q.end || p.top != q.top || p.height != q.height || p.baseline != q.baseline || !slices.Equal(p.segs, q.segs) {
			return "lines differ"
		}
	}
	return ""
}

// TestUndoSharesParagraphs checks that undo steps, which share the
// paragraphs an edit didn't touch, give back every earlier text.
func TestUndoSharesParagraphs(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for trial := 0; trial < 50; trial++ {
		var e Editor
		e.SetMarkdown(reDocSmall(8))
		texts := []string{e.Markdown()}
		for step := 0; step < 40; step++ {
			n := e.Len()
			a, b := r.IntN(n+1), r.IntN(n+1)
			if a == b {
				b = min(n, a+1)
			}
			e.SetCaret(a, b)
			steps := len(e.undo)
			switch r.IntN(3) {
			case 0:
				e.Insert([]string{"x", "y\nz", ""}[r.IntN(3)])
			case 1:
				e.ToggleStyle([]Inline{Bold, Italic, Strike}[r.IntN(3)])
			case 2:
				e.SetBlock([]Block{Bullet, Heading2, Quote}[r.IntN(3)])
			}
			if len(e.undo) > steps {
				texts = append(texts, e.Markdown())
			} else {
				texts[len(texts)-1] = e.Markdown()
			}
		}
		if len(e.undo) != len(texts)-1 {
			t.Fatalf("trial %d: %d undo steps for %d edits", trial, len(e.undo), len(texts)-1)
		}
		for i := len(texts) - 2; i >= 0; i-- {
			e.Undo()
			if got := e.Markdown(); got != texts[i] {
				t.Fatalf("trial %d: undo to step %d gave\n%q\nwant\n%q", trial, i, got, texts[i])
			}
		}
		for i := 1; i < len(texts); i++ {
			e.Redo()
			if got := e.Markdown(); got != texts[i] {
				t.Fatalf("trial %d: redo to step %d gave\n%q\nwant\n%q", trial, i, got, texts[i])
			}
		}
	}
}

// BenchmarkTypingLongText types into a text of 4,000 paragraphs and draws
// a frame. Only the paragraph typed into is laid out again, so
// the time hardly grows with the text; it used to lay out all of them.
func BenchmarkTypingLongText(b *testing.B) {
	var e Editor
	e.SetMarkdown(reDocSmall(4000))
	e.SetCaret(e.Len()/2, e.Len()/2)
	th := fish.NewTheme()
	w := fishtest.New(b, func(gtx layout.Context) layout.Dimensions {
		return RichEditor(th, &e, "Notes").Layout(gtx)
	}, fishtest.Theme(th), fishtest.Size(1000, 800))
	e.replace(e.caret, e.caret, "000000", e.marksAt())
	w.Frames(2)
	for i := 0; b.Loop(); i++ {
		e.record("type")
		e.lastEdit = "type"
		// Rewriting what was typed last keeps the paragraph the same
		// length, and gives the shaper a text it has not seen.
		e.replace(e.caret-6, e.caret, fmt.Sprintf("%06d", i%1_000_000), e.marksAt())
		w.Frame()
	}
}
