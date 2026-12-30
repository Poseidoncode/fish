// SPDX-License-Identifier: Apache-2.0

// Package edgecheck lays out the Experimental widgets with odd data at
// odd sizes, and fails on a panic.
package edgecheck

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/canvas"
	"github.com/Poseidoncode/fish/charts"
	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/data"
	"github.com/Poseidoncode/fish/dock"
	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/printing"
	"github.com/Poseidoncode/fish/richedit"
)

var oddTexts = []string{"", " ", "مرحبا بالعالم", "中文字串測試，很長很長很長很長很長很長很長很長很長很長", "e\u0301\u200d👩‍👩‍👧", strings.Repeat("W", 3000), "a\nb\r\nc\td", "\x00\x01\uFFFD", "\u202e reversed"}

func TestOddSizes(t *testing.T) {
	sizes := []image.Point{{0, 0}, {1, 1}, {3, 600}, {600, 3}, {320, 480}, {6000, 200}}
	nan := math.NaN()
	type widget struct {
		name string
		make func(th *fish.Theme) layout.Widget
	}
	widgets := []widget{
		{"grid empty", func(th *fish.Theme) layout.Widget {
			v := data.NewView(data.NewFrame(data.Col("a", data.String), data.Col("b", data.Float)))
			g := new(data.Grid)
			return func(gtx layout.Context) layout.Dimensions { v.Sync(); return data.GridView(th, g, v).Layout(gtx) }
		}},
		{"grid no columns", func(th *fish.Theme) layout.Widget {
			v := data.NewView(data.NewFrame())
			g := new(data.Grid)
			return func(gtx layout.Context) layout.Dimensions { v.Sync(); return data.GridView(th, g, v).Layout(gtx) }
		}},
		{"grid odd", func(th *fish.Theme) layout.Widget {
			f := data.NewFrame(data.Col("名前", data.String), data.Col("n", data.Float), data.Col("i", data.Int), data.Col("t", data.Time))
			for i, s := range oddTexts {
				f.Append(s, []float64{nan, math.Inf(1), math.Inf(-1), math.Copysign(0, -1), 1e308, 5e-324}[i%6], int64(math.MinInt64+i), time.Unix(int64(i)*1e9, 0))
			}
			v := data.NewView(f)
			v.SetGroup(0, data.Agg{Col: 1, Op: data.Sum})
			v.Wait(t.Context())
			v.ExpandAll(true)
			g := new(data.Grid)
			return func(gtx layout.Context) layout.Dimensions { v.Sync(); return data.GridView(th, g, v).Layout(gtx) }
		}},
		{"rich editor", func(th *fish.Theme) layout.Widget {
			e := new(richedit.Editor)
			e.SetMarkdown(strings.Join(oddTexts, "\n\n") + "\n\n# \n- \n1. \n> ")
			return func(gtx layout.Context) layout.Dimensions { return richedit.RichEditor(th, e, "Notes").Layout(gtx) }
		}},
		{"print preview", func(th *fish.Theme) layout.Widget {
			p := new(printing.Preview)
			p.Page = 7
			doc := printing.Document{Page: printing.Page{Margins: printing.UniformMargins(1000)}, Pages: func(gtx layout.Context, page int) bool {
				fish.Text(th, fish.Body, oddTexts[page%len(oddTexts)]).Layout(gtx)
				return page < 2
			}}
			return func(gtx layout.Context) layout.Dimensions { return printing.PreviewOf(th, p, doc).Layout(gtx) }
		}},
		{"tree table", func(th *fish.Theme) layout.Widget {
			tr := new(fish.Tree)
			root := &fish.TreeNode{Label: oddTexts[2]}
			n := root
			for i := range 60 {
				c := &fish.TreeNode{Label: fmt.Sprint(i, oddTexts[i%len(oddTexts)])}
				n.Children = append(n.Children, c)
				n.Open = true
				n = c
			}
			cols := []fish.TableColumn{{Title: "A"}, {Title: ""}}
			cell := func(gtx layout.Context, n *fish.TreeNode, col int) layout.Dimensions {
				return fish.Text(th, fish.Body, n.Label).Layout(gtx)
			}
			return func(gtx layout.Context) layout.Dimensions {
				return fish.TreeTable(th, tr, cols, cell, root).Layout(gtx)
			}
		}},
		{"tree table empty", func(th *fish.Theme) layout.Widget {
			tr := new(fish.Tree)
			return func(gtx layout.Context) layout.Dimensions {
				return fish.TreeTable(th, tr, nil, func(gtx layout.Context, n *fish.TreeNode, col int) layout.Dimensions { return layout.Dimensions{} }).Layout(gtx)
			}
		}},
		{"charts odd", func(th *fish.Theme) layout.Widget {
			c := new(charts.Chart)
			lines := []charts.Line{
				{Name: "empty", Data: &charts.Points{}},
				{Name: "one", Data: &charts.Points{X: []float64{1}, Y: []float64{1}}},
				{Name: "nan", Data: &charts.Points{X: []float64{0, 1, 2}, Y: []float64{nan, nan, nan}}},
				{Name: "inf", Data: &charts.Points{X: []float64{0, 1, 2}, Y: []float64{math.Inf(1), 0, math.Inf(-1)}}},
				{Name: "same x", Data: &charts.Points{X: []float64{5, 5, 5}, Y: []float64{1, 2, 3}}},
				{Name: "huge", Data: &charts.Points{X: []float64{-1e300, 1e300}, Y: []float64{-1e300, 1e300}}},
			}
			return func(gtx layout.Context) layout.Dimensions { return charts.LineChart(th, c, lines...).Layout(gtx) }
		}},
		{"bar odd", func(th *fish.Theme) layout.Widget {
			c := new(charts.Chart)
			return func(gtx layout.Context) layout.Dimensions {
				return charts.BarChart(th, c, []string{"", oddTexts[3]}, charts.Bars{Name: "x", Values: []float64{nan, math.Inf(1)}}).Layout(gtx)
			}
		}},
		{"gauge odd", func(th *fish.Theme) layout.Widget {
			g := new(controls.Gauge)
			i := 0
			vals := []float64{nan, math.Inf(1), math.Inf(-1), 5, -5, 1e300}
			return func(gtx layout.Context) layout.Dimensions {
				i++
				s := controls.GaugeOf(th, g, vals[i%len(vals)])
				s.Min, s.Max = 10, 10
				s.Label, s.Unit = oddTexts[3], oddTexts[2]
				return s.Layout(gtx)
			}
		}},
		{"dock", func(th *fish.Theme) layout.Widget {
			w := new(dock.Workspace)
			p := dock.Panel{ID: "a", Title: oddTexts[5], Content: func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Max} }}
			return func(gtx layout.Context) layout.Dimensions { return dock.WorkspaceOf(th, w, p).Layout(gtx) }
		}},
		{"dock empty", func(th *fish.Theme) layout.Widget {
			w := new(dock.Workspace)
			return func(gtx layout.Context) layout.Dimensions { return dock.WorkspaceOf(th, w).Layout(gtx) }
		}},
		{"canvas", func(th *fish.Theme) layout.Widget {
			v := new(canvas.View)
			img := canvas.NewImage(0, 0)
			v.Zoom = 1e9
			return func(gtx layout.Context) layout.Dimensions { return canvas.ViewOf(th, v, img).Layout(gtx) }
		}},
	}
	for _, w := range widgets {
		for _, rtl := range []bool{false, true} {
			for _, dens := range []fish.Density{fish.Comfortable, fish.Touch} {
				th := fish.NewTheme()
				th.RTL = rtl
				th.Density = dens
				lay := w.make(th)
				var r input.Router
				var ops op.Ops
				now := time.Unix(1e6, 0)
				for _, sz := range sizes {
					for _, sc := range []float32{0.25, 1, 4} {
						for range 3 {
							ops.Reset()
							now = now.Add(16 * time.Millisecond)
							gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: sc, PxPerSp: sc},
								Constraints: layout.Exact(sz), Source: r.Source()}
							func() {
								defer func() {
									if e := recover(); e != nil {
										t.Fatalf("%s at %v scale %v rtl %v: panic: %v", w.name, sz, sc, rtl, e)
									}
								}()
								lay(gtx)
							}()
							r.Frame(&ops)
						}
					}
				}
			}
		}
	}
}
