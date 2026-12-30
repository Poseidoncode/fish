// SPDX-License-Identifier: Apache-2.0

// Command split-layout is the cookbook recipe for resizable panes: a list
// beside a detail view that is itself split into a message and a notes
// field, with dividers that remember where the user left them, and one
// pane at a time in narrow windows. See docs/cookbook/split-layout.md.
//
//	go run ./examples/cookbook/split-layout
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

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
		w.Option(app.Title("Split layout"), app.Size(unit.Dp(1100), unit.Dp(720)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	path := prefsPath()
	ui := newUI(th, loadPrefs(path))
	ui.save = func(p prefs) { savePrefs(path, p) }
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

// prefs are the divider positions the window remembers.
type prefs struct {
	List, Notes float32
}

func prefsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "fish-cookbook", "split-layout.json")
}

func loadPrefs(path string) prefs {
	p := prefs{List: 0.32, Notes: 0.7}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &p)
	}
	return p
}

func savePrefs(path string, p prefs) {
	if path == "" {
		return
	}
	b, _ := json.Marshal(p)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		_ = os.WriteFile(path, b, 0o644)
	}
}

type message struct{ From, Subject, Body string }

type ui struct {
	th *fish.Theme
	// outer splits the list from the detail; inner splits the message
	// from the notes, one above the other.
	outer, inner fish.Split
	save         func(prefs)

	messages []message
	rows     []widget.Clickable
	selected int
	notes    []widget.Editor
	list     widget.List
	back     widget.Clickable
	// detail is whether a narrow window shows the message rather than
	// the list.
	detail bool
}

func newUI(th *fish.Theme, p prefs) *ui {
	u := &ui{th: th, save: func(prefs) {}}
	u.outer.Ratio, u.inner.Ratio = p.List, p.Notes
	u.list.Axis = layout.Vertical
	for i := 1; i <= 20; i++ {
		u.messages = append(u.messages, message{
			From:    []string{"Ada", "Grace", "Linus", "Margaret"}[i%4],
			Subject: fmt.Sprintf("Weekly report %d", i),
			Body:    fmt.Sprintf("Here is report %d. Output rose by %d%% while downtime fell. The details are in the attached sheet.", i, i%7+2),
		})
	}
	u.rows = make([]widget.Clickable, len(u.messages))
	u.notes = make([]widget.Editor, len(u.messages))
	return u
}

// narrow is the width below which one pane shows at a time.
const narrow = 640

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	// Gio leaves the window clear; paint the theme's background first.
	paint.Fill(gtx.Ops, u.th.Scheme.Background)
	for i := range u.rows {
		if u.rows[i].Clicked(gtx) {
			u.selected, u.detail = i, true
		}
	}
	if u.back.Clicked(gtx) {
		u.detail = false
	}
	if gtx.Constraints.Max.X < gtx.Dp(narrow) {
		if u.detail {
			return u.detailPane(gtx)
		}
		return u.listPane(gtx)
	}
	// Remember a divider once the user lets go of it, not on every
	// pixel of a drag.
	if (u.outer.Changed() && !u.outer.Dragging()) || (u.inner.Changed() && !u.inner.Dragging()) {
		u.save(prefs{List: u.outer.Ratio, Notes: u.inner.Ratio})
	}
	s := fish.SplitOf(u.th, &u.outer, u.listPane, u.detailPane)
	s.MinFirst, s.MinSecond = 220, 320
	s.Label = "Message list width"
	return s.Layout(gtx)
}

func (u *ui) listPane(gtx layout.Context) layout.Dimensions {
	th := u.th
	return fish.List(th, &u.list).Layout(gtx, len(u.messages), func(gtx layout.Context, i int) layout.Dimensions {
		m := u.messages[i]
		row := fish.ListItem(th, &u.rows[i], m.Subject, m.From)
		row.Selected = i == u.selected
		return row.Layout(gtx)
	})
}

func (u *ui) detailPane(gtx layout.Context) layout.Dimensions {
	th := u.th
	m := u.messages[u.selected]
	bar := fish.TopAppBar(th, m.Subject)
	if gtx.Constraints.Max.X < gtx.Dp(narrow) {
		bar.Navigation = fish.IconButton(th, &u.back, icBack, "Back").Layout
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(bar.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			s := fish.SplitOf(th, &u.inner,
				func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(fish.S5).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return fish.Column(gtx, fish.S3,
							fish.Text(th, fish.LabelText, "From "+m.From).Muted().Layout,
							fish.Text(th, fish.Body, m.Body).Layout,
						)
					})
				},
				func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(fish.S5).Layout(gtx, fish.TextField(th, &u.notes[u.selected], "Notes", "Write a note").Layout)
				},
			)
			s.Axis = layout.Vertical
			s.MinFirst, s.MinSecond = 120, 96
			s.Label = "Notes height"
			return s.Layout(gtx)
		}),
	)
}

var icBack = func() *widget.Icon {
	ic, err := widget.NewIcon(icons.NavigationArrowBack)
	if err != nil {
		panic(err)
	}
	return ic
}()
