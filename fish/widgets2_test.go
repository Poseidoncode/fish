// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/widget"
)

// TestLayoutAllMore lays out the components added to match Material 3.
func TestLayoutAllMore(t *testing.T) {
	var (
		c       widget.Clickable
		fm      FabMenu
		split   SplitButton
		group   ButtonGroup
		menu    Menu
		sel     Select
		dp      DatePicker
		df      DateField
		wheel   Wheel
		tp      TimePicker
		tf      TimeField
		tabs    Tabs
		car     Carousel
		sheet   Sheet
		rs      RangeSlider
		chip    InputChip
		search  Search
		toaster Toaster
	)
	fm.Toggle()
	menu.Open()
	df.Popup.Open()
	tf.Popup.Open()
	sheet.Show()
	search.Popup.Open()
	toaster.PushAction(Neutral, "Archived", "", "Undo", "u")
	items := []MenuItem{{Label: "One"}, {Divider: true}, {Label: "Two", Danger: true, Shortcut: "Del"}}
	for _, dark := range []bool{false, true} {
		h := newHarness(dark)
		th := h.th
		widgets := map[string]layout.Widget{
			"FAB":         FAB(th, &c, nil, "Add").Layout,
			"ExtendedFAB": ExtendedFAB(th, &c, nil, "Compose").Layout,
			"FabMenu":     FABMenu(th, &fm, FabMenuItem{Label: "Photo"}, FabMenuItem{Label: "Note"}).Layout,
			"SplitButton": SplitButtonOf(th, &split, "Send", items...).Layout,
			"ButtonGroup": ButtonGroupOf(th, &group, "A", "B", "C").Layout,
			"Select":      SelectField(th, &sel, "Pick", "x", "y").Layout,
			"Calendar":    Calendar(th, &dp).Layout,
			"DateInput":   DateInput(th, &df, "Date").Layout,
			"ScrollField": ScrollField(th, &wheel, "a", "b", "c").Layout,
			"Clock":       Clock(th, &tp).Layout,
			"TimeInput":   TimeInput(th, &tf, "Time").Layout,
			"AppBar":      TopAppBar(th, "Title").Layout,
			"AppBarLarge": AppBarStyle{Title: "Large", Size: AppBarLarge, th: th}.Layout,
			"Toolbar":     FloatingToolbar(th, Text(th, Body, "x").Layout).Layout,
			"Docked":      DockedToolbar(th, Text(th, Body, "x").Layout).Layout,
			"NavBar":      NavigationBar(th, &tabs, Destination{Label: "Home"}, Destination{Label: "Inbox", Badge: "3"}).Layout,
			"NavRail":     NavigationRail(th, &tabs, Destination{Label: "Home"}, Destination{Label: "Inbox", Badge: "•"}).Layout,
			"Carousel":    CarouselOf(th, &car, 5, func(gtx layout.Context, i int) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Min} }).Layout,
			"RangeSlider": RangeSliderOf(th, &rs).Layout,
			"AssistChip":  AssistChip(th, &c, nil, "Help").Layout,
			"Suggestion":  SuggestionChip(th, &c, "Maybe").Layout,
			"EntryChip":   EntryChip(th, &chip, "Ada").Layout,
			"SearchBar":   SearchBar(th, &search, "Search", "alpha", "beta").Layout,
			"Toasts":      Toasts(th, &toaster).Layout,
			"Menu": func(gtx layout.Context) layout.Dimensions {
				return DropdownMenu(th, &menu, items...).Layout(gtx, Text(th, Body, "Anchor").Layout)
			},
			"BottomSheet": func(gtx layout.Context) layout.Dimensions {
				return BottomSheet(th, &sheet, "Share").Layout(gtx, Text(th, Body, "x").Layout)
			},
			"SideSheet": func(gtx layout.Context) layout.Dimensions {
				return SideSheet(th, &sheet, "Filters").Layout(gtx, Text(th, Body, "x").Layout)
			},
			"Drawer": func(gtx layout.Context) layout.Dimensions {
				return NavigationDrawer(th, &sheet).Layout(gtx, Text(th, Body, "x").Layout)
			},
			"RichTooltip": func(gtx layout.Context) layout.Dimensions {
				return RichTooltip(th, &c, "T", "Body").Layout(gtx, Text(th, Body, "Anchor").Layout)
			},
			"Glyph": Glyph(GlyphCalendar, 24, th.Scheme.Text),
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

func TestMenuChoose(t *testing.T) {
	h := newHarness(false)
	var m Menu
	items := []MenuItem{{Label: "One"}, {Label: "Two"}, {Label: "Three"}}
	w := func(gtx layout.Context) layout.Dimensions {
		return DropdownMenu(h.th, &m, items...).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(100, 30)}
		})
	}
	m.Open()
	h.frame(w)
	h.frame(w)
	// Rows are 36dp tall below a 6dp gap and 6dp padding; pick the second.
	h.click(image.Pt(20, 30+6+6+36+18))
	h.frame(w)
	if i, ok := m.Chosen(); !ok || i != 1 {
		t.Fatalf("Chosen = %d, %v; want 1, true", i, ok)
	}
	if m.IsOpen() {
		t.Error("menu stayed open after a choice")
	}
	// A click outside closes without a choice.
	m.Open()
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(700, 500))
	h.frame(w)
	if m.IsOpen() {
		t.Error("click outside did not close the menu")
	}
	if _, ok := m.Chosen(); ok {
		t.Error("click outside chose an item")
	}
}

func TestCalendarPick(t *testing.T) {
	h := newHarness(false)
	var d DatePicker
	d.ShowMonth(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	w := func(gtx layout.Context) layout.Dimensions {
		c := Calendar(h.th, &d)
		c.Today = time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)
		return c.Layout(gtx)
	}
	h.frame(w)
	d0 := h.frame(w)
	// December 2026 starts on a Tuesday; the grid starts on Sunday Nov 29.
	// Row 0 is the header (34dp + 4) and weekday row (24 + 4).
	gridTop := d0.Size.Y - 6*40
	pick := func(row, col int) {
		h.click(image.Pt(col*40+20, gridTop+row*40+20))
		h.frame(w)
	}
	pick(1, 3) // Wednesday Dec 9
	if want := time.Date(2026, 12, 9, 0, 0, 0, 0, time.Local); !d.Start.Equal(want) || !d.Changed() {
		t.Fatalf("Start = %v, want %v", d.Start, want)
	}
	d.Range = true
	pick(2, 0) // Sunday Dec 13 ends the range
	if want := time.Date(2026, 12, 13, 0, 0, 0, 0, time.Local); !d.End.Equal(want) {
		t.Fatalf("End = %v, want %v", d.End, want)
	}
}

func TestWheelTap(t *testing.T) {
	h := newHarness(false)
	var wh Wheel
	w := ScrollField(h.th, &wh, "a", "b", "c", "d", "e").Layout
	h.frame(w)
	d := h.frame(w)
	// Tap the row just below the middle.
	h.click(image.Pt(d.Size.X/2, d.Size.Y/2+36))
	for i := 0; i < 40; i++ {
		h.frame(w)
	}
	if wh.Selected != 1 || !wh.Changed() {
		t.Fatalf("Selected = %d, want 1", wh.Selected)
	}
}

func TestButtonGroupAndChips(t *testing.T) {
	h := newHarness(false)
	var g ButtonGroup
	w := ButtonGroupOf(h.th, &g, "One", "Two").Layout
	h.frame(w)
	d := h.frame(w)
	h.click(image.Pt(d.Size.X-10, d.Size.Y/2))
	h.frame(w)
	if g.Index() != 1 || !g.Changed() {
		t.Fatalf("selected %d, want 1", g.Index())
	}

	var c InputChip
	cw := EntryChip(h.th, &c, "Ada").Layout
	h.frame(cw)
	d = h.frame(cw)
	h.click(image.Pt(d.Size.X-14, d.Size.Y/2))
	h.frame(cw)
	if !c.Removed() {
		t.Fatal("remove button did not report")
	}
}

func TestSheetDismiss(t *testing.T) {
	h := newHarness(false)
	var s Sheet
	w := func(gtx layout.Context) layout.Dimensions {
		return SideSheet(h.th, &s, "Filters").Layout(gtx, Text(h.th, Body, "x").Layout)
	}
	s.Show()
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(h.size.X-20, 300)) // inside the panel
	h.frame(w)
	if !s.Visible() {
		t.Fatal("click inside the sheet closed it")
	}
	h.click(image.Pt(20, 300)) // on the scrim
	h.frame(w)
	if s.Visible() {
		t.Fatal("click on the scrim did not close the sheet")
	}
}

func TestRangeSliderDrag(t *testing.T) {
	h := newHarness(false)
	r := RangeSlider{Low: 0.2, High: 0.8}
	w := RangeSliderOf(h.th, &r).Layout
	h.frame(w)
	h.frame(w)
	// Drag the high thumb (x = 8 + 784*0.8) to the middle.
	from := f32.Pt(8+784*0.8, 12)
	to := f32.Pt(8+784*0.5, 12)
	h.router.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: from},
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: to},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: to},
	)
	h.frame(w)
	if r.High < 0.48 || r.High > 0.52 || r.Low != 0.2 || !r.Changed() {
		t.Fatalf("Low, High = %v, %v; want 0.2, 0.5", r.Low, r.High)
	}
}

func TestToastAction(t *testing.T) {
	h := newHarness(false)
	var q Toaster
	q.PushAction(Neutral, "Archived", "", "Undo", "undo")
	w := Toasts(h.th, &q).Layout
	for i := 0; i < 40; i++ {
		h.frame(w) // let the toast slide in
	}
	// The toast is 340dp wide at the bottom right with a 24dp margin; the
	// action button sits left of the 22dp close button.
	x := h.size.X - 24 - 16 - 22 - 8 - 20
	y := h.size.Y - 24 - 16 - 10
	h.click(image.Pt(x, y))
	h.frame(w)
	if k, ok := q.Action(); !ok || k != "undo" {
		t.Fatalf("Action = %q, %v; want undo", k, ok)
	}
}
