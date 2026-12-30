// SPDX-License-Identifier: Apache-2.0

package mon

import (
	"context"
	"math"
	"math/rand/v2"
	"time"
)

// Sample is one reading of one sensor.
type Sample struct {
	Sensor int
	Time   time.Time
	Value  float64
}

// Sim stands in for a connection to the plant, such as an OPC UA, Modbus
// or MQTT client. It knows nothing about the UI: it only produces
// samples. Replace it with a real client that pushes into a Store.
//
// Readings follow each sensor's Base, Swing and Period with noise, and a
// few scripted events repeat so every status shows: the heat exchanger
// runs hot for two minutes in every ten, the feed pump's pressure spikes
// for a minute in every fifteen, and the agitator's vibration sensor goes
// silent for three minutes in every thirty.
type Sim struct {
	sensors []Sensor
	rnd     *rand.Rand
	noise   []float64
	out     []Sample
}

// NewSim returns a simulator of sensors; the same seed gives the same
// readings.
func NewSim(sensors []Sensor, seed uint64) *Sim {
	return &Sim{sensors: sensors, rnd: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)), noise: make([]float64, len(sensors))}
}

// Step returns the readings at t. The slice is reused by the next call.
func (s *Sim) Step(t time.Time) []Sample {
	s.out = s.out[:0]
	sec := float64(t.Unix())
	minute := t.Unix() / 60
	for i, sn := range s.sensors {
		if sn.Tag == "VT-504" && minute%30 >= 20 && minute%30 < 23 {
			continue // offline
		}
		// Noise is a slow random walk pulled back to zero, so values
		// wander like real ones instead of jumping.
		s.noise[i] = s.noise[i]*0.9 + s.rnd.NormFloat64()*sn.Noise
		v := sn.Base + sn.Swing*math.Sin(2*math.Pi*sec/sn.Period+float64(i)) + s.noise[i]
		switch {
		case sn.Tag == "TT-103" && minute%10 >= 7 && minute%10 < 9:
			v = 87 + s.noise[i] // between the warning and alarm limits
		case sn.Tag == "PT-202" && minute%15 == 11:
			v = 9.4 + s.noise[i] // above the alarm limit
		}
		v = math.Max(sn.Min, math.Min(sn.Max, v))
		s.out = append(s.out, Sample{Sensor: i, Time: t, Value: v})
	}
	return s.out
}

// Feed steps sim every interval and pushes the readings into store,
// until ctx is done. Run it on its own goroutine.
func Feed(ctx context.Context, sim *Sim, store *Store, interval time.Duration) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case t := <-tick.C:
			store.Push(sim.Step(t))
		}
	}
}
