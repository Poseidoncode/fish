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
