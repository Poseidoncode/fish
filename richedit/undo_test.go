// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"fmt"
	"image"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/Poseidoncode/loaves/io/key"
)

// state is the text and the caret at one moment, in memory of its own.
type state struct {
	paras         []para
	caret, anchor int
}

func stateOf(e *Editor) state {
	s := state{caret: e.caret, anchor: e.anchor}
	for _, p := range e.paras {
		s.paras = append(s.paras, para{text: slices.Clone(p.text), marks: slices.Clone(p.marks), block: p.block})
	}
	return s
}

func (s state) sameText(o state) bool {
	return slices.EqualFunc(s.paras, o.paras, func(a, b para) bool {
		return a.block == b.block && slices.Equal(a.text, b.text) && slices.Equal(a.marks, b.marks)
	})
}

func (s state) equal(o state) bool {
	return s.caret == o.caret && s.anchor == o.anchor && s.sameText(o)
}

func (s state) String() string {
	e := Editor{paras: s.paras}
	return fmt.Sprintf("%q, selection %d to %d", e.Markdown(), s.anchor, s.caret)
}

// Undo takes the text and the caret back to where they were before a
// step, and Redo to where they were when it was taken back. That holds
// whatever the step is made of: letters typed in several places, lines
// joined and split, lists ended, text pasted over a selection.
func TestUndoAndRedoOfKeys(t *testing.T) {
	type step struct{ before, after state }
	r := rand.New(rand.NewPCG(9, 10))
	for trial := range 60 {
		var e Editor
		e.SetMarkdown(reDocSmall(r.IntN(8)))
		w := newWindow(&e, image.Pt(300, 200))
		var done, undone []step
		var did []string
		fail := func(format string, args ...any) {
			t.Helper()
			t.Fatalf("trial %d, after %s: %s", trial, strings.Join(did[max(0, len(did)-6):], ", "), fmt.Sprintf(format, args...))
		}
		undo := func() {
			t.Helper()
			did = append(did, "undo")
			was := stateOf(&e)
			w.shortcut("Z")
			want := was
			if n := len(done) - 1; n >= 0 {
				want = done[n].before
				undone = append(undone, step{before: want, after: was})
				done = done[:n]
			}
			if got := stateOf(&e); !got.equal(want) {
				fail("got %v\nwant %v", got, want)
			}
		}
		redo := func() {
			t.Helper()
			did = append(did, "redo")
			was := stateOf(&e)
			w.shortcut("Y")
			want := was
			if n := len(undone) - 1; n >= 0 {
				want = undone[n].after
				done = append(done, step{before: was, after: want})
				undone = undone[:n]
			}
			if got := stateOf(&e); !got.equal(want) {
				fail("got %v\nwant %v", got, want)
			}
		}
		for range 120 {
			switch r.IntN(12) {
			case 0:
				undo()
			case 1:
				redo()
			default:
				was := stateOf(&e)
				did = append(did, w.edit(r))
				now := stateOf(&e)
				switch {
				case len(e.undo) == len(done)+1:
					done, undone = append(done, step{before: was, after: now}), nil
				case len(e.undo) != len(done):
					fail("%d undo steps, want %d or one more", len(e.undo), len(done))
				case !now.sameText(was) && len(done) == 0:
					fail("the text changed without an undo step")
				case !now.sameText(was):
					done[len(done)-1].after = now
				}
			}
			if len(e.undo) != len(done) || len(e.redo) != len(undone) {
				fail("%d steps to undo and %d to redo, want %d and %d", len(e.undo), len(e.redo), len(done), len(undone))
			}
			w.check(t, did[len(did)-1])
		}
		n := len(done)
		for range n + 1 {
			undo()
		}
		for range len(undone) + 1 {
			redo()
		}
	}
}

// edit does one thing at random that changes the text or moves the caret,
// and returns its name.
func (w *window) edit(r *rand.Rand) string {
	e := w.ed
	some := func() (a, b int) {
		a = r.IntN(e.Len() + 1)
		return a, min(e.Len(), a+r.IntN(1+r.IntN(40)))
	}
	switch r.IntN(12) {
	case 0, 1, 2:
		s := []string{"x", "é", "狐", " ", "\n", "a b", "1\r\n2\n"}[r.IntN(7)]
		w.input(s)
		return fmt.Sprintf("typing %q", s)
	case 3:
		// An input method can change text away from the caret.
		a, b := some()
		s := []string{"", "y", "zz"}[r.IntN(3)]
		w.router.Queue(key.EditEvent{Range: key.Range{Start: a, End: b}, Text: s})
		w.frame()
		return fmt.Sprintf("replacing %d to %d by %q", a, b, s)
	case 4:
		a, b := some()
		w.router.Queue(key.SelectionEvent{Start: a, End: b})
		w.frame()
		return fmt.Sprintf("the input method selecting %d to %d", a, b)
	case 5:
		b, a := some()
		e.SetCaret(a, b)
		w.frame()
		return fmt.Sprintf("selecting %d to %d", b, a)
	case 6, 7, 8:
		n := []key.Name{
			key.NameReturn, key.NameDeleteBackward, key.NameDeleteForward,
			key.NameLeftArrow, key.NameUpArrow, key.NameHome,
		}[r.IntN(6)]
		mods := []key.Modifiers{0, 0, key.ModShortcutAlt}[r.IntN(3)]
		if n == key.NameReturn {
			mods = 0
		}
		w.chord(n, mods)
		return fmt.Sprint(mods, " ", n)
	case 9:
		n := []key.Name{"B", "I", "U", "X"}[r.IntN(4)]
		w.shortcut(n)
		return "Ctrl+" + string(n)
	case 10:
		b := []Block{Paragraph, Bullet, Numbered, Heading2, Quote}[r.IntN(5)]
		e.SetBlock(b)
		w.frame()
		return fmt.Sprint("making block ", b)
	default:
		html := []string{"<b>bold</b>", "<h1>top</h1><ul><li>a</li><li>b</li></ul>", "<p>one</p><p></p>"}[r.IntN(3)]
		e.insertParas(e.parseHTML(html))
		w.frame()
		return fmt.Sprintf("pasting %q", html)
	}
}

// Only the last edits can be taken back.
func TestUndoLimit(t *testing.T) {
	var e Editor
	for range maxUndo + 10 {
		e.Insert("x")
	}
	steps := 0
	for ; e.CanUndo(); steps++ {
		e.Undo()
	}
	if got := e.Text(); steps != maxUndo || got != strings.Repeat("x", 10) {
		t.Errorf("%d steps back to %q, want %d steps back to ten letters", steps, got, maxUndo)
	}
	for e.CanRedo() {
		e.Redo()
	}
	if got := e.Len(); got != maxUndo+10 {
		t.Errorf("%d letters after Redo, want %d", got, maxUndo+10)
	}
}

// A step keeps only the paragraphs it changed, however long the text.
func TestUndoKeepsOnlyWhatChanged(t *testing.T) {
	var e Editor
	e.SetMarkdown(reDocSmall(2000))
	e.SetCaret(e.Len(), e.Len())
	e.Insert("x")
	if n := len(e.undo[0].old); n != 1 {
		t.Errorf("a letter at the end keeps %d paragraphs for Undo, want 1", n)
	}
	e.Undo()
	if n := len(e.redo[0].old); n != 1 {
		t.Errorf("taking it back keeps %d paragraphs for Redo, want 1", n)
	}
}
