// SPDX-License-Identifier: Apache-2.0

package charts

import "math"

// sample is a point to draw, in data units. move starts a new piece of
// line, after a gap or at the start.
type sample struct {
	x, y float64
	move bool
}

// column collects the points of one pixel column.
type column struct {
	n                  int
	fx, fy, lx, ly     float64 // first and last
	mnx, mny, mxx, mxy float64 // lowest and highest
	gap                bool    // a NaN Y lies in the column
}

func (c *column) add(x, y float64) {
	if math.IsNaN(y) {
		c.gap = true
		return
	}
	if c.n == 0 {
		c.fx, c.fy, c.mnx, c.mny, c.mxx, c.mxy = x, y, x, y, x, y
	}
	if y < c.mny {
		c.mnx, c.mny = x, y
	}
	if y > c.mxy {
		c.mxx, c.mxy = x, y
	}
	c.lx, c.ly = x, y
	c.n++
}

// downsampler reduces the visible part of a series to at most four
// samples per pixel column. Its buffers are reused between frames.
type downsampler struct {
	cols []column
	out  []sample
	// lo and hi are the lowest and highest visible Y; ok reports
	// whether any finite Y is visible.
	lo, hi float64
	ok     bool
}

// run reduces the points of s with X in [x0, x1] to w columns. The points
// just outside the range on each side are kept too, so lines reach the
// edges of the plot.
func (d *downsampler) run(s Series, x0, x1 float64, w int) []sample {
	d.out = d.out[:0]
	d.lo, d.hi, d.ok = math.Inf(1), math.Inf(-1), false
	n := s.Len()
	if n == 0 || w <= 0 || !(x1 > x0) {
		return d.out
	}
	i0 := max(0, search(s, x0)-1)
	i1 := min(n, search(s, x1)+1)
	if cap(d.cols) < w+2 {
		d.cols = make([]column, w+2)
	}
	cols := d.cols[:w+2]
	clear(cols)
	// Column 0 holds the point before x0 and column w+1 the one after x1.
	scale := float64(w) / (x1 - x0)
	colOf := func(x float64) int {
		if x < x0 {
			return 0
		}
		if x > x1 {
			return w + 1
		}
		return 1 + min(w-1, int((x-x0)*scale))
	}
	if p, ok := s.(*Points); ok {
		xs, ys := p.X[i0:i1], p.Y[i0:i1]
		for k, x := range xs {
			cols[colOf(x)].add(x, ys[k])
		}
	} else {
		for i := i0; i < i1; i++ {
			x, y := s.At(i)
			cols[colOf(x)].add(x, y)
		}
	}
	move := true
	for i := range cols {
		c := &cols[i]
		if c.n == 0 {
			if c.gap {
				move = true
			}
			continue
		}
		if i > 0 && i <= w {
			d.lo, d.hi, d.ok = math.Min(d.lo, c.mny), math.Max(d.hi, c.mxy), true
		}
		d.emit(c.fx, c.fy, move)
		if c.mnx <= c.mxx {
			d.emit(c.mnx, c.mny, false)
			d.emit(c.mxx, c.mxy, false)
		} else {
			d.emit(c.mxx, c.mxy, false)
			d.emit(c.mnx, c.mny, false)
		}
		d.emit(c.lx, c.ly, false)
		move = c.gap
	}
	return d.out
}

// emit appends a sample unless it repeats the previous one.
func (d *downsampler) emit(x, y float64, move bool) {
	if k := len(d.out); k > 0 && !move {
		if p := d.out[k-1]; p.x == x && p.y == y {
			return
		}
	}
	d.out = append(d.out, sample{x, y, move})
}

// LTTB reduces s to about threshold points with the largest triangle
// three buckets method, which keeps the shape of a line. Use it to shrink
// data before handing it to a chart; charts themselves keep every peak by
// drawing the lowest and highest point of each pixel column. NaN Y values
// are dropped.
func LTTB(s Series, threshold int) *Points {
	n := s.Len()
	out := &Points{}
	if threshold >= n || threshold < 3 {
		for i := 0; i < n; i++ {
			x, y := s.At(i)
			if !math.IsNaN(y) {
				out.X, out.Y = append(out.X, x), append(out.Y, y)
			}
		}
		return out
	}
	out.X, out.Y = make([]float64, 0, threshold), make([]float64, 0, threshold)
	every := float64(n-2) / float64(threshold-2)
	a := 0
	ax, ay := s.At(0)
	out.X, out.Y = append(out.X, ax), append(out.Y, ay)
	for i := 0; i < threshold-2; i++ {
		// The average of the next bucket.
		s0 := int(float64(i+1)*every) + 1
		s1 := min(n, int(float64(i+2)*every)+1)
		var avx, avy float64
		cnt := 0
		for j := s0; j < s1; j++ {
			x, y := s.At(j)
			if !math.IsNaN(y) {
				avx += x
				avy += y
				cnt++
			}
		}
		if cnt > 0 {
			avx /= float64(cnt)
			avy /= float64(cnt)
		}
		// The point of this bucket with the largest triangle.
		b0 := int(float64(i)*every) + 1
		b1 := int(float64(i+1)*every) + 1
		best, bestArea := -1, -1.0
		ax, ay = s.At(a)
		for j := b0; j < b1; j++ {
			x, y := s.At(j)
			if math.IsNaN(y) {
				continue
			}
			area := math.Abs((ax-avx)*(y-ay) - (ax-x)*(avy-ay))
			if area > bestArea {
				best, bestArea = j, area
			}
		}
		if best >= 0 {
			x, y := s.At(best)
			out.X, out.Y = append(out.X, x), append(out.Y, y)
			a = best
		}
	}
	x, y := s.At(n - 1)
	out.X, out.Y = append(out.X, x), append(out.Y, y)
	return out
}
