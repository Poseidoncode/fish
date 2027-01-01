// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
)

// Blocks returns the text as widgets, one per paragraph and one per row
// of a table, drawn without the editor's box, caret or selection: for
// printing.Paginate, which breaks pages between them, or for showing the
// text read-only.
func Blocks(th *fish.Theme, e *Editor) []layout.Widget {
	e.init()
	var ws []layout.Widget
	for i := range e.paras {
		if e.paras[i].cell.col > 0 {
			continue
		}
		ws = append(ws, func(gtx layout.Context) layout.Dimensions {
			w := gtx.Constraints.Max.X
			e.layout(gtx, th, w)
			v := &e.view
			if i >= len(v.paras) {
				return layout.Dimensions{}
			}
			end := i
			for {
				e.laid(end)
				if end++; end >= len(v.paras) || v.paras[end].src.cell.col == 0 {
					break
				}
			}
			v.flow()
			// A paragraph's height runs to where the next one starts.
			h := v.paras[i].span
			if end < len(v.paras) {
				h += v.gap(v.paras[end-1].src, v.paras[end].src)
			}
			for j := i; j < end; j++ {
				e.drawPara(gtx, th, j, 0, h, 0, -1, -1)
			}
			return layout.Dimensions{Size: image.Pt(w, h)}
		})
	}
	return ws
}
