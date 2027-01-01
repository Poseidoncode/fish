// SPDX-License-Identifier: Apache-2.0

package fishtest

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/system"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/gallery"
)

// TestLive drives a window on the screen. It runs where a display is
// available, such as under xvfb-run on Linux (tools/fishtest-live.sh).
func TestLive(t *testing.T) {
	th := fish.NewTheme()
	a := gallery.New(th)
	w := Live(t, a.Layout, Theme(th), Size(1100, 760))
	w.Find("Forms").Click()
	if a.Page != gallery.Forms {
		t.Fatalf("page = %v", a.Page)
	}
	w.Find("Full name").SetText("Live")
	w.Press("Short+A")
	w.Press("Short+C")
	if got := w.Clipboard(); got != "Live" {
		t.Errorf("clipboard = %q", got)
	}
	w.Find("Dark").Click()
	if !th.Dark() {
		t.Error("not dark")
	}
	img := w.Screenshot()
	if img.Bounds().Dx() != w.Size().X {
		t.Errorf("screenshot %v, window %v", img.Bounds(), w.Size())
	}
}

// TestRecordRealInput records a session while xdotool clicks and types
// in the window as a person would, then replays it without a display.
func TestRecordRealInput(t *testing.T) {
	if _, err := exec.LookPath("xdotool"); err != nil || os.Getenv("DISPLAY") == "" {
		t.Skip("needs xdotool and an X display")
	}
	// Where the controls are, from a window without a display of the
	// same size.
	th0 := fish.NewTheme()
	a0 := gallery.New(th0)
	h := New(t, a0.Layout, Theme(th0), Size(1100, 760))
	forms := h.Find("Forms").Center()
	dark := h.Find("Dark").Center()

	th := fish.NewTheme()
	a := gallery.New(th)
	w := Live(t, a.Layout, Theme(th), Size(1100, 760))
	if m := w.Metric(); m.PxPerDp != 1 {
		t.Skipf("the display has %v pixels per dp; the test needs 1", m.PxPerDp)
	}
	errc := make(chan error, 1)
	go func() {
		errc <- func() error {
			out, err := exec.Command("xdotool", "search", "--sync", "--name", "fishtest: "+t.Name()).Output()
			if err != nil {
				return fmt.Errorf("finding the window: %v", err)
			}
			id := strings.Fields(string(out))[0]
			x := func(args ...string) error {
				time.Sleep(150 * time.Millisecond)
				if out, err := exec.Command("xdotool", args...).CombinedOutput(); err != nil {
					return fmt.Errorf("xdotool %v: %v %s", args, err, out)
				}
				return nil
			}
			steps := [][]string{
				{"mousemove", "--window", id, fmt.Sprint(forms.X), fmt.Sprint(forms.Y)},
				{"click", "1"},
				{"mousemove", "--window", id, fmt.Sprint(dark.X), fmt.Sprint(dark.Y)},
				{"click", "1"},
				// F12 by its keycode: with the keymap of xkeyboard-config
				// 2.46, xdotool finds the name F12 on a level that needs
				// Alt, and sends Alt+F12.
				{"key", "96"},
			}
			for _, s := range steps {
				if err := x(s...); err != nil {
					return err
				}
			}
			time.Sleep(300 * time.Millisecond)
			w.live.win.Perform(system.ActionClose)
			return nil
		}()
	}()
	s := w.Record()
	if err := <-errc; err != nil {
		t.Fatal(err)
	}
	t.Logf("recorded:\n%s", s)
	var did []string
	for _, st := range s.Steps {
		did = append(did, st.Do+" "+st.Target+st.Name)
	}
	if got := strings.Join(did, ", "); got != "click Forms, click Dark, match step-1" {
		t.Fatalf("steps: %s", got)
	}
	if a.Page != gallery.Forms || !th.Dark() {
		t.Errorf("the person's clicks didn't reach the window: page %v, dark %v", a.Page, th.Dark())
	}
	// Replay without a display, comparing with a picture recorded now.
	s.Steps = s.Steps[:2]
	th2 := fish.NewTheme()
	a2 := gallery.New(th2)
	r := New(t, a2.Layout, Theme(th2), Size(s.Size[0], s.Size[1]))
	r.Run(s)
	if a2.Page != gallery.Forms || !th2.Dark() {
		t.Errorf("replay: page %v, dark %v", a2.Page, th2.Dark())
	}
}
