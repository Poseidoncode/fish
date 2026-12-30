// SPDX-License-Identifier: Apache-2.0

package data

import (
	"context"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// TestDroppedViewsAreFreed checks that a frame doesn't keep views alive:
// a program that makes a view for each screen it opens over one
// long-lived frame must not keep every old view, its rows and its
// background sorting.
func TestDroppedViewsAreFreed(t *testing.T) {
	f := NewFrame(Col("n", Int))
	for i := range 1000 {
		f.Append(int64(i))
	}
	var freed atomic.Int32
	for range 20 {
		v := NewView(f)
		v.SetSort(0, true)
		if err := v.Wait(context.Background()); err != nil {
			t.Fatal(err)
		}
		runtime.AddCleanup(v, func(*atomic.Int32) { freed.Add(1) }, &freed)
	}
	for i := 0; i < 50 && freed.Load() < 20; i++ {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	if n := freed.Load(); n < 20 {
		t.Fatalf("%d of 20 dropped views were freed", n)
	}
	// Appending after the views are gone still works and drops them.
	f.Append(int64(1))
	if hs := f.hooks.Load(); hs != nil && len(*hs) != 0 {
		t.Errorf("%d append hooks left", len(*hs))
	}
}

// TestCloseStopsAView checks that a closed view no longer follows its
// frame.
func TestCloseStopsAView(t *testing.T) {
	f := NewFrame(Col("n", Int))
	v := NewView(f)
	calls := 0
	v.OnChange = func() { calls++ }
	f.Append(int64(1))
	if calls == 0 {
		t.Fatal("OnChange not called before Close")
	}
	v.Close()
	calls = 0
	f.Append(int64(2))
	if calls != 0 {
		t.Errorf("OnChange called %d times after Close", calls)
	}
}
