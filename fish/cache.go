// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
)

// Cache keeps the drawing of a widget that rarely changes, such as a
// rendered document, a chart or a block of text, and replays it in later
// frames instead of laying it out again. Laying out text is the largest
// part of most frames, so caching static parts of a screen makes those
// frames several times cheaper.
//
// The widget is laid out again when the version passed to Layout changes,
// when the constraints or the screen density change, when the theme's
// colors, density, direction or fonts change, and after Invalidate. Use it
// only for content whose look depends on nothing else: animations inside
// a cached widget freeze, and widgets that react to input inside it keep
// receiving events only if their state handles them outside Layout.
type Cache struct {
	ops   op.Ops
	call  op.CallOp
	dims  layout.Dimensions
	key   cacheKey
	valid bool
	// Hits and Misses count replays and fresh layouts, for tuning.
	Hits, Misses int
}

type cacheKey struct {
	version any
	cs      layout.Constraints
	metric  unit.Metric
	scheme  Scheme
	density Density
	rtl     bool
	shaper  *text.Shaper
	enabled bool
	presses uint64
	// style changes when a theme field that changes drawing, such as
	// Strings or Type, is set directly.
	style uint64
}

// Invalidate makes the next Layout draw the widget again.
func (c *Cache) Invalidate() { c.valid = false }

// Layout replays the cached drawing of w, or draws w if version or the
// conditions above changed. version must be comparable, for example a
// string, a number or a struct of them.
func (c *Cache) Layout(gtx layout.Context, th *Theme, version any, w layout.Widget) layout.Dimensions {
	k := cacheKey{
		version: version,
		cs:      gtx.Constraints,
		metric:  gtx.Metric,
		scheme:  th.Scheme,
		density: th.Density,
		rtl:     isRTL(gtx),
		shaper:  th.Shaper,
		enabled: gtx.Enabled(),
		style:   th.styleVersion(),
	}
	if !c.valid || k != c.key {
		c.ops.Reset()
		cg := gtx
		cg.Ops = &c.ops
		m := op.Record(&c.ops)
		c.dims = w(cg)
		c.call = m.Stop()
		c.key, c.valid = k, true
		c.Misses++
	} else {
		c.Hits++
	}
	c.call.Add(gtx.Ops)
	return c.dims
}
