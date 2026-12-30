// SPDX-License-Identifier: Apache-2.0

package studio

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
	"github.com/Poseidoncode/fish/studio/doc"
)

func open(t *testing.T) (*Studio, *fishtest.Window) {
	t.Helper()
	th := fish.NewTheme()
	s := New(th)
	w := fishtest.New(t, s.Layout, fishtest.Theme(th), fishtest.Size(1280, 800))
	return s, w
}

// shot writes a screenshot when STUDIO_SHOT names a folder, to look at.
func shot(t *testing.T, w *fishtest.Window, name string) {
	if dir := os.Getenv("STUDIO_SHOT"); dir != "" {
		if err := fishtest.WritePNG(filepath.Join(dir, name+".png"), w.Screenshot()); err != nil {
			t.Fatal(err)
		}
	}
}

// pick clicks just inside the start of the control named name that is
// furthest left: the one in the preview, not the inspector's.
func pick(w *fishtest.Window, name string) {
	all := w.FindAll(fishtest.Name(name))
	e := all[0]
	for _, o := range all {
		if o.Bounds().Min.X < e.Bounds().Min.X {
			e = o
		}
	}
	w.ClickAt(e.Bounds().Min.Add(image.Pt(6, 6)))
}

func source(t *testing.T, s *Studio) string {
	t.Helper()
	src, err := s.Source()
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

// TestBuildAScreen adds widgets from the palette, edits them in the
// inspector, picks them in the preview, and undoes.
func TestBuildAScreen(t *testing.T) {
	s, w := open(t)
	s.Reset(doc.Starter("Empty", "ui"))
	w.Frames(2)
	// The empty screen's title, picked in the preview.
	// A text's accessible area can be wider than its words, so click
	// near its start.
	pick(w, "Screen")
	if s.Selected() == nil || s.Selected().Kind != doc.Text {
		t.Fatalf("clicking the title selected %v", s.Selected())
	}
	w.Find("Button").Click() // the palette
	if n := s.Selected(); n == nil || n.Kind != doc.Button {
		t.Fatalf("selected %v after adding a button", n)
	}
	w.Find("Text").SetText("Send")
	w.Frames(2)
	if s.Selected().Text != "Send" {
		t.Fatalf("button text %q", s.Selected().Text)
	}
	if !strings.Contains(source(t, s), `fish.Button(th, &s.button, "Send").Layout`) {
		t.Errorf("the code doesn't have the button:\n%s", source(t, s))
	}
	w.Find("Field name").SetText("send")
	w.Frames(2)
	if !strings.Contains(source(t, s), "send widget.Clickable") {
		t.Errorf("rename didn't reach the code:\n%s", source(t, s))
	}
	// Typing made one undo step for each property.
	w.Find("Text field").Click()
	w.Find("Switch").Click()
	shot(t, w, "build")
	if got := len(s.Screen().Root.Children[0].Children); got != 4 {
		t.Fatalf("%d widgets, want 4", got)
	}
	w.Find("Undo").Click()
	w.Find("Undo").Click()
	if got := len(s.Screen().Root.Children[0].Children); got != 2 {
		t.Fatalf("%d widgets after two undos, want 2", got)
	}
	w.Find("Redo").Click()
	if got := len(s.Screen().Root.Children[0].Children); got != 3 {
		t.Fatalf("%d widgets after redo, want 3", got)
	}
	// Picking the button in the preview selects it, and Delete removes it.
	pick(w, "Send")
	if n := s.Selected(); n == nil || n.Text != "Send" {
		t.Fatalf("picked %v", n)
	}
	w.Find("Delete").Click()
	if strings.Contains(source(t, s), "Send") {
		t.Error("the deleted button is still in the code")
	}
}

// TestStartersDrawn draws each starting screen and its code.
func TestStartersDrawn(t *testing.T) {
	s, w := open(t)
	for _, name := range doc.Starters {
		s.Reset(doc.Starter(name, "ui"))
		w.Frames(3)
		shot(t, w, "starter-"+strings.ToLower(name))
		if s.Screen().Root == nil {
			t.Fatal("no screen")
		}
	}
	w.Find("Code").Click()
	w.Frames(2)
	shot(t, w, "code")
	if !w.Has("type Orders struct {") {
		t.Error("the code tab doesn't show the code")
	}
}

// TestSaveAndOpen saves a screen, edits the file as a person would, and
// opens it again.
func TestSaveAndOpen(t *testing.T) {
	s, w := open(t)
	path := filepath.Join(t.TempDir(), "settings.go")
	s.Path = path
	w.Find("Save").Click()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Dirty() {
		t.Error("dirty after saving")
	}
	edited := strings.Replace(string(src), `"Revert"`, `"Undo changes"`, 1)
	edited = strings.Replace(edited, "\treturn s\n}", "\ts.darkMode.Value = true // start dark\n\treturn s\n}", 1)
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.Load(path, []byte(edited)); err != nil {
		t.Fatal(err)
	}
	w.Frames(2)
	if !w.Has("Undo changes") {
		t.Error("the edited label isn't in the preview")
	}
	if s.Dirty() {
		t.Error("dirty right after opening")
	}
	// A change in Studio keeps the hand-written statement.
	w.Find("Badge").Click()
	w.Find("Save").Click()
	out, _ := os.ReadFile(path)
	if !bytes.Contains(out, []byte("s.darkMode.Value = true // start dark")) || !bytes.Contains(out, []byte("fish.Badge(")) {
		t.Errorf("saved file:\n%s", out)
	}
}

func TestTheme(t *testing.T) {
	s, w := open(t)
	w.Find("Write a newTheme function").Click()
	w.Find("Dark").Click()
	w.Frames(2)
	shot(t, w, "theme")
	if s.Screen().Theme == nil || !s.Screen().Theme.Dark {
		t.Fatalf("theme %+v", s.Screen().Theme)
	}
	if !strings.Contains(source(t, s), "fish.WithDark(true)") {
		t.Error("no newTheme in the code")
	}
}

// TestChangedMark checks the toolbar's "(changed)", which is worked out
// again only after an edit, an undo or a save.
func TestChangedMark(t *testing.T) {
	s, w := open(t)
	s.Path = filepath.Join(t.TempDir(), "settings.go")
	w.Find("Save").Click()
	w.Frames(2)
	if !w.Has("settings.go") || w.Has("settings.go (changed)") {
		t.Fatalf("after saving:\n%s", w.Dump())
	}
	w.Find("Badge").Click()
	w.Frames(2)
	if !w.Has("settings.go (changed)") {
		t.Fatalf("after adding a badge:\n%s", w.Dump())
	}
	s.Undo()
	w.Frames(2)
	if !w.Has("settings.go") {
		t.Fatalf("after undoing:\n%s", w.Dump())
	}
	w.Find("Badge").Click()
	w.Find("Save").Click()
	w.Frames(2)
	if !w.Has("settings.go") {
		t.Fatalf("after saving again:\n%s", w.Dump())
	}
}

// BenchmarkLargeScreenFrame draws Studio with a screen of 3,000 widgets.
// The outline takes each row's depth from its walk, and the toolbar
// writes the screen as Go only after an edit, so a frame costs time
// growing with the widgets, not with their square.
func BenchmarkLargeScreenFrame(b *testing.B) {
	sc := doc.NewScreen("ui", "Big")
	for i := 0; i < 3000; i++ {
		c := doc.New(doc.Text)
		c.Text = "Label " + strconv.Itoa(i)
		if i%2 == 0 {
			c = doc.New(doc.Button)
			c.Text = "Save " + strconv.Itoa(i)
			c.Name = "save" + strconv.Itoa(i)
		}
		sc.Root.Children = append(sc.Root.Children, c)
	}
	th := fish.NewTheme()
	s := New(th)
	s.Reset(sc)
	w := fishtest.New(b, s.Layout, fishtest.Theme(th), fishtest.Size(1600, 1000))
	w.Frames(2)
	for b.Loop() {
		w.Frame()
	}
}
