// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/widget"
)

func (h *harness) key(names ...key.Name) {
	for _, n := range names {
		h.router.Queue(key.Event{Name: n, State: key.Press}, key.Event{Name: n, State: key.Release})
	}
}

// TestLayoutAllNew lays out the newer components under every theme
// variant: light and dark, high contrast, compact and right-to-left.
func TestLayoutAllNew(t *testing.T) {
	var (
		table    Table
		tree     Tree
		exp      [2]Expander
		reorder  Reorder
		swipe    Swipe
		rich     RichTextState
		md       Markdown
		link     widget.Clickable
		menuBar  MenuBar
		picker   ColorPicker
		colorFld ColorField
		file     widget.Clickable
		field    Field
		auto     Autocomplete
		nav      = NewNavigator("home")
		tabs     Tabs
	)
	md.SetText("# Title\n\nSome *text* and a [link](https://gioui.org).\n\n- one\n- two")
	roots := []*TreeNode{{Label: "a", Children: []*TreeNode{{Label: "b"}}}}
	roots[0].Open = true
	img := paint.NewImageOp(image.NewNRGBA(image.Rect(0, 0, 40, 30)))
	for _, variant := range []string{"light", "dark", "hc", "compact", "rtl"} {
		h := newHarness(variant == "dark")
		th := h.th
		switch variant {
		case "hc":
			th.SetHighContrast(true)
		case "compact":
			th.Density = Compact
		case "rtl":
			th.RTL = true
		}
		field.Rules = []Rule{th.Required()}
		widgets := map[string]layout.Widget{
			"Table": func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.Y = 300
				return DataTable(th, &table, []TableColumn{{Title: "A", Sortable: true}, {Title: "B", Width: 60, Align: text.End}}, 50,
					func(gtx layout.Context, row, col int) layout.Dimensions {
						return TableText(th, "x", text.Start)(gtx)
					}).Layout(gtx)
			},
			"Tree": func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.Y = 200
				return TreeView(th, &tree, roots...).Layout(gtx)
			},
			"Accordion": Accordion(th, &exp[0], "Q", Text(th, Body, "A").Layout).Layout,
			"Stepper":   Stepper(th, &exp[1], 1, "a", "b", "c").Layout,
			"VertStepper": func(gtx layout.Context) layout.Dimensions {
				s := Stepper(th, &exp, 2, "a", "b")
				s.Vertical = true
				return s.Layout(gtx)
			},
			"Reorder":      ReorderList(th, &reorder, 3, func(gtx layout.Context, i int) layout.Dimensions { return Text(th, Body, "item").Layout(gtx) }).Layout,
			"Swipe":        SwipeToDismiss(th, &swipe, Text(th, Body, "row").Layout).Layout,
			"RichText":     RichText(th, &rich, Span{Text: "a "}, Span{Text: "b", Mono: true}, Span{Text: "c", URL: "https://x"}).Layout,
			"Markdown":     MarkdownView(th, &md).Layout,
			"Hyperlink":    Hyperlink(th, &link, "link").Layout,
			"Image":        Image(th, img).Layout,
			"Placeholder":  Image(th, paint.ImageOp{}).Layout,
			"AvatarImage":  AvatarImage(th, img, 40).Layout,
			"MenuBar":      MenuBarOf(th, &menuBar, MenuGroup{Title: "File", Items: []MenuNode{{MenuItem: MenuItem{Label: "Open"}}}}).Layout,
			"ColorPicker":  ColorPickerOf(th, &picker, RGB(0xff0000)).Layout,
			"ColorField":   ColorFieldOf(th, &colorFld, "Color").Layout,
			"FileField":    FileField(th, &file, "File", "Choose").Layout,
			"FormField":    FormField(th, &field, "Name", "").Layout,
			"Autocomplete": AutocompleteField(th, &auto, "Country", "", "Taiwan", "Italy").Layout,
			"Navigator":    NavigatorView(th, nav, func(gtx layout.Context, r Route) layout.Dimensions { return Text(th, Body, r.Name).Layout(gtx) }).Layout,
			"Scaffold":     Scaffold(th, &tabs, Text(th, Body, "content").Layout, Destination{Label: "A"}, Destination{Label: "B"}).Layout,
		}
		for name, w := range widgets {
			w := w
			root := func(gtx layout.Context) layout.Dimensions { return th.Root(gtx, w) }
			h.frame(root)
			if d := h.frame(root); d.Size.X <= 0 && d.Size.Y <= 0 {
				t.Errorf("%s/%s: empty size", variant, name)
			}
		}
	}
}

func TestTableSortSelectKeys(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var tb Table
	vals := []int{3, 1, 2}
	w := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max = image.Pt(400, 300)
		ts := DataTable(th, &tb, []TableColumn{{Title: "N", Sortable: true}}, len(vals), func(gtx layout.Context, row, col int) layout.Dimensions {
			return TableText(th, itoa(vals[row]), text.Start)(gtx)
		})
		ts.Less = func(a, b, col int) bool { return vals[a] < vals[b] }
		return th.Root(gtx, ts.Layout)
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(50, 20)) // header
	h.frame(w)
	h.frame(w)
	if tb.SortColumn != 0 || tb.order[0] != 1 || tb.order[2] != 0 {
		t.Fatalf("sort: column %d order %v", tb.SortColumn, tb.order)
	}
	h.click(image.Pt(50, 40+22)) // first visible row: value 1, data row 1
	h.frame(w)
	h.frame(w)
	if tb.Selected != 1 || !tb.SelectionChanged() {
		t.Fatalf("selected %d", tb.Selected)
	}
	h.key(key.NameDownArrow)
	h.frame(w)
	if tb.Selected != 2 {
		t.Fatalf("after Down: selected %d", tb.Selected)
	}
}

func TestTreeKeys(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var tr Tree
	child := &TreeNode{Label: "child"}
	root := &TreeNode{Label: "root", Children: []*TreeNode{child}}
	w := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max = image.Pt(300, 200)
		return TreeView(th, &tr, root).Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(150, 17))
	h.frame(w)
	h.frame(w)
	if tr.Selected != root {
		t.Fatal("root not selected")
	}
	h.key(key.NameRightArrow)
	h.frame(w)
	if !root.Open {
		t.Fatal("Right did not open the node")
	}
	h.key(key.NameRightArrow)
	h.frame(w)
	if tr.Selected != child {
		t.Fatal("Right on an open node did not move to its child")
	}
	h.key(key.NameLeftArrow)
	h.frame(w)
	if tr.Selected != root {
		t.Fatal("Left did not move to the parent")
	}
}

func TestSliderDragAndKeys(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var f widget.Float
	w := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = 216
		return th.Root(gtx, Slider(th, &f).Layout)
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(108, 12))
	h.frame(w)
	h.frame(w)
	if f.Value < 0.45 || f.Value > 0.55 {
		t.Fatalf("click at the middle gave %v", f.Value)
	}
	h.key(key.NameEnd)
	h.frame(w)
	if f.Value != 1 {
		t.Fatalf("End gave %v", f.Value)
	}
	h.key(key.NameLeftArrow)
	h.frame(w)
	if f.Value != 0.99 {
		t.Fatalf("Left gave %v", f.Value)
	}
}

func TestReorderKeys(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var r Reorder
	w := func(gtx layout.Context) layout.Dimensions {
		return ReorderList(th, &r, 3, func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 40)}
		}).Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(10, 20)) // first handle
	h.frame(w)
	h.frame(w)
	h.key(key.NameDownArrow)
	h.frame(w)
	if from, to, ok := r.Moved(); !ok || from != 0 || to != 1 {
		t.Fatalf("moved %v %v %v", from, to, ok)
	}
}

func TestMenuBarKeys(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var m MenuBar
	w := func(gtx layout.Context) layout.Dimensions {
		return MenuBarOf(th, &m,
			MenuGroup{Title: "File", Items: []MenuNode{
				{MenuItem: MenuItem{Label: "Open"}},
				{MenuItem: MenuItem{Label: "Export"}, Children: []MenuNode{{MenuItem: MenuItem{Label: "PDF"}, ID: "pdf"}}},
			}},
		).Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(20, 20)) // File
	h.frame(w)
	h.frame(w)
	h.key(key.NameDownArrow, key.NameDownArrow, key.NameRightArrow, key.NameReturn)
	h.frame(w)
	h.frame(w)
	if id, ok := m.Chosen(); !ok || id != "pdf" {
		t.Fatalf("chosen %q %v", id, ok)
	}
}

func TestAutocompleteKeys(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var a Autocomplete
	w := func(gtx layout.Context) layout.Dimensions {
		return AutocompleteField(th, &a, "", "", "Taiwan", "Italy", "Tanzania").Layout(gtx)
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(100, 20))
	h.frame(w)
	h.router.Queue(key.EditEvent{Range: key.Range{Start: 0, End: 0}, Text: "ta"})
	h.frame(w)
	h.frame(w)
	if !a.Popup.IsOpen() {
		t.Fatal("suggestions did not open")
	}
	h.key(key.NameDownArrow, key.NameDownArrow)
	h.frame(w)
	h.key(key.NameReturn)
	h.frame(w)
	h.frame(w)
	if v, ok := a.Chosen(); !ok || v != "Tanzania" {
		t.Fatalf("chosen %q %v (text %q)", v, ok, a.Editor.Text())
	}
}

func TestNavigatorStack(t *testing.T) {
	h := newHarness(false)
	th := h.th
	n := NewNavigator("home")
	var seen []string
	w := func(gtx layout.Context) layout.Dimensions {
		return NavigatorView(th, n, func(gtx layout.Context, r Route) layout.Dimensions {
			seen = append(seen, r.Name)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}).Layout(gtx)
	}
	h.frame(w)
	n.Push("detail", 7)
	seen = nil
	h.frame(w)
	if len(seen) != 2 {
		t.Fatalf("transition should draw both pages, drew %v", seen)
	}
	for i := 0; i < 40; i++ {
		h.frame(w)
	}
	seen = nil
	h.frame(w)
	if len(seen) != 1 || seen[0] != "detail" || n.Current().Arg != 7 {
		t.Fatalf("after transition drew %v", seen)
	}
	if !n.Pop() || n.Current().Name != "home" || n.Pop() {
		t.Fatal("pop")
	}
}

func TestFocusVisible(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var a, b widget.Clickable
	var f widget.Float
	var visA, visB, visF, focF bool
	w := func(gtx layout.Context) layout.Dimensions {
		return th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			return Column(gtx, 0,
				func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Max.X = 200
					d := Slider(th, &f).Layout(gtx)
					visF, focF = th.keyFocus(gtx, &f), gtx.Focused(&f)
					return d
				},
				func(gtx layout.Context) layout.Dimensions {
					d := Button(th, &a, "A").Layout(gtx)
					visA = th.keyFocus(gtx, &a)
					return d
				},
				func(gtx layout.Context) layout.Dimensions {
					d := Button(th, &b, "B").Layout(gtx)
					visB = th.keyFocus(gtx, &b)
					return d
				},
			)
		})
	}
	h.frame(w)
	h.frame(w)
	h.click(image.Pt(100, 12)) // the slider takes focus on press
	h.frame(w)
	h.frame(w)
	if !focF || visF {
		t.Fatalf("slider focused %v, ring %v; want focus without a ring", focF, visF)
	}
	h.now = h.now.Add(time.Second) // the user pauses, then presses Tab
	h.router.MoveFocus(key.FocusForward)
	h.frame(w)
	h.frame(w)
	if !visA || visB {
		t.Fatalf("after Tab: ring on A %v, on B %v", visA, visB)
	}
}

func TestCalendarKeys(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var d DatePicker
	d.ShowMonth(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	w := func(gtx layout.Context) layout.Dimensions { return Calendar(th, &d).Layout(gtx) }
	h.frame(w)
	// Focus Dec 31 (Thursday; the grid starts on Sunday Nov 29), then
	// move one day right into January and press Enter.
	h.frame(func(gtx layout.Context) layout.Dimensions {
		gtx.Execute(key.FocusCmd{Tag: &d.days[32]})
		return w(gtx)
	})
	h.frame(w)
	h.key(key.NameRightArrow)
	h.frame(w)
	h.frame(w)
	h.key(key.NameReturn)
	h.frame(w)
	h.frame(w)
	if got := d.Start.Format("2006-01-02"); got != "2027-01-01" {
		t.Fatalf("picked %s, month %s", got, d.month.Format("2006-01"))
	}
}
