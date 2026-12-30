// SPDX-License-Identifier: Apache-2.0

package data

import (
	"math"
	"sync"
	"time"

	"github.com/Poseidoncode/fish/charts"
)

// Stream is a live series for a chart that any goroutine may feed: a
// device reader, a network client, a timer. Push stores samples; the
// window's goroutine calls Sync at the start of a frame to move them into
// the series the chart draws, so drawing never waits for a lock. The
// series keeps the newest points up to its capacity.
type Stream struct {
	// OnChange, if set, is called by Push, from the pushing goroutine,
	// at most once per frame's Sync; set it to the window's Invalidate.
	OnChange func()

	mu       sync.Mutex
	pending  []point
	notified bool
	dropped  int
	ring     *charts.Ring
	last     point
	has      bool
}

type point struct{ x, y float64 }

// NewStream returns a stream whose series keeps up to capacity points.
func NewStream(capacity int) *Stream {
	return &Stream{ring: charts.NewRing(capacity)}
}

// Push adds a sample at t. Samples should come in time order.
func (s *Stream) Push(t time.Time, v float64) {
	s.PushAt(float64(t.UnixNano())/1e9, v)
}

// PushAt adds a sample with any X, such as seconds, in ascending order.
func (s *Stream) PushAt(x, y float64) {
	s.mu.Lock()
	// Keep at most a ring's worth of pending samples; older ones would
	// be dropped by the ring anyway.
	if len(s.pending) >= s.ring.Cap() {
		copy(s.pending, s.pending[1:])
		s.pending = s.pending[:len(s.pending)-1]
		s.dropped++
	}
	s.pending = append(s.pending, point{x, y})
	notify := !s.notified
	s.notified = true
	s.mu.Unlock()
	if notify && s.OnChange != nil {
		s.OnChange()
	}
}

// Sync moves the samples pushed since the last call into the series. Call
// it on the window's goroutine before drawing; it reports whether there
// were any.
func (s *Stream) Sync() bool {
	s.mu.Lock()
	p := s.pending
	s.pending = s.pending[len(s.pending):]
	s.notified = false
	s.mu.Unlock()
	for _, q := range p {
		s.ring.Push(q.x, q.y)
	}
	if len(p) > 0 {
		s.last, s.has = p[len(p)-1], true
	}
	s.mu.Lock()
	if len(s.pending) == 0 {
		s.pending = p[:0]
	}
	s.mu.Unlock()
	return len(p) > 0
}

// Series returns the series for a chart, such as charts.Line's Data. Use
// it on the window's goroutine.
func (s *Stream) Series() *charts.Ring { return s.ring }

// Latest returns the newest synced sample.
func (s *Stream) Latest() (x, y float64, ok bool) { return s.last.x, s.last.y, s.has }

// Len returns the number of points in the series.
func (s *Stream) Len() int { return s.ring.Len() }

// Stats returns the smallest, largest and mean value of the points with
// X at or after from, NaN when there are none.
func (s *Stream) Stats(from float64) (lo, hi, mean float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	n, sum := 0, 0.0
	for i := s.ring.Len() - 1; i >= 0; i-- {
		x, y := s.ring.At(i)
		if x < from {
			break
		}
		if math.IsNaN(y) {
			continue
		}
		lo, hi, sum = min(lo, y), max(hi, y), sum+y
		n++
	}
	if n == 0 {
		return math.NaN(), math.NaN(), math.NaN()
	}
	return lo, hi, sum / float64(n)
}

// Reset removes every point.
func (s *Stream) Reset() {
	s.mu.Lock()
	s.pending = s.pending[:0]
	s.mu.Unlock()
	s.ring.Reset()
	s.has = false
}
