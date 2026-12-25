// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"image"

	"gioui.org/f32"
	"gioui.org/op"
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
