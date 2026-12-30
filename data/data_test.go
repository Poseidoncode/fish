// SPDX-License-Identifier: Apache-2.0

package data

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"
)

func testFrame(n int) *Frame {
	f := NewFrame(
		Col("ID", Int),
		Col("Name", String),
		Col("Category", String),
		Col("Value", Float).Format(Fixed(2)),
		Col("At", Time).Format(TimeLayout("2006-01-02 15:04", nil)),
	)
	r := rand.New(rand.NewPCG(1, 2))
	cats := []string{"Hardware", "Tools", "Garden", "Electrical", "Paint"}
	ids := make([]int64, n)
	names := make([]string, n)
	cs := make([]string, n)
	vals := make([]float64, n)
	ats := make([]time.Time, n)
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for i := range n {
		ids[i] = int64(i)
		names[i] = fmt.Sprintf("item %d", r.IntN(n))
		cs[i] = cats[r.IntN(len(cats))]
		vals[i] = math.Round(r.Float64()*10000) / 100
		ats[i] = t0.Add(time.Duration(i) * time.Second)
	}
	f.AppendColumns(ids, names, cs, vals, ats)
	return f
}

func wait(t *testing.T, v *View) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := v.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	v.Sync()
}

func TestFrameTextAndFormats(t *testing.T) {
	f := NewFrame(Col("N", Int), Col("X", Float).Format(Fixed(2)), Col("S", String), Col("T", Time))
	f.Append(1234567, 1234.5, "héllo", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	f.Append(int64(-5), math.NaN(), "", time.Unix(0, 0))
	s := f.Snapshot()
	for _, c := range []struct {
		row, col int
		want     string
	}{
		{0, 0, "1,234,567"}, {0, 1, "1,234.50"}, {0, 2, "héllo"}, {0, 3, "2026-01-02 03:04:05"},
		{1, 0, "-5"}, {1, 1, ""}, {1, 2, ""},
	} {
		if got := s.Text(c.row, c.col); got != c.want {
			t.Errorf("Text(%d, %d) = %q, want %q", c.row, c.col, got, c.want)
		}
	}
	if f.Len() != 2 || s.Len() != 2 {
		t.Errorf("Len = %d, snapshot %d", f.Len(), s.Len())
	}
}

func TestAppendPanicsOnWrongType(t *testing.T) {
	f := NewFrame(Col("N", Int))
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	f.Append("x")
}

func TestSortFilterGroup(t *testing.T) {
	f := testFrame(200_000)
	v := NewView(f)
	v.SetSort(3, true)
	wait(t, v)
	if v.Len() != f.Len() {
		t.Fatalf("Len = %d", v.Len())
	}
	s := f.Snapshot()
	prev := math.Inf(1)
	for i := range v.Len() {
		x := s.Float(v.FrameRow(i), 3)
		if x > prev {
			t.Fatalf("row %d: %v after %v", i, x, prev)
		}
		prev = x
	}
	v.SetFilter(Contains("tools", 2))
	wait(t, v)
	for i := range v.Len() {
		if s.Str(v.FrameRow(i), 2) != "Tools" {
			t.Fatalf("row %d is %s", i, s.Str(v.FrameRow(i), 2))
		}
	}
	if v.Count() < 30000 || v.Count() > 50000 {
		t.Errorf("%d tools of 200,000", v.Count())
	}
	v.SetFilter(nil)
	v.SetGroup(2, Agg{Sum, 3}, Agg{Max, 3})
	wait(t, v)
	gs := v.Groups()
	if len(gs) != 5 || v.Len() != 5 {
		t.Fatalf("%d groups, %d rows shown", len(gs), v.Len())
	}
	names := []string{}
	total := 0
	for _, g := range gs {
		names = append(names, g.Text)
		total += g.Count
	}
	if !slices.IsSorted(names) || total != f.Len() {
		t.Errorf("groups %v, %d rows", names, total)
	}
	v.Toggle(1) // open the second group
	if v.Len() != 5+gs[1].Count {
		t.Fatalf("after opening %s: %d rows", gs[1].Text, v.Len())
	}
	if r := v.Row(1); r.Kind != GroupRow || r.Group != gs[1] {
		t.Fatalf("row 1 = %+v", r)
	}
	prev = math.Inf(1)
	for i := 2; i < 2+gs[1].Count; i++ {
		fr := v.FrameRow(i)
		if s.Str(fr, 2) != gs[1].Text || s.Float(fr, 3) > prev {
			t.Fatalf("row %d of the open group: %s %v", i, s.Str(fr, 2), s.Float(fr, 3))
		}
		prev = s.Float(fr, 3)
	}
	if r := v.Row(2 + gs[1].Count); r.Kind != GroupRow || r.Group != gs[2] {
		t.Fatalf("the row after the open group = %+v", r)
	}
	if h := v.GroupHeader(gs[0]); h == "" {
		t.Error("empty header")
	} else {
		t.Log(h)
	}
}

func TestAppendWhileSorted(t *testing.T) {
	f := testFrame(10_000)
	v := NewView(f)
	changes := make(chan struct{}, 100)
	v.OnChange = func() {
		select {
		case changes <- struct{}{}:
		default:
		}
	}
	v.SetSort(3, false)
	wait(t, v)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 500 {
			f.Append(int64(10_000+i), "new", "Tools", float64(i%100), time.Unix(int64(i), 0))
		}
	}()
	wg.Wait()
	deadline := time.Now().Add(5 * time.Second)
	for v.Sync(); v.Len() != 10_500 && time.Now().Before(deadline); v.Sync() {
		time.Sleep(10 * time.Millisecond)
	}
	if v.Len() != 10_500 {
		t.Fatalf("Len = %d after appending 500", v.Len())
	}
	s := f.Snapshot()
	for i := 1; i < v.Len(); i++ {
		if s.Float(v.FrameRow(i), 3) < s.Float(v.FrameRow(i-1), 3) {
			t.Fatalf("not sorted at %d", i)
		}
	}
}

func TestIdentityFollowsAppends(t *testing.T) {
	f := testFrame(10)
	v := NewView(f)
	v.Sync()
	f.Append(int64(99), "x", "Paint", 1.0, time.Unix(0, 0))
	v.Sync()
	if v.Len() != 11 || v.FrameRow(10) != 10 {
		t.Fatalf("Len %d", v.Len())
	}
}

func TestNaNSortsLast(t *testing.T) {
	f := NewFrame(Col("X", Float))
	f.AppendColumns([]float64{3, math.NaN(), 1, 2, math.NaN()})
	v := NewView(f)
	for _, desc := range []bool{false, true} {
		v.SetSort(0, desc)
		wait(t, v)
		var got []string
		for i := range v.Len() {
			got = append(got, string(v.AppendText(nil, i, 0)))
		}
		want := "1 2 3  "
		if desc {
			want = "3 2 1  "
		}
		if s := fmt.Sprint(got); s != "["+want+"]" {
			t.Errorf("desc=%v: %v", desc, got)
		}
	}
}

func TestContainsFold(t *testing.T) {
	for _, c := range []struct {
		hay, needle string
		want        bool
	}{{"Cordless DRILL", "drill", true}, {"abc", "", true}, {"ab", "abc", false}, {"xAbC", "abc", true}} {
		if got := containsFoldASCII(c.hay, c.needle); got != c.want {
			t.Errorf("containsFold(%q, %q) = %v", c.hay, c.needle, got)
		}
	}
}

func TestStringDictionaryToPlain(t *testing.T) {
	f := NewFrame(Col("S", String))
	for i := range 1000 {
		f.Append(fmt.Sprintf("v%05d", (i*7919)%1000))
	}
	before := f.Snapshot()
	if before.strs[0].codes == nil {
		t.Fatal("a column of 1000 values isn't a dictionary")
	}
	vals := make([]string, dictLimit+10)
	for i := range vals {
		vals[i] = fmt.Sprintf("u%06d", len(vals)-i)
	}
	f.AppendColumns(vals)
	after := f.Snapshot()
	if after.strs[0].codes != nil {
		t.Fatal("still a dictionary after more distinct values than the limit")
	}
	for i := range 1000 {
		if before.Str(i, 0) != after.Str(i, 0) {
			t.Fatalf("row %d changed: %q, %q", i, before.Str(i, 0), after.Str(i, 0))
		}
	}
	v := NewView(f)
	v.SetSort(0, false)
	wait(t, v)
	for i := 1; i < v.Len(); i++ {
		if after.Str(v.FrameRow(i), 0) < after.Str(v.FrameRow(i-1), 0) {
			t.Fatalf("not sorted at %d", i)
		}
	}
}

// TestGallopMatchesMerge checks that placing a few rows by binary search
// gives what a merge gives, equal rows of the first list first.
func TestGallopMatchesMerge(t *testing.T) {
	less := func(x, y int32) int { return int(x/3) - int(y/3) }
	for _, na := range []int{0, 1, 5, 100, 1000} {
		for _, nb := range []int{0, 1, 3, 10} {
			a := make([]int32, na)
			for i := range a {
				a[i] = int32(i * 2)
			}
			b := make([]int32, nb)
			for i := range b {
				b[i] = int32(i*7 + 1)
			}
			want := make([]int32, na+nb)
			got := make([]int32, na+nb)
			mergeInto(want, a, b, less)
			gallopInto(got, a, b, less)
			if !slices.Equal(got, want) {
				t.Fatalf("%d and %d rows: %v, want %v", na, nb, got, want)
			}
		}
	}
}
