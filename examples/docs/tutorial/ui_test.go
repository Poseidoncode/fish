// SPDX-License-Identifier: Apache-2.0

package main

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/i18n"
)

func TestTimer(t *testing.T) {
	u := newUI(fish.NewTheme(), i18n.NewBundle("en"))
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	u.now = func() time.Time { return now }
	finished := 0
	u.done = func() { finished++ }

	// frame lays out the window once, as the frame loop does, without
	// opening a window.
	frame := func() {
		gtx := layout.Context{
			Ops:         new(op.Ops),
			Constraints: layout.Exact(image.Pt(420, 520)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Now:         now,
		}
		u.Layout(gtx)
	}

	frame()
	if got := u.clock(); got != "25:00" {
		t.Fatalf("before the start the clock shows %s, want 25:00", got)
	}
	u.start.Click()
	frame()
	now = now.Add(10 * time.Minute)
	frame()
	if got := u.clock(); got != "15:00" {
		t.Errorf("after 10 minutes the clock shows %s, want 15:00", got)
	}
	now = now.Add(15 * time.Minute)
	frame()
	if finished != 1 || u.running {
		t.Errorf("after 25 minutes: finished %d times, running %v", finished, u.running)
	}
}
