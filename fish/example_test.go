// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"fmt"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// A window's frame loop with one Fish button. State, such as the
// Clickable, lives outside the loop; styles are built every frame.
func Example() {
	run := func(w *app.Window) error {
		th := fish.NewTheme()
		var save widget.Clickable
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				return e.Err
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				if save.Clicked(gtx) {
					fmt.Println("saved")
				}
				th.Root(gtx, func(gtx layout.Context) layout.Dimensions {
					return fish.Center(gtx, fish.Button(th, &save, "Save").Layout)
				})
				e.Frame(gtx.Ops)
			}
		}
	}
	_ = run
}

// Buttons come in several emphasis levels and sizes; Clicked reports
// presses.
func ExampleButton() {
	th := fish.NewTheme()
	var save, cancel widget.Clickable
	_ = func(gtx layout.Context) layout.Dimensions {
		if save.Clicked(gtx) {
			// Save.
		}
		return fish.Row(gtx, layout.Middle, fish.S3,
			fish.Button(th, &save, "Save").Layout,
			fish.GhostButton(th, &cancel, "Cancel").WithSize(fish.Small).Layout,
		)
	}
}

// A form validates its fields together and focuses the first one that is
// wrong. Messages come from th.Strings, so they follow the language.
func ExampleForm() {
	th := fish.NewTheme()
	var name, email fish.Field
	name.Rules = []fish.Rule{th.Required(), th.MinLength(2)}
	email.Rules = []fish.Rule{th.Required(), th.EmailRule()}
	form := fish.Form{Fields: []*fish.Field{&name, &email}}
	var submit widget.Clickable
	_ = func(gtx layout.Context) layout.Dimensions {
		if submit.Clicked(gtx) && form.Validate(gtx) {
			// Use name.Editor.Text() and email.Editor.Text().
		}
		return fish.Column(gtx, fish.S4,
			fish.FormField(th, &name, "Name", "Ada Lovelace").Layout,
			fish.FormField(th, &email, "Email", "ada@example.com").Layout,
			fish.Button(th, &submit, "Create account").Layout,
		)
	}
}

// A data table draws only the rows in view, so it handles many thousands
// of rows. Less sorts by a column; Key keeps the selection on the same
// record when the rows change.
func ExampleDataTable() {
	th := fish.NewTheme()
	type person struct {
		id   int
		name string
	}
	people := []person{{1, "Ada"}, {2, "Grace"}, {3, "Linus"}}
	var table fish.Table
	cols := []fish.TableColumn{
		{Title: "ID", Width: 80, Sortable: true},
		{Title: "Name", Sortable: true},
	}
	_ = func(gtx layout.Context) layout.Dimensions {
		t := fish.DataTable(th, &table, cols, len(people), func(gtx layout.Context, row, col int) layout.Dimensions {
			if col == 0 {
				return fish.TableText(th, fmt.Sprint(people[row].id), text.Start)(gtx)
			}
			return fish.TableText(th, people[row].name, text.Start)(gtx)
		})
		t.Less = func(a, b, col int) bool {
			if col == 0 {
				return people[a].id < people[b].id
			}
			return people[a].name < people[b].name
		}
		t.Key = func(row int) any { return people[row].id }
		return t.Layout(gtx)
	}
}

// Override restyles part of the window, like a CSS class.
func ExampleTheme_Override() {
	th := fish.NewTheme()
	var del widget.Clickable
	danger := fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(0))
	_ = func(gtx layout.Context) layout.Dimensions {
		return th.Override(gtx, fish.Button(th, &del, "Delete").Layout, danger)
	}
}

// Scaffold adapts navigation to the window: a bottom bar on phones, a
// rail on tablets and a sidebar on desktops.
func ExampleScaffold() {
	th := fish.NewTheme()
	var tabs fish.Tabs
	dests := []fish.Destination{{Label: "Home"}, {Label: "Settings"}}
	content := func(gtx layout.Context) layout.Dimensions {
		return fish.Text(th, fish.Title, dests[tabs.Selected].Label).Layout(gtx)
	}
	_ = func(gtx layout.Context) layout.Dimensions {
		s := fish.Scaffold(th, &tabs, content, dests...)
		s.Title = "My app"
		return s.Layout(gtx)
	}
}

// Dialogs and notifications are drawn last, over the rest of the window.
func ExampleDialog() {
	th := fish.NewTheme()
	var (
		modal          fish.Modal
		toasts         fish.Toaster
		open, ok, quit widget.Clickable
	)
	_ = func(gtx layout.Context) layout.Dimensions {
		if open.Clicked(gtx) {
			modal.Show()
		}
		if ok.Clicked(gtx) {
			modal.Hide()
			toasts.Push(fish.Positive, "Deleted", "The file was removed.")
		}
		if quit.Clicked(gtx) {
			modal.Hide()
		}
		full := gtx.Constraints.Max
		fish.Button(th, &open, "Delete file").Layout(gtx)
		gtx.Constraints = layout.Exact(full)
		fish.Dialog(th, &modal, "Delete the file?", "This cannot be undone.").Layout(gtx, nil,
			fish.OutlineButton(th, &quit, "Cancel").Layout,
			fish.DangerButton(th, &ok, "Delete").Layout,
		)
		return fish.Toasts(th, &toasts).Layout(gtx)
	}
}

// A Value carries data from other goroutines to the window; a Theme is
// used only by the goroutine that lays out the window.
func ExampleValue() {
	status := fish.NewValue("Connecting…")
	go func() {
		status.Set("Connected") // safe from any goroutine
	}()
	th := fish.NewTheme()
	_ = func(gtx layout.Context) layout.Dimensions {
		return fish.Text(th, fish.Body, status.Get()).Layout(gtx)
	}
}
