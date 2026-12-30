// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"math"
	"strconv"
	"time"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
)

// summaryEvery is how often a chart whose data keeps changing remakes its
// screen reader summary.
const summaryEvery = 2 * time.Second

// summaryKey is what a chart's summary depends on.
type summaryKey struct {
	v      View
	kind   kind
	n      int
	vers   uint64
	labels int
}

// describe adds the chart's name and a summary of what it shows for
// screen readers, such as "Temperature 72.5 (61.2–88.0); 08:00–13:30".
// The summary is made again only when the view or the data change, and at
// most every summaryEvery while data keeps changing.
func (c *Chart) describe(gtx layout.Context) {
	label := c.Label
	if label == "" {
		switch c.kind {
		case kindLine, kindSpark:
			if len(c.lines) > 0 {
				label = c.lines[0].Name
			}
		case kindScatter:
			if len(c.scatters) > 0 {
				label = c.scatters[0].Name
			}
		case kindBar:
			if len(c.bars) > 0 {
				label = c.bars[0].Name
			}
		}
	}
	if label != "" {
		semantic.LabelOp(label).Add(gtx.Ops)
	}
	if c.Description != "" {
		semantic.DescriptionOp(c.Description).Add(gtx.Ops)
		return
	}
	k := summaryKey{v: c.View, kind: c.kind, labels: len(c.barLabels)}
	c.series(func(_ int, s Series) {
		k.n += s.Len()
		if v, ok := s.(interface{ Version() uint64 }); ok {
			k.vers += v.Version()
		}
	})
	if k != c.sumKey && (c.summary == "" || gtx.Now.Sub(c.sumAt) >= summaryEvery || gtx.Now.IsZero()) {
		c.sumKey, c.sumAt = k, gtx.Now
		c.sumBuf = c.appendSummary(c.sumBuf[:0])
		c.summary = string(c.sumBuf)
	}
	if c.summary != "" {
		semantic.DescriptionOp(c.summary).Add(gtx.Ops)
	}
}

func (c *Chart) appendSummary(b []byte) []byte {
	nf := c.th.Strings.Numbers
	sep := func() {
		if len(b) > 0 {
			b = append(b, "; "...)
		}
	}
	switch c.kind {
	case kindLine, kindSpark:
		for i := range c.lines {
			l := &c.lines[i]
			lo, hi, last, ok := visible(l.Data, c.View.X0, c.View.X1)
			if !ok {
				continue
			}
			step, ref := c.axes.ystep, c.axes.yref
			if c.dual && l.Axis == Right {
				step, ref = c.axes.rstep, c.axes.rref
			}
			if step == 0 {
				step, ref = niceStep(hi-lo, 4), math.Max(math.Abs(lo), math.Abs(hi))
			}
			sep()
			if l.Name != "" {
				b = append(append(b, l.Name...), ' ')
			}
			b = appendNum(b, last, step/10, ref, nf)
			b = append(b, " ("...)
			b = appendNum(b, lo, step/10, ref, nf)
			b = append(b, "–"...)
			b = appendNum(b, hi, step/10, ref, nf)
			b = append(b, ')')
		}
		if c.kind == kindLine && len(b) > 0 {
			b = append(b, "; "...)
			b = c.axes.appendX(b, c.View.X0, c)
			b = append(b, "–"...)
			b = c.axes.appendX(b, c.View.X1, c)
		}
	case kindScatter:
		for i := range c.scatters {
			sep()
			b = append(append(b, c.scatters[i].Name...), ' ')
			b = strconv.AppendInt(b, int64(c.scatters[i].Data.Len()), 10)
		}
	case kindBar:
		for g := range c.bars {
			br := &c.bars[g]
			best := -1
			for i, v := range br.Values {
				if i < len(c.barLabels) && !math.IsNaN(v) && (best < 0 || v > br.Values[best]) {
					best = i
				}
			}
			if best < 0 {
				continue
			}
			sep()
			b = append(append(b, br.Name...), ' ')
			b = append(append(b, c.barLabels[best]...), ' ')
			b = appendNum(b, br.Values[best], c.axes.ystep/10, c.axes.yref, nf)
		}
	}
	return b
}

// visible returns the range and the last value of s within x0..x1.
func visible(s Series, x0, x1 float64) (lo, hi, last float64, ok bool) {
	n := s.Len()
	lo, hi = math.Inf(1), math.Inf(-1)
	for i := search(s, x0); i < n; i++ {
		x, y := s.At(i)
		if x > x1 {
			break
		}
		if math.IsNaN(y) {
			continue
		}
		lo, hi, last, ok = math.Min(lo, y), math.Max(hi, y), y, true
	}
	return lo, hi, last, ok
}
