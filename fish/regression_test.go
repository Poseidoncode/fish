// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	fishfonts "github.com/Poseidoncode/fish/fish/fonts"
)

// Each test here covers a bug that was found after v0.1.0.

// pointerAt sends one mouse event. Drag is a move with the button held.
func (h *harness) pointerAt(k pointer.Kind, x, y float32) {
	e := pointer.Event{Kind: k, Source: pointer.Mouse, Position: f32.Pt(x, y)}
	if k == pointer.Press || k == pointer.Drag {
		e.Buttons = pointer.ButtonPrimary
	}
	if k == pointer.Drag {
		e.Kind = pointer.Move
	}
	h.router.Queue(e)
}

// frames lays w out n times.
func (h *harness) frames(n int, w layout.Widget) {
	for i := 0; i < n; i++ {
		h.frame(w)
	}
}

func (h *harness) focused(tag any) bool { return h.router.Source().Focused(tag) }

func TestAutocompleteCaseFolding(t *testing.T) {
	h := newHarness(false)
	var a Autocomplete
	w := func(gtx layout.Context) layout.Dimensions {
		return AutocompleteField(h.th, &a, "", "", "ȺȺx").Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(100, 20))
	h.frame(w)
	h.router.Queue(key.EditEvent{Text: "x"})
	h.frames(5, w) // panicked: lower-casing Ⱥ makes it longer
	if !a.Popup.IsOpen() {
		t.Fatal("no suggestions for a matching option")
	}
	for _, c := range []struct {
		s, q       string
		start, end int
	}{
		{"ȺȺx", "x", 4, 5},
		{"ȺȺx", "ⱥX", 2, 5},
		{"Kelvin", "KEL", 0, 3},
		{"\u212aelvin", "kel", 0, 5},
		{"Berlin", "LIN", 3, 6},
	} {
		if start, end := foldIndex(c.s, c.q); start != c.start || end != c.end {
			t.Errorf("foldIndex(%q, %q) = %d, %d; want %d, %d", c.s, c.q, start, end, c.start, c.end)
		}
	}
	if start, _ := foldIndex("Berlin", "x"); start >= 0 {
		t.Errorf("foldIndex found a missing text at %d", start)
	}
}

func TestDialogRestoresOffset(t *testing.T) {
	h := newHarness(false)
	var m Modal
	var c widget.Clickable
	m.Show()
	w := func(gtx layout.Context) layout.Dimensions {
		Dialog(h.th, &m, "T", "M").Layout(gtx, nil)
		gtx.Constraints = layout.Exact(image.Pt(20, 20))
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(20, 20)} })
	}
	for i := 0; i < 40; i++ {
		h.frame(w)
	}
	h.pointerAt(pointer.Move, 10, 10)
	h.frame(w)
	h.frame(w)
	if !c.Hovered() {
		t.Fatal("widget drawn after an open dialog is not where it was laid out")
	}
}

func TestNavigatorReplaceArg(t *testing.T) {
	n := NewNavigator("home")
	n.Push("detail", 1)
	n.Replace("detail", 2)
	if n.Current().Arg != 2 {
		t.Fatalf("Arg = %v, want 2", n.Current().Arg)
	}
	// Arguments that == cannot compare must not panic.
	n.Replace("detail", []int{1})
	n.Replace("detail", []int{2})
	if got := n.Current().Arg.([]int)[0]; got != 2 {
		t.Fatalf("Arg = %v, want [2]", got)
	}
}

func TestBindingWatcherChangesValue(t *testing.T) {
	v := NewValue(0)
	v.Watch(func(x int) {
		if x > 10 {
			v.Set(10)
		}
	})
	b := Binding[int]{Value: v}
	f := 0
	b.Sync(&f)
	f = 50
	for i := 0; i < 5; i++ {
		b.Sync(&f)
	}
	if f != v.Get() {
		t.Fatalf("field %d value %d", f, v.Get())
	}

	name := NewValue("")
	name.Watch(func(s string) {
		if up := strings.ToUpper(s); up != s {
			name.Set(up)
		}
	})
	eb := EditorBinding{Value: name}
	var e widget.Editor
	eb.Sync(&e)
	e.SetText("ab")
	for i := 0; i < 3; i++ {
		eb.Sync(&e)
	}
	if e.Text() != "AB" || name.Get() != "AB" {
		t.Fatalf("editor %q, value %q; want AB", e.Text(), name.Get())
	}
}

func TestMenuBarSkipsDisabled(t *testing.T) {
	h := newHarness(false)
	var m MenuBar
	w := func(gtx layout.Context) layout.Dimensions {
		return MenuBarOf(h.th, &m,
			MenuGroup{Title: "File", Items: []MenuNode{{MenuItem: MenuItem{Label: "Open"}}}},
			MenuGroup{Title: "Edit", Items: []MenuNode{{MenuItem: MenuItem{Label: "Undo", Disabled: true}, ID: "undo"}, {MenuItem: MenuItem{Label: "Redo"}, ID: "redo"}}},
		).Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(20, 20))
	h.frame(w)
	h.frame(w)
	h.key(key.NameRightArrow, key.NameReturn)
	h.frame(w)
	h.frame(w)
	if id, ok := m.Chosen(); !ok || id != "redo" {
		t.Fatalf("Chosen = %q, %v; want redo", id, ok)
	}
}

func TestMenuKeyboard(t *testing.T) {
	for _, still := range []bool{false, true} {
		for _, c := range []struct {
			key  key.Name
			want int
		}{{key.NameDownArrow, 1}, {key.NameUpArrow, 3}} {
			h := newHarness(false)
			if still {
				h.th.Motion.Fast, h.th.Motion.Normal, h.th.Motion.Slow = 0, 0, 0
			}
			var m Menu
			w := func(gtx layout.Context) layout.Dimensions {
				return h.th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
					return DropdownMenu(h.th, &m,
						MenuItem{Label: "off", Disabled: true}, MenuItem{Label: "a"}, MenuItem{Label: "b"},
						MenuItem{Label: "c"}, MenuItem{Label: "off", Disabled: true},
					).Layout(gtx, Label(h.th, "x").Layout)
				})
			}
			h.frames(2, w)
			m.Open()
			h.frames(3, w)
			if !h.focused(&m.keyTag) {
				t.Fatalf("still=%v: an open menu has no keyboard focus", still)
			}
			h.key(c.key, key.NameReturn)
			h.frames(2, w)
			if i, ok := m.Chosen(); !ok || i != c.want {
				t.Errorf("still=%v: %s then Enter chose %d, %v; want %d", still, c.key, i, ok, c.want)
			}
		}
	}
}

func TestSelectKeyboard(t *testing.T) {
	h := newHarness(false)
	s := Select{Selected: -1}
	w := func(gtx layout.Context) layout.Dimensions {
		return h.th.Root(gtx, SelectField(h.th, &s, "", "a", "b", "c").Layout)
	}
	h.frames(2, w)
	h.click(image.Pt(50, 15))
	h.frames(20, w)
	h.key(key.NameUpArrow, key.NameReturn)
	h.frames(3, w)
	if s.Selected != 2 || s.Menu.IsOpen() {
		t.Fatalf("Selected = %d, open = %v; want 2, closed", s.Selected, s.Menu.IsOpen())
	}
}

func TestLongMenuScrolls(t *testing.T) {
	h := newHarness(false)
	var m Menu
	var items []MenuItem
	for i := 0; i < 40; i++ {
		items = append(items, MenuItem{Label: itoa(i)})
	}
	w := func(gtx layout.Context) layout.Dimensions {
		return h.th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			return DropdownMenu(h.th, &m, items...).Layout(gtx, Label(h.th, "x").Layout)
		})
	}
	h.frames(2, w)
	m.Open()
	h.frames(20, w)
	p := &m.list.Position
	if p.Count == 0 || p.Count*36 > h.size.Y {
		t.Fatalf("%d rows of 36 px shown in a window of height %d", p.Count, h.size.Y)
	}
	h.key(key.NameUpArrow) // to the last item
	h.frames(5, w)
	if last := p.First + p.Count - 1; last != 39 || p.OffsetLast < 0 {
		t.Fatalf("last visible row = %d (cut by %d); want 39 in full", last, -p.OffsetLast)
	}
	h.key(key.NameDownArrow) // around to the first item
	h.frames(5, w)
	if p.First != 0 || p.Offset != 0 {
		t.Fatalf("first visible row = %d at offset %d; want 0, 0", p.First, p.Offset)
	}
}

func TestComboCloses(t *testing.T) {
	h := newHarness(false)
	var a Autocomplete
	w := func(gtx layout.Context) layout.Dimensions {
		s := AutocompleteField(h.th, &a, "", "", "one", "two")
		s.ShowAll = true
		return s.Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(100, 20))
	h.frame(w)
	h.frame(w)
	if !a.Popup.IsOpen() {
		t.Fatal("a click did not open the list")
	}
	h.key(key.NameEscape)
	for i := 0; i < 5; i++ {
		h.frame(w)
	}
	if a.Popup.IsOpen() {
		t.Fatal("still open after Escape")
	}
	h.click(image.Pt(100, 20))
	h.frames(3, w)
	if !a.Popup.IsOpen() {
		t.Fatal("a second click did not open the list again")
	}
	h.click(image.Pt(700, 580))
	h.frames(5, w)
	if a.Popup.IsOpen() {
		t.Fatal("still open after a click outside")
	}
}

func TestRangeSliderEqualThumbs(t *testing.T) {
	h := newHarness(false)
	r := RangeSlider{Low: 0.5, High: 0.5}
	w := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = 216
		return RangeSliderOf(h.th, &r).Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	h.pointerAt(pointer.Move, 107, 12)
	h.pointerAt(pointer.Press, 107, 12)
	h.frame(w)
	if r.Changed() || r.Low != 0.5 || r.High != 0.5 {
		t.Fatalf("a press alone changed the range to %v-%v", r.Low, r.High)
	}
	for x := float32(110); x <= 180; x += 10 {
		h.pointerAt(pointer.Drag, x, 12)
		h.frame(w)
	}
	h.pointerAt(pointer.Release, 180, 12)
	h.frame(w)
	if r.High < 0.7 || r.Low != 0.5 {
		t.Fatalf("dragged right, got %v-%v", r.Low, r.High)
	}
}

func TestNestedBoundaryInput(t *testing.T) {
	for _, nested := range []bool{false, true} {
		h := newHarness(false)
		var outer, inner Boundary
		var c widget.Clickable
		clicked := 0
		w := func(gtx layout.Context) layout.Dimensions {
			btn := func(gtx layout.Context) layout.Dimensions {
				for c.Clicked(gtx) {
					clicked++
				}
				return Button(h.th, &c, "OK").Layout(gtx)
			}
			return outer.Layout(gtx, h.th, func(gtx layout.Context) layout.Dimensions {
				if !nested {
					return btn(gtx)
				}
				return inner.Layout(gtx, h.th, btn)
			})
		}
		for i := 0; i < 12; i++ {
			h.frame(w)
		}
		if !outer.Replaying() {
			t.Fatal("not replaying")
		}
		h.click(image.Pt(20, 15))
		for i := 0; i < 5; i++ {
			h.frame(w)
		}
		if !c.Hovered() || clicked != 1 {
			t.Errorf("nested=%v: hovered=%v, clicked=%d; want true, 1", nested, c.Hovered(), clicked)
		}
	}
}

func TestDialogKeepsFocus(t *testing.T) {
	h := newHarness(false)
	var m Modal
	var back, cancel, ok widget.Clickable
	n := 0
	w := func(gtx layout.Context) layout.Dimensions {
		return h.th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			for back.Clicked(gtx) {
				n++
				m.Show()
			}
			g := gtx
			g.Constraints.Min = image.Point{}
			Button(h.th, &back, "Delete").Layout(g)
			return Dialog(h.th, &m, "T", "M").Layout(gtx, nil,
				Button(h.th, &cancel, "Cancel").Layout, Button(h.th, &ok, "OK").Layout)
		})
	}
	h.frames(2, w)
	h.router.MoveFocus(key.FocusForward)
	h.frame(w)
	h.key(key.NameReturn)
	h.frames(4, w)
	if !m.Visible() || n != 1 {
		t.Fatalf("visible=%v n=%d; want the dialog opened once", m.Visible(), n)
	}
	h.key(key.NameReturn)
	h.frames(3, w)
	if n != 1 {
		t.Fatalf("Enter reached the button behind the dialog (n=%d)", n)
	}
	// Tab and Shift+Tab stay inside.
	for _, dir := range []key.FocusDirection{key.FocusForward, key.FocusBackward} {
		seen := map[string]bool{}
		for i := 0; i < 6; i++ {
			h.router.MoveFocus(dir)
			h.frames(3, w)
			switch {
			case h.focused(&back):
				t.Fatalf("focus left the dialog on step %d", i)
			case h.focused(&cancel):
				seen["cancel"] = true
			case h.focused(&ok):
				seen["ok"] = true
			}
		}
		if len(seen) != 2 {
			t.Errorf("direction %v reached only %v", dir, seen)
		}
	}
	// Closing gives focus back.
	h.key(key.NameEscape)
	h.frames(3, w)
	if m.Visible() || !h.focused(&back) {
		t.Fatalf("after Escape: visible=%v, focus back=%v; want false, true", m.Visible(), h.focused(&back))
	}
}

// An app that stops laying out an open dialog must not lose the keyboard.
func TestVanishedDialogReleasesFocus(t *testing.T) {
	h := newHarness(false)
	var m Modal
	var b widget.Clickable
	show := true
	m.Show()
	w := func(gtx layout.Context) layout.Dimensions {
		d := Button(h.th, &b, "Behind").Layout(gtx)
		if show {
			Dialog(h.th, &m, "T", "M").Layout(gtx, nil)
		}
		return d
	}
	h.frames(4, w)
	show = false
	h.frames(3, w)
	h.router.MoveFocus(key.FocusForward)
	h.frames(3, w)
	if !h.focused(&b) {
		t.Fatal("the button cannot take focus after the dialog is gone")
	}
}

func TestEscapeClosesNewestOverlay(t *testing.T) {
	h := newHarness(false)
	var m Modal
	var s Select
	m.Show()
	w := func(gtx layout.Context) layout.Dimensions {
		return Dialog(h.th, &m, "T", "M").Layout(gtx, SelectField(h.th, &s, "", "a", "b").Layout)
	}
	h.frame(w)
	h.frame(w)
	s.Menu.Open()
	h.frame(w)
	h.frame(w)
	h.key(key.NameEscape)
	h.frame(w)
	h.frame(w)
	if !m.Visible() || s.Menu.IsOpen() {
		t.Fatalf("Escape: dialog visible=%v, select open=%v; want only the select closed", m.Visible(), s.Menu.IsOpen())
	}
	h.key(key.NameEscape)
	h.frames(2, w)
	if m.Visible() {
		t.Fatal("a second Escape did not close the dialog")
	}
}

func TestTimePickerFollowsFields(t *testing.T) {
	h := newHarness(false)
	tp := TimePicker{Hour: 9, Minute: 0}
	w := func(gtx layout.Context) layout.Dimensions { return Clock(h.th, &tp).Layout(gtx) }
	h.frame(w)
	h.frame(w)
	tp.Hour, tp.Minute = 14, 30
	h.frame(w)
	h.frame(w)
	if tp.Hour != 14 || tp.Minute != 30 {
		t.Fatalf("got %d:%d", tp.Hour, tp.Minute)
	}
}

func TestTableFollowsData(t *testing.T) {
	h := newHarness(false)
	tb := Table{SortColumn: 0, Selected: -1}
	vals := []int{3, 1, 2}
	w := func(gtx layout.Context) layout.Dimensions {
		s := DataTable(h.th, &tb, []TableColumn{{Title: "N", Sortable: true}}, len(vals), func(gtx layout.Context, r, c int) layout.Dimensions {
			return TableText(h.th, itoa(vals[r]), text.Start)(gtx)
		})
		s.Less = func(a, b, _ int) bool { return vals[a] < vals[b] }
		return s.Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	vals = []int{1, 2, 3}
	h.frame(w)
	h.frame(w)
	var got []int
	for _, i := range tb.order {
		got = append(got, vals[i])
	}
	if got[0] != 1 || got[1] != 2 {
		t.Fatalf("shown order %v", got)
	}
}

func TestColorPickerBlack(t *testing.T) {
	h := newHarness(false)
	var c ColorPicker
	c.SetColor(color.NRGBA{A: 255})
	w := func(gtx layout.Context) layout.Dimensions { return ColorPickerOf(h.th, &c).Layout(gtx) }
	h.frame(w)
	if got := c.Color(); got != (color.NRGBA{A: 255}) {
		t.Fatalf("got %v", got)
	}
}

func TestToastSlidesIn(t *testing.T) {
	h := newHarness(false)
	var q Toaster
	q.Push(Neutral, "Saved", "")
	w := Toasts(h.th, &q).Layout
	at := func() float32 {
		a := h.th.anims.m[animKey{q.toasts[0], slotOpen}]
		if a == nil {
			t.Fatal("no entrance animation")
		}
		if a.to != 1 || a.from != 0 {
			t.Fatalf("animates from %v to %v, want 0 to 1", a.from, a.to)
		}
		return float32(h.now.Sub(a.start)) / float32(a.dur)
	}
	h.frame(w)
	if p := at(); p >= 1 {
		t.Fatalf("entrance already finished in the first frame (%v)", p)
	}
}

func TestSliderKeysRTL(t *testing.T) {
	h := newHarness(false)
	h.th.RTL = true
	f := widget.Float{Value: 0.5}
	w := func(gtx layout.Context) layout.Dimensions { return h.th.Root(gtx, Slider(h.th, &f).Layout) }
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(700, 12))
	h.frame(w)
	h.frame(w)
	byMouse := f.Value
	h.key(key.NameRightArrow)
	h.frame(w)
	h.frame(w)
	if byMouse <= 0.5 || f.Value <= byMouse {
		t.Fatalf("a click on the right gave %v, then Right gave %v; want both to increase", byMouse, f.Value)
	}
}

func TestFabMenuCloses(t *testing.T) {
	h := newHarness(false)
	var m FabMenu
	m.Toggle()
	w := func(gtx layout.Context) layout.Dimensions {
		return FABMenu(h.th, &m, FabMenuItem{Label: "a"}).Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	h.key(key.NameEscape)
	h.frame(w)
	h.frame(w)
	if m.Open() {
		t.Fatal("Escape did not close the FAB menu")
	}
	m.Toggle()
	h.frames(2, w)
	h.click(image.Pt(700, 20))
	h.frames(2, w)
	if m.Open() {
		t.Fatal("a click outside did not close the FAB menu")
	}
}

// On Android an unhandled Back key leaves the app, so a navigator may take
// it only when there is a page to go back to.
func TestNavigatorBackKey(t *testing.T) {
	h := newHarness(false)
	n := NewNavigator("home")
	w := func(gtx layout.Context) layout.Dimensions {
		return NavigatorView(h.th, n, func(gtx layout.Context, r Route) layout.Dimensions {
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}).Layout(gtx)
	}
	back := func() bool {
		h.router.WakeupTime()
		h.router.Queue(key.Event{Name: key.NameBack})
		_, handled := h.router.WakeupTime()
		h.frames(2, w)
		return handled
	}
	h.frames(2, w)
	if back() {
		t.Error("Back was taken at the root")
	}
	n.Push("detail", nil)
	h.frames(60, w)
	if !back() || n.Current().Name != "home" {
		t.Errorf("Back on a pushed page did not return home (at %q)", n.Current().Name)
	}
}

// Run with -race: windows on different goroutines share the icon cache.

func TestIconsInTwoWindows(t *testing.T) {
	ic, _ := widget.NewIcon(icons.ContentAdd)
	var wg sync.WaitGroup
	for g := 0; g < 2; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h := newHarness(false)
			var c widget.Clickable
			for i := 0; i < 50; i++ {
				h.frame(IconButton(h.th, &c, ic, "x").Layout)
			}
		}()
	}
	wg.Wait()
}

func TestAddFallbackFontsCopies(t *testing.T) {
	th := NewTheme()
	base := fishfonts.Collection()
	faces := make([]text.FontFace, 2, 64)
	faces[0] = base[0]
	faces[1].Font.Typeface = "mine"
	th.AddFallbackFonts(base[0])
	th.AddFallbackFonts(faces[:1]...)
	if faces[1].Font.Typeface != "mine" {
		t.Fatal("the caller's array was overwritten")
	}
}

func TestDateFieldClosesOnSameDay(t *testing.T) {
	h := newHarness(false)
	var d DateField
	w := func(gtx layout.Context) layout.Dimensions { return DateInput(h.th, &d, "").Layout(gtx) }
	h.frames(2, w)
	var first time.Time
	for i := 0; i < 2; i++ {
		d.Popup.Open()
		h.frames(3, w)
		d.Picker.days[20].Click()
		h.frames(3, w)
		if d.Popup.IsOpen() {
			t.Fatalf("pick %d left the calendar open", i+1)
		}
		if i == 0 {
			first = d.Picker.Start
		} else if first.IsZero() || d.Picker.Start != first {
			t.Fatalf("picked %v, then %v; want the same day", first, d.Picker.Start)
		}
	}
}

func TestMarkdownFollowsTheme(t *testing.T) {
	h := newHarness(false)
	var m Markdown
	m.SetText("# Title\n\n[link](https://example.com)")
	w := func(gtx layout.Context) layout.Dimensions { return MarkdownView(h.th, &m).Layout(gtx) }
	h.frame(w)
	size, link := m.rendered[0].Size, m.rendered[len(m.rendered)-1].Color
	h.th.SetAccent(Accents[4].Accent)
	h.frame(w)
	if got := m.rendered[len(m.rendered)-1].Color; got == link {
		t.Error("the link kept the old accent")
	}
	body := h.th.Type[Body]
	body.Size *= 2
	h.th.Type[Body] = body
	h.frame(w)
	if got := m.rendered[0].Size; got != 2*size {
		t.Errorf("heading size = %v, want %v", got, 2*size)
	}
}

func TestOpenURLRejectsSchemes(t *testing.T) {
	// Only refused links: others would open a browser.
	for _, u := range []string{"file:///etc/passwd", "-a Calculator", "/etc/passwd", "javascript:alert(1)", "", "x-app://run"} {
		if OpenURL(u) == nil {
			t.Errorf("OpenURL(%q) was not refused", u)
		}
	}
}

func TestInternedForgets(t *testing.T) {
	var m interned[int]
	now := time.Unix(1e6, 0)
	kept := m.get(now, -1)
	for i := 0; i < 1000; i++ {
		now = now.Add(10 * time.Second)
		m.get(now, i)
		if m.get(now, -1) != kept {
			t.Fatalf("the pointer of a key in use changed after %d keys", i)
		}
	}
	if n := len(m.cur) + len(m.old); n > 200 {
		t.Fatalf("%d of 1000 unused keys are kept", n)
	}
}

func TestChineseStringsComplete(t *testing.T) {
	en, zh := EnglishStrings, ChineseStrings
	for _, p := range [][2]string{
		{en.PreviousMonth, zh.PreviousMonth}, {en.NextMonth, zh.NextMonth}, {en.Hue, zh.Hue},
		{en.SaturationBrightness, zh.SaturationBrightness}, {en.Reorder, zh.Reorder},
		{en.Actions, zh.Actions}, {en.Previous, zh.Previous}, {en.Next, zh.Next},
	} {
		if p[0] == "" || p[1] == "" || p[0] == p[1] {
			t.Errorf("untranslated string %q, %q", p[0], p[1])
		}
	}
	day := time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC)
	if got := en.Dates.Day(day); got != "May 4, 2026" {
		t.Errorf("English date %q", got)
	}
	if got := zh.Dates.Day(day); !strings.Contains(got, "年") {
		t.Errorf("Chinese date %q", got)
	}
}

// A 1 px border covers exactly the outermost pixels of its rectangle.
func TestBorderIsSharp(t *testing.T) {
	win, err := headless.NewWindow(40, 40)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	h := newHarness(false)
	h.size = image.Pt(40, 40)
	h.frame(func(gtx layout.Context) layout.Dimensions {
		fillRRect(gtx, image.Rect(0, 0, 40, 40), 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		strokeRRect(gtx, image.Rect(10, 10, 30, 30), 6, 1, color.NRGBA{A: 255})
		return layout.Dimensions{Size: h.size}
	})
	if err := win.Frame(&h.ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	if err := win.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	for x, dark := range map[int]bool{9: false, 10: true, 11: false, 28: false, 29: true, 30: false} {
		if g := img.RGBAAt(x, 20).G; dark && g > 20 || !dark && g < 235 {
			t.Errorf("pixel %d has gray level %d, dark should be %v", x, g, dark)
		}
	}
}
