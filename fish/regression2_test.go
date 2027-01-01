// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/widget"
)

// Each test here covers a bug that was found after v0.2.0.

func (h *harness) root(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return h.th.Root(gtx, w) }
}

func fixed(w, hh int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(w, hh)} }
}

// A dialog that fades out takes no more clicks.
func TestDialogClosingTakesNoClicks(t *testing.T) {
	h := newHarness(false)
	var m Modal
	var ok widget.Clickable
	n := 0
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		for ok.Clicked(gtx) {
			n++
			m.Hide()
		}
		return Dialog(h.th, &m, "Delete?", "Sure").Layout(gtx, nil, Button(h.th, &ok, "Delete").Layout)
	})
	m.Show()
	h.frames(30, w)
	var p image.Point
	for y := 200; y < 400 && n == 0; y += 8 {
		p = image.Pt(560, y)
		h.click(p)
		h.frames(2, w)
	}
	if n != 1 {
		t.Fatalf("setup: n=%d", n)
	}
	h.frames(3, w)
	h.click(p)
	h.frames(3, w)
	if n != 1 {
		t.Errorf("action fired %d times", n)
	}
}

// A menu that fades out takes no more clicks.
func TestMenuClosingTakesNoClicks(t *testing.T) {
	h := newHarness(false)
	var m Menu
	var c widget.Clickable
	n := 0
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		for c.Clicked(gtx) {
			m.Popup.Toggle()
		}
		gtx.Constraints.Min = image.Point{}
		d := DropdownMenu(h.th, &m, MenuItem{Label: "Delete"}).Layout(gtx, Button(h.th, &c, "Menu").Layout)
		if _, ok := m.Chosen(); ok {
			n++
		}
		return d
	})
	h.frames(3, w)
	h.click(image.Pt(20, 20))
	h.frames(20, w)
	h.click(image.Pt(60, 70))
	h.frames(2, w)
	h.click(image.Pt(60, 70))
	h.frames(4, w)
	if n != 1 {
		t.Errorf("menu item fired %d times", n)
	}
}

// Tall dialog content leaves room for the actions.
func TestDialogKeepsActionsVisible(t *testing.T) {
	h := newHarness(false)
	var m Modal
	m.Show()
	var got layout.Constraints
	var l layout.List
	l.Axis = layout.Vertical
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		return Dialog(h.th, &m, "T", "M").Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return l.Layout(gtx, 100, func(gtx layout.Context, i int) layout.Dimensions { return fixed(100, 40)(gtx) })
		}, func(gtx layout.Context) layout.Dimensions {
			got = gtx.Constraints
			return fixed(80, 40)(gtx)
		})
	})
	h.frames(30, w)
	if got.Max.Y < 40 {
		t.Errorf("actions get max height %d", got.Max.Y)
	}
}

// Back closes an open dialog and leaves the page behind it alone.
func TestBackClosesDialogFirst(t *testing.T) {
	h := newHarness(false)
	var m Modal
	nav := NewNavigator("home")
	nav.Push("detail", nil)
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		NavigatorView(h.th, nav, func(gtx layout.Context, r Route) layout.Dimensions {
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}).Layout(gtx)
		return Dialog(h.th, &m, "T", "M").Layout(gtx, nil)
	})
	h.frames(30, w)
	m.Show()
	h.frames(30, w)
	h.key(key.NameBack)
	h.frames(3, w)
	if m.Visible() || nav.Depth() != 2 {
		t.Errorf("Back: dialog visible=%v depth=%d; want false, 2", m.Visible(), nav.Depth())
	}
}

// Sheet content gets no more height than is visible.
func TestSheetContentFits(t *testing.T) {
	h := newHarness(false)
	var s Sheet
	s.Show()
	var got int
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		return BottomSheet(h.th, &s, "T").Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			got = gtx.Constraints.Max.Y
			return layout.Dimensions{Size: gtx.Constraints.Max}
		})
	})
	h.frames(40, w)
	avail := 600*9/10 - 22 - 2*24
	if got > avail {
		t.Errorf("content may use %d px but at most %d are visible (title not counted)", got, avail)
	}
	var side Sheet
	side.Show()
	w = h.root(func(gtx layout.Context) layout.Dimensions {
		return SideSheet(h.th, &side, "T").Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			got = gtx.Constraints.Max.Y
			return layout.Dimensions{Size: gtx.Constraints.Max}
		})
	})
	h.frames(40, w)
	if got > 600-2*24 {
		t.Errorf("side sheet content may use %d px but at most %d are visible", got, 600-2*24)
	}
}

func smallTable(h *harness, tb *Table) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max = image.Pt(400, 300)
		return DataTable(h.th, tb, []TableColumn{{Title: "A"}}, 20, func(gtx layout.Context, r, c int) layout.Dimensions {
			return TableText(h.th, "x", 0)(gtx)
		}).Layout(gtx)
	}
}

// Arrow keys work in a table whose Boundary could replay.
func TestTableKeysInBoundary(t *testing.T) {
	for _, cached := range []bool{false, true} {
		h := newHarness(false)
		tb := Table{Selected: -1, SortColumn: -1}
		var b Boundary
		inner := smallTable(h, &tb)
		w := h.root(func(gtx layout.Context) layout.Dimensions {
			if cached {
				return b.Layout(gtx, h.th, inner)
			}
			return inner(gtx)
		})
		h.frames(5, w)
		h.pointerAt(pointer.Move, 100, 60)
		h.frames(3, w)
		h.click(image.Pt(100, 60))
		h.frames(3, w)
		before := tb.Selected
		h.pointerAt(pointer.Move, 700, 500)
		h.frames(40, w)
		h.key(key.NameDownArrow)
		h.frames(5, w)
		if before < 0 {
			t.Fatal("setup: nothing selected")
		}
		if tb.Selected != before+1 {
			t.Errorf("cached=%v: Down moved selection %d -> %d (replaying=%v)", cached, before, tb.Selected, b.Replaying())
		}
	}
}

// Shift+Tab does not reach a table behind a dialog.
func TestDialogKeepsFocusFromTable(t *testing.T) {
	h := newHarness(false)
	tb := Table{Selected: 0, SortColumn: -1}
	var m Modal
	var ok widget.Clickable
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		smallTable(h, &tb)(gtx)
		return Dialog(h.th, &m, "T", "M").Layout(gtx, nil, Button(h.th, &ok, "OK").Layout)
	})
	h.frames(3, w)
	m.Show()
	h.frames(30, w)
	for i := 0; i < 10; i++ {
		h.router.MoveFocus(key.FocusBackward)
		h.frames(4, w)
		if h.focused(&tb.focusKey) {
			h.key(key.NameDownArrow)
			h.frames(2, w)
			t.Errorf("Shift+Tab step %d focused the table behind the dialog; Down moved selection to %d", i, tb.Selected)
			return
		}
	}
}

// Arrow keys work in a tree whose Boundary could replay.
func TestTreeKeysInBoundary(t *testing.T) {
	h := newHarness(false)
	var tr Tree
	roots := []*TreeNode{{Label: "a"}, {Label: "b"}, {Label: "c"}}
	var b Boundary
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		return b.Layout(gtx, h.th, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max = image.Pt(300, 200)
			return TreeView(h.th, &tr, roots...).Layout(gtx)
		})
	})
	h.pointerAt(pointer.Move, 100, 15)
	h.frames(3, w)
	h.click(image.Pt(100, 15))
	h.frames(3, w)
	h.pointerAt(pointer.Move, 700, 500)
	h.frames(40, w)
	h.key(key.NameDownArrow)
	h.frames(5, w)
	if tr.Selected != roots[1] {
		t.Errorf("Down did not move the tree selection (selected a=%v, replaying=%v)", tr.Selected == roots[0], b.Replaying())
	}
}

// Two key presses in one frame both count.
func TestTreeTwoKeysInOneFrame(t *testing.T) {
	h := newHarness(false)
	var tr Tree
	roots := []*TreeNode{{Label: "a"}, {Label: "b"}, {Label: "c"}}
	w := h.root(func(gtx layout.Context) layout.Dimensions { return TreeView(h.th, &tr, roots...).Layout(gtx) })
	h.frames(3, w)
	h.click(image.Pt(100, 15))
	h.frames(3, w)
	h.key(key.NameDownArrow, key.NameDownArrow)
	h.frames(4, w)
	if tr.Selected != roots[2] {
		t.Errorf("two Downs in one frame moved to b=%v", tr.Selected == roots[1])
	}
}

func nestedMenuBar(h *harness, m *MenuBar) layout.Widget {
	deep := func(p string) []MenuNode {
		return []MenuNode{
			{MenuItem: MenuItem{Label: "x" + p}, Children: []MenuNode{{MenuItem: MenuItem{Label: p + "-leaf"}}}},
		}
	}
	return func(gtx layout.Context) layout.Dimensions {
		return MenuBarOf(h.th, m,
			MenuGroup{Title: "File", Items: []MenuNode{
				{MenuItem: MenuItem{Label: "A"}, Children: deep("a")},
				{MenuItem: MenuItem{Label: "B"}, Children: deep("b")},
				{MenuItem: MenuItem{Label: "C"}},
				{MenuItem: MenuItem{Label: "D"}},
			}},
			MenuGroup{Title: "Edit", Items: []MenuNode{{MenuItem: MenuItem{Label: "Copy"}}}},
			MenuGroup{Title: "View", Items: []MenuNode{{MenuItem: MenuItem{Label: "Zoom"}}}},
		).Layout(gtx)
	}
}

// A pointer resting on a title does not undo the arrow keys.
func TestMenuBarArrowWithRestingPointer(t *testing.T) {
	h := newHarness(false)
	var m MenuBar
	w := h.root(nestedMenuBar(h, &m))
	h.frames(3, w)
	h.click(image.Pt(20, 20))
	h.frames(3, w)
	if m.open != 1 {
		t.Fatalf("setup open=%d", m.open)
	}
	h.key(key.NameRightArrow)
	h.frame(w)
	first := m.open
	h.frames(5, w)
	// First item of File has children, so Right without a highlight goes to Edit.
	if m.open != 2 {
		t.Errorf("Right arrow: open right after=%d, later=%d; want 2", first, m.open)
	}
}

// A pointer resting on an item does not undo the arrow keys.
func TestMenuBarDownWithRestingPointer(t *testing.T) {
	h := newHarness(false)
	var m MenuBar
	w := h.root(nestedMenuBar(h, &m))
	h.frames(3, w)
	h.click(image.Pt(20, 20))
	h.frames(20, w)
	h.pointerAt(pointer.Move, 60, 65)
	h.frames(3, w)
	if m.hl[0] != 0 {
		t.Fatalf("setup hl=%v", m.hl)
	}
	h.key(key.NameDownArrow)
	h.frames(3, w)
	if m.hl[0] != 1 {
		t.Errorf("Down with a resting pointer: highlight=%d, want 1", m.hl[0])
	}
}

// Moving to another submenu closes the nested one.
func TestMenuBarClosesNestedSubmenu(t *testing.T) {
	h := newHarness(false)
	var m MenuBar
	w := h.root(nestedMenuBar(h, &m))
	h.frames(3, w)
	m.Open(0, 0, 0) // File > A > xa
	h.frames(20, w)
	h.pointerAt(pointer.Move, 60, 50+36+10) // hover B
	h.frames(20, w)
	if m.sub[0] != 1 {
		t.Fatalf("setup sub=%v", m.sub)
	}
	if len(m.sub) > 1 && m.sub[1] >= 0 {
		t.Errorf("hovering B also opened its nested submenu: sub=%v", m.sub)
	}
}

// The menu bar gives the focus back when it closes.
func TestMenuBarRestoresFocus(t *testing.T) {
	h := newHarness(false)
	var m MenuBar
	var e widget.Editor
	bar := nestedMenuBar(h, &m)
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(bar), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return TextField(h.th, &e, "Name", "").Layout(gtx)
		}))
	})
	h.frames(3, w)
	h.router.Source().Execute(key.FocusCmd{Tag: &e})
	h.frames(3, w)
	if !h.focused(&e) {
		t.Fatal("setup: editor has no focus")
	}
	h.click(image.Pt(20, 20))
	h.frames(3, w)
	h.key(key.NameEscape)
	h.frames(5, w)
	if m.open != 0 {
		t.Fatal("setup: menu still open")
	}
	if !h.focused(&e) {
		t.Errorf("editor focus not restored after the menu bar closed")
	}
}

// The clear button works while suggestions are open.
func TestSearchClearWithSuggestions(t *testing.T) {
	h := newHarness(false)
	h.size = image.Pt(500, 600)
	var s Search
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		return SearchBar(h.th, &s, "Search", "apple", "apricot").Layout(gtx)
	})
	h.frames(3, w)
	h.click(image.Pt(100, 24))
	h.frames(3, w)
	s.Editor.SetText("ap")
	h.frames(20, w)
	if !s.Popup.IsOpen() {
		t.Fatal("setup: popup closed")
	}
	h.click(image.Pt(500-8-15, 24))
	h.frames(3, w)
	if s.Editor.Text() != "" {
		t.Errorf("clear button ignored while suggestions are open; text=%q open=%v", s.Editor.Text(), s.Popup.IsOpen())
	}
}

// Down and Enter pick a search suggestion.
func TestSearchArrowKeys(t *testing.T) {
	h := newHarness(false)
	var s Search
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		return SearchBar(h.th, &s, "Search", "apple", "apricot").Layout(gtx)
	})
	h.frames(3, w)
	h.click(image.Pt(100, 24))
	h.frames(5, w)
	h.key(key.NameDownArrow, key.NameReturn)
	h.frames(5, w)
	if q, _ := s.Submitted(); q != "apple" {
		t.Errorf("Down+Enter submitted %q, want apple", q)
	}
}

// A swipe that the system cancels does not dismiss the row.
func TestSwipeCancelKeepsRow(t *testing.T) {
	h := newHarness(false)
	var s Swipe
	gone := false
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max = image.Pt(400, 60)
		d := SwipeToDismiss(h.th, &s, fixed(400, 60)).Layout(gtx)
		gone = gone || s.Dismissed()
		return d
	})
	h.frames(3, w)
	h.pointerAt(pointer.Press, 350, 30)
	h.frame(w)
	for x := float32(330); x > 50; x -= 40 {
		h.pointerAt(pointer.Drag, x, 30)
		h.frame(w)
	}
	h.router.Queue(pointer.Event{Kind: pointer.Cancel})
	h.frames(60, w)
	if gone {
		t.Errorf("a cancelled swipe dismissed the row")
	}
}

// Grids start at the right in right-to-left layout.
func TestGridRTL(t *testing.T) {
	h := newHarness(false)
	var a, b widget.Clickable
	na, nb := 0, 0
	w := func(gtx layout.Context) layout.Dimensions {
		gtx.Locale = system.Locale{Language: "ar", Direction: system.RTL}
		for a.Clicked(gtx) {
			na++
		}
		for b.Clicked(gtx) {
			nb++
		}
		cell := func(c *widget.Clickable) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions { return c.Layout(gtx, fixed(400, 50)) }
		}
		return Grid(gtx, 2, 0, cell(&a), cell(&b))
	}
	h.frames(2, w)
	h.click(image.Pt(700, 20))
	h.frames(2, w)
	if na != 1 {
		t.Errorf("first grid cell is not on the right in RTL (first=%d second=%d)", na, nb)
	}
}

// A loading button takes no clicks.
func TestLoadingButtonTakesNoClicks(t *testing.T) {
	h := newHarness(false)
	var c widget.Clickable
	n := 0
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		for c.Clicked(gtx) {
			n++
		}
		b := Button(h.th, &c, "Save")
		b.Loading = true
		gtx.Constraints.Min = image.Point{}
		return b.Layout(gtx)
	})
	h.frames(3, w)
	h.click(image.Pt(15, 15))
	h.frames(3, w)
	if n != 0 {
		t.Errorf("a loading button reported %d clicks", n)
	}
}

// Escape in a time field keeps the earlier time.
func TestTimeFieldEscapeRestores(t *testing.T) {
	h := newHarness(false)
	tf := TimeField{Set: true}
	tf.Picker.Hour = 9
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = 300
		return TimeInput(h.th, &tf, "").Layout(gtx)
	})
	h.frames(3, w)
	tf.Popup.Open()
	h.frames(20, w)
	h.router.Source().Execute(key.FocusCmd{Tag: &tf.Picker.hours})
	h.frames(3, w)
	h.key(key.NameDownArrow)
	h.frames(20, w)
	h.key(key.NameEscape)
	h.frames(20, w)
	if tf.Popup.IsOpen() {
		t.Fatal("setup: still open")
	}
	if tf.Picker.Hour != 9 {
		t.Errorf("Escape kept the changed hour %d, want 9", tf.Picker.Hour)
	}
}

// A button that was loading has its focus back afterwards.
func TestLoadingButtonKeepsFocus(t *testing.T) {
	h := newHarness(false)
	var c widget.Clickable
	loading := false
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		b := Button(h.th, &c, "Save")
		b.Loading = loading
		return b.Layout(gtx)
	})
	h.frames(3, w)
	h.router.Source().Execute(key.FocusCmd{Tag: &c})
	h.frames(3, w)
	loading = true
	h.frames(5, w)
	if !h.focused(loadingKey{&c}) {
		t.Error("the loading button lost the focus")
	}
	loading = false
	h.frames(5, w)
	if !h.focused(&c) {
		t.Error("the focus did not return to the button")
	}
}

// Dragging closes a sheet, but not a persistent one.
func TestPersistentSheetIgnoresDrag(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		h := newHarness(false)
		s := Sheet{Persistent: persistent}
		s.Show()
		w := h.root(func(gtx layout.Context) layout.Dimensions {
			return BottomSheet(h.th, &s, "").Layout(gtx, fixed(200, 300))
		})
		h.frames(60, w)
		top := float32(600 - (300 + 2*24 + 22))
		h.pointerAt(pointer.Press, 400, top+10)
		h.frame(w)
		for y := top + 30; y < top+200; y += 40 {
			h.pointerAt(pointer.Drag, 400, y)
			h.frame(w)
		}
		h.pointerAt(pointer.Release, 400, top+190)
		h.frames(3, w)
		if s.Visible() != persistent {
			t.Errorf("persistent=%v: visible=%v after dragging", persistent, s.Visible())
		}
	}
}

// Tabs that don't fit scroll, and the selected one is brought into view.
func TestTabBarScrolls(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		h := newHarness(false)
		h.th.RTL = rtl
		h.size = image.Pt(300, 100)
		var tabs Tabs
		labels := []string{"Overview", "Buttons", "Forms", "Pickers", "Navigation", "Structure", "Data"}
		var size image.Point
		w := h.root(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			d := TabBar(h.th, &tabs, labels...).Layout(gtx)
			size = d.Size
			return d
		})
		h.frames(3, w)
		if size.X > 300 {
			t.Errorf("rtl=%v: the tab bar is %d wide in a space of 300", rtl, size.X)
		}
		first := tabs.offset
		tabs.Selected = len(labels) - 1
		h.frames(30, w)
		if tabs.offset == first {
			t.Errorf("rtl=%v: the last tab was not scrolled into view", rtl)
		}
		// The last tab is now at the far edge.
		tabs.Selected = len(labels) - 2
		h.frames(30, w)
		tabs.offset = map[bool]int{false: 1 << 20, true: 0}[rtl]
		h.frames(3, w)
		h.click(image.Pt(map[bool]int{false: 280, true: 20}[rtl], 20))
		h.frames(3, w)
		if tabs.Selected != len(labels)-1 {
			t.Errorf("rtl=%v: a click on the last tab selected %d", rtl, tabs.Selected)
		}
	}
}

// A wheel turned back right after a turn away from either end moves the
// tabs back, and so does the first turn after a tab was scrolled into
// view.
func TestTabBarWheelBack(t *testing.T) {
	h := newHarness(false)
	h.size = image.Pt(300, 100)
	var tabs Tabs
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		return TabBar(h.th, &tabs, "Overview", "Buttons", "Forms", "Pickers", "Navigation", "Structure", "Data").Layout(gtx)
	})
	h.frames(3, w)
	wheel := func(turn int) {
		h.router.Queue(pointer.Event{
			Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(150, 20), Scroll: f32.Pt(float32(turn), 0),
		})
		h.frame(w)
	}
	wheel(1 << 20)
	end := tabs.offset
	if end < 100 {
		t.Fatalf("the tab bar scrolls by %d only", end)
	}
	for i, tc := range []struct{ turn, want int }{
		{-30, end - 30},
		{30, end},
		{-1 << 20, 0},
		{30, 30},
		{-30, 0},
	} {
		wheel(tc.turn)
		if tabs.offset != tc.want {
			t.Fatalf("turn %d, by %d: the tabs are at %d, want %d", i, tc.turn, tabs.offset, tc.want)
		}
	}
	// The last tab is scrolled into view, and the wheel turned back in
	// the next frame.
	tabs.Selected = 6
	h.frame(w)
	if tabs.offset != end {
		t.Fatalf("with the last tab selected the tabs are at %d, want %d", tabs.offset, end)
	}
	wheel(-60)
	if want := end - 60; tabs.offset != want {
		t.Errorf("after the jump to the last tab: the tabs are at %d, want %d", tabs.offset, want)
	}
}

// Wrapped rows start at the right in right-to-left layout.
func TestWrapRTL(t *testing.T) {
	h := newHarness(false)
	h.th.RTL = true
	var c widget.Clickable
	n := 0
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		for c.Clicked(gtx) {
			n++
		}
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return Wrap(gtx, 0, func(gtx layout.Context) layout.Dimensions { return c.Layout(gtx, fixed(100, 40)) }, fixed(100, 40))
	})
	h.frames(3, w)
	h.click(image.Pt(750, 20))
	h.frames(3, w)
	if n != 1 {
		t.Error("the first item is not at the right edge")
	}
}

// A table forgets the state of rows that are far out of view.
func TestTablePrunesRows(t *testing.T) {
	h := newHarness(false)
	tb := Table{Selected: -1, SortColumn: -1}
	w := h.root(func(gtx layout.Context) layout.Dimensions {
		return DataTable(h.th, &tb, []TableColumn{{Title: "A"}}, 5000, func(gtx layout.Context, r, c int) layout.Dimensions {
			return TableText(h.th, "x", 0)(gtx)
		}).Layout(gtx)
	})
	for first := 0; first < 4900; first += 10 {
		tb.List.Position = layout.Position{First: first, BeforeEnd: true}
		h.frame(w)
	}
	if n := len(tb.rows); n > 200 {
		t.Errorf("the table keeps %d rows", n)
	}
}

// Focus is visible on widgets that Gio clips to their own size.
func TestFocusIsVisible(t *testing.T) {
	const width, height = 200, 80
	win, err := headless.NewWindow(width, height)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	for name, widgetOf := range map[string]func(th *Theme, c *widget.Clickable) layout.Widget{
		"button": func(th *Theme, c *widget.Clickable) layout.Widget { return Button(th, c, "Save").Layout },
		"link":   func(th *Theme, c *widget.Clickable) layout.Widget { return Hyperlink(th, c, "Link").Layout },
		"item":   func(th *Theme, c *widget.Clickable) layout.Widget { return ListItem(th, c, "Title", "Sub").Layout },
		"chip":   func(th *Theme, c *widget.Clickable) layout.Widget { return AssistChip(th, c, nil, "Chip").Layout },
	} {
		h := newHarness(false)
		h.size = image.Pt(width, height)
		var c widget.Clickable
		inner := widgetOf(h.th, &c)
		w := func(gtx layout.Context) layout.Dimensions {
			paint.Fill(gtx.Ops, h.th.Scheme.Surface)
			gtx.Constraints.Min = image.Point{}
			return layout.UniformInset(12).Layout(gtx, inner)
		}
		shot := func() *image.RGBA {
			h.frames(30, w)
			if err := win.Frame(&h.ops); err != nil {
				t.Fatal(err)
			}
			img := image.NewRGBA(image.Rect(0, 0, width, height))
			if err := win.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			return img
		}
		before := shot()
		h.router.MoveFocus(key.FocusForward)
		after := shot()
		changed := 0
		for i := 0; i < len(before.Pix); i += 4 {
			if d := int(before.Pix[i]) - int(after.Pix[i]); d > 20 || d < -20 {
				changed++
			}
		}
		if changed < 100 {
			t.Errorf("%s: focus changes only %d pixels", name, changed)
		}
	}
}
