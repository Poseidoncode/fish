// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"image"
	"os"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// frameAllocs returns the allocations of one steady frame of page p.
func frameAllocs(t testing.TB, p Page, prof string) float64 {
	th := fish.NewTheme()
	a := New(th)
	a.Page = p
	a.NoBoundaries = os.Getenv("FISH_LIVE") != ""
	var r input.Router
	var ops op.Ops
	now := time.Unix(1e6, 0)
	frame := func() {
		ops.Reset()
		now = now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5}, Constraints: layout.Exact(image.Pt(2040, 1350)), Source: r.Source()}
		a.Layout(gtx)
		r.Frame(&ops)
	}
	for i := 0; i < 30; i++ {
		frame()
	}
	if prof != "" {
		runtime.MemProfileRate = 1
		defer func() { runtime.MemProfileRate = 512 * 1024 }()
		for i := 0; i < 200; i++ {
			frame()
		}
		runtime.GC()
		runtime.GC()
		f, _ := os.Create(prof)
		pprof.Lookup("allocs").WriteTo(f, 0)
		f.Close()
	}
	return testing.AllocsPerRun(50, frame)
}

func TestFrameAllocsProfile(t *testing.T) {
	out := os.Getenv("FISH_ALLOC_PROFILE")
	if out == "" {
		t.Skip("set FISH_ALLOC_PROFILE to write a profile")
	}
	for _, p := range []Page{Overview, Buttons, Forms, Pickers, Navigation, Structure, Data, Content, Feedback, Foundations} {
		if pg := os.Getenv("FISH_PAGE"); pg != "" && pg != pageInfo[p].title[:3] {
			continue
		}
		frameAllocs(t, p, out+"."+pageInfo[p].title[:3])
	}
}

func TestFrameAllocsReport(t *testing.T) {
	for _, p := range []Page{Overview, Buttons, Forms, Pickers, Navigation, Structure, Data, Content, Feedback, Foundations} {
		t.Logf("%-12s %.0f allocs per frame", pageInfo[p].title, frameAllocs(t, p, ""))
	}
}

// TestFrameAllocsBudget fails when a gallery page starts allocating
// noticeably more per frame. Most of what remains comes from Gio's own
// input router, which sorts focusable widgets with a sort that allocates;
// with that sort fixed, cached frames make none.
func TestFrameAllocsBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	for _, p := range []Page{Overview, Buttons, Forms, Pickers, Navigation, Structure, Data, Content, Feedback, Foundations} {
		if n := frameAllocs(t, p, ""); n > 70 {
			t.Errorf("%s: %.0f allocations per frame, budget 70", pageInfo[p].title, n)
		}
	}
}
