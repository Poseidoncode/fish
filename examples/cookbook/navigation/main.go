// SPDX-License-Identifier: Apache-2.0

// Command navigation is the cookbook recipe for an app with several
// pages: a Scaffold for the top-level destinations, which turns into a
// bottom bar, a rail or a sidebar with the window's width, and a
// Navigator for pages opened from a list, with a back button, Alt+Left
// and the Android back button. See docs/cookbook/navigation.md.
//
//	go run ./examples/cookbook/navigation
package main

import (
	"fmt"
	"log"
	"os"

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
		w.Option(app.Title("Navigation"), app.Size(unit.Dp(1000), unit.Dp(700)))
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

// The top-level destinations, in the order of the Scaffold's items.
const (
	pageProjects = iota
	pageSettings
)

// Routes of the projects stack.
const (
	routeList   = "list"
	routeDetail = "detail" // Arg is the project's index
)

type project struct{ Name, Owner, Status string }

type ui struct {
	th    *fish.Theme
	tabs  fish.Tabs
	dests []fish.Destination
	// nav is the stack of the Projects destination; each destination
	// with pages of its own has one.
	nav      *fish.Navigator
	projects []project
	rows     []widget.Clickable
	back     widget.Clickable
	list     widget.List
	compact  widget.Bool
}

func newUI(th *fish.Theme) *ui {
	u := &ui{th: th, nav: fish.NewNavigator(routeList)}
	u.list.Axis = layout.Vertical
	u.dests = []fish.Destination{
		{Icon: mustIcon(icons.FileFolder), Label: "Projects"},
		{Icon: mustIcon(icons.ActionSettings), Label: "Settings"},
	}
	for i := 1; i <= 12; i++ {
		st := "Active"
		if i%4 == 0 {
			st = "Paused"
		}
		u.projects = append(u.projects, project{fmt.Sprintf("Project %d", i), []string{"Ada", "Grace", "Linus"}[i%3], st})
	}
	u.rows = make([]widget.Clickable, len(u.projects))
	return u
}

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	// Gio leaves the window clear; paint the theme's background first.
	paint.Fill(gtx.Ops, u.th.Scheme.Background)
	// Handle input before drawing, so the frame shows its effect.
	for i := range u.rows {
		if u.rows[i].Clicked(gtx) {
			u.nav.Push(routeDetail, i)
		}
	}
	if u.back.Clicked(gtx) {
		u.nav.Pop()
	}
	s := fish.Scaffold(u.th, &u.tabs, u.content, u.dests...)
	s.Title = "Navigation"
	return s.Layout(gtx)
}

func (u *ui) content(gtx layout.Context) layout.Dimensions {
	if u.tabs.Selected == pageSettings {
		return u.settings(gtx)
	}
	return fish.NavigatorView(u.th, u.nav, u.page).Layout(gtx)
}

// page draws one route of the projects stack.
func (u *ui) page(gtx layout.Context, r fish.Route) layout.Dimensions {
	th := u.th
	switch r.Name {
	case routeDetail:
		p := u.projects[r.Arg.(int)]
		bar := fish.TopAppBar(th, p.Name)
		bar.Navigation = fish.IconButton(th, &u.back, icBack, "Back").Layout
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(bar.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return fish.Column(gtx, fish.S3,
						fish.Text(th, fish.Body, "Owner: "+p.Owner).Layout,
						fish.Text(th, fish.Body, "Status: "+p.Status).Layout,
					)
				})
			}),
		)
	default:
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(fish.TopAppBar(th, "Projects").Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return fish.List(th, &u.list).Layout(gtx, len(u.projects), func(gtx layout.Context, i int) layout.Dimensions {
					p := u.projects[i]
					row := fish.ListItem(th, &u.rows[i], p.Name, p.Owner)
					row.Trailing = fish.Badge(th, statusIntent(p.Status), p.Status).Layout
					return row.Layout(gtx)
				})
			}),
		)
	}
}

func (u *ui) settings(gtx layout.Context) layout.Dimensions {
	th := u.th
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(fish.TopAppBar(th, "Settings").Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(fish.S6).Layout(gtx, fish.Switch(th, &u.compact, "Compact lists").Layout)
		}),
	)
}

func statusIntent(s string) fish.Intent {
	if s == "Active" {
		return fish.Positive
	}
	return fish.Neutral
}

var icBack = mustIcon(icons.NavigationArrowBack)

func mustIcon(data []byte) *widget.Icon {
	ic, err := widget.NewIcon(data)
	if err != nil {
		panic(err)
	}
	return ic
}
