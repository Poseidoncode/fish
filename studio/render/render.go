// SPDX-License-Identifier: Apache-2.0

// Package render draws a Studio screen without compiling it: each node
// of the document is laid out with the Fish call its code would make,
// so the preview looks the way the program will.
package render

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/charts"
	"github.com/Poseidoncode/fish/controls"
	"github.com/Poseidoncode/fish/data"
	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/studio/doc"
)

// Preview draws a screen and, in design mode, lets a click pick the
// node under it.
type Preview struct {
	// Design makes clicks select nodes instead of using the widgets.
	Design bool
	// Selected is the node drawn with a selection outline.
	Selected *doc.Node
	// Picked is set when a click picks a node; the caller clears it.
	Picked *doc.Node

	state map[string]any
	hover *doc.Node
	// picked is set by the first, innermost, node that sees a press in
	// a frame; the containers around it see the same press after it.
	picked bool
}

// key names a node's state: its kind and name, so that renaming a
// control gives it fresh state, as the program would.
func key(n *doc.Node) string {
	if n.Name != "" {
		return string(n.Kind) + ":" + n.Name
	}
	return fmt.Sprintf("%s:%p", n.Kind, n)
}

func get[T any](p *Preview, n *doc.Node, make func() *T) *T {
	if p.state == nil {
		p.state = map[string]any{}
	}
	k := key(n)
	if v, ok := p.state[k].(*T); ok {
		return v
	}
	v := make()
	p.state[k] = v
	return v
}

func newOf[T any]() func() *T { return func() *T { return new(T) } }

// Layout draws the screen with th.
func (p *Preview) Layout(gtx layout.Context, th *fish.Theme, s *doc.Screen) layout.Dimensions {
	p.picked = false
	paint.FillShape(gtx.Ops, th.Scheme.Background, clip.Rect{Max: gtx.Constraints.Max}.Op())
	if s.LayoutKept() {
		return layout.UniformInset(fish.S6).Layout(gtx, fish.Text(th, fish.Body,
			"Studio couldn't read this screen's Layout method, so it keeps it as written. Edit it in your editor; Studio still writes the rest.").Muted().Layout)
	}
	gtx.Constraints.Min = gtx.Constraints.Max
	return p.dims(gtx, th, s.Root)
}

// Gap returns the size a gap's Go code stands for.
func Gap(code string) unit.Dp {
	code = strings.TrimSpace(code)
	switch code {
	case "", "0":
		return 0
	case "fish.S1":
		return fish.S1
	case "fish.S2":
		return fish.S2
	case "fish.S3":
		return fish.S3
	case "fish.S4":
		return fish.S4
	case "fish.S5":
		return fish.S5
	case "fish.S6":
		return fish.S6
	case "fish.S8":
		return fish.S8
	case "fish.S10":
		return fish.S10
	case "fish.S12":
		return fish.S12
	}
	if v, ok := strings.CutPrefix(code, "unit.Dp("); ok {
		if f, err := strconv.ParseFloat(strings.TrimSuffix(v, ")"), 32); err == nil {
			return unit.Dp(f)
		}
	}
	if f, err := strconv.ParseFloat(code, 32); err == nil {
		return unit.Dp(f)
	}
	return fish.S3
}

// Gaps lists the gaps Studio offers.
var Gaps = []string{"0", "fish.S1", "fish.S2", "fish.S3", "fish.S4", "fish.S5", "fish.S6", "fish.S8", "fish.S10", "fish.S12"}

// Roles lists the text roles, Intents the badge intents, Variants the
// button variants and Alignments a row's alignments, as their Go names.
var (
	Roles      = []string{"Display", "Title", "Heading", "Subheading", "Body", "BodyStrong", "LabelText", "Caption", "Overline"}
	Intents    = []string{"Neutral", "Info", "Positive", "Caution", "Critical"}
	Variants   = []string{"Button", "OutlineButton", "GhostButton"}
	Alignments = []string{"Start", "Middle", "End", "Baseline"}
)

func role(s string) fish.TextRole {
	for i, r := range Roles {
		if r == s {
			return fish.TextRole(i)
		}
	}
	return fish.Body
}

func intent(s string) fish.Intent {
	for i, r := range Intents {
		if r == s {
			return fish.Intent(i)
		}
	}
	return fish.Info
}

func alignment(s string) layout.Alignment {
	switch s {
	case "Start":
		return layout.Start
	case "End":
		return layout.End
	case "Baseline":
		return layout.Baseline
	}
	return layout.Middle
}

// dims draws a node, with its pick area and outline.
func (p *Preview) dims(gtx layout.Context, th *fish.Theme, n *doc.Node) layout.Dimensions {
	if !p.Design {
		return p.draw(gtx, th, n)
	}
	// The node's own area goes under its children's, so the innermost
	// node gets the click; over the widget itself, so the widget doesn't.
	m := op.Record(gtx.Ops)
	d := p.draw(gtx, th, n)
	call := m.Stop()
	area := clip.Rect{Max: d.Size}.Push(gtx.Ops)
	if !n.Kind.Container() {
		call.Add(gtx.Ops)
	}
	event.Op(gtx.Ops, n)
	pointer.CursorPointer.Add(gtx.Ops)
	area.Pop()
	if n.Kind.Container() {
		call.Add(gtx.Ops)
	}
	for {
		e, ok := gtx.Event(pointer.Filter{Target: n, Kinds: pointer.Press | pointer.Enter | pointer.Leave})
		if !ok {
			break
		}
		pe, ok := e.(pointer.Event)
		if !ok {
			continue
		}
		switch pe.Kind {
		case pointer.Press:
			if !p.picked {
				p.Picked, p.picked = n, true
			}
		case pointer.Enter:
			if p.hover == nil || !n.Kind.Container() {
				p.hover = n
			}
		case pointer.Leave:
			if p.hover == n {
				p.hover = nil
			}
		}
	}
	switch n {
	case p.Selected:
		outline(gtx, d.Size, th.Scheme.Primary.Base, 2)
	case p.hover:
		outline(gtx, d.Size, withAlpha(th.Scheme.Primary.Base, 0x80), 1)
	}
	return d
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA { c.A = a; return c }

func outline(gtx layout.Context, sz image.Point, c color.NRGBA, w unit.Dp) {
	px := float32(gtx.Dp(w))
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: clip.Rect{Max: sz}.Path(), Width: px}.Op())
}

func (p *Preview) widget(th *fish.Theme, n *doc.Node) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return p.dims(gtx, th, n) }
}

// draw lays a node out as the generated code would.
func (p *Preview) draw(gtx layout.Context, th *fish.Theme, n *doc.Node) layout.Dimensions {
	switch n.Kind {
	case doc.Column, doc.Row:
		return p.flex(gtx, th, n)
	case doc.Card:
		return fish.Card(th).Layout(gtx, p.only(th, n))
	case doc.Inset:
		return layout.UniformInset(Gap(n.Gap)).Layout(gtx, p.only(th, n))
	case doc.Text:
		l := fish.Text(th, role(n.Role), n.Text)
		if n.Muted {
			l = l.Muted()
		}
		return l.Layout(gtx)
	case doc.Button:
		c := get(p, n, newOf[widget.Clickable]())
		switch n.Role {
		case "OutlineButton":
			return fish.OutlineButton(th, c, n.Text).Layout(gtx)
		case "GhostButton":
			return fish.GhostButton(th, c, n.Text).Layout(gtx)
		}
		return fish.Button(th, c, n.Text).Layout(gtx)
	case doc.TextField:
		f := get(p, n, func() *fish.Field {
			f := new(fish.Field)
			f.Editor.SingleLine = true
			return f
		})
		return fish.FormField(th, f, n.Text, n.Hint).Layout(gtx)
	case doc.Switch:
		return fish.Switch(th, get(p, n, newOf[widget.Bool]()), n.Text).Layout(gtx)
	case doc.Checkbox:
		return fish.Checkbox(th, get(p, n, newOf[widget.Bool]()), n.Text).Layout(gtx)
	case doc.Slider:
		return fish.Column(gtx, fish.S2,
			fish.Text(th, fish.LabelText, n.Text).Layout,
			fish.Slider(th, get(p, n, newOf[widget.Float]())).WithLabel(n.Text).Layout,
		)
	case doc.Select:
		return fish.SelectField(th, get(p, n, newOf[fish.Select]()), n.Text, n.Options...).Layout(gtx)
	case doc.Badge:
		return fish.Badge(th, intent(n.Role), n.Text).Layout(gtx)
	case doc.Divider:
		return fish.Divider(th)(gtx)
	case doc.Spacer:
		if n.Weight > 0 && Gap(n.Gap) == 0 {
			return layout.Spacer{}.Layout(gtx)
		}
		return fish.Gap(Gap(n.Gap))(gtx)
	case doc.Gauge:
		g := controls.GaugeOf(th, get(p, n, newOf[controls.Gauge]()), sample(n))
		g.Label, g.Unit, g.Min, g.Max = n.Text, n.Hint, n.Min, n.Max
		return g.Layout(gtx)
	case doc.Chart:
		st := get(p, n, func() *chartState { return newChart() })
		return charts.LineChart(th, &st.chart, charts.Line{Name: n.Text, Data: st.data.Series()}).Layout(gtx)
	case doc.Table:
		st := get(p, n, func() *tableState { return &tableState{} })
		st.update(n.Options)
		return data.GridView(th, &st.grid, st.view).Layout(gtx)
	case doc.Code:
		return codeBox(gtx, th, n)
	}
	return layout.Dimensions{}
}

func (p *Preview) only(th *fish.Theme, n *doc.Node) layout.Widget {
	if len(n.Children) == 0 {
		return func(gtx layout.Context) layout.Dimensions {
			return fish.Text(th, fish.Caption, "Empty").Muted().Layout(gtx)
		}
	}
	return p.widget(th, n.Children[0])
}

func (p *Preview) flex(gtx layout.Context, th *fish.Theme, n *doc.Node) layout.Dimensions {
	gap := Gap(n.Gap)
	if len(n.Children) == 0 {
		// An empty column or row still shows, so it can be picked.
		sz := image.Pt(gtx.Constraints.Min.X, gtx.Dp(fish.S10))
		if n.Kind == doc.Row {
			sz.X = max(sz.X, gtx.Dp(fish.S12)*2)
		}
		sz = gtx.Constraints.Constrain(sz)
		paint.FillShape(gtx.Ops, withAlpha(th.Scheme.Border, 0x60), clip.Rect{Max: sz}.Op())
		return layout.Dimensions{Size: sz}
	}
	fl := layout.Flex{Alignment: alignment(n.Role)}
	if n.Kind == doc.Column {
		fl = layout.Flex{Axis: layout.Vertical}
	}
	var cs []layout.FlexChild
	for i, c := range n.Children {
		if i > 0 && gap > 0 {
			cs = append(cs, layout.Rigid(fish.Gap(gap)))
		}
		if c.Weight > 0 {
			cs = append(cs, layout.Flexed(c.Weight, p.widget(th, c)))
		} else {
			cs = append(cs, layout.Rigid(p.widget(th, c)))
		}
	}
	return fl.Layout(gtx, cs...)
}

// codeBox stands in for code Studio doesn't run.
func codeBox(gtx layout.Context, th *fish.Theme, n *doc.Node) layout.Dimensions {
	first, _, _ := strings.Cut(strings.TrimSpace(n.Code), "\n")
	if len(first) > 60 {
		first = first[:57] + "…"
	}
	m := op.Record(gtx.Ops)
	d := layout.UniformInset(fish.S2).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fish.Column(gtx, fish.S1,
			fish.Text(th, fish.Caption, "Go code").Muted().Layout,
			fish.Text(th, fish.Caption, first).Layout,
		)
	})
	call := m.Stop()
	rr := gtx.Dp(fish.S1)
	paint.FillShape(gtx.Ops, withAlpha(th.Scheme.Border, 0x50), clip.UniformRRect(image.Rectangle{Max: d.Size}, rr).Op(gtx.Ops))
	call.Add(gtx.Ops)
	return d
}

// sample is a gauge's value in the preview: two thirds of its range.
func sample(n *doc.Node) float64 { return n.Min + (n.Max-n.Min)*2/3 }

type chartState struct {
	chart charts.Chart
	data  *data.Stream
}

func newChart() *chartState {
	s := &chartState{data: data.NewStream(256)}
	s.chart.XTime = true
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range 120 {
		x := float64(i)
		s.data.Push(t0.Add(time.Duration(i)*time.Second), 50+20*math.Sin(x/9)+8*math.Sin(x/3.1))
	}
	s.data.Sync()
	return s
}

type tableState struct {
	grid data.Grid
	view *data.View
	cols string
}

// update fills the table with sample rows when its columns change.
func (t *tableState) update(cols []string) {
	k := strings.Join(cols, ",")
	if t.view != nil && k == t.cols {
		return
	}
	t.cols = k
	var cs []data.Column
	for _, c := range cols {
		name, kind, _ := strings.Cut(c, ":")
		switch kind {
		case "int":
			cs = append(cs, data.Col(name, data.Int))
		case "float":
			cs = append(cs, data.Col(name, data.Float))
		case "time":
			cs = append(cs, data.Col(name, data.Time))
		default:
			cs = append(cs, data.Col(name, data.String))
		}
	}
	f := data.NewFrame(cs...)
	names := []string{"Ada", "Grace", "Linus", "Margaret", "Ken", "Barbara", "Dennis", "Frances"}
	t0 := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	for i := range 40 {
		row := make([]any, len(cs))
		for j, c := range cs {
			switch c.Kind {
			case data.Int:
				row[j] = int64((i*37 + j*11) % 100)
			case data.Float:
				row[j] = float64((i*53+j*7)%1000) / 10
			case data.Time:
				row[j] = t0.Add(time.Duration(i) * 7 * time.Hour)
			default:
				row[j] = names[(i+j)%len(names)]
			}
		}
		f.Append(row...)
	}
	t.view = data.NewView(f)
	t.grid = data.Grid{}
}
