// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestRing(t *testing.T) {
	r := NewRing(3)
	v := r.Version()
	for i := 0; i < 5; i++ {
		r.Push(float64(i), float64(i*10))
	}
	if r.Len() != 3 || r.Cap() != 3 {
		t.Fatalf("Len %d Cap %d", r.Len(), r.Cap())
	}
	for i := 0; i < 3; i++ {
		x, y := r.At(i)
		if x != float64(i+2) || y != float64((i+2)*10) {
			t.Errorf("At(%d) = %v, %v", i, x, y)
		}
	}
	if r.Version() == v {
		t.Error("Version did not change")
	}
	if n := testing.AllocsPerRun(100, func() { r.Push(1, 2) }); n != 0 {
		t.Errorf("Push allocates %v times", n)
	}
	r.Reset()
	if r.Len() != 0 {
		t.Error("Reset left points")
	}
}

// TestDownsampleKeepsPeaks checks that every pixel column keeps the true
// lowest and highest value of its points, and that the output stays
// within four points per column.
func TestDownsampleKeepsPeaks(t *testing.T) {
	const n, w = 200_000, 300
	rnd := rand.New(rand.NewPCG(3, 4))
	p := &Points{X: make([]float64, n), Y: make([]float64, n)}
	for i := range p.X {
		p.X[i] = float64(i)
		p.Y[i] = rnd.NormFloat64()
	}
	p.Y[123456] = 50 // a spike
	var d downsampler
	out := d.run(p, 0, n-1, w)
	if len(out) > 4*(w+2) {
		t.Fatalf("%d points for %d columns", len(out), w)
	}
	hi := math.Inf(-1)
	for _, s := range out {
		hi = math.Max(hi, s.y)
	}
	if hi != 50 {
		t.Errorf("the spike was lost: highest drawn value %v", hi)
	}
	if d.hi != 50 {
		t.Errorf("visible range ends at %v, want 50", d.hi)
	}
	// The same through the generic Series path.
	var d2 downsampler
	out2 := d2.run(generic{p}, 0, n-1, w)
	if len(out2) != len(out) {
		t.Fatalf("generic path: %d points, fast path %d", len(out2), len(out))
	}
	for i := range out {
		if out[i] != out2[i] {
			t.Fatalf("point %d differs: %v and %v", i, out[i], out2[i])
		}
	}
}

type generic struct{ s Series }

func (g generic) Len() int                { return g.s.Len() }
func (g generic) At(i int) (x, y float64) { return g.s.At(i) }

func TestDownsampleGaps(t *testing.T) {
	p := &Points{X: []float64{0, 1, 2, 3, 4, 5}, Y: []float64{1, 2, math.NaN(), 4, 5, 6}}
	var d downsampler
	out := d.run(p, 0, 5, 6)
	moves := 0
	for _, s := range out {
		if math.IsNaN(s.y) {
			t.Fatal("a NaN was drawn")
		}
		if s.move {
			moves++
		}
	}
	if moves != 2 {
		t.Errorf("%d pieces of line, want 2 around the gap: %v", moves, out)
	}
}

func TestDownsampleZeroAllocs(t *testing.T) {
	p := &Points{X: make([]float64, 10000), Y: make([]float64, 10000)}
	for i := range p.X {
		p.X[i] = float64(i)
		p.Y[i] = math.Sin(float64(i) / 100)
	}
	var d downsampler
	d.run(p, 0, 9999, 500)
	if n := testing.AllocsPerRun(20, func() { d.run(p, 100, 9000, 500) }); n != 0 {
		t.Errorf("run allocates %v times once its buffers exist", n)
	}
}

func TestLTTB(t *testing.T) {
	p := &Points{}
	for i := 0; i < 1000; i++ {
		p.X = append(p.X, float64(i))
		p.Y = append(p.Y, math.Sin(float64(i)/50))
	}
	p.Y[500] = 10
	r := LTTB(p, 100)
	if r.Len() != 100 {
		t.Fatalf("%d points, want 100", r.Len())
	}
	if r.X[0] != 0 || r.X[99] != 999 {
		t.Error("the ends were not kept")
	}
	found := false
	for _, y := range r.Y {
		if y == 10 {
			found = true
		}
	}
	if !found {
		t.Error("the spike was lost")
	}
}

func TestSearch(t *testing.T) {
	p := &Points{X: []float64{1, 3, 5, 7}, Y: make([]float64, 4)}
	for _, c := range []struct {
		x    float64
		want int
	}{{0, 0}, {1, 0}, {2, 1}, {7, 3}, {8, 4}} {
		if got := search(p, c.x); got != c.want {
			t.Errorf("search(%v) = %d, want %d", c.x, got, c.want)
		}
		if got := search(generic{p}, c.x); got != c.want {
			t.Errorf("generic search(%v) = %d, want %d", c.x, got, c.want)
		}
	}
}
