// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"math"
	"testing"
	"time"

	"github.com/Poseidoncode/fish/fish"
)

func TestNumTicks(t *testing.T) {
	for _, c := range []struct {
		lo, hi float64
		n      int
		want   []float64
	}{
		{0, 100, 5, []float64{0, 20, 40, 60, 80, 100}},
		{0, 1, 4, []float64{0, 0.2, 0.4, 0.6, 0.8, 1}},
		{-3, 7, 5, []float64{-2, 0, 2, 4, 6}},
		{0.1, 0.35, 5, []float64{0.1, 0.15, 0.2, 0.25, 0.3, 0.35}},
	} {
		got, _ := numTicks(nil, c.lo, c.hi, c.n)
		if len(got) != len(c.want) {
			t.Errorf("numTicks(%v, %v, %d) = %v, want %v", c.lo, c.hi, c.n, got, c.want)
			continue
		}
		for i := range got {
			if math.Abs(got[i]-c.want[i]) > 1e-12 {
				t.Errorf("numTicks(%v, %v, %d) = %v, want %v", c.lo, c.hi, c.n, got, c.want)
				break
			}
		}
	}
}

func TestAppendNum(t *testing.T) {
	for _, c := range []struct {
		v, step, ref float64
		want         string
	}{
		{20, 20, 100, "20"},
		{0.25, 0.05, 0.4, "0.25"},
		{1.5e6, 5e5, 2e6, "1.5M"},
		{3e9, 1e9, 3e9, "3G"},
		{250000, 50000, 250000, "250k"},
		{50000, 50000, 250000, "50k"},
		{-4, 2, 6, "-4"},
		{80000, 20000, 85000, "80,000"},
		{81672, 200, 85000, "81,672"},
		{-12345.5, 0.5, 20000, "-12,345.5"},
		{9999, 1, 9999, "9999"},
	} {
		if got := string(appendNum(nil, c.v, c.step, c.ref, fish.NumberFormat{})); got != c.want {
			t.Errorf("appendNum(%v, %v) = %q, want %q", c.v, c.step, got, c.want)
		}
	}
}

// TestAppendNumLocales writes the same numbers with the marks of each
// built-in language.
func TestAppendNumLocales(t *testing.T) {
	for _, c := range []struct {
		v, step, ref float64
		en, zh, de   string
	}{
		{0.25, 0.05, 0.4, "0.25", "0.25", "0,25"},
		{81672, 200, 85000, "81,672", "81,672", "81.672"},
		{-12345.5, 0.5, 20000, "-12,345.5", "-12,345.5", "-12.345,5"},
		{1.5e6, 5e5, 2e6, "1.5M", "1.5M", "1,5M"},
		{9999, 1, 9999, "9999", "9999", "9999"},
		{120, 20, 120, "120", "120", "120"},
	} {
		for _, l := range []struct {
			s    fish.Strings
			want string
		}{{fish.EnglishStrings, c.en}, {fish.ChineseStrings, c.zh}, {fish.GermanStrings, c.de}} {
			if got := string(appendNum(nil, c.v, c.step, c.ref, l.s.Numbers)); got != l.want {
				t.Errorf("appendNum(%v) with %q marks = %q, want %q", c.v, string(l.s.Numbers.Decimal), got, l.want)
			}
		}
	}
}

// TestAppendTimeLocales checks the day and month labels of a time axis in
// each built-in language.
func TestAppendTimeLocales(t *testing.T) {
	v := float64(time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC).Unix())
	for _, c := range []struct {
		d          fish.DateLabels
		day, month string
	}{
		{fish.EnglishDates, "Dec 24", "Dec 2026"},
		{fish.ChineseDates, "12 月 24 日", "2026 年 12 月"},
		{fish.GermanDates, "24. Dez.", "Dez. 2026"},
		{fish.DateLabels{}, "Dec 24", "Dec 2026"},
	} {
		if got := string(appendTime(nil, v, 86400, time.UTC, &c.d)); got != c.day {
			t.Errorf("day label %q, want %q", got, c.day)
		}
		if got := string(appendTime(nil, v, 30*86400, time.UTC, &c.d)); got != c.month {
			t.Errorf("month label %q, want %q", got, c.month)
		}
	}
}

func TestTimeTicks(t *testing.T) {
	loc := time.UTC
	lo := float64(time.Date(2026, 12, 24, 10, 7, 0, 0, loc).Unix())
	hi := lo + 3600
	ticks, step := timeTicks(nil, lo, hi, 6, loc)
	if step != 15*60 {
		t.Fatalf("step %v, want 15 minutes", step)
	}
	var labels []string
	for _, v := range ticks {
		labels = append(labels, string(appendTime(nil, v, step, loc, nil)))
	}
	want := []string{"10:15", "10:30", "10:45", "11:00"}
	if len(labels) != len(want) {
		t.Fatalf("labels %v, want %v", labels, want)
	}
	for i := range want {
		if labels[i] != want[i] {
			t.Fatalf("labels %v, want %v", labels, want)
		}
	}
	days, step := timeTicks(nil, lo, lo+10*86400, 5, loc)
	if step != 86400 && step != 7*86400 {
		t.Fatalf("10 days: step %v", step)
	}
	for _, v := range days {
		if tm := time.Unix(int64(v), 0).In(loc); tm.Hour() != 0 || tm.Minute() != 0 {
			t.Errorf("day tick at %v", tm)
		}
	}
}
