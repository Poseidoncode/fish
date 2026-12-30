// SPDX-License-Identifier: Apache-2.0

package charts

import "math"

// A Series is a sequence of points. Line and area charts need X in
// ascending order; scatter charts take any order. A NaN Y is a gap.
//
// A Series whose points change should also have a Version method that
// returns a new number after each change, as Points and Ring do; charts
// use it to replay their drawing while nothing changed. A Series without
// one is drawn again every frame.
type Series interface {
	Len() int
	At(i int) (x, y float64)
}

// Points is a Series held in two slices of equal length. Charts read the
// slices directly, which makes very long series cheap. After changing the
// slices, call Changed.
type Points struct {
	X, Y    []float64
	version uint64
}

// Len returns the number of points.
func (p *Points) Len() int { return min(len(p.X), len(p.Y)) }

// At returns point i.
func (p *Points) At(i int) (x, y float64) { return p.X[i], p.Y[i] }

// Changed tells charts that the points changed.
func (p *Points) Changed() { p.version++ }

// Version returns a number that changes with every call to Changed.
func (p *Points) Version() uint64 { return p.version + 1 }

// Ring is a Series of at most a fixed number of points, for live data:
// when it is full, Push drops the oldest point. It does not allocate after
// NewRing. Push X in ascending order to draw it as a line.
type Ring struct {
	x, y    []float64
	start   int
	n       int
	version uint64
}

// NewRing returns an empty ring that holds up to capacity points.
func NewRing(capacity int) *Ring {
	capacity = max(1, capacity)
	return &Ring{x: make([]float64, capacity), y: make([]float64, capacity)}
}

// Push adds a point, dropping the oldest one if the ring is full.
func (r *Ring) Push(x, y float64) {
	c := len(r.x)
	if r.n < c {
		i := (r.start + r.n) % c
		r.x[i], r.y[i] = x, y
		r.n++
	} else {
		r.x[r.start], r.y[r.start] = x, y
		r.start = (r.start + 1) % c
	}
	r.version++
}

// Reset removes every point.
func (r *Ring) Reset() {
	r.start, r.n = 0, 0
	r.version++
}

// Len returns the number of points.
func (r *Ring) Len() int { return r.n }

// Cap returns the most points the ring holds.
func (r *Ring) Cap() int { return len(r.x) }

// At returns point i, 0 being the oldest.
func (r *Ring) At(i int) (x, y float64) {
	j := (r.start + i) % len(r.x)
	return r.x[j], r.y[j]
}

// Version returns a number that changes with every Push and Reset.
func (r *Ring) Version() uint64 { return r.version + 1 }

// bounds returns the range of X and of the finite Y values of s.
func bounds(s Series) (x0, x1, y0, y1 float64, ok bool) {
	n := s.Len()
	x0, y0 = math.Inf(1), math.Inf(1)
	x1, y1 = math.Inf(-1), math.Inf(-1)
	for i := 0; i < n; i++ {
		x, y := s.At(i)
		if math.IsNaN(x) {
			continue
		}
		x0, x1 = math.Min(x0, x), math.Max(x1, x)
		if !math.IsNaN(y) && !math.IsInf(y, 0) {
			y0, y1 = math.Min(y0, y), math.Max(y1, y)
			ok = true
		}
	}
	return x0, x1, y0, y1, ok
}

// search returns the smallest index i with X(i) >= x, for a series sorted
// by X.
func search(s Series, x float64) int {
	if p, ok := s.(*Points); ok {
		xs := p.X[:p.Len()]
		lo, hi := 0, len(xs)
		for lo < hi {
			m := int(uint(lo+hi) >> 1)
			if xs[m] < x {
				lo = m + 1
			} else {
				hi = m
			}
		}
		return lo
	}
	lo, hi := 0, s.Len()
	for lo < hi {
		m := int(uint(lo+hi) >> 1)
		if mx, _ := s.At(m); mx < x {
			lo = m + 1
		} else {
			hi = m
		}
	}
	return lo
}
