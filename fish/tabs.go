// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"

	"github.com/Poseidoncode/loaves/gesture"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/widget"
)

// Tabs is the state of a tab bar or segmented control.
type Tabs struct {
	// Selected is the index of the active tab.
	Selected int
	clicks   []widget.Clickable
	changed  bool

	// Scrolling of tab bars that are wider than their space.
	scroll gesture.Scroll
	offset int
	shown  int // the tab last scrolled into view, plus 1
	view   int // the width it was scrolled into
}

// scrollTabs updates the scroll offset of a tab bar of width total in a
// space of width view. When the selection changes, it brings the selected
// tab, at x with width w, into view.
func (t *Tabs) scrollTabs(gtx layout.Context, view, total, x, w int) {
	over := total - view
	if over <= 0 {
		t.offset, t.shown = 0, 0
		return
	}
	// How far the next turn of a wheel may go is known only when the bar
	// has its place, below.
	t.offset += t.scroll.Update(gtx.Metric, gtx.Source, gtx.Now, gesture.Horizontal,
		pointer.ScrollRange{}, pointer.ScrollRange{})
	if t.shown != t.Selected+1 || t.view != view {
		t.shown, t.view = t.Selected+1, view
		// Show a bit of the next tab too, to hint that there is more.
		peek := gtx.Dp(24)
		t.offset = max(t.offset, x+w+peek-view)
		t.offset = min(t.offset, x-peek)
	}
	t.offset = max(0, min(over, t.offset))
	// Asks for no events, only for the wheel's range to be this.
	gtx.Event(pointer.Filter{Target: &t.scroll, ScrollX: pointer.ScrollRange{Min: -t.offset, Max: over - t.offset}})
}

// Changed reports whether the selection changed since the last call.
func (t *Tabs) Changed() bool {
	c := t.changed
	t.changed = false
	return c
}

func (t *Tabs) update(gtx layout.Context, n int) {
	if len(t.clicks) < n {
		t.clicks = append(t.clicks, make([]widget.Clickable, n-len(t.clicks))...)
	}
	for i := 0; i < n; i++ {
		// The arrow keys move between tabs while one has focus, in rows
		// as well as in columns.
		for _, m := range arrowKeys(gtx, &t.clicks[i]) {
			j := i + m.X + m.Y
			if isRTL(gtx) {
				j = i - m.X + m.Y
			}
			if m.Home {
				j = 0
			} else if m.End {
				j = n - 1
			}
			if j >= 0 && j < n && j != i {
				t.Selected, t.changed = j, true
				gtx.Execute(key.FocusCmd{Tag: &t.clicks[j]})
			}
		}
		for t.clicks[i].Clicked(gtx) {
			if t.Selected != i {
				t.Selected = i
				t.changed = true
			}
		}
	}
	if t.Selected >= n {
		t.Selected = n - 1
	}
	if t.Selected < 0 {
		t.Selected = 0
	}
}

// TabsVariant selects the look of a tab bar.
type TabsVariant uint8

const (
	// Underline marks the active tab with a sliding line.
	Underline TabsVariant = iota
	// Segmented draws a pill track with a sliding thumb.
	Segmented
)

// TabBarStyle draws a row of tabs.
type TabBarStyle struct {
	State   *Tabs
	Labels  []string
	Variant TabsVariant
	// Fill gives every tab an equal share of the available width.
	Fill bool
	th   *Theme
}

// TabBar returns an underline tab bar.
func TabBar(th *Theme, state *Tabs, labels ...string) TabBarStyle {
	return TabBarStyle{State: state, Labels: labels, th: th}
}

// SegmentedControl returns a segmented control.
func SegmentedControl(th *Theme, state *Tabs, labels ...string) TabBarStyle {
	return TabBarStyle{State: state, Labels: labels, Variant: Segmented, th: th}
}

// Layout draws the tabs. Tabs that don't fit the available width scroll.
func (t TabBarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := t.th
	sc := &th.Scheme
	n := len(t.Labels)
	if n == 0 {
		return layout.Dimensions{}
	}
	t.State.update(gtx, n)
	seg := t.Variant == Segmented

	var padX, h, inset int
	if seg {
		padX, h, inset = gtx.Dp(14), gtx.Dp(th.dense(34)), gtx.Dp(3)
	} else {
		padX, h = gtx.Dp(14), gtx.Dp(th.dense(42))
	}
	label := func(i int) LabelStyle {
		l := Text(th, LabelText, t.Labels[i])
		l.Size = th.Type[Body].Size
		l.MaxLines = 1
		return l
	}
	// Measure.
	widths := make([]int, n)
	total := 0
	for i := range t.Labels {
		if t.Fill {
			break // equal widths; no need to shape the labels twice
		}
		m := op.Record(gtx.Ops)
		cg := gtx
		cg.Constraints.Min = image.Point{}
		d := label(i).Layout(cg)
		m.Stop()
		widths[i] = d.Size.X + 2*padX
		total += widths[i]
	}
	if t.Fill {
		avail := gtx.Constraints.Max.X - 2*inset
		for i := range widths {
			widths[i] = avail / n
		}
		total = avail / n * n
	}
	xs := make([]int, n)
	x := inset
	for i, w := range widths {
		xs[i] = x
		x += w
	}
	size := image.Pt(total+2*inset, h)
	if !seg && t.Fill {
		size.X = gtx.Constraints.Max.X
	}
	if isRTL(gtx) {
		for i, w := range widths {
			xs[i] = size.X - xs[i] - w
		}
	}

	sel := t.State.Selected
	view := image.Pt(min(size.X, gtx.Constraints.Max.X), h)
	t.State.scrollTabs(gtx, view.X, size.X, xs[sel], widths[sel])
	if size.X > view.X {
		defer clip.Rect{Max: view}.Push(gtx.Ops).Pop()
		t.State.scroll.Add(gtx.Ops)
		defer op.Offset(image.Pt(-t.State.offset, 0)).Push(gtx.Ops).Pop()
	}
	ix := th.Animate(gtx, t.State, slotValue, float32(xs[sel]), th.Motion.Normal)
	iw := th.Animate(gtx, t.State, slotExtra, float32(widths[sel]), th.Motion.Normal)

	rr := gtx.Dp(th.Radius.Md)
	if seg {
		fillRRect(gtx, image.Rectangle{Max: size}, rr, sc.SurfaceSunken)
		thumb := image.Rect(int(ix), inset, int(ix+iw), h-inset)
		thumbCol := sc.Surface
		if sc.Dark {
			thumbCol = Lighten(sc.SurfaceRaised, 0.06)
		}
		Shadow(gtx, th, thumb, rr-inset, 1)
		fillRRect(gtx, thumb, rr-inset, thumbCol)
	} else {
		lh := max(1, gtx.Dp(1))
		fillRRect(gtx, image.Rect(0, h-lh, size.X, h), 0, sc.Border)
		bar := gtx.Dp(2)
		fillRRect(gtx, image.Rect(int(ix)+gtx.Dp(6), h-bar, int(ix+iw)-gtx.Dp(6), h), bar/2, sc.Primary.Base)
	}

	for i := range t.Labels {
		c := &t.State.clicks[i]
		off := op.Offset(image.Pt(xs[i], 0)).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(widths[i], h))
		c.Layout(cg, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			semantic.LabelOp(t.Labels[i]).Add(gtx.Ops)
			semantic.SelectedOp(i == sel).Add(gtx.Ops)
			en := gtx.Enabled()
			th.noteClickable(c)
			hover := th.AnimateBool(gtx, c, slotHover, en && c.Hovered(), th.Motion.Fast)
			active := th.AnimateBool(gtx, c, slotValue, i == sel, th.Motion.Normal)
			focus := th.AnimateBool(gtx, c, slotFocus, en && th.keyFocus(gtx, c), th.Motion.Fast)
			l := label(i)
			l.Color = Mix(Mix(sc.TextSubtle, sc.Text, hover*0.7), sc.Text, active)
			if !seg && active > 0.5 {
				l.Weight = th.Type[LabelText].Weight + 100
			}
			r := image.Rectangle{Max: gtx.Constraints.Min}
			if !seg {
				fillRRect(gtx, r.Inset(gtx.Dp(4)), rr, WithAlpha(sc.Text, 0.05*hover*(1-active)))
			}
			m := op.Record(gtx.Ops)
			lg := gtx
			lg.Constraints.Min = image.Point{}
			d := l.Layout(lg)
			call := m.Stop()
			o := op.Offset(image.Pt((r.Dx()-d.Size.X)/2, (r.Dy()-d.Size.Y)/2)).Push(gtx.Ops)
			call.Add(gtx.Ops)
			o.Pop()
			focusRingInside(gtx, th, r.Inset(gtx.Dp(2)), rr-inset, focus)
			return layout.Dimensions{Size: r.Max}
		})
		off.Pop()
	}
	return layout.Dimensions{Size: view}
}
