// SPDX-License-Identifier: Apache-2.0

package data

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// failing is a source whose pages always fail, as a database that went
// away does.
type failing struct{ loads atomic.Int32 }

func (*failing) Columns() []Column                { return []Column{Col("a", String)} }
func (*failing) Len(context.Context) (int, error) { return 1000, nil }
func (s *failing) Load(context.Context, int, int) ([][]string, error) {
	s.loads.Add(1)
	return nil, errors.New("connection refused")
}

// TestPagedFailedPageWaits checks that a page that failed isn't asked
// for again on every frame: a window draws a frame after each change,
// and a page loaded again at once would ask the source many times a
// second for as long as it fails.
func TestPagedFailedPageWaits(t *testing.T) {
	src := &failing{}
	p := NewPaged(src)
	deadline := time.Now().Add(time.Second)
	for !p.isKnown() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	// About 100 frames in half a second, each asking for the first rows.
	for range 100 {
		p.Want(0, 20)
		time.Sleep(5 * time.Millisecond)
	}
	if p.Err() == nil {
		t.Fatal("no error reported")
	}
	if n := src.loads.Load(); n > 10 {
		t.Errorf("the source was asked %d times in half a second", n)
	}
	// Reload asks again at once.
	before := src.loads.Load()
	p.Reload()
	for !p.isKnown() {
		time.Sleep(time.Millisecond)
	}
	p.Want(0, 20)
	time.Sleep(20 * time.Millisecond)
	if src.loads.Load() == before {
		t.Error("Reload didn't load the pages again")
	}
}

func (p *Paged) isKnown() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.known
}

// growing is a source that gets another row before each count.
type growing struct{ n atomic.Int32 }

func (*growing) Columns() []Column                  { return []Column{Col("a", String)} }
func (s *growing) Len(context.Context) (int, error) { return int(s.n.Add(1)), nil }
func (*growing) Load(context.Context, int, int) ([][]string, error) {
	return nil, nil
}
func (*growing) LoadSorted(context.Context, int, int, int, bool) ([][]string, error) {
	return nil, nil
}

// TestPagedSortKeepsNewCount checks that SetSort, which shows the old
// number of rows until the source has counted them again, doesn't put it
// in place of the new one.
func TestPagedSortKeepsNewCount(t *testing.T) {
	src := &growing{}
	p := NewPaged(src)
	for !p.isKnown() {
		time.Sleep(time.Millisecond)
	}
	counted := make(chan struct{}, 1)
	p.OnChange = func() { counted <- struct{}{} }
	p.Len() // from now on the model tells when it has counted
	old := 0
	const rounds = 5000
	for i := range rounds {
		p.SetSort(0, i%2 == 0)
		if !p.isKnown() {
			t.Fatal("the number of rows isn't known while the source counts them again")
		}
		<-counted
		if p.Len() != int(src.n.Load()) {
			old++
		}
	}
	if old > 0 {
		t.Errorf("the old number of rows came back %d times of %d", old, rounds)
	}
}

// gated is a source that counts its rows once the gate is open.
type gated struct {
	growing
	gate chan struct{}
}

func (s *gated) Len(ctx context.Context) (int, error) {
	<-s.gate
	return s.growing.Len(ctx)
}

// TestPagedOnChangeAfterNew checks that a program may set OnChange after
// NewPaged, which has begun to count the rows by then: without a race,
// and without missing the notice once it has shown the model.
func TestPagedOnChangeAfterNew(t *testing.T) {
	for _, shown := range []bool{false, true} {
		src := &gated{gate: make(chan struct{})}
		if !shown {
			close(src.gate) // the count ends while OnChange is being set
		}
		p := NewPaged(src)
		notices := make(chan struct{}, 1)
		p.OnChange = func() { notices <- struct{}{} }
		if !shown {
			// Taking p.mu here would put the two in order, and hide a
			// race from the detector.
			time.Sleep(10 * time.Millisecond)
		} else {
			if n := p.Len(); n != 0 {
				t.Fatalf("%d rows before the source has counted them", n)
			}
			close(src.gate)
			select {
			case <-notices:
			case <-time.After(5 * time.Second):
				t.Fatal("no notice of the number of rows")
			}
		}
		for !p.isKnown() {
			time.Sleep(time.Millisecond)
		}
		if n := p.Len(); n != 1 {
			t.Errorf("%d rows, want 1", n)
		}
	}
}
