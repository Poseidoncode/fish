// SPDX-License-Identifier: Apache-2.0

package bench

import (
	"image"
	"runtime"
	"strconv"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// tenThousand is a screen of 10,000 widgets laid out every frame, with no
// list to skip the ones out of view: labels, badges, checkboxes and
// buttons in a grid of 100 columns.
type tenThousand struct {
	th     *fish.Theme
	labels []string
	boxes  []widget.Bool
	clicks []widget.Clickable
	cellFn func(gtx layout.Context, i int) (layout.Dimensions, bool)
}

const numWidgets = 10_000

func newTenThousand() *tenThousand {
	t := &tenThousand{th: fish.NewTheme(), labels: make([]string, numWidgets), boxes: make([]widget.Bool, numWidgets), clicks: make([]widget.Clickable, numWidgets)}
	for i := range t.labels {
		t.labels[i] = "Item " + strconv.Itoa(i)
	}
	t.cellFn = t.cell
	return t
}

func (t *tenThousand) cell(gtx layout.Context, i int) (layout.Dimensions, bool) {
	th := t.th
	switch i % 4 {
	case 0:
		return fish.Text(th, fish.Caption, t.labels[i]).Layout(gtx), true
	case 1:
		return fish.Badge(th, fish.Info, t.labels[i]).Layout(gtx), true
	case 2:
		return fish.Checkbox(th, &t.boxes[i], t.labels[i]).Layout(gtx), true
	}
	return fish.GhostButton(th, &t.clicks[i], t.labels[i]).Layout(gtx), true
}

// layout places the widgets 100 to a row, 80 px apart.
func (t *tenThousand) layout(gtx layout.Context) layout.Dimensions {
	cg := gtx
	cg.Constraints = layout.Constraints{Max: image.Pt(80, 40)}
	for i := 0; i < numWidgets; i++ {
		st := op.Offset(image.Pt(i%100*80, i/100*40)).Push(gtx.Ops)
		t.cellFn(cg, i)
		st.Pop()
	}
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

// BenchmarkTenThousandWidgets lays out 10,000 widgets in every frame and
// reports the live heap after the run.
func BenchmarkTenThousandWidgets(b *testing.B) {
	t := newTenThousand()
	f := newFrames(8000, 4000)
	f.frame(t.layout)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f.frame(t.layout)
	}
	b.StopTimer()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	b.ReportMetric(float64(m.HeapAlloc)/1e6, "heap-MB")
}

// BenchmarkTenThousandWidgetsFirst is the first frame of the same screen,
// when every label is shaped for the first time.
func BenchmarkTenThousandWidgetsFirst(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		t := newTenThousand()
		f := newFrames(8000, 4000)
		b.StartTimer()
		f.frame(t.layout)
	}
}
