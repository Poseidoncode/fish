// SPDX-License-Identifier: Apache-2.0

// Command form-validation is the cookbook recipe for a validated form:
// rules per field, errors that appear once a field is left, a submit
// button that focuses the first wrong field, and a notification when the
// form is sent. See docs/cookbook/form-validation.md.
//
//	go run ./examples/cookbook/form-validation
package main

import (
	"log"
	"os"
	"regexp"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Form validation"), app.Size(unit.Dp(560), unit.Dp(720)))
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

// signup is what the form produces.
type signup struct{ Name, Email, Team string }

// ui is the window's state. It lives outside the frame loop; styles are
// made every frame.
type ui struct {
	th                *fish.Theme
	name, email, team fish.Field
	terms             widget.Bool
	form              fish.Form
	submit, clear     widget.Clickable
	toasts            fish.Toaster
	list              widget.List
	termsErr          bool

	// sent receives every valid form; a real program would save it.
	sent []signup
}

var teamRE = regexp.MustCompile(`^[a-z0-9-]+$`)

func newUI(th *fish.Theme) *ui {
	u := &ui{th: th}
	u.list.Axis = layout.Vertical
	// Rules run in order; the first message wins. Messages from the
	// theme follow its language.
	u.name.Rules = []fish.Rule{th.Required(), th.MinLength(2)}
	u.email.Rules = []fish.Rule{th.Required(), th.EmailRule()}
	u.team.Rules = []fish.Rule{fish.Pattern(teamRE, "Use lowercase letters, digits and dashes.")}
	for _, f := range []*fish.Field{&u.name, &u.email, &u.team} {
		f.Editor.SingleLine = true
		f.Editor.Submit = true
	}
	u.form = fish.Form{Fields: []*fish.Field{&u.name, &u.email, &u.team}}
	return u
}

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	// Gio leaves the window clear; paint the theme's background first.
	paint.Fill(gtx.Ops, u.th.Scheme.Background)
	th := u.th
	if u.clear.Clicked(gtx) {
		for _, f := range u.form.Fields {
			f.Reset()
		}
		u.terms.Value, u.termsErr = false, false
	}
	if u.submit.Clicked(gtx) {
		// Validate shows every error and focuses the first wrong field.
		ok := u.form.Validate(gtx)
		u.termsErr = !u.terms.Value
		if ok && !u.termsErr {
			u.sent = append(u.sent, signup{u.name.Editor.Text(), u.email.Editor.Text(), u.team.Editor.Text()})
			u.toasts.Push(fish.Positive, "Account created", "Welcome, "+u.name.Editor.Text()+".")
			for _, f := range u.form.Fields {
				f.Reset()
			}
			u.terms.Value = false
		}
	}
	if u.terms.Update(gtx) && u.terms.Value {
		u.termsErr = false
	}
	full := gtx.Constraints.Max
	fish.List(th, &u.list).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fish.Card(th).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Column(gtx, fish.S4,
					fish.Text(th, fish.Title, "Create an account").Layout,
					fish.FormField(th, &u.name, "Name", "Ada Lovelace").Layout,
					fish.FormField(th, &u.email, "Email", "ada@example.com").Layout,
					func(gtx layout.Context) layout.Dimensions {
						f := fish.FormField(th, &u.team, "Team (optional)", "analytics")
						f.Helper = "Lowercase letters, digits and dashes."
						return f.Layout(gtx)
					},
					func(gtx layout.Context) layout.Dimensions {
						return fish.Column(gtx, fish.S1,
							fish.Checkbox(th, &u.terms, "I accept the terms of use").Layout,
							func(gtx layout.Context) layout.Dimensions {
								if !u.termsErr {
									return layout.Dimensions{}
								}
								return fish.Text(th, fish.Caption, "Accept the terms to continue.").WithColor(th.Scheme.Danger.Base).Layout(gtx)
							},
						)
					},
					func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = 0
						return fish.Row(gtx, layout.Middle, fish.S3,
							fish.Button(th, &u.submit, "Create account").Layout,
							fish.GhostButton(th, &u.clear, "Clear").Layout,
						)
					},
				)
			})
		})
	})
	gtx.Constraints = layout.Exact(full)
	return fish.Toasts(th, &u.toasts).Layout(gtx)
}
