// SPDX-License-Identifier: Apache-2.0

// Command background-loading is the cookbook recipe for loading data
// without freezing the window: the work runs on its own goroutine, sends
// progress through a fish.Value and its result through a channel, and
// the window shows a progress bar, the result, or the error with a way
// to try again. See docs/cookbook/background-loading.md.
//
//	go run ./examples/cookbook/background-loading
//	go run ./examples/cookbook/background-loading -fail
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

func main() {
	fail := flag.Bool("fail", false, "make the first load fail")
	flag.Parse()
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Background loading"), app.Size(unit.Dp(560), unit.Dp(640)))
		if err := run(w, *fail); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, fail bool) error {
	th := fish.NewTheme()
	ui := newUI(th, slowLoad(fail), w.Invalidate)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			ui.cancel()
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, ui.Layout)
			e.Frame(gtx.Ops)
		}
	}
}

// loadFunc loads the data. It reports progress from 0 to 1 and stops
// early, returning ctx.Err(), when ctx is cancelled. It runs on its own
// goroutine, so it must not touch the window's state.
type loadFunc func(ctx context.Context, progress func(float32)) ([]string, error)

// slowLoad pretends to download 40 records, a little at a time.
func slowLoad(failFirst bool) loadFunc {
	calls := 0
	return func(ctx context.Context, progress func(float32)) ([]string, error) {
		calls++
		var out []string
		for i := 1; i <= 40; i++ {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(50 * time.Millisecond):
			}
			if failFirst && calls == 1 && i == 25 {
				return nil, errors.New("the server closed the connection")
			}
			out = append(out, fmt.Sprintf("Record %d", i))
			progress(float32(i) / 40)
		}
		return out, nil
	}
}

// result is what a load hands back to the window's goroutine.
type result struct {
	items []string
	err   error
}

type ui struct {
	th   *fish.Theme
	load loadFunc

	// progress is written by the load's goroutine and read by the
	// window's; fish.Value locks for you and its watcher redraws the
	// window. done carries the result. Nothing else is shared.
	progress *fish.Value[float32]
	done     chan result
	stop     context.CancelFunc

	loading bool
	items   []string
	err     error

	invalidate func()

	start, cancelBtn, retry widget.Clickable
	list                    widget.List
}

// newUI returns the window's state; invalidate redraws the window and
// may be called from any goroutine.
func newUI(th *fish.Theme, load loadFunc, invalidate func()) *ui {
	u := &ui{th: th, load: load, progress: fish.NewValue[float32](0)}
	u.list.Axis = layout.Vertical
	u.progress.Watch(func(float32) { invalidate() })
	u.invalidate = invalidate
	return u
}

// begin starts a load, cancelling one that is running.
func (u *ui) begin() {
	u.cancel()
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan result, 1)
	u.stop, u.done, u.loading, u.err = stop, done, true, nil
	u.progress.Set(0)
	go func() {
		items, err := u.load(ctx, u.progress.Set)
		done <- result{items, err}
		u.invalidate()
	}()
}

// cancel stops a running load; its result is dropped.
func (u *ui) cancel() {
	if u.stop != nil {
		u.stop()
		u.stop = nil
	}
	u.done, u.loading = nil, false
}

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	// Gio leaves the window clear; paint the theme's background first.
	paint.Fill(gtx.Ops, u.th.Scheme.Background)
	// Take the result, if it came, without waiting.
	select {
	case r := <-u.done:
		u.loading, u.done, u.stop = false, nil, nil
		if r.err != nil {
			u.err = r.err
		} else {
			u.items, u.err = r.items, nil
		}
	default:
	}
	if u.start.Clicked(gtx) || u.retry.Clicked(gtx) {
		u.begin()
	}
	if u.cancelBtn.Clicked(gtx) {
		u.cancel()
	}
	th := u.th
	return layout.UniformInset(fish.S6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(fish.Text(th, fish.Title, "Records").Layout),
			layout.Rigid(fish.Gap(fish.S4)),
			layout.Rigid(u.status),
			layout.Rigid(fish.Gap(fish.S4)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return fish.List(th, &u.list).Layout(gtx, len(u.items), func(gtx layout.Context, i int) layout.Dimensions {
					return fish.ListItem(th, nil, u.items[i], "").Layout(gtx)
				})
			}),
		)
	})
}

// status shows what the load is doing and the buttons that fit.
func (u *ui) status(gtx layout.Context) layout.Dimensions {
	th := u.th
	gtx.Constraints.Min.X = 0
	switch {
	case u.loading:
		p := u.progress.Get()
		return fish.Column(gtx, fish.S3,
			fish.Text(th, fish.Body, fmt.Sprintf("Loading… %d%%", int(p*100))).Layout,
			fish.ProgressBar(th, u.progress, p).Layout,
			fish.OutlineButton(th, &u.cancelBtn, "Cancel").Layout,
		)
	case u.err != nil:
		return fish.Column(gtx, fish.S3,
			fish.Text(th, fish.Body, "Loading failed: "+u.err.Error()).WithColor(th.Scheme.Danger.Base).Layout,
			fish.Button(th, &u.retry, "Try again").Layout,
		)
	case u.items == nil:
		return fish.Button(th, &u.start, "Load records").Layout(gtx)
	default:
		return fish.Row(gtx, layout.Middle, fish.S3,
			fish.Text(th, fish.Body, fmt.Sprintf("%d records", len(u.items))).Muted().Layout,
			fish.SecondaryButton(th, &u.start, "Reload").Layout,
		)
	}
}
