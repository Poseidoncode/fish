// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"fmt"
	"image"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// TestTouch works common components with a finger, as on a phone: taps,
// swipes, and the soft keyboard a text field asks for (plan M12).
func TestTouch(t *testing.T) {
	th := fish.NewTheme(fish.WithSystemFonts(false))
	var (
		list    widget.List
		save    widget.Clickable
		saved   int
		field   fish.Field
		volume  widget.Float
		wifi    widget.Bool
		clicked []int
		rows    [60]widget.Clickable
	)
	list.Axis = layout.Vertical
	labels := make([]string, len(rows))
	for i := range labels {
		labels[i] = fmt.Sprintf("Row %d", i)
	}
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		if save.Clicked(gtx) {
			saved++
		}
		for i := range rows {
			if rows[i].Clicked(gtx) {
				clicked = append(clicked, i)
			}
		}
		return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return fish.Column(gtx, 12,
						fish.FormField(th, &field, "Name", "Ada").Layout,
						fish.Slider(th, &volume).WithLabel("Volume").Layout,
						fish.Switch(th, &wifi, "Wi-Fi").Layout,
						fish.Button(th, &save, "Save").Layout,
					)
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return fish.List(th, &list).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
						return fish.ListItem(th, &rows[i], labels[i], "").Layout(gtx)
					})
				}),
			)
		})
	}, fishtest.Theme(th), fishtest.Size(400, 760), fishtest.Scale(2))

	w.Find("Save").Tap()
	if saved != 1 {
		t.Errorf("a tap on Save clicked it %d times", saved)
	}
	w.Find("Wi-Fi").Tap()
	if !wifi.Value {
		t.Error("a tap didn't turn the switch on")
	}
	if w.KeyboardShown() {
		t.Error("the soft keyboard shows before a field has the focus")
	}
	w.Find("Name").Tap()
	if !w.KeyboardShown() {
		t.Error("a tap on a text field didn't ask for the soft keyboard")
	}
	w.Type("Grace")
	if field.Editor.Text() != "Grace" {
		t.Errorf("typed %q", field.Editor.Text())
	}
	sl := w.Find("Volume")
	b := sl.Bounds()
	w.SwipeFrom(b.Min.Add(fishtestPt(4, b.Dy()/2)), b.Min.Add(fishtestPt(b.Dx()*3/4, b.Dy()/2)))
	if volume.Value < 0.5 {
		t.Errorf("swiping the slider set %.2f, want about 0.75", volume.Value)
	}
	// A swipe up scrolls the list, and doesn't click the row it starts on.
	first := w.Find("Row 0")
	first.Swipe(0, -600)
	if w.Has("Row 0") {
		t.Error("the list didn't scroll")
	}
	if len(clicked) > 0 {
		t.Errorf("the swipe clicked rows %v", clicked)
	}
	w.Find("Row 12").Tap()
	if len(clicked) != 1 || clicked[0] != 12 {
		t.Errorf("tapped rows %v, want [12]", clicked)
	}
}

func fishtestPt(x, y int) (p image.Point) { return image.Pt(x, y) }
