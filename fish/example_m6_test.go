// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// A labeled text field with a hint below it. The editor lives outside
// the frame loop and keeps the text.
func ExampleTextField() {
	th := fish.NewTheme()
	var email widget.Editor
	email.SingleLine = true
	_ = func(gtx layout.Context) layout.Dimensions {
		f := fish.TextField(th, &email, "Email", "you@example.com")
		f.Helper = "We'll never share your email."
		return f.Layout(gtx)
	}
	// Read email.Text() when the form is sent.
}

// A switch with its label; Update reports a click.
func ExampleSwitch() {
	th := fish.NewTheme()
	var wifi widget.Bool
	_ = func(gtx layout.Context) layout.Dimensions {
		if wifi.Update(gtx) {
			// Turn Wi-Fi on or off as wifi.Value says.
		}
		return fish.Switch(th, &wifi, "Wi-Fi").Layout(gtx)
	}
}

// A drop-down choice; Selected is the index of the option.
func ExampleSelectField() {
	th := fish.NewTheme()
	var size fish.Select
	sizes := []string{"Small", "Medium", "Large"}
	size.Selected = 1
	_ = func(gtx layout.Context) layout.Dimensions {
		if size.Changed() {
			// Use sizes[size.Selected].
		}
		return fish.SelectField(th, &size, "Size", sizes...).Layout(gtx)
	}
}

// Tabs over the content they switch; Selected is the open tab.
func ExampleTabBar() {
	th := fish.NewTheme()
	var tabs fish.Tabs
	pages := []string{"General", "Members", "Billing"}
	_ = func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, fish.S4,
			fish.TabBar(th, &tabs, pages...).Layout,
			fish.Text(th, fish.Body, pages[tabs.Selected]).Layout,
		)
	}
}

// Notifications that stack in a corner and go away by themselves. Push
// from the frame loop, as a button's click does; draw the toasts last,
// over the window.
func ExampleToaster() {
	th := fish.NewTheme()
	var toasts fish.Toaster
	var save widget.Clickable
	_ = func(gtx layout.Context) layout.Dimensions {
		if save.Clicked(gtx) {
			toasts.Push(fish.Positive, "Changes saved", "Your profile was updated.")
		}
		dims := fish.Button(th, &save, "Save").Layout(gtx)
		fish.Toasts(th, &toasts).Layout(gtx)
		return dims
	}
}

// A field that opens a calendar; the picked day is in Picker.
func ExampleDateInput() {
	th := fish.NewTheme()
	var due fish.DateField
	due.Picker.Start = time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)
	_ = func(gtx layout.Context) layout.Dimensions {
		return fish.DateInput(th, &due, "Due date").Layout(gtx)
	}
}

// A search bar with suggestions. Changed reports typing, for live
// filtering; Submitted reports Enter or a picked suggestion.
func ExampleSearchBar() {
	th := fish.NewTheme()
	var search fish.Search
	docs := []string{"Buttons", "Date picker", "Dialogs", "Tables"}
	_ = func(gtx layout.Context) layout.Dimensions {
		dims := fish.SearchBar(th, &search, "Search the docs", docs...).Layout(gtx)
		if q, ok := search.Submitted(); ok {
			_ = q // Open the page for q.
		}
		return dims
	}
}
