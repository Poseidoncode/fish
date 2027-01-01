// SPDX-License-Identifier: Apache-2.0

package data

import (
	"context"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/paint"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

func gridWindow(t *testing.T, v *View) (*fishtest.Window, *Grid) {
	th := fish.NewTheme()
	var g Grid
	// The timeout counts in the window's time. The default of 5 s can pass
	// in one real second, and a busy machine takes longer to sort a million
	// rows under the race detector.
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		paint.Fill(gtx.Ops, th.Scheme.Background)
		return GridView(th, &g, v).Layout(gtx)
	}, fishtest.Theme(th), fishtest.Size(900, 600), fishtest.Timeout(5*time.Minute))
	return w, &g
}

func idle(v *View) func() bool {
	return func() bool { _, _, busy := v.Busy(); return !busy && v.Wait(context.Background()) == nil }
}

func TestGridSortSelectKeys(t *testing.T) {
	f := testFrame(1_000_000)
	v := NewView(f)
	w, g := gridWindow(t, v)
	w.Find("Value").Click()
	w.Wait("sorting", func() bool {
		col, _ := v.Sort()
		return col == 3 && idle(v)()
	})
	w.Frame()
	s := f.Snapshot()
	first := v.FrameRow(0)
	if s.Float(first, 3) != 0 {
		t.Errorf("smallest value = %v", s.Float(first, 3))
	}
	// The first row's ID shows; click it.
	w.Find(s.Text(first, 0)).Click()
	if k, ok := g.Selection(); !ok || k != int64(first) || !g.SelectionChanged() {
		t.Fatalf("selection %v %v", k, ok)
	}
	w.Press("Down")
	if k, _ := g.Selection(); k != int64(v.FrameRow(1)) {
		t.Errorf("Down selected frame row %d, want %d", k, v.FrameRow(1))
	}
	w.Press("End")
	if k, _ := g.Selection(); k != int64(v.FrameRow(v.Len()-1)) {
		t.Errorf("End selected frame row %d", k)
	}
	w.WaitFor(s.Text(v.FrameRow(v.Len()-1), 0))
	// Descending on a second click.
	w.Find("Value ↑").Click()
	w.Wait("sorting down", func() bool { _, d := v.Sort(); return d && idle(v)() })
	w.Frame()
	if got := s.Float(v.FrameRow(0), 3); got != 100 {
		t.Errorf("largest value = %v", got)
	}
}

func TestGridGroups(t *testing.T) {
	f := testFrame(100_000)
	v := NewView(f)
	v.SetGroup(2, Agg{Sum, 3})
	w, _ := gridWindow(t, v)
	w.Wait("grouping", idle(v))
	w.Frame()
	tools := w.FindBy(fishtest.Contains("Tools · "))
	if tools.Description() != "collapsed" {
		t.Errorf("Tools is %q", tools.Description())
	}
	tools.Click()
	if tools.Description() != "expanded" || v.Len() <= 5 {
		t.Fatalf("after a click: %q, %d rows", tools.Description(), v.Len())
	}
	w.Press("Space") // closes it again from the keyboard
	if v.Len() != 5 {
		t.Errorf("after Space: %d rows", v.Len())
	}
}

func TestGridLooks(t *testing.T) {
	f := testFrame(1000)
	v := NewView(f)
	v.SetSort(3, true)
	w, g := gridWindow(t, v)
	w.Wait("sorting", idle(v))
	w.Frame()
	g.Select(int64(v.FrameRow(2)))
	w.Frame()
	w.Match("grid")
}

func TestGridLiveAppend(t *testing.T) {
	f := testFrame(10)
	v := NewView(f)
	w, _ := gridWindow(t, v)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 100 {
			f.Append(int64(1000+i), "live", "Paint", float64(i), time.Unix(0, 0))
		}
	}()
	<-done
	w.Wait("110 rows", func() bool { return v.Len() == 110 })
}
