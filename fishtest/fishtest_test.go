// SPDX-License-Identifier: Apache-2.0

package fishtest_test

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
	"github.com/Poseidoncode/fish/gallery"
)

func galleryWindow(t testing.TB, page gallery.Page, opts ...fishtest.Option) (*fishtest.Window, *gallery.App, *fish.Theme) {
	th := fish.NewTheme()
	a := gallery.New(th)
	a.Page = page
	opts = append([]fishtest.Option{fishtest.Theme(th), fishtest.Size(1100, 760)}, opts...)
	return fishtest.New(t, a.Layout, opts...), a, th
}

func TestTypeAndClipboard(t *testing.T) {
	w, _, _ := galleryWindow(t, gallery.Forms)
	// The gallery's field starts with a name in it.
	w.Find("Full name").Type(" Byron")
	w.Press("Short+A")
	w.Press("Short+C")
	if got := w.Clipboard(); got != "Ada Lovelace Byron" {
		t.Fatalf("clipboard = %q", got)
	}
	w.Find("Full name").SetText("Grace")
	w.Press("Short+A")
	w.Press("Short+C")
	if got := w.Clipboard(); got != "Grace" {
		t.Fatalf("after SetText, clipboard = %q", got)
	}
	// Paste into another field, then copy it back.
	w.Find("Email").Type("")
	w.Paste("ada@example.com")
	w.Press("Short+A")
	w.Press("Short+C")
	if got := w.Clipboard(); got != "ada@example.com" {
		t.Fatalf("pasted text = %q", got)
	}
}

func TestSliderClickDragAndKeys(t *testing.T) {
	w, _, _ := galleryWindow(t, gallery.Forms)
	vol := w.FindBy(fishtest.All(fishtest.Name("Volume"), fishtest.Description("%")))
	if got := vol.Description(); got != "65%" {
		t.Fatalf("volume starts at %s", got)
	}
	vol.ClickAt(0, .5)
	if got := vol.Description(); got != "0%" {
		t.Fatalf("after a click at the left end: %s", got)
	}
	vol.DragBy(vol.Bounds().Dx()/2, 0)
	if got := vol.Description(); got == "0%" {
		t.Fatalf("drag didn't move the slider")
	}
	vol.ClickAt(0, .5)
	w.Press("Right")
	if got := vol.Description(); got == "0%" {
		t.Errorf("the right arrow didn't move the slider: %s", got)
	}
}

func TestNavigateAndRoles(t *testing.T) {
	w, a, th := galleryWindow(t, gallery.Overview)
	w.Find("Data").Click()
	if a.Page != gallery.Data {
		t.Fatalf("page = %v after clicking Data", a.Page)
	}
	sel := w.FindBy(fishtest.All(fishtest.Role("button"), fishtest.Selected()))
	if !sel.Find("Data").Exists() {
		t.Errorf("the selected navigation button isn't Data:\n%s", w.Dump())
	}
	w.Find("Dark").Click()
	if !th.Dark() {
		t.Error("clicking Dark didn't switch the theme")
	}
	radios := w.FindAll(fishtest.Role("radio"))
	if len(radios) != len(fish.Accents) {
		t.Fatalf("%d accent radios, want %d", len(radios), len(fish.Accents))
	}
	radios[3].Click()
	if !radios[3].Selected() || radios[0].Selected() {
		t.Errorf("radio 3 selected=%v, radio 0 selected=%v", radios[3].Selected(), radios[0].Selected())
	}
}

func TestKeyboardFocusOrder(t *testing.T) {
	w, _, _ := galleryWindow(t, gallery.Forms)
	w.Find("Full name").SetText("x")
	w.MoveFocus(true)
	w.Type("y@z")
	w.Press("Short+A")
	w.Press("Short+C")
	if got := w.Clipboard(); got != "y@z" {
		t.Errorf("Tab didn't move to the email field: copied %q", got)
	}
}

func TestParseKeysErrors(t *testing.T) {
	ft := &fakeT{TB: t}
	ft.run(func() {
		w, _, _ := galleryWindow(ft, gallery.Overview)
		w.Press("Hyper+Q")
	})
	if !strings.Contains(ft.msg, `unknown modifier "Hyper"`) {
		t.Errorf("message = %q", ft.msg)
	}
}

func TestFindTimesOutWithTree(t *testing.T) {
	ft := &fakeT{TB: t}
	ft.run(func() {
		w, _, _ := galleryWindow(ft, gallery.Overview, fishtest.Timeout(200e6))
		w.Find("No such control")
	})
	if !strings.Contains(ft.msg, `timed out after 200ms waiting for name "No such control"`) || !strings.Contains(ft.msg, `"Overview"`) {
		t.Errorf("message = %q", ft.msg)
	}
}

func TestScriptRunAndFiles(t *testing.T) {
	w, a, th := galleryWindow(t, gallery.Overview)
	s := fishtest.Script{Steps: []fishtest.Step{
		{Do: "click", Target: "Forms"},
		{Do: "find", Target: "Full name"},
		{Do: "click", Target: "Full name", Nth: 1},
		{Do: "key", Keys: "Short+A"},
		{Do: "type", Text: "Lin"},
		{Do: "key", Keys: "Short+A"},
		{Do: "key", Keys: "Short+C"},
		{Do: "click", Target: "Dark"},
		{Do: "wait", Wait: "500ms"},
	}}
	w.Run(s)
	if a.Page != gallery.Forms || !th.Dark() || w.Clipboard() != "Lin" {
		t.Fatalf("page %v, dark %v, clipboard %q", a.Page, th.Dark(), w.Clipboard())
	}
	path := filepath.Join(t.TempDir(), "s.json")
	if err := fishtest.WriteScript(path, s); err != nil {
		t.Fatal(err)
	}
	back, err := fishtest.ReadScript(path)
	if err != nil || back.String() != (fishtest.Script{Version: 1, Steps: s.Steps}).String() {
		t.Fatalf("read back %v, %v", back, err)
	}
}

func TestReplayRecordedSession(t *testing.T) {
	th := fish.NewTheme()
	a := gallery.New(th)
	w := fishtest.Replay(t, "testdata/gallery-session.json", a.Layout, fishtest.Theme(th))
	if a.Page != gallery.Data {
		t.Errorf("page after the session = %v", a.Page)
	}
	if !th.Dark() {
		t.Error("the session switched to dark; the theme is light")
	}
	_ = w
}

func TestMatch(t *testing.T) {
	dir := t.TempDir()
	w, _, _ := galleryWindow(t, gallery.Buttons)
	w.Match("buttons", fishtest.Dir(dir))
	if _, err := os.Stat(filepath.Join(dir, "buttons.png")); err != nil {
		t.Fatalf("first Match didn't record: %v", err)
	}
	w.Match("buttons", fishtest.Dir(dir))
	if t.Failed() {
		t.Fatal("the same picture differs")
	}
	ft := &fakeT{TB: t}
	ft.run(func() {
		w2, _, _ := galleryWindow(ft, gallery.Buttons)
		w2.Find("Dark").Click()
		w2.Match("buttons", fishtest.Dir(dir))
	})
	if !strings.Contains(ft.errs, "of pixels differ from") {
		t.Errorf("a dark window matched the light picture: %q", ft.errs)
	}
}

// fakeT records failures instead of failing the test.
type fakeT struct {
	testing.TB
	mu        sync.Mutex
	msg, errs string
}

func (f *fakeT) Helper() {}
func (f *fakeT) Fatalf(format string, args ...any) {
	f.mu.Lock()
	f.msg = fmt.Sprintf(format, args...)
	f.mu.Unlock()
	runtime.Goexit()
}
func (f *fakeT) Fatal(args ...any) { f.Fatalf("%s", fmt.Sprint(args...)) }
func (f *fakeT) Errorf(format string, args ...any) {
	f.mu.Lock()
	f.errs += fmt.Sprintf(format, args...)
	f.mu.Unlock()
}
func (f *fakeT) Skipf(format string, args ...any) { f.TB.Skipf(format, args...) }
func (f *fakeT) Failed() bool                     { return f.msg != "" || f.errs != "" }

func (f *fakeT) run(fn func()) {
	done := make(chan struct{})
	go func() { defer close(done); fn() }()
	<-done
}

// BenchmarkFindAll finds 1,600 buttons and reads each one's name. The
// elements of one FindAll share its search until the next frame, so
// reading them all doesn't search the tree once per element.
func BenchmarkFindAll(b *testing.B) {
	th := fish.NewTheme()
	clicks := make([]widget.Clickable, 1600)
	w := fishtest.New(b, func(gtx layout.Context) layout.Dimensions {
		cg := gtx
		cg.Constraints = layout.Constraints{Max: image.Pt(100, 40)}
		for i := range clicks {
			st := op.Offset(image.Pt(i%50*100, i/50*40)).Push(gtx.Ops)
			fish.GhostButton(th, &clicks[i], fmt.Sprintf("Button %d", i)).Layout(cg)
			st.Pop()
		}
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}, fishtest.Theme(th), fishtest.Size(5000, 1300))
	w.Frames(2)
	for b.Loop() {
		for _, e := range w.FindAll(fishtest.Role("button")) {
			_ = e.Name()
		}
	}
}
