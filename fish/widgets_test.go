// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

// harness runs frames of a widget tree against a real input router.
type harness struct {
	th     *Theme
	router input.Router
	ops    op.Ops
	now    time.Time
	size   image.Point
}

func newHarness(dark bool) *harness {
	return &harness{th: NewTheme(WithDark(dark)), now: time.Unix(1e6, 0), size: image.Pt(800, 600)}
}

func (h *harness) frame(w layout.Widget) layout.Dimensions {
	h.ops.Reset()
	h.now = h.now.Add(16 * time.Millisecond)
	gtx := layout.Context{
		Ops:         &h.ops,
		Now:         h.now,
		Constraints: layout.Constraints{Max: h.size},
		Source:      h.router.Source(),
	}
	gtx.Metric.PxPerDp, gtx.Metric.PxPerSp = 1, 1
	d := w(gtx)
	h.router.Frame(&h.ops)
	return d
}

func (h *harness) click(p image.Point) {
	pos := f32.Pt(float32(p.X), float32(p.Y))
	h.router.Queue(
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos},
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos},
	)
}

// press clicks at p with a frame between press and release, as widgets
// that move the keyboard focus on press defer the rest of the input.
func (h *harness) press(p image.Point, w layout.Widget) {
	pos := f32.Pt(float32(p.X), float32(p.Y))
	h.router.Queue(
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos},
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos},
	)
	h.frame(w)
	h.router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
}

// TestLayoutAll lays out every component in both schemes, enabled and
// disabled, and checks that each has a size.
func TestLayoutAll(t *testing.T) {
	var (
		c      widget.Clickable
		b      widget.Bool
		e      widget.Editor
		f      widget.Float
		en     widget.Enum
		tabs   Tabs
		list   widget.List
		toasts Toaster
		modal  Modal
	)
	e.SingleLine = true
	list.Axis = layout.Vertical
	toasts.Push(Positive, "Saved", "All good")
	modal.Show()
	for _, dark := range []bool{false, true} {
		h := newHarness(dark)
		th := h.th
		widgets := map[string]layout.Widget{
			"Text":       Text(th, Title, "Hello").Layout,
			"Button":     Button(th, &c, "Save").Layout,
			"Secondary":  SecondaryButton(th, &c, "Save").Layout,
			"Outline":    OutlineButton(th, &c, "Save").WithSize(Small).Layout,
			"Ghost":      GhostButton(th, &c, "Save").WithSize(Large).Layout,
			"Danger":     DangerButton(th, &c, "Delete").Layout,
			"Loading":    ButtonStyle{Text: "Wait", Loading: true, Clickable: &c, th: th}.Layout,
			"IconButton": IconButton(th, &c, nil, "Nothing").Layout,
			"TextField":  TextField(th, &e, "Name", "Your name").Layout,
			"Checkbox":   Checkbox(th, &b, "Check").Layout,
			"Switch":     Switch(th, &b, "Switch").Layout,
			"Radio":      Radio(th, &en, "a", "Option A").Layout,
			"Chip":       Chip(th, &b, "Chip").Layout,
			"Slider":     Slider(th, &f).Layout,
			"Progress":   ProgressBar(th, &f, 0.5).Layout,
			"Spinner":    Spinner(th).Layout,
			"Badge":      Badge(th, Caution, "Pending").Layout,
			"Avatar":     Avatar(th, "Ada Lovelace").Layout,
			"Divider":    Divider(th),
			"Tabs":       TabBar(th, &tabs, "One", "Two").Layout,
			"Segmented":  SegmentedControl(th, &tabs, "One", "Two").Layout,
			"ListItem":   ListItem(th, &c, "Title", "Subtitle").Layout,
			"NavItem":    NavItem(th, &c, nil, "Home", true).Layout,
			"Card": func(gtx layout.Context) layout.Dimensions {
				return Card(th).Layout(gtx, Text(th, Body, "Inside").Layout)
			},
			"Tooltip": func(gtx layout.Context) layout.Dimensions {
				return Tooltip(th, &c, "Tip").Layout(gtx, Text(th, Body, "Anchor").Layout)
			},
			"List": func(gtx layout.Context) layout.Dimensions {
				return List(th, &list).Layout(gtx, 50, func(gtx layout.Context, i int) layout.Dimensions {
					return Text(th, Body, "Row").Layout(gtx)
				})
			},
			"Dialog": func(gtx layout.Context) layout.Dimensions {
				return Dialog(th, &modal, "Title", "Message").Layout(gtx, nil, Button(th, &c, "OK").Layout)
			},
			"Toasts": Toasts(th, &toasts).Layout,
			"Wrap": func(gtx layout.Context) layout.Dimensions {
				return Wrap(gtx, S2, Badge(th, Info, "a").Layout, Badge(th, Info, "b").Layout)
			},
			"Grid": func(gtx layout.Context) layout.Dimensions {
				return Grid(gtx, 2, S2, Text(th, Body, "a").Layout, Text(th, Body, "b").Layout, Text(th, Body, "c").Layout)
			},
		}
		for name, w := range widgets {
			for _, disabled := range []bool{false, true} {
				d := h.frame(func(gtx layout.Context) layout.Dimensions {
					if disabled {
						gtx = gtx.Disabled()
					}
					return w(gtx)
				})
				if d.Size.X <= 0 || d.Size.Y <= 0 {
					t.Errorf("%s (dark=%v, disabled=%v): empty size %v", name, dark, disabled, d.Size)
				}
			}
		}
	}
}

func TestButtonClick(t *testing.T) {
	h := newHarness(false)
	var c widget.Clickable
	w := Button(h.th, &c, "Go").Layout
	d := h.frame(w)
	h.click(d.Size.Div(2))
	clicked := false
	h.frame(func(gtx layout.Context) layout.Dimensions {
		clicked = c.Clicked(gtx)
		return w(gtx)
	})
	if !clicked {
		t.Fatal("button was not clicked")
	}
	h.frame(w)
	h.click(d.Size.Add(image.Pt(5, 5)))
	h.frame(func(gtx layout.Context) layout.Dimensions {
		if c.Clicked(gtx) {
			t.Error("click outside the button registered")
		}
		return w(gtx)
	})
}

func TestToggles(t *testing.T) {
	h := newHarness(false)
	var b widget.Bool
	for _, w := range []layout.Widget{Switch(h.th, &b, "").Layout, Checkbox(h.th, &b, "Label").Layout, Chip(h.th, &b, "Chip").Layout} {
		was := b.Value
		d := h.frame(w)
		h.click(image.Pt(5, d.Size.Y/2))
		h.frame(w)
		if b.Value == was {
			t.Errorf("value did not toggle")
		}
	}
}

func TestRadioAndTabs(t *testing.T) {
	h := newHarness(false)
	var e widget.Enum
	e.Value = "a"
	row := func(gtx layout.Context) layout.Dimensions {
		return Column(gtx, 0, Radio(h.th, &e, "a", "A").Layout, Radio(h.th, &e, "b", "B").Layout)
	}
	// Gio delivers input to a handler from the frame after it first
	// asked for events, so lay out twice before clicking.
	h.frame(row)
	d := h.frame(row)
	h.click(image.Pt(5, d.Size.Y*3/4))
	h.frame(row)
	if e.Value != "b" {
		t.Errorf("radio value = %q, want b", e.Value)
	}

	var tabs Tabs
	bar := SegmentedControl(h.th, &tabs, "One", "Two", "Three").Layout
	d = h.frame(bar)
	h.click(image.Pt(d.Size.X-10, d.Size.Y/2))
	h.frame(bar)
	if tabs.Selected != 2 || !tabs.Changed() {
		t.Errorf("selected tab = %d, want 2 and a change", tabs.Selected)
	}
	if tabs.Changed() {
		t.Error("Changed should reset after reading")
	}
}

func TestModalDismiss(t *testing.T) {
	h := newHarness(false)
	var m Modal
	var ok widget.Clickable
	dialog := func(gtx layout.Context) layout.Dimensions {
		return Dialog(h.th, &m, "Title", "Message").Layout(gtx, nil, Button(h.th, &ok, "OK").Layout)
	}
	m.Show()
	h.frame(dialog)
	h.frame(dialog)
	// A click on the panel keeps it open.
	h.click(image.Pt(h.size.X/2, h.size.Y*2/5+20))
	h.frame(dialog)
	if !m.Visible() {
		t.Fatal("click inside the panel closed the dialog")
	}
	// A click on the backdrop closes it.
	h.click(image.Pt(5, 5))
	h.frame(dialog)
	h.frame(dialog)
	if m.Visible() {
		t.Fatal("click on the backdrop did not close the dialog")
	}
	// Escape closes it too.
	m.Show()
	h.frame(dialog)
	h.router.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	h.frame(dialog)
	h.frame(dialog)
	if m.Visible() {
		t.Fatal("Escape did not close the dialog")
	}
	// Persistent dialogs ignore both.
	m.Persistent = true
	m.Show()
	h.frame(dialog)
	h.click(image.Pt(5, 5))
	h.router.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	h.frame(dialog)
	h.frame(dialog)
	if !m.Visible() {
		t.Fatal("persistent dialog closed")
	}
}

func TestToastExpires(t *testing.T) {
	h := newHarness(false)
	var q Toaster
	q.PushFor(Info, "Hi", "", time.Second)
	w := Toasts(h.th, &q).Layout
	h.frame(w)
	if q.Len() != 1 {
		t.Fatalf("toasts = %d, want 1", q.Len())
	}
	h.now = h.now.Add(2 * time.Second)
	for i := 0; i < 30; i++ {
		h.frame(w)
	}
	if q.Len() != 0 {
		t.Fatalf("toast did not expire: %d left", q.Len())
	}
}

func TestInitials(t *testing.T) {
	for in, want := range map[string]string{"Ada Lovelace": "AL", "mei": "M", "王小明": "王", "": "?", "a b c": "AB"} {
		if got := initials(in); got != want {
			t.Errorf("initials(%q) = %q, want %q", in, got, want)
		}
	}
}
