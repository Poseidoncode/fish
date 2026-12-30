// SPDX-License-Identifier: Apache-2.0

// Command ui-tests is the cookbook recipe for testing a window with the
// fishtest package: a small to-do list whose tests type, press keys,
// click by name, compare screenshots and replay a recorded session. See
// docs/cookbook/ui-tests.md.
//
//	go run ./examples/cookbook/ui-tests
//	go test ./examples/cookbook/ui-tests
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/Poseidoncode/fish/fish"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("To do"), app.Size(unit.Dp(480), unit.Dp(560)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	ui := newUI(th)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, ui.Layout)
			e.Frame(gtx.Ops)
		}
	}
}

var deleteIcon = func() *widget.Icon {
	ic, err := widget.NewIcon(icons.ActionDelete)
	if err != nil {
		panic(err)
	}
	return ic
}()

// task is one line of the list.
type task struct {
	text   string
	done   widget.Bool
	remove widget.Clickable
}

// ui is the window's state.
type ui struct {
	th        *fish.Theme
	entry     fish.Field
	add       widget.Clickable
	clearDone widget.Clickable
	tasks     []*task
	list      widget.List
	toasts    fish.Toaster
}

func newUI(th *fish.Theme) *ui {
	u := &ui{th: th}
	u.list.Axis = layout.Vertical
	u.entry.Editor.SingleLine = true
	u.entry.Editor.Submit = true
	return u
}

// addTask adds the entry's text as a task; empty text is ignored.
func (u *ui) addTask() {
	text := strings.TrimSpace(u.entry.Editor.Text())
	if text == "" {
		return
	}
	u.tasks = append(u.tasks, &task{text: text})
	u.entry.Editor.SetText("")
}

// left returns how many tasks are not done.
func (u *ui) left() int {
	n := 0
	for _, t := range u.tasks {
		if !t.done.Value {
			n++
		}
	}
	return n
}

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	paint.Fill(gtx.Ops, u.th.Scheme.Background)
	th := u.th
	for {
		e, ok := u.entry.Editor.Update(gtx)
		if !ok {
			break
		}
		if _, ok := e.(widget.SubmitEvent); ok {
			u.addTask()
		}
	}
	if u.add.Clicked(gtx) {
		u.addTask()
	}
	for i := 0; i < len(u.tasks); i++ {
		if u.tasks[i].remove.Clicked(gtx) {
			u.toasts.Push(fish.Info, "Deleted", u.tasks[i].text)
			u.tasks = append(u.tasks[:i], u.tasks[i+1:]...)
			i--
		}
	}
	if u.clearDone.Clicked(gtx) {
		kept := u.tasks[:0]
		for _, t := range u.tasks {
			if !t.done.Value {
				kept = append(kept, t)
			}
		}
		u.tasks = kept
	}
	full := gtx.Constraints.Max
	layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(fish.Text(th, fish.Title, "To do").Layout),
			layout.Rigid(layout.Spacer{Height: fish.S4}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.End}.Layout(gtx,
					layout.Flexed(1, fish.FormField(th, &u.entry, "New task", "Buy milk").Layout),
					layout.Rigid(layout.Spacer{Width: fish.S3}.Layout),
					layout.Rigid(fish.Button(th, &u.add, "Add").Layout),
				)
			}),
			layout.Rigid(layout.Spacer{Height: fish.S4}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if len(u.tasks) == 0 {
					return fish.Text(th, fish.Body, "Nothing to do.").Muted().Layout(gtx)
				}
				return fish.List(th, &u.list).Layout(gtx, len(u.tasks), func(gtx layout.Context, i int) layout.Dimensions {
					t := u.tasks[i]
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, fish.Checkbox(th, &t.done, t.text).Layout),
						// An icon button has no name, only a description,
						// which screen readers and fishtest read.
						layout.Rigid(fish.IconButton(th, &t.remove, deleteIcon, "Delete "+t.text).Layout),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = 0
				return fish.Row(gtx, layout.Middle, fish.S3,
					fish.Text(th, fish.Caption, fmt.Sprintf("%d left", u.left())).Layout,
					fish.GhostButton(th, &u.clearDone, "Clear done").Layout,
				)
			}),
		)
	})
	gtx.Constraints = layout.Exact(full)
	return fish.Toasts(th, &u.toasts).Layout(gtx)
}
