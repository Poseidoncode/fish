// SPDX-License-Identifier: Apache-2.0

package data

import (
	"context"
	"image"
	"sync"
	"testing"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

var (
	bigOnce  sync.Once
	bigFrame *Frame
)

// big returns the benchmark scenario's frame of ten million rows
// (docs/bench/data-scenarios.md), made once.
func big() *Frame {
	bigOnce.Do(func() { bigFrame = Scenario(10_000_000) })
	return bigFrame
}

// BenchmarkGridScroll10M scrolls a grid of ten million rows by three rows
// a frame and measures a frame: input, layout and op recording.
func BenchmarkGridScroll10M(b *testing.B) {
	benchScroll(b, NewView(big()))
}

// BenchmarkGridScroll10MSorted does the same on the rows sorted by value.
func BenchmarkGridScroll10MSorted(b *testing.B) {
	v := NewView(big())
	v.SetSort(3, true)
	if err := v.Wait(context.Background()); err != nil {
		b.Fatal(err)
	}
	benchScroll(b, v)
}

func benchScroll(b *testing.B, v *View) {
	th := fish.NewTheme()
	var g Grid
	w := fishtest.New(b, func(gtx layout.Context) layout.Dimensions {
		return GridView(th, &g, v).Layout(gtx)
	}, fishtest.Theme(th), fishtest.Size(1280, 800))
	w.Frames(3)
	at := f32.Pt(640, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		w.Router().Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: at, Scroll: f32.Pt(0, 120)})
		w.Frame()
	}
	b.StopTimer()
	if g.List.Position.First == 0 {
		b.Fatal("the grid didn't scroll")
	}
}

func benchCompute(b *testing.B, set func(v *View)) {
	f := big()
	b.ResetTimer()
	for b.Loop() {
		v := NewView(f)
		set(v)
		if err := v.Wait(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkSort10M sorts ten million rows by a float column.
func BenchmarkSort10M(b *testing.B) {
	benchCompute(b, func(v *View) { v.SetSort(3, false) })
}

// BenchmarkSortString10M sorts them by a text column.
func BenchmarkSortString10M(b *testing.B) {
	benchCompute(b, func(v *View) { v.SetSort(1, false) })
}

// BenchmarkFilter10M keeps the rows whose name contains a word.
func BenchmarkFilter10M(b *testing.B) {
	benchCompute(b, func(v *View) { v.SetFilter(Contains("drill", 1)) })
}

// BenchmarkGroup10M groups them by category with two aggregates.
func BenchmarkGroup10M(b *testing.B) {
	benchCompute(b, func(v *View) { v.SetGroup(2, Agg{Sum, 3}, Agg{Mean, 3}) })
}

var _ = image.Point{}

// BenchmarkSortedAppend adds 1,000 rows to a view of 1,000,000 rows
// sorted by value, as a stream does a few times a second. The new rows
// are placed by binary search, so the time grows with the rows only by
// copying them, not by comparing each.
func BenchmarkSortedAppend(b *testing.B) {
	const n = 1_000_000
	f := Scenario(n + 1000)
	v := NewView(f)
	defer v.Close()
	req := request{sortCol: 3, groupCol: -1}
	full := f.Snapshot()
	part := *full
	part.n = n
	prev, _ := v.compute(context.Background(), &part, req, nil)
	for b.Loop() {
		v.compute(context.Background(), full, req, prev)
	}
}
