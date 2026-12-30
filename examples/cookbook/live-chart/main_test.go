// SPDX-License-Identifier: Apache-2.0

package main

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/examples/cookbook/internal/cooktest"
	"github.com/Poseidoncode/fish/fish"
)

func TestLiveChart(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th)
	win := cooktest.New(1000, 640)
	win.Frame(th, u.Layout)
	if u.status() != controls.Offline {
		t.Error("no data yet should read as offline")
	}
	base := float64(win.Now.Unix())
	for i, v := range []float64{70, 72, 78} {
		u.box.put(sample{base + float64(i), v})
	}
	win.Frame(th, u.Layout)
	if u.temp.Len() != 3 || u.status() != controls.Warning {
		t.Fatalf("after three samples: %d points, status %v", u.temp.Len(), u.status())
	}
	u.box.put(sample{base + 3, 90})
	win.Frame(th, u.Layout)
	if u.status() != controls.Fault {
		t.Errorf("90 °C reads as %v", u.status())
	}
	u.pause.Value = true
	win.Frame(th, u.Layout)
	if u.chart.Follow {
		t.Error("Pause did not stop following")
	}
	{
		u.pause.Value = false
		for i := 4; i < 600; i++ {
			x := float64(i)
			u.box.put(sample{base + x/10, 70 + 12*math.Sin(x/90) + 3*math.Sin(x/14)})
		}
		win.Frames(2, th, u.Layout)
		win.Save(t, "live-chart")
	}
}

// The sensor and the window run on different goroutines; run with -race.
func TestLiveChartSensor(t *testing.T) {
	th := fish.NewTheme()
	u := newUI(th)
	var mu sync.Mutex
	redraws := 0
	u.box.notify = func() { mu.Lock(); redraws++; mu.Unlock() }
	stop := make(chan struct{})
	go sensor(&u.box, 200, stop)
	win := cooktest.New(1000, 640)
	deadline := time.Now().Add(2 * time.Second)
	for u.temp.Len() < 20 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		win.Frame(th, u.Layout)
	}
	close(stop)
	if u.temp.Len() < 20 {
		t.Fatalf("got %d samples in 2 s at 200 a second", u.temp.Len())
	}
	mu.Lock()
	defer mu.Unlock()
	if redraws == 0 {
		t.Error("samples did not redraw the window")
	}
}
