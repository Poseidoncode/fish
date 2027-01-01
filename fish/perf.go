// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"fmt"
	"image"
	"runtime/metrics"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish/fonts"
)

// perfState collects the numbers that the performance overlay shows.
type perfState struct {
	// Counters for the frame being laid out.
	boundaryHits, boundaryMisses int
	labelHits, labelMisses       int

	frames  [240]time.Time // when recent frames were laid out
	next    int
	layouts [60]perfSample
	nextL   int

	samples []metrics.Sample
	lines   [3]string
	shown   time.Time
	panel   func(gtx layout.Context) layout.Dimensions
}

type perfSample struct {
	used                     bool // false until a frame is recorded here
	layout                   time.Duration
	allocs                   uint64
	boundaryHits, boundaries int
	labelHits, labelsLaidOut int
}

// Perf reports numbers about the last frames, as the performance overlay
// shows them. It is filled in by Theme.Root while PerfOverlay is set.
type Perf struct {
	// FPS is the number of frames laid out in the last second.
	FPS int
	// Layout is the average time Root spent laying the window out, over
	// the last frames, and LayoutMax the longest of those times.
	Layout, LayoutMax time.Duration
	// Allocs is the average number of heap allocations made while Root
	// laid the window out, per frame; it counts every goroutine, so work
	// in the background, such as loading a font, adds to it.
	Allocs float64
	// BoundaryHits and Boundaries count, in the last frame, the
	// Boundaries that replayed their drawing and all Boundaries.
	BoundaryHits, Boundaries int
	// LabelHits and Labels count, in the last frame, the labels drawn
	// from the label cache and all labels.
	LabelHits, Labels int
}

// Perf returns numbers about the recent frames. They are zero unless
// PerfOverlay is set.
func (th *Theme) Perf() Perf {
	p := &th.perf
	var out Perf
	if len(p.frames) > 0 {
		last := p.frames[(p.next+len(p.frames)-1)%len(p.frames)]
		for _, t := range p.frames {
			if !t.IsZero() && last.Sub(t) < time.Second {
				out.FPS++
			}
		}
	}
	n := 0
	var allocs uint64
	for _, s := range p.layouts {
		if !s.used {
			continue
		}
		n++
		out.Layout += s.layout
		out.LayoutMax = max(out.LayoutMax, s.layout)
		allocs += s.allocs
	}
	if n > 0 {
		out.Layout /= time.Duration(n)
		out.Allocs = float64(allocs) / float64(n)
	}
	last := p.layouts[(p.nextL+len(p.layouts)-1)%len(p.layouts)]
	out.BoundaryHits, out.Boundaries = last.boundaryHits, last.boundaries
	out.LabelHits, out.Labels = last.labelHits, last.labelsLaidOut
	return out
}

var perfMetrics = []string{"/gc/heap/allocs:objects"}

// perfBegin starts measuring a frame and returns what perfEnd needs.
func (th *Theme) perfBegin() (time.Time, uint64) {
	p := &th.perf
	if p.samples == nil {
		p.samples = make([]metrics.Sample, len(perfMetrics))
		for i, name := range perfMetrics {
			p.samples[i].Name = name
		}
	}
	p.boundaryHits, p.boundaryMisses = 0, 0
	th.labels.hits, th.labels.misses = 0, 0
	metrics.Read(p.samples)
	return time.Now(), p.samples[0].Value.Uint64()
}

// perfEnd records the frame and draws the overlay on top of the window.
func (th *Theme) perfEnd(gtx layout.Context, start time.Time, allocs0 uint64) {
	p := &th.perf
	d := time.Since(start)
	p.labelHits, p.labelMisses = th.labels.hits, th.labels.misses
	metrics.Read(p.samples)
	allocs := p.samples[0].Value.Uint64() - allocs0
	p.frames[p.next] = gtx.Now
	p.next = (p.next + 1) % len(p.frames)
	p.layouts[p.nextL] = perfSample{
		used: true, layout: d, allocs: allocs,
		boundaryHits: p.boundaryHits, boundaries: p.boundaryHits + p.boundaryMisses,
		labelHits: p.labelHits, labelsLaidOut: p.labelHits + p.labelMisses,
	}
	p.nextL = (p.nextL + 1) % len(p.layouts)

	// New text twice a second, so that it can be read and so that the
	// overlay itself allocates little.
	if gtx.Now.Sub(p.shown) >= 500*time.Millisecond || p.lines[0] == "" {
		p.shown = gtx.Now
		s := th.Perf()
		p.lines[0] = fmt.Sprintf("%d fps · layout %.1f ms (max %.1f)", s.FPS, ms(s.Layout), ms(s.LayoutMax))
		p.lines[1] = fmt.Sprintf("%.0f allocs/frame", s.Allocs)
		p.lines[2] = fmt.Sprintf("cached %d/%d sections · %d/%d labels", s.BoundaryHits, s.Boundaries, s.LabelHits, s.Labels)
	}
	if p.panel == nil {
		p.panel = th.perfPanel
	}
	m := op.Record(gtx.Ops)
	th.Override(gtx, p.panel, perfLook)
	op.Defer(gtx.Ops, m.Stop())
}

var perfLook = Tweaks(DarkMode(true), Typeface(fonts.Mono))

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// perfPanel draws the overlay in the bottom right corner, away from the
// window's title and actions.
func (th *Theme) perfPanel(gtx layout.Context) layout.Dimensions {
	p := &th.perf
	pad := gtx.Dp(8)
	m := op.Record(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints.Min = image.Point{}
	off := op.Offset(image.Pt(pad, pad)).Push(gtx.Ops)
	line := func(i int) layout.Widget {
		l := Text(th, Caption, p.lines[i])
		l.Color = th.Scheme.Text
		return l.Layout
	}
	dims := Column(cgtx, 2, line(0), line(1), line(2))
	off.Pop()
	content := m.Stop()
	size := dims.Size.Add(image.Pt(2*pad, 2*pad))
	margin := gtx.Dp(12)
	at := image.Pt(gtx.Constraints.Max.X-size.X-margin, gtx.Constraints.Max.Y-size.Y-margin)
	defer op.Offset(at).Push(gtx.Ops).Pop()
	fillRRect(gtx, image.Rectangle{Max: size}, gtx.Dp(unit.Dp(6)), WithAlpha(RGB(0x111114), 0.86))
	content.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}
