// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
)

// Animation slots, so one widget can animate several properties.
const (
	slotHover uint8 = iota
	slotPress
	slotFocus
	slotValue
	slotOpen
	slotExtra
)

type animKey struct {
	id   any
	slot uint8
}

type anim struct {
	from, to float32
	start    time.Time
	dur      time.Duration
	seen     time.Time
}

type animStore struct {
	m         map[animKey]*anim
	lastSweep time.Time
}

// Animate returns a value that eases toward target over d, for the
// property identified by id (typically a pointer to widget state) and slot.
// The first call for a property returns target without animating. While a
// transition runs, Animate schedules another frame.
func (th *Theme) Animate(gtx layout.Context, id any, slot uint8, target float32, d time.Duration) float32 {
	s := &th.anims
	if s.m == nil {
		s.m = make(map[animKey]*anim)
	}
	now := gtx.Now
	s.sweep(now)
	k := animKey{id, slot}
	a, ok := s.m[k]
	if !ok {
		a = &anim{from: target, to: target, start: now, dur: d}
		s.m[k] = a
	}
	a.seen = now
	if a.to != target {
		a.from = a.value(now)
		a.to = target
		a.start = now
		a.dur = d
	}
	v := a.value(now)
	if v != a.to {
		th.invalidate(gtx, op.InvalidateCmd{})
	}
	return v
}

// AnimateBool is Animate for a boolean target, returning 0..1.
func (th *Theme) AnimateBool(gtx layout.Context, id any, slot uint8, on bool, d time.Duration) float32 {
	t := float32(0)
	if on {
		t = 1
	}
	return th.Animate(gtx, id, slot, t, d)
}

func (a *anim) value(now time.Time) float32 {
	if a.dur <= 0 || a.from == a.to {
		return a.to
	}
	p := float32(now.Sub(a.start)) / float32(a.dur)
	if p >= 1 {
		a.from = a.to
		return a.to
	}
	if p < 0 {
		p = 0
	}
	return a.from + (a.to-a.from)*EaseOutCubic(p)
}

// sweep forgets properties that have not been laid out for a while.
func (s *animStore) sweep(now time.Time) {
	if now.Sub(s.lastSweep) < 10*time.Second {
		return
	}
	s.lastSweep = now
	for k, a := range s.m {
		if now.Sub(a.seen) > 30*time.Second {
			delete(s.m, k)
		}
	}
}

// EaseOutCubic decelerates to a stop.
func EaseOutCubic(t float32) float32 {
	t = 1 - t
	return 1 - t*t*t
}

// EaseInOutCubic accelerates, then decelerates.
func EaseInOutCubic(t float32) float32 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	t = -2*t + 2
	return 1 - t*t*t/2
}

func lerp(a, b, t float32) float32 { return a + (b-a)*t }
