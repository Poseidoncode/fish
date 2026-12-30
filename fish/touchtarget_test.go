// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// TestTouchTargets lays out the components a phone screen uses in Touch
// density, the default on Android and iOS, and checks that every button,
// check box, radio button and switch is at least fish.TouchTarget high,
// and icon-sized ones as wide, and that a tap anywhere in a text field's
// box, not only on its line of text, opens the soft keyboard (plan M12).
func TestTouchTargets(t *testing.T) {
	th := fish.NewTheme(fish.WithSystemFonts(false))
	th.Density = fish.Touch
	var (
		btn, small, icon, item, nav, action, entry widget.Clickable
		check, sw, chip                            widget.Bool
		radio                                      widget.Enum
		tabs, seg                                  fish.Tabs
		sel                                        fish.Select
		ed                                         widget.Editor
		date                                       fish.DatePicker
		color                                      fish.ColorPicker
		tree                                       fish.Tree
		exp                                        fish.Expander
		ichip                                      fish.InputChip
		list                                       widget.List
	)
	ed.SingleLine = true
	date.ShowMonth(time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC))
	root := &fish.TreeNode{Label: "Documents", Children: []*fish.TreeNode{{Label: "Report"}}}
	list.Axis = layout.Vertical
	_ = entry
	widgets := []layout.Widget{
		fish.Button(th, &btn, "Save").Layout,
		func(gtx layout.Context) layout.Dimensions {
			b := fish.Button(th, &small, "Small")
			b.Size = fish.Small
			return b.Layout(gtx)
		},
		fish.IconButton(th, &icon, nil, "Menu").Layout,
		fish.Checkbox(th, &check, "Remember me").Layout,
		fish.Switch(th, &sw, "Wi-Fi").Layout,
		fish.Radio(th, &radio, "a", "Option A").Layout,
		fish.ListItem(th, &item, "Inbox", "").Layout,
		fish.NavItem(th, &nav, nil, "Settings", false).Layout,
		fish.TabBar(th, &tabs, "One", "Two").Layout,
		fish.SegmentedControl(th, &seg, "Day", "Week").Layout,
		fish.SuggestionChip(th, &action, "Reply").Layout,
		fish.Chip(th, &chip, "Filter").Layout,
		fish.EntryChip(th, &ichip, "Ada").Layout,
		fish.SelectField(th, &sel, "Size", "S", "M").Layout,
		fish.TextField(th, &ed, "Name", "").Layout,
		fish.Accordion(th, &exp, "More", func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }).Layout,
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.Y = gtx.Dp(200)
			return fish.TreeView(th, &tree, root).Layout(gtx)
		},
		fish.Calendar(th, &date).Layout,
		fish.ColorPickerOf(th, &color, fish.RGB(0xdc2626), fish.RGB(0x2563eb)).Layout,
	}
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		return fish.List(th, &list).Layout(gtx, len(widgets), func(gtx layout.Context, i int) layout.Dimensions {
			return layout.UniformInset(8).Layout(gtx, widgets[i])
		})
	}, fishtest.Theme(th), fishtest.Size(420, 900))

	min := int(fish.TouchTarget) - 1 // rounding
	seen := map[string]bool{}
	var small2 []string
	for range 8 {
		for _, n := range w.Router().AppendSemantics(nil) {
			b := n.Desc.Bounds
			if b.Empty() {
				continue
			}
			switch n.Desc.Class {
			case semantic.Button, semantic.CheckBox, semantic.RadioButton, semantic.Switch:
			default:
				continue
			}
			name := n.Desc.Label + n.Desc.Description
			key := fmt.Sprintf("%v %q", n.Desc.Class, name)
			if seen[key] {
				continue
			}
			seen[key] = true
			if b.Dy() < min || b.Dx() < min {
				small2 = append(small2, fmt.Sprintf("%s %dx%d", key, b.Dx(), b.Dy()))
			}
		}
		list.Position.First++
		w.Frame()
	}
	list.Position.First, list.Position.Offset = 14, 0 // the text field
	w.Frame()
	name := w.FindBy(fishtest.Role("editor"))
	b := name.Bounds()
	w.TapAt(image.Pt(b.Min.X+4, b.Min.Y-gtx(w, 10)))
	if !w.KeyboardShown() {
		t.Error("a tap in a text field's padding didn't open the soft keyboard")
	}
	if len(seen) < 20 {
		t.Errorf("checked only %d controls", len(seen))
	}
	if len(small2) > 0 {
		t.Errorf("%d targets smaller than %v dp:\n  %s", len(small2), fish.TouchTarget, strings.Join(small2, "\n  "))
	}
}

// gtx converts dp to pixels in w.
func gtx(w *fishtest.Window, dp float32) int { return int(dp * w.Metric().PxPerDp) }
