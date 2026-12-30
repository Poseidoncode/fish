// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"

	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
)

// TreeTable returns a tree whose rows have columns, such as a folder
// listing with sizes and dates or a bill of materials with quantities.
// The first column holds the tree, as TreeView draws it, under
// columns[0]'s title; cell draws the other columns of a node. The arrow
// keys work as in TreeView. Columns of TreeTable aren't sortable.
//
// Experimental: TreeTable, TreeStyle.Columns and TreeStyle.Cell may
// change or be removed in any minor release of Fish v1; the v1
// compatibility promise does not cover them. See docs/rfc/widgets.md.
func TreeTable(th *Theme, t *Tree, columns []TableColumn, cell func(gtx layout.Context, n *TreeNode, col int) layout.Dimensions, roots ...*TreeNode) TreeStyle {
	s := TreeView(th, t, roots...)
	s.Columns, s.Cell = columns, cell
	return s
}

// columnWidths splits total among the columns as TableStyle does, into
// the tree's reused slice.
func (s TreeStyle) columnWidths(gtx layout.Context, total int) []int {
	t := s.State
	if cap(t.widths) < len(s.Columns) {
		t.widths = make([]int, len(s.Columns))
	}
	ws := t.widths[:len(s.Columns)]
	fixed, weights := 0, float32(0)
	for i, c := range s.Columns {
		if c.Width > 0 {
			ws[i] = gtx.Dp(c.Width)
			fixed += ws[i]
		} else {
			weights += weightOr1(c.Weight)
		}
	}
	rest := max(0, total-fixed)
	for i, c := range s.Columns {
		if c.Width == 0 {
			ws[i] = int(float32(rest) * weightOr1(c.Weight) / weights)
		}
	}
	return ws
}

func weightOr1(w float32) float32 {
	if w == 0 {
		return 1
	}
	return w
}

// table draws a tree table: the header, then the rows.
func (s TreeStyle) table(gtx layout.Context, rows []treeRow) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	t := s.State
	padX := gtx.Dp(12)
	w := gtx.Constraints.Max.X
	ws := s.columnWidths(gtx, w-2*padX*len(s.Columns))
	rowH := gtx.Dp(th.dense(36))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			h := gtx.Dp(th.dense(36))
			fillRRect(gtx, image.Rectangle{Max: image.Pt(w, h)}, 0, sc.SurfaceSunken)
			x := 0
			for i, c := range s.Columns {
				cw := ws[i] + 2*padX
				l := Text(th, LabelText, c.Title).Muted()
				l.MaxLines = 1
				l.Alignment = c.Align
				m := op.Record(gtx.Ops)
				cg := gtx
				cg.Constraints = layout.Constraints{Min: image.Pt(ws[i], 0), Max: image.Pt(ws[i], h)}
				d := l.Layout(cg)
				call := m.Stop()
				off := opOffset(gtx, image.Pt(startX(gtx, w, x+padX, ws[i]), (h-d.Size.Y)/2))
				call.Add(gtx.Ops)
				off.Pop()
				x += cw
			}
			fillRRect(gtx, image.Rect(0, h-max(1, gtx.Dp(1)), w, h), 0, sc.Border)
			return layout.Dimensions{Size: image.Pt(w, h)}
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return List(th, &t.List).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
				r := rows[i]
				n := r.n
				return n.select_.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					semantic.Button.Add(gtx.Ops)
					semantic.LabelOp(n.Label).Add(gtx.Ops)
					semantic.SelectedOp(t.Selected == n).Add(gtx.Ops)
					st := clickState(gtx, th, &n.select_)
					size := image.Pt(w, rowH)
					rect := image.Rectangle{Max: size}
					sel := t.Selected == n
					if sel {
						fillRRect(gtx, rect, 0, sc.Primary.Soft)
					}
					fillRRect(gtx, rect, 0, stateOverlay(sc.Text, st.hover*0.6, st.press))
					// The tree column; its cell starts at the row's start.
					s.treeCell(gtx, r, w, ws[0]+2*padX, rowH, sel)
					x := ws[0] + 2*padX
					for col := 1; col < len(s.Columns) && s.Cell != nil; col++ {
						cw := ws[col]
						cg := gtx
						cg.Constraints = layout.Constraints{Min: image.Pt(cw, 0), Max: image.Pt(cw, rowH)}
						if isRTL(gtx) {
							cg.Constraints.Min.X = 0
						}
						m := op.Record(gtx.Ops)
						d := s.Cell(cg, n, col)
						call := m.Stop()
						cx := x + padX
						if isRTL(gtx) {
							cx = w - x - padX - cw + alignedX(s.Columns[col].Align, cw, d.Size.X)
						}
						off := opOffset(gtx, image.Pt(cx, (rowH-d.Size.Y)/2))
						call.Add(gtx.Ops)
						off.Pop()
						x += cw + 2*padX
					}
					fillRRect(gtx, image.Rect(0, rowH-max(1, gtx.Dp(1)), w, rowH), 0, WithAlpha(sc.Border, 0.7))
					focusRingInside(gtx, th, rect, 0, st.focus)
					return layout.Dimensions{Size: size}
				})
			})
		}),
	)
}
