// SPDX-License-Identifier: Apache-2.0

package mon

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/gpu/headless"
)

// frameTimes reports the median and the 99th percentile of d, in
// milliseconds, and how many frames missed a 60 Hz (16.7 ms) and a
// 120 Hz (8.3 ms) deadline.
func frameTimes(b *testing.B, d []time.Duration) {
	slices.Sort(d)
	ms := func(p float64) float64 {
		return float64(d[min(len(d)-1, int(float64(len(d))*p))]) / 1e6
	}
	over := func(limit time.Duration) float64 {
		n := 0
		for _, x := range d {
			if x > limit {
				n++
			}
		}
		return float64(n) / float64(len(d)) * 100
	}
	b.ReportMetric(ms(0.5), "p50-ms")
	b.ReportMetric(ms(0.99), "p99-ms")
	b.ReportMetric(over(16_667*time.Microsecond), "%over-60Hz")
	b.ReportMetric(over(8_333*time.Microsecond), "%over-120Hz")
}

// BenchmarkLiveFrame is the monitoring screen at 1280×820 with new
// readings from all 20 sensors in every frame: draining them, updating
// statuses and alarms, laying out the screen and routing input. It
// excludes GPU work; BenchmarkLiveFrameGPU includes it.
func BenchmarkLiveFrame(b *testing.B) {
	a := newTestApp(false)
	sim := NewSim(a.sensors, 3)
	tm := feed(a, sim, t0, 30*time.Minute)
	f := newFrames(1280, 820)
	f.frame(a)
	d := make([]time.Duration, 0, b.N)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		for _, s := range sim.Step(tm) {
			a.Ingest(s)
		}
		tm = tm.Add(time.Second)
		f.now = tm
		f.frame(a)
		d = append(d, time.Since(start))
	}
	frameTimes(b, d)
}

// BenchmarkLiveFrameGPU adds rendering with Gio's headless GPU backend.
// In a container without a GPU that is Mesa's software renderer, so the
// numbers are an upper bound.
func BenchmarkLiveFrameGPU(b *testing.B) {
	win, err := headless.NewWindow(1280, 820)
	if err != nil {
		b.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	a := newTestApp(false)
	sim := NewSim(a.sensors, 3)
	tm := feed(a, sim, t0, 30*time.Minute)
	f := newFrames(1280, 820)
	f.frame(a)
	win.Frame(&f.ops)
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	d := make([]time.Duration, 0, b.N)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		for _, s := range sim.Step(tm) {
			a.Ingest(s)
		}
		tm = tm.Add(time.Second)
		f.now = tm
		f.frame(a)
		if err := win.Frame(&f.ops); err != nil {
			b.Fatal(err)
		}
		// Reading one pixel waits for the GPU to finish the frame.
		if err := win.Screenshot(img); err != nil {
			b.Fatal(err)
		}
		d = append(d, time.Since(start))
	}
	frameTimes(b, d)
}
