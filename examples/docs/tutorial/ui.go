// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/i18n"
)

// lengths are the timer's lengths, in minutes.
var lengths = []int{15, 25, 50}

// UI is the timer's window. Its state lives here, outside the frame
// loop.
type UI struct {
	th *fish.Theme
	tr *i18n.Bundle

	length fish.Select
	dark   widget.Bool
	start  widget.Clickable

	running bool
	ends    time.Time

	now  func() time.Time // the clock; tests set their own
	done func()           // called when the time is up
}

func newUI(th *fish.Theme, tr *i18n.Bundle) *UI {
	u := &UI{th: th, tr: tr, now: time.Now}
	u.length.Selected = 1 // 25 minutes
	return u
}

// Layout draws the window. It first handles what the user did since
// the last frame, then lays out the widgets.
func (u *UI) Layout(gtx layout.Context) layout.Dimensions {
	u.update(gtx)
	th, tr := u.th, u.tr

	var options []string
	for _, m := range lengths {
		options = append(options, tr.N("%d minute", "%d minutes", m))
	}
	label := tr.T("Start")
	if u.running {
		label = tr.T("Stop")
	}
	return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, fish.S4,
			fish.Text(th, fish.Display, u.clock()).Layout,
			fish.SelectField(th, &u.length, tr.T("Length"), options...).Layout,
			fish.Switch(th, &u.dark, tr.T("Dark mode")).Layout,
			fish.Button(th, &u.start, label).Layout,
		)
	})
}

func (u *UI) update(gtx layout.Context) {
	if u.dark.Update(gtx) {
		u.th.SetDark(u.dark.Value)
	}
	if u.start.Clicked(gtx) {
		u.running = !u.running
		u.ends = u.now().Add(time.Duration(lengths[u.length.Selected]) * time.Minute)
	}
	if u.running {
		if !u.now().Before(u.ends) {
			u.running = false
			if u.done != nil {
				u.done()
			}
		} else {
			// Draw again in a second, to show the new time.
			gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
		}
	}
}

// clock is the time left, as minutes and seconds.
func (u *UI) clock() string {
	left := time.Duration(lengths[u.length.Selected]) * time.Minute
	if u.running {
		left = u.ends.Sub(u.now()).Round(time.Second)
	}
	return fmt.Sprintf("%02d:%02d", int(left.Minutes()), int(left.Seconds())%60)
}
