// SPDX-License-Identifier: Apache-2.0

package mon

import (
	"image"
	"image/color"
	"strconv"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
)

func fill(gtx layout.Context, c color.NRGBA) { paint.Fill(gtx.Ops, c) }

func itoa(n int) string { return strconv.Itoa(n) }

// gridFunc lays out n items in rows of cols equal columns. fish.Grid has
// a minimum column width for the whole program (fish.GridMinColumn), too
// wide for small tiles; see ADR-004.
func gridFunc(gtx layout.Context, cols, gap, n int, item func(gtx layout.Context, i int) (layout.Dimensions, bool)) layout.Dimensions {
	w := gtx.Constraints.Max.X
	cw := max(0, (w-(cols-1)*gap)/cols)
	y := 0
	for i := 0; i < n; i += cols {
		rowH := 0
		for j := 0; j < cols && i+j < n; j++ {
			cg := gtx
			cg.Constraints = layout.Constraints{Min: image.Pt(cw, 0), Max: image.Pt(cw, gtx.Constraints.Max.Y)}
			t := op.Offset(image.Pt(j*(cw+gap), y)).Push(gtx.Ops)
			d, _ := item(cg, i+j)
			t.Pop()
			rowH = max(rowH, d.Size.Y)
		}
		y += rowH + gap
	}
	return layout.Dimensions{Size: image.Pt(w, max(0, y-gap))}
}
