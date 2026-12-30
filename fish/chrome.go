// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
)

// chromeKey names the drawing of a control's surface: its shadow,
// background and border. Two calls with the same key draw the same
// ops, so the first drawing can be replayed instead of built again.
type chromeKey struct {
	kind uint8
	rect image.Rectangle
	// inner is a second shape, such as a switch's thumb.
	inner   image.Rectangle
	corners corners
	elev    unit.Dp
	fill    color.NRGBA
	overlay color.NRGBA
	border  color.NRGBA
	width   float32
	// The drawing also depends on the shadow color and the screen
	// density, which can change in the middle of a frame, as under
	// Theme.Override.
	shadow color.NRGBA
	metric unit.Metric
}

const (
	chromeCard uint8 = iota + 1
	chromeButton
	chromeField
	chromeSwitch
)

type chromeEntry struct {
	ops  op.Ops
	call op.CallOp
}

// chromeCache keeps the drawings of control surfaces, in two
// generations like labelCache: entries not drawn for a generation are
// dropped.
type chromeCache struct {
	cur, prev map[chromeKey]*chromeEntry
}

const chromeCacheSize = 512

// chrome draws a control's surface with draw, or replays the drawing
// made the last time with the same key.
func (th *Theme) chrome(gtx layout.Context, k chromeKey, draw func(gtx layout.Context)) {
	c := &th.chromes
	k.metric = gtx.Metric
	if k.elev > 0 {
		k.shadow = th.Scheme.Shadow
	}
	e, ok := c.cur[k]
	if !ok {
		if e, ok = c.prev[k]; ok {
			delete(c.prev, k)
		} else {
			e = new(chromeEntry)
			cg := gtx
			cg.Ops = &e.ops
			m := op.Record(&e.ops)
			draw(cg)
			e.call = m.Stop()
		}
		if c.cur == nil || len(c.cur) >= chromeCacheSize {
			c.prev, c.cur = c.cur, make(map[chromeKey]*chromeEntry)
		}
		c.cur[k] = e
	}
	e.call.Add(gtx.Ops)
}
