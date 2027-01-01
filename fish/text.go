// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"time"

	"github.com/Poseidoncode/loaves/io/system"
	"image/color"

	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// LabelStyle draws text in a step of the type scale.
type LabelStyle struct {
	Text       string
	Color      color.NRGBA
	Size       unit.Sp
	Weight     font.Weight
	LineHeight float32
	Alignment  text.Alignment
	// MaxLines limits the number of lines; 0 means no limit.
	MaxLines int
	// Truncator is shown in place of truncated text.
	Truncator string
	// Selectable, if set, lets the user select and copy the text.
	Selectable *widget.Selectable
	th         *Theme
}

// Text returns a label using role from the type scale.
func Text(th *Theme, role TextRole, txt string) LabelStyle {
	spec := th.Type[role]
	c := th.Scheme.Text
	switch role {
	case Caption, Overline:
		c = th.Scheme.TextSubtle
	}
	return LabelStyle{
		Text:       txt,
		Color:      c,
		Size:       spec.Size,
		Weight:     spec.Weight,
		LineHeight: spec.LineHeight,
		Truncator:  "…",
		th:         th,
	}
}

// Label is shorthand for Text(th, Body, txt).
func Label(th *Theme, txt string) LabelStyle { return Text(th, Body, txt) }

// Muted returns l with the muted text color.
func (l LabelStyle) Muted() LabelStyle { l.Color = l.th.Scheme.TextMuted; return l }

// Subtle returns l with the subtle text color.
func (l LabelStyle) Subtle() LabelStyle { l.Color = l.th.Scheme.TextSubtle; return l }

// WithColor returns l drawn in c.
func (l LabelStyle) WithColor(c color.NRGBA) LabelStyle { l.Color = c; return l }

// Layout draws the label.
func (l LabelStyle) Layout(gtx layout.Context) layout.Dimensions {
	col := l.Color
	if !gtx.Enabled() {
		col = l.th.Scheme.TextDisabled
	}
	return l.layoutColor(gtx, col)
}

// layoutColor draws the label in col, ignoring the disabled state.
func (l LabelStyle) layoutColor(gtx layout.Context, col color.NRGBA) layout.Dimensions {
	f := l.th.font(l.Weight)
	if l.th.CrispText && gtx.Metric.PxPerDp > 0 && gtx.Metric.PxPerDp < 1.25 && f.Weight < font.Bold {
		// Thin strokes look faint without high-density pixels.
		f.Weight += 100
	}
	if l.Selectable != nil {
		textMat := colorMacro(gtx, col)
		selMat := colorMacro(gtx, WithAlpha(l.th.Scheme.Primary.Base, 0.3))
		if l.Selectable.Text() != l.Text {
			l.Selectable.SetText(l.Text)
		}
		l.Selectable.Alignment = l.Alignment
		l.Selectable.MaxLines = l.MaxLines
		l.Selectable.Truncator = l.Truncator
		l.Selectable.LineHeightScale = l.LineHeight
		dims := l.Selectable.Layout(gtx, l.th.Shaper, f, l.Size, textMat, selMat)
		l.th.selectableTouch(gtx, l.Selectable, dims.Size)
		return dims
	}
	draw := func(gtx layout.Context) layout.Dimensions {
		lbl := widget.Label{
			Alignment:       l.Alignment,
			MaxLines:        l.MaxLines,
			Truncator:       l.Truncator,
			LineHeightScale: l.LineHeight,
		}
		mat := colorMacro(gtx, col)
		m := op.Record(gtx.Ops)
		dims := lbl.Layout(gtx, l.th.Shaper, f, l.Size, l.Text, mat)
		call := m.Stop()
		if dims.Size.Y >= gtx.Constraints.Max.Y {
			call.Add(gtx.Ops)
			return dims
		}
		// Gio gives the label's screen reader node the whole space
		// offered, a million pixels high inside a list; laid out again
		// in its own height, the node covers the text. The shaper keeps
		// the lines, so the second layout costs little, and only when
		// the label's drawing isn't cached.
		gtx.Constraints.Max.Y = max(dims.Size.Y, gtx.Constraints.Min.Y)
		return lbl.Layout(gtx, l.th.Shaper, f, l.Size, l.Text, mat)
	}
	if l.th.NoTextCache {
		return draw(gtx)
	}
	k := labelKey{
		text: l.Text, font: f, size: l.Size, col: col, align: l.Alignment,
		maxLines: l.MaxLines, trunc: l.Truncator, lh: l.LineHeight,
		cs: gtx.Constraints, metric: gtx.Metric, locale: gtx.Locale,
		shaper: l.th.Shaper,
	}
	return l.th.labels.layout(gtx, k, draw)
}

// labelKey is everything a label's drawing depends on.
type labelKey struct {
	text     string
	font     font.Font
	size     unit.Sp
	col      color.NRGBA
	align    text.Alignment
	maxLines int
	trunc    string
	lh       float32
	cs       layout.Constraints
	metric   unit.Metric
	locale   system.Locale
	shaper   *text.Shaper
}

type labelEntry struct {
	ops  op.Ops
	call op.CallOp
	dims layout.Dimensions
}

// labelCache keeps the drawing operations of recently drawn labels, so a
// label that looks the same as in the previous frame is replayed instead
// of walking its glyphs again. It keeps two generations: entries unused
// for a whole generation are dropped, which bounds its size even while
// colors animate.
//
// A generation holds at least labelCacheSize labels, and at least twice
// as many as the busiest of the last two frames drew, so a screen with
// more labels than labelCacheSize still replays them all instead of
// shaping every label in every frame.
type labelCache struct {
	cur, prev map[labelKey]*labelEntry
	// hits and misses count labels drawn from the cache and drawn anew,
	// for the performance overlay.
	hits, misses int
	// frame is the time of the frame being counted; seen and lastSeen
	// count the labels drawn in it and in the frame before.
	frame          time.Time
	seen, lastSeen int
}

const labelCacheSize = 2048

// limit is the size at which a new generation starts.
func (c *labelCache) limit() int {
	return max(labelCacheSize, 2*max(c.seen, c.lastSeen))
}

func (c *labelCache) layout(gtx layout.Context, k labelKey, draw layout.Widget) layout.Dimensions {
	if !gtx.Now.IsZero() {
		if !gtx.Now.Equal(c.frame) {
			c.frame, c.lastSeen, c.seen = gtx.Now, c.seen, 0
			// After a busy screen goes away, start new generations so
			// its labels are dropped.
			if len(c.cur)+len(c.prev) > 2*c.limit() {
				c.prev, c.cur = c.cur, make(map[labelKey]*labelEntry)
			}
		}
		c.seen++
	}
	e, ok := c.cur[k]
	if !ok {
		if e, ok = c.prev[k]; ok {
			delete(c.prev, k)
		} else {
			c.misses++
			c.hits--
			e = new(labelEntry)
			cg := gtx
			cg.Ops = &e.ops
			m := op.Record(&e.ops)
			e.dims = draw(cg)
			e.call = m.Stop()
		}
		if c.cur == nil || len(c.cur) >= c.limit() {
			c.prev, c.cur = c.cur, make(map[labelKey]*labelEntry)
		}
		c.cur[k] = e
	}
	c.hits++
	e.call.Add(gtx.Ops)
	return e.dims
}

func colorMacro(gtx layout.Context, c color.NRGBA) op.CallOp {
	m := op.Record(gtx.Ops)
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	return m.Stop()
}
