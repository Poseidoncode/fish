// SPDX-License-Identifier: Apache-2.0

// This file was laid out with Fish Studio. Edit it here or in Studio:
// Studio reads it back and keeps the code it doesn't know as it is.

package main

import (
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// Settings is a screen laid out in Fish Studio. It holds the screen's state.
type Settings struct {
	th                *fish.Theme
	displayName       fish.Field
	email             fish.Field
	language          fish.Select
	darkMode          widget.Bool
	tellNewVersions   widget.Bool
	sendWeeklySummary widget.Bool
	textSize          widget.Float
	save              widget.Clickable
	revert            widget.Clickable
	status            string // shown next to the buttons; written by hand
}

// NewSettings returns the screen's state.
func NewSettings(th *fish.Theme) *Settings {
	s := &Settings{th: th}
	s.displayName.Editor.SingleLine = true
	s.email.Editor.SingleLine = true
	s.status = "All changes saved"
	return s
}

// Layout draws the screen.
func (s *Settings) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	paint.Fill(gtx.Ops, th.Scheme.Background)
	return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, fish.S4,
			fish.Text(th, fish.Title, "Settings").Layout,
			func(gtx layout.Context) layout.Dimensions {
				return fish.Card(th).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return fish.Column(gtx, fish.S5,
						fish.Text(th, fish.Heading, "General").Layout,
						fish.FormField(th, &s.displayName, "Display name", "Ada Lovelace").Layout,
						fish.FormField(th, &s.email, "Email (optional)", "ada@example.com").Layout,
						fish.SelectField(th, &s.language, "Language", "English", "繁體中文", "العربية").Layout,
						fish.Divider(th),
						fish.Text(th, fish.Heading, "Appearance and notifications").Layout,
						fish.Switch(th, &s.darkMode, "Dark mode").Layout,
						fish.Switch(th, &s.tellNewVersions, "Tell me about new versions").Layout,
						fish.Checkbox(th, &s.sendWeeklySummary, "Send a weekly summary").Layout,
						func(gtx layout.Context) layout.Dimensions {
							return fish.Column(gtx, fish.S2,
								fish.Text(th, fish.LabelText, "Text size").Layout,
								fish.Slider(th, &s.textSize).WithLabel("Text size").Layout,
							)
						},
					)
				})
			},
			func(gtx layout.Context) layout.Dimensions {
				return fish.Row(gtx, layout.Middle, fish.S3,
					fish.Button(th, &s.save, "Save").Layout,
					fish.GhostButton(th, &s.revert, "Revert").Layout,
					fish.Text(th, fish.Caption, s.status).Muted().Layout,
				)
			},
		)
	})
}
