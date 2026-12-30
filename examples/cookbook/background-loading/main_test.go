// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Poseidoncode/fish/examples/cookbook/internal/cooktest"
	"github.com/Poseidoncode/fish/fish"
)

// stepLoad is a load the test drives: each value sent on step reports
// progress, and closing step (or sending on fail) ends it.
type stepLoad struct {
	step chan float32
	fail chan error
}

func newStepLoad() *stepLoad { return &stepLoad{step: make(chan float32), fail: make(chan error)} }

func (s *stepLoad) load(ctx context.Context, progress func(float32)) ([]string, error) {
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case err := <-s.fail:
			return nil, err
		case p, ok := <-s.step:
			if !ok {
				return []string{"a", "b", "c"}, nil
			}
			progress(p)
		}
	}
}

// waitFor lays out frames until cond holds or a second has passed.
func waitFor(t *testing.T, win *cooktest.Window, th *fish.Theme, u *ui, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(time.Millisecond)
		win.Frame(th, u.Layout)
	}
}

func TestBackgroundLoading(t *testing.T) {
	th := fish.NewTheme()
	s := newStepLoad()
	var redraws atomic.Int32
	u := newUI(th, s.load, func() { redraws.Add(1) })
	win := cooktest.New(560, 640)
	win.Frame(th, u.Layout)

	u.start.Click()
	win.Frame(th, u.Layout)
	if !u.loading {
		t.Fatal("Load did not start loading")
	}
	s.step <- 0.5
	waitFor(t, win, th, u, func() bool { return u.progress.Get() == 0.5 })
	if redraws.Load() == 0 {
		t.Error("progress did not redraw the window")
	}
	win.Save(t, "background-loading")
	close(s.step)
	waitFor(t, win, th, u, func() bool { return !u.loading })
	if len(u.items) != 3 || u.err != nil {
		t.Fatalf("got %v, %v", u.items, u.err)
	}
}

func TestBackgroundLoadingErrorAndRetry(t *testing.T) {
	th := fish.NewTheme()
	s := newStepLoad()
	u := newUI(th, s.load, func() {})
	win := cooktest.New(560, 640)
	win.Frame(th, u.Layout)
	u.start.Click()
	win.Frame(th, u.Layout)
	s.fail <- errors.New("offline")
	waitFor(t, win, th, u, func() bool { return !u.loading })
	if u.err == nil || u.items != nil {
		t.Fatalf("after a failure: items %v, err %v", u.items, u.err)
	}
	u.retry.Click()
	win.Frame(th, u.Layout)
	close(s.step)
	waitFor(t, win, th, u, func() bool { return !u.loading })
	if u.err != nil || len(u.items) != 3 {
		t.Fatalf("after retrying: items %v, err %v", u.items, u.err)
	}
}

func TestBackgroundLoadingCancel(t *testing.T) {
	th := fish.NewTheme()
	s := newStepLoad()
	u := newUI(th, s.load, func() {})
	win := cooktest.New(560, 640)
	win.Frame(th, u.Layout)
	u.start.Click()
	win.Frame(th, u.Layout)
	u.cancelBtn.Click()
	win.Frames(2, th, u.Layout)
	if u.loading || u.err != nil || u.items != nil {
		t.Fatalf("after Cancel: loading %v, items %v, err %v", u.loading, u.items, u.err)
	}
}
