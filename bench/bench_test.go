// SPDX-License-Identifier: Apache-2.0

// Package bench holds Fish's performance benchmarks. The numbers of each
// release are kept in results/, so a release can be compared with the
// one before it; see README.md in this directory.
package bench

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/gallery"
)

// frames drives layouts the way a window does: one router, one op list,
// the clock moving 16 ms per frame.
type frames struct {
	r    input.Router
	ops  op.Ops
	now  time.Time
	size image.Point
}

func newFrames(w, h int) *frames {
	return &frames{now: time.Unix(1e6, 0), size: image.Pt(w, h)}
}

func (f *frames) frame(w layout.Widget) {
	f.ops.Reset()
	f.now = f.now.Add(16 * time.Millisecond)
	gtx := layout.Context{
		Ops:         &f.ops,
		Now:         f.now,
		Metric:      unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5},
		Constraints: layout.Exact(f.size),
		Source:      f.r.Source(),
	}
	w(gtx)
	f.r.Frame(&f.ops)
}

var pages = []struct {
	name string
	page gallery.Page
}{
	{"Overview", gallery.Overview},
	{"Buttons", gallery.Buttons},
	{"Forms", gallery.Forms},
	{"Pickers", gallery.Pickers},
	{"Navigation", gallery.Navigation},
	{"Structure", gallery.Structure},
	{"Data", gallery.Data},
	{"Content", gallery.Content},
	{"Feedback", gallery.Feedback},
	{"Foundations", gallery.Foundations},
}

// BenchmarkGalleryFrame measures one steady frame of each gallery page,
// with the page's boundaries caching what did not change.
func BenchmarkGalleryFrame(b *testing.B) {
	benchGallery(b, false)
}

// BenchmarkGalleryFrameLive lays every section out in every frame, which
// is the cost of a frame where everything changed.
func BenchmarkGalleryFrameLive(b *testing.B) {
	benchGallery(b, true)
}

func benchGallery(b *testing.B, live bool) {
	for _, p := range pages {
		b.Run(p.name, func(b *testing.B) {
			a := gallery.New(fish.NewTheme())
			a.Page = p.page
			a.NoBoundaries = live
			f := newFrames(2040, 1350)
			for i := 0; i < 30; i++ {
				f.frame(a.Layout)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				f.frame(a.Layout)
			}
		})
	}
}

// BenchmarkDataTableScroll scrolls a table of 100,000 rows by a few rows
// every frame. One frame must stay under 16.7 ms for 60 Hz.
func BenchmarkDataTableScroll(b *testing.B) {
	const rows = 100_000
	th := fish.NewTheme()
	names := make([]string, rows)
	nums := make([]string, rows)
	for i := range names {
		names[i] = fmt.Sprintf("Person %d", i)
		nums[i] = fmt.Sprintf("%d", i*37%100_000)
	}
	cols := []fish.TableColumn{
		{Title: "Name", Weight: 2, Sortable: true},
		{Title: "Number", Width: 120, Align: text.End, Sortable: true},
	}
	var t fish.Table
	t.SortColumn, t.Selected = -1, -1
	cell := func(gtx layout.Context, row, col int) layout.Dimensions {
		if col == 0 {
			return fish.TableText(th, names[row], text.Start)(gtx)
		}
		return fish.TableText(th, nums[row], text.End)(gtx)
	}
	w := func(gtx layout.Context) layout.Dimensions {
		return fish.DataTable(th, &t, cols, rows, cell).Layout(gtx)
	}
	f := newFrames(1200, 900)
	for i := 0; i < 10; i++ {
		f.frame(w)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		t.List.Position.First = (t.List.Position.First + 3) % (rows - 100)
		f.frame(w)
	}
}

// BenchmarkEditorKeystroke types one character per frame into a
// multi-line text field holding 20,000 lines.
func BenchmarkEditorKeystroke(b *testing.B) {
	for _, lines := range []int{2_000, 20_000} {
		b.Run(fmt.Sprintf("lines=%d", lines), func(b *testing.B) {
			th := fish.NewTheme()
			var e widget.Editor
			var sb strings.Builder
			for i := 0; i < lines; i++ {
				fmt.Fprintf(&sb, "Line %d of the text, long enough to be a realistic line.\n", i)
			}
			e.SetText(sb.String())
			e.SetCaret(len(sb.String())/2, len(sb.String())/2)
			e.Insert("000000")
			w := func(gtx layout.Context) layout.Dimensions {
				return fish.TextField(th, &e, "Notes", "").Layout(gtx)
			}
			f := newFrames(1200, 900)
			for i := 0; i < 5; i++ {
				f.frame(w)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Rewrite what was typed last: the line doesn't grow
				// with the number of iterations, and the shaper has
				// not seen the new one, as when typing.
				e.Delete(-6)
				e.Insert(fmt.Sprintf("%06d", i%1_000_000))
				f.frame(w)
			}
		})
	}
}

// BenchmarkTreeView draws a steady frame of a tree with 100,000 open
// rows. Only the rows in view are asked for clicks, so a frame costs
// about the same whatever the length of the tree.
func BenchmarkTreeView(b *testing.B) {
	th := fish.NewTheme()
	var roots []*fish.TreeNode
	for len(roots)*101 < 100_000 {
		r := &fish.TreeNode{Label: fmt.Sprintf("Folder %d", len(roots))}
		r.Open = true
		for j := 0; j < 100; j++ {
			r.Children = append(r.Children, &fish.TreeNode{Label: fmt.Sprintf("File %d", j)})
		}
		roots = append(roots, r)
	}
	var t fish.Tree
	w := func(gtx layout.Context) layout.Dimensions {
		return fish.TreeView(th, &t, roots...).Layout(gtx)
	}
	f := newFrames(1200, 900)
	for i := 0; i < 5; i++ {
		f.frame(w)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f.frame(w)
	}
}

// BenchmarkDataTableGrowing adds a row to a sorted table of 100,000 rows
// every frame, as a live log does. The new row is put in place without
// sorting every row again.
func BenchmarkDataTableGrowing(b *testing.B) {
	th := fish.NewTheme()
	names := make([]string, 100_000)
	for i := range names {
		names[i] = fmt.Sprintf("Person %d", i*7919%len(names))
	}
	cols := []fish.TableColumn{{Title: "Name", Sortable: true}}
	var t fish.Table
	t.SortColumn, t.Selected = 0, -1
	cell := func(gtx layout.Context, row, col int) layout.Dimensions {
		return fish.TableText(th, names[row], text.Start)(gtx)
	}
	w := func(gtx layout.Context) layout.Dimensions {
		s := fish.DataTable(th, &t, cols, len(names), cell)
		s.Less = func(a, b, col int) bool { return names[a] < names[b] }
		return s.Layout(gtx)
	}
	f := newFrames(1200, 900)
	for i := 0; i < 5; i++ {
		f.frame(w)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		names = append(names, fmt.Sprintf("Person %d", i))
		f.frame(w)
	}
}
