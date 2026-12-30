// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

func TestOverrideAppliesAndRestores(t *testing.T) {
	h := newHarness(false)
	th := h.th
	before := th.tokens()
	red := RGB(0xdc2626)
	var inside Tone
	var radius Radii
	var dark bool
	h.frame(func(gtx layout.Context) layout.Dimensions {
		return th.Override(gtx, func(gtx layout.Context) layout.Dimensions {
			inside, radius, dark = th.Scheme.Primary, th.Radius, th.Scheme.Dark
			return layout.Dimensions{}
		}, DarkMode(true), PrimaryColor(red), Rounded(0))
	})
	if inside.Base != red || radius != (Radii{}) || !dark {
		t.Fatalf("tweaks not applied inside: primary %v, radius %v, dark %v", inside.Base, radius, dark)
	}
	if !sameTokens(th.tokens(), before) {
		t.Fatal("Override must put the theme back")
	}
}

func TestOverrideRestoresAfterPanic(t *testing.T) {
	th := NewTheme()
	before := th.tokens()
	func() {
		defer func() { recover() }()
		th.Override(layout.Context{}, func(layout.Context) layout.Dimensions { panic("boom") }, Rounded(0))
	}()
	if !sameTokens(th.tokens(), before) {
		t.Fatal("Override must put the theme back after a panic")
	}
}

// A Boundary inside an Override, next to one outside it, keeps replaying:
// switching looks every frame must not look like a change.
func TestOverrideKeepsCachesWarm(t *testing.T) {
	h := newHarness(false)
	th := h.th
	var inner, outer Boundary
	square := Rounded(0)
	red := PrimaryColor(RGB(0xdc2626))
	var c1, c2 widget.Clickable
	w := func(gtx layout.Context) layout.Dimensions {
		return Column(gtx, 8,
			func(gtx layout.Context) layout.Dimensions {
				return outer.Layout(gtx, th, Button(th, &c1, "Save").Layout)
			},
			func(gtx layout.Context) layout.Dimensions {
				return th.Override(gtx, func(gtx layout.Context) layout.Dimensions {
					return inner.Layout(gtx, th, Button(th, &c2, "Delete").Layout)
				}, square, red)
			},
		)
	}
	for i := 0; i < 10; i++ {
		h.frame(w)
	}
	if !inner.Replaying() || !outer.Replaying() {
		t.Fatalf("want both boundaries to replay; inner %v, outer %v", inner.Replaying(), outer.Replaying())
	}
}

func TestOverrideAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector adds allocations")
	}
	th := NewTheme()
	var ops op.Ops
	var c widget.Clickable
	look := Tweaks(Rounded(0), PrimaryColor(RGB(0xdc2626)), TextScale(1.2))
	now := time.Unix(1e6, 0)
	frame := func() {
		ops.Reset()
		now = now.Add(time.Second)
		gtx := layout.Context{Ops: &ops, Now: now, Constraints: layout.Constraints{Max: image.Pt(800, 600)}, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		th.Override(gtx, Button(th, &c, "Delete").Layout, look, Dense())
	}
	for i := 0; i < 20; i++ {
		frame()
	}
	if n := testing.AllocsPerRun(50, frame); n > 0 {
		t.Errorf("a steady frame with an Override made %v allocations, want 0", n)
	}
}

func sameTokens(a, b themeTokens) bool {
	a.strings.Dates.Month, b.strings.Dates.Month = nil, nil
	return a.scheme == b.scheme && a.accent == b.accent && a.face == b.face && a.typ == b.typ &&
		a.radius == b.radius && a.motion == b.motion && a.finger == b.finger && a.hc == b.hc &&
		a.density == b.density && a.crispText == b.crispText && a.strings.Search == b.strings.Search
}
