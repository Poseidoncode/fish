// SPDX-License-Identifier: Apache-2.0

package mon

import (
	"flag"
	"runtime"
	"testing"
	"time"
)

var soak = flag.Duration("soak", 4*time.Hour, "simulated time of TestSoak")

// TestSoak runs the screen through hours of simulated data, at one reading
// a second from each of the 20 sensors and a frame every five simulated
// seconds, and checks that the live heap stops growing once the trend
// history is full: from the end of the first hour to the end of the run
// it may grow by at most 5%.
//
// Time is simulated, so four hours take seconds; the frames are laid out
// with the router as in a window, but not rendered on a GPU. A wall-clock
// run of the real program is in bench/README.md.
func TestSoak(t *testing.T) {
	if testing.Short() {
		t.Skip("soak test skipped in -short mode")
	}
	a := newTestApp(false)
	sim := NewSim(a.sensors, 7)
	f := newFrames(1280, 820)
	live := func() uint64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	goroutines := runtime.NumGoroutine()
	var hourly []uint64
	start := time.Now()
	tm := t0
	frames := 0
	for step := 1; tm.Before(t0.Add(*soak)); step++ {
		for _, s := range sim.Step(tm) {
			a.Ingest(s)
		}
		if step%5 == 0 {
			f.now = tm
			f.frame(a)
			frames++
			// Acknowledge now and then, as an operator would.
			if step%600 == 0 {
				for i := range a.alarms {
					if !a.alarms[i].Acked && !a.alarms[i].Active {
						a.alarms[i].Acked = true
						a.dirty = true
					}
				}
			}
		}
		if step%3600 == 0 {
			hourly = append(hourly, live())
			t.Logf("after %v simulated: live heap %.1f MB, %d alarms", tm.Add(time.Second).Sub(t0), float64(hourly[len(hourly)-1])/1e6, len(a.alarms))
		}
		tm = tm.Add(time.Second)
	}
	t.Logf("%d frames in %v", frames, time.Since(start).Round(time.Millisecond))
	if len(hourly) < 2 {
		t.Skipf("-soak %v is too short to compare hours", *soak)
	}
	first, last := hourly[0], hourly[len(hourly)-1]
	if growth := float64(last)/float64(first) - 1; growth > 0.05 {
		t.Errorf("live heap grew %.1f%% from the first hour (%d bytes) to the last (%d bytes)", growth*100, first, last)
	}
	if g := runtime.NumGoroutine(); g > goroutines {
		t.Errorf("%d goroutines at the end, %d at the start", g, goroutines)
	}
}
