// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"fmt"

	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
)

// Two resizable panes: a sidebar and the content. The Split lives
// outside the frame loop; save Ratio when Changed reports a move.
func ExampleSplitOf() {
	th := fish.NewTheme()
	var split fish.Split
	split.Ratio = 0.25
	sidebar := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Max} }
	content := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Max} }
	_ = func(gtx layout.Context) layout.Dimensions {
		s := fish.SplitOf(th, &split, sidebar, content)
		s.Label = "Resize sidebar"
		dims := s.Layout(gtx)
		if split.Changed() {
			// Save split.Ratio.
		}
		return dims
	}
}

// NumberFormat writes numbers with the marks of a language. The theme's
// Strings.Numbers holds the one for the theme's language.
func ExampleNumberFormat_Append() {
	en := fish.EnglishStrings.Numbers
	de := fish.GermanStrings.Numbers
	fmt.Println(string(en.Append(nil, 1234567.891, 2)))
	fmt.Println(string(de.Append(nil, 1234567.891, 2)))
	// Output:
	// 1,234,567.89
	// 1.234.567,89
}

// A number field that the user drags sideways or types into, as in the
// panels of drawing programs. Experimental.
func ExampleNumberInput() {
	th := fish.NewTheme()
	var size fish.NumberField
	size.Value = 12
	_ = func(gtx layout.Context) layout.Dimensions {
		in := fish.NumberInput(th, &size, "Size")
		in.Min, in.Max = 1, 500
		in.Unit = "px"
		dims := in.Layout(gtx)
		if size.Changed() {
			// Use size.Value.
		}
		return dims
	}
}

// Command keys and a spring-loaded tool key: hold Space for the hand
// tool, tap it to keep the hand. Experimental.
func ExampleShortcuts() {
	th := fish.NewTheme()
	var keys fish.Shortcuts
	keys.Add("undo", fish.Shortcut{Modifiers: key.ModShortcut, Name: "Z"})
	keys.AddSpring("hand", fish.Shortcut{Name: key.NameSpace})
	_ = func(gtx layout.Context) layout.Dimensions {
		return th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
			dims := layout.Dimensions{Size: gtx.Constraints.Max} // the window's content
			for _, e := range keys.Update(gtx, th) {
				switch {
				case e.ID == "undo":
					// Undo.
				case e.ID == "hand" && e.Kind == fish.ShortcutHold:
					// Hand tool for now; back on ShortcutRelease.
				}
			}
			return dims
		})
	}
	fmt.Println(keys.Label("undo") != "")
	// Output: true
}
