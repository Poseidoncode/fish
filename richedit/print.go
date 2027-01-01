// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
)

// Blocks returns the text as widgets, one per paragraph, drawn without
// the editor's box, caret or selection: for printing.Paginate, which
// breaks pages between them, or for showing the text read-only.
func Blocks(th *fish.Theme, e *Editor) []layout.Widget {
	e.init()
	ws := make([]layout.Widget, len(e.paras))
	for i := range ws {
		ws[i] = func(gtx layout.Context) layout.Dimensions {
			w := gtx.Constraints.Max.X
			e.layout(gtx, th, w)
			v := &e.view
			if i >= len(v.paras) {
				return layout.Dimensions{}
			}
			e.laid(i)
			// A paragraph's height runs to where the next one starts.
			h := v.paras[i].height
			if i+1 < len(v.paras) {
				h += v.gap(e.paras[i].block, e.paras[i+1].block)
			}
			e.drawPara(gtx, th, i, 0, h, 0, -1, -1)
			return layout.Dimensions{Size: image.Pt(w, h)}
		}
	}
	return ws
}
