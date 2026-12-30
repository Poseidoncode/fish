// SPDX-License-Identifier: Apache-2.0

// Command datagrid runs the data benchmark scenarios of
// docs/bench/data-scenarios.md with Fish and prints the results in Go's
// benchmark format, so benchstat and the site's performance page read
// them. Other frameworks can make the same rows and report the same
// measurements for comparison.
//
//	go run ./bench/datagrid                  # 10,000,000 rows, CPU only
//	EGL_PLATFORM=surfaceless go run ./bench/datagrid -gpu   # also draw each frame with the GPU
package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"log"
	"os"
	"runtime"
	"slices"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/data"
	"github.com/Poseidoncode/fish/fish"
)

var (
	rows   = flag.Int("rows", 10_000_000, "rows in the scenario")
	frames = flag.Int("frames", 300, "frames to scroll")
	gpu    = flag.Bool("gpu", false, "draw every frame with the GPU (headless) and include it in the frame time")
	budget = flag.Duration("budget", 8*time.Millisecond, "fail when the median frame takes longer")
)

func main() {
	flag.Parse()
	log.SetFlags(0)
	name := scale(*rows)
	fmt.Printf("# data scenarios, %d rows, %s %s/%s, %d CPUs\n", *rows, runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	t0 := time.Now()
	f := data.Scenario(*rows)
	report("DataLoad"+name, 1, time.Since(t0))

	v := data.NewView(f)
	median := scroll(v, "DataGridScroll"+name)
	for _, c := range []struct {
		name string
		set  func(v *data.View)
	}{
		{"DataSortFloat" + name, func(v *data.View) { v.SetSort(3, true) }},
		{"DataSortText" + name, func(v *data.View) { v.SetSort(1, false) }},
		{"DataFilter" + name, func(v *data.View) { v.SetFilter(data.Contains("drill", 1)) }},
		{"DataGroup" + name, func(v *data.View) { v.SetGroup(2, data.Agg{Op: data.Sum, Col: 3}, data.Agg{Op: data.Mean, Col: 3}) }},
	} {
		v := data.NewView(f)
		t := time.Now()
		c.set(v)
		if err := v.Wait(context.Background()); err != nil {
			log.Fatal(err)
		}
		report(c.name, 1, time.Since(t))
	}
	sorted := data.NewView(f)
	sorted.SetSort(3, true)
	sorted.Wait(context.Background())
	scroll(sorted, "DataGridScrollSorted"+name)
	if median > *budget {
		fmt.Fprintf(os.Stderr, "median frame %v is over the budget of %v\n", median, *budget)
		os.Exit(1)
	}
}

func scale(n int) string {
	switch {
	case n%1_000_000 == 0:
		return fmt.Sprintf("%dM", n/1_000_000)
	case n%1000 == 0:
		return fmt.Sprintf("%dk", n/1000)
	}
	return fmt.Sprint(n)
}

// scroll scrolls a 1280×800 dp grid by three rows a frame and reports
// the frame times: input, layout and op recording, and with -gpu the
// drawing too.
func scroll(v *data.View, name string) time.Duration {
	th := fish.NewTheme()
	var g data.Grid
	var router input.Router
	var ops op.Ops
	size := image.Pt(1280, 800)
	var win *headless.Window
	if *gpu {
		var err error
		win, err = headless.NewWindow(size.X, size.Y)
		if err != nil {
			log.Fatalf("-gpu: %v", err)
		}
		defer win.Release()
	}
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	frame := func() {
		ops.Reset()
		now = now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size), Source: router.Source()}
		th.Root(gtx, func(gtx layout.Context) layout.Dimensions { return data.GridView(th, &g, v).Layout(gtx) })
		router.Frame(&ops)
		if win != nil {
			if err := win.Frame(&ops); err != nil {
				log.Fatal(err)
			}
			// Screenshot waits for the GPU to finish the frame.
			img := image.NewRGBA(image.Rect(0, 0, 1, 1))
			if err := win.Screenshot(img); err != nil {
				log.Fatal(err)
			}
		}
	}
	for range 5 {
		frame()
	}
	times := make([]time.Duration, 0, *frames)
	for range *frames {
		router.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(640, 400), Scroll: f32.Pt(0, 120)})
		t := time.Now()
		frame()
		times = append(times, time.Since(t))
	}
	slices.Sort(times)
	p50 := times[len(times)/2]
	p99 := times[len(times)*99/100]
	var sum time.Duration
	for _, t := range times {
		sum += t
	}
	what := "cpu"
	if *gpu {
		what = "gpu"
	}
	fmt.Printf("Benchmark%s/%s-%d\t%d\t%d ns/op\t%d p50-ns\t%d p99-ns\n", name, what, runtime.GOMAXPROCS(0), len(times), int64(sum)/int64(len(times)), p50.Nanoseconds(), p99.Nanoseconds())
	return p50
}

func report(name string, n int, d time.Duration) {
	fmt.Printf("Benchmark%s-%d\t%d\t%d ns/op\n", name, runtime.GOMAXPROCS(0), n, d.Nanoseconds()/int64(n))
}
