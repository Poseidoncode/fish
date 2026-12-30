// SPDX-License-Identifier: Apache-2.0

// Command canvasbench measures the canvas package on this computer's GPU,
// in a real window: a still image, brush dabs, a live filter, panning,
// turning and zooming, on images of 4096 and 8192 pixels. It prints frame
// times and writes them to a file, for deciding whether the canvas needs
// a direct GPU path (docs/rfc/gpu-canvas.md).
//
//	go run ./cmd/canvasbench                    # every scenario, 5 s each
//	go run ./cmd/canvasbench -seconds 10 -only 4k-dab,4k-filter
//
// Keep the window in front and the computer otherwise idle. Frame
// intervals are capped by the display's refresh rate: at 60 Hz a frame
// takes at least 16.7 ms, so look at "over 16.7 ms", and at the submit
// time, which is the time spent rendering and presenting.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/canvas"
	"github.com/Poseidoncode/fish/fish"
)

func main() {
	seconds := flag.Float64("seconds", 5, "measured seconds per scenario")
	warmup := flag.Float64("warmup", 1, "seconds per scenario before measuring")
	only := flag.String("only", "", "comma-separated scenarios to run (default: all)")
	out := flag.String("out", "canvasbench-results.txt", "file the results are written to")
	list := flag.Bool("list", false, "list the scenarios and exit")
	quit := flag.Bool("quit", false, "close the window when done, instead of showing the results")
	flag.Parse()
	all := scenarios()
	if *list {
		for _, s := range all {
			fmt.Printf("%-14s %s\n", s.name, s.what)
		}
		return
	}
	var run []scenario
	for _, s := range all {
		if *only == "" || contains(strings.Split(*only, ","), s.name) {
			run = append(run, s)
		}
	}
	if len(run) == 0 {
		log.Fatalf("canvasbench: no scenario matches -only %q; see -list", *only)
	}
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Fish canvas benchmark"), app.Size(unit.Dp(1600), unit.Dp(1000)))
		r := newRunner(run, dur(*warmup), dur(*seconds))
		if err := loop(w, r, *out, *quit); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func dur(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func contains(list []string, s string) bool {
	for _, l := range list {
		if strings.TrimSpace(l) == s {
			return true
		}
	}
	return false
}

func loop(w *app.Window, r *runner, out string, quit bool) error {
	var ops op.Ops
	written := false
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			begin := time.Now()
			gtx := app.NewContext(&ops, e)
			r.layout(gtx, begin)
			laid := time.Now()
			e.Frame(gtx.Ops)
			r.record(begin, laid.Sub(begin), time.Since(laid))
			if r.done() && !written {
				written = true
				text := report(r.results, header(gtx))
				fmt.Print(text)
				if err := os.WriteFile(out, []byte(text), 0o644); err != nil {
					log.Printf("canvasbench: %v", err)
				} else {
					log.Printf("canvasbench: results in %s; close the window to quit", out)
				}
				if quit {
					return nil
				}
				w.Invalidate()
			}
		}
	}
}

// header describes this run: the system, Loaves and the window.
func header(gtx layout.Context) string {
	gio := "github.com/Poseidoncode/loaves (version unknown)"
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, d := range bi.Deps {
			if d.Path == "github.com/Poseidoncode/loaves" {
				gio = "github.com/Poseidoncode/loaves " + d.Version
				if d.Replace != nil {
					gio += " => " + d.Replace.Path + " " + d.Replace.Version
				}
			}
		}
	}
	return fmt.Sprintf("# canvasbench %s, %s/%s, %d CPUs, %s, pen fields: %v, dynamic tiles: %v\n# window %d×%d px, %.2f px per dp; the GPU and the display's refresh rate are not known to the program: note them here.",
		time.Now().Format("2006-01-02 15:04"), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), gio, canvas.PenPressure(), canvas.DynamicTiles(),
		gtx.Constraints.Max.X, gtx.Constraints.Max.Y, gtx.Metric.PxPerDp)
}

// runner steps through the scenarios, one frame at a time.
type runner struct {
	th        *fish.Theme
	list      []scenario
	warm, run time.Duration
	idx       int
	frame     int
	started   time.Time
	// measureFrom is the first measured frame's start: a scenario runs
	// for its full time even when its first frames were slow.
	measureFrom time.Time
	lastBegin   time.Time
	view        canvas.View
	img         *canvas.Image
	current     result
	results     []result
	measuring   bool
}

func newRunner(list []scenario, warm, run time.Duration) *runner {
	return &runner{th: fish.NewTheme(fish.WithDark(true)), list: list, warm: warm, run: run}
}

func (r *runner) done() bool { return r.idx >= len(r.list) }

// layout draws the next frame of the current scenario, or the results.
func (r *runner) layout(gtx layout.Context, now time.Time) {
	if r.done() {
		text := report(r.results, "Done. The results are printed and written to the -out file.")
		layout.UniformInset(24).Layout(gtx, fish.Text(r.th, fish.Caption, text).Layout)
		return
	}
	s := r.list[r.idx]
	if r.img == nil {
		r.img = s.img()
		r.view = canvas.View{}
		r.started = time.Now() // making the image is not measured
		r.measureFrom = time.Time{}
		r.frame = 0
		r.current = result{name: s.name, what: s.what}
	}
	if r.frame == 1 {
		s.setup(&r.view) // after the first frame fitted the image
	}
	if r.frame > 1 {
		s.step(r.frame, r.img, &r.view)
	}
	r.measuring = r.frame > 1 && now.Sub(r.started) >= r.warm
	if r.measuring && r.measureFrom.IsZero() {
		r.measureFrom = now
	}
	canvas.ViewOf(r.th, &r.view, r.img).Layout(gtx)
	gtx.Execute(op.InvalidateCmd{})
	r.frame++
}

// record keeps a frame's times, and moves on once the scenario has run
// long enough.
func (r *runner) record(begin time.Time, layout, submit time.Duration) {
	if r.done() {
		return
	}
	if r.measuring && !r.lastBegin.IsZero() {
		r.current.samples = append(r.current.samples, sample{interval: begin.Sub(r.lastBegin), layout: layout, submit: submit})
	}
	r.lastBegin = begin
	if !r.measureFrom.IsZero() && begin.Sub(r.measureFrom) >= r.run && len(r.current.samples) >= 2 {
		r.results = append(r.results, r.current)
		r.idx++
		r.img = nil
		r.lastBegin = time.Time{}
	}
}
