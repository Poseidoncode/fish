// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"image"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
)

type f32Point = f32.Point

func opOffset(gtx C, d int) op.TransformStack {
	return op.Offset(image.Pt(d, d)).Push(gtx.Ops)
}

type recorded struct {
	call op.CallOp
	dims D
}

func recordWidget(gtx C, w func(C) D) recorded {
	m := op.Record(gtx.Ops)
	d := w(gtx)
	return recorded{m.Stop(), d}
}

func dp(v float32) unit.Dp   { return unit.Dp(v) }
func spOf(v float32) unit.Sp { return unit.Sp(v) }

func clipRRect(gtx layout.Context, r image.Rectangle, radius int) clip.Op {
	return clip.UniformRRect(r, radius).Op(gtx.Ops)
}
