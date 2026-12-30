// SPDX-License-Identifier: Apache-2.0

package main

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
)

// TestRunner runs two short scenarios on the headless GPU, as the window
// would, and checks the report.
func TestRunner(t *testing.T) {
	win, err := headless.NewWindow(800, 500)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	var list []scenario
	for _, s := range scenarios() {
		if s.name == "4k-dab" || s.name == "4k-pan-turned" {
			list = append(list, s)
		}
	}
	r := newRunner(list, 20*time.Millisecond, 100*time.Millisecond)
	var ops op.Ops
	var router input.Router
	for i := 0; i < 400 && !r.done(); i++ {
		ops.Reset()
		begin := time.Now()
		gtx := layout.Context{Ops: &ops, Now: begin, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(800, 500)), Source: router.Source()}
		r.layout(gtx, begin)
		laid := time.Now()
		if err := win.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		router.Frame(&ops)
		r.record(begin, laid.Sub(begin), time.Since(laid))
	}
	if !r.done() || len(r.results) != 2 {
		t.Fatalf("finished %v with %d results", r.done(), len(r.results))
	}
	for _, res := range r.results {
		if len(res.samples) < 2 {
			t.Errorf("%s: %d samples", res.name, len(res.samples))
		}
	}
	text := report(r.results, "# test")
	for _, want := range []string{"4k-dab", "4k-pan-turned", "interval p50 p95 p99", "over 16.7 / 8.3 ms"} {
		if !strings.Contains(text, want) {
			t.Errorf("report lacks %q:\n%s", want, text)
		}
	}
	t.Log("\n" + text)
}
