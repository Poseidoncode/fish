// SPDX-License-Identifier: Apache-2.0

package mon

import "sync"

// Store hands samples from a feed's goroutine to the UI's. A feed calls
// Push from any goroutine; the UI calls Drain once per frame. This is the
// only place the two meet, so the UI packages need no locks and know
// nothing about where data comes from.
type Store struct {
	// Notify, if set, is called after each Push, typically to invalidate
	// the window. Set it before the feed starts.
	Notify func()

	mu      sync.Mutex
	pending []Sample
	spare   []Sample
}

// Push adds a batch of samples. It copies them.
func (s *Store) Push(batch []Sample) {
	s.mu.Lock()
	s.pending = append(s.pending, batch...)
	s.mu.Unlock()
	if s.Notify != nil {
		s.Notify()
	}
}

// Drain calls f for each sample pushed since the last Drain, oldest
// first.
func (s *Store) Drain(f func(Sample)) {
	s.mu.Lock()
	batch := s.pending
	s.pending = s.spare[:0]
	s.mu.Unlock()
	for _, x := range batch {
		f(x)
	}
	s.spare = batch
}
