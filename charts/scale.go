// SPDX-License-Identifier: Apache-2.0

package charts

import (
	"math"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/Poseidoncode/fish/fish"
)

// niceStep returns a step of 1, 2 or 5 times a power of ten that splits
// span into about n parts.
func niceStep(span float64, n int) float64 {
	if !(span > 0) || n < 1 {
		return 1
	}
	raw := span / float64(n)
	p := math.Pow(10, math.Floor(math.Log10(raw)))
	switch f := raw / p; {
	case f < 1.5:
		return p
	case f < 3:
		return 2 * p
	case f < 7:
		return 5 * p
	}
	return 10 * p
}

// numTicks appends to dst the multiples of a nice step within [lo, hi].
func numTicks(dst []float64, lo, hi float64, n int) ([]float64, float64) {
	dst = dst[:0]
	step := niceStep(hi-lo, n)
	start := math.Ceil(lo/step) * step
	for v := start; v <= hi+step*1e-9 && len(dst) < 64; v += step {
		// Avoid -0 and accumulated error such as 0.30000000000000004.
		r := math.Round(v/step) * step
		if r == 0 {
			r = 0
		}
		dst = append(dst, r)
	}
	return dst, step
}

// appendNum formats v for an axis whose ticks are step apart and whose
// largest absolute value is ref, so every label of an axis uses the same
// suffix. nf gives the decimal and group marks.
func appendNum(b []byte, v, step, ref float64, nf fish.NumberFormat) []byte {
	var tmp [40]byte
	var suffix byte
	switch ref = math.Abs(ref); {
	case ref >= 1e9:
		v, step, suffix = v/1e9, step/1e9, 'G'
	case ref >= 1e6:
		v, step, suffix = v/1e6, step/1e6, 'M'
	case ref >= 1e5:
		v, step, suffix = v/1e3, step/1e3, 'k'
	}
	num := strconv.AppendFloat(tmp[:0], v, 'f', decimals(step), 64)
	b = localize(b, num, suffix == 0, nf)
	if suffix != 0 {
		b = append(b, suffix)
	}
	return b
}

// localize appends the number that num holds, such as -12345.5 as
// strconv writes it, to b with the marks of nf. With grouping, numbers of
// 10,000 and more get group marks; smaller numbers are left as they are.
func localize(b, num []byte, grouping bool, nf fish.NumberFormat) []byte {
	dec, grp := nf.Marks()
	start := 0
	if len(num) > 0 && num[0] == '-' {
		b = append(b, '-')
		start = 1
	}
	end := start
	for end < len(num) && num[end] >= '0' && num[end] <= '9' {
		end++
	}
	digits := end - start
	for i := start; i < end; i++ {
		if grouping && digits >= 5 && i > start && (end-i)%3 == 0 {
			b = utf8.AppendRune(b, grp)
		}
		b = append(b, num[i])
	}
	for _, ch := range num[end:] {
		if ch == '.' {
			b = utf8.AppendRune(b, dec)
		} else {
			b = append(b, ch)
		}
	}
	return b
}

// decimals returns the digits after the point that step needs.
func decimals(step float64) int {
	if step >= 1 || step <= 0 {
		return 0
	}
	return min(9, int(math.Ceil(-math.Log10(step)-1e-9)))
}

// timeSteps are the steps of a time axis, in seconds.
var timeSteps = []float64{
	1, 5, 15, 30,
	60, 5 * 60, 15 * 60, 30 * 60,
	3600, 3 * 3600, 6 * 3600, 12 * 3600,
	86400, 7 * 86400, 30 * 86400, 365 * 86400,
}

// timeTicks appends to dst tick positions, in Unix seconds, within
// [lo, hi], about n of them, aligned to whole units in loc.
func timeTicks(dst []float64, lo, hi float64, n int, loc *time.Location) ([]float64, float64) {
	dst = dst[:0]
	raw := (hi - lo) / float64(max(1, n))
	step := timeSteps[len(timeSteps)-1]
	for _, s := range timeSteps {
		if s >= raw {
			step = s
			break
		}
	}
	if !(hi > lo) {
		return dst, step
	}
	t := time.Unix(int64(math.Floor(lo)), 0).In(loc)
	switch {
	case step >= 365*86400:
		t = time.Date(t.Year(), 1, 1, 0, 0, 0, 0, loc)
	case step >= 30*86400:
		t = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc)
	case step >= 86400:
		t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	default:
		_, off := t.Zone()
		sec := (t.Unix() + int64(off)) / int64(step) * int64(step)
		t = time.Unix(sec-int64(off), 0).In(loc)
	}
	for len(dst) < 64 {
		v := float64(t.Unix())
		if v > hi {
			break
		}
		if v >= lo {
			dst = append(dst, v)
		}
		switch {
		case step >= 365*86400:
			t = t.AddDate(1, 0, 0)
		case step >= 30*86400:
			t = t.AddDate(0, 1, 0)
		case step >= 7*86400:
			t = t.AddDate(0, 0, 7)
		case step >= 86400:
			t = t.AddDate(0, 0, 1)
		default:
			t = t.Add(time.Duration(step) * time.Second)
		}
	}
	return dst, step
}

// appendTime formats a time tick for an axis whose ticks are step seconds
// apart, with the month and day formats of d where it has them.
func appendTime(b []byte, v, step float64, loc *time.Location, d *fish.DateLabels) []byte {
	t := time.Unix(int64(math.Round(v)), 0).In(loc)
	switch {
	case step >= 365*86400:
		return t.AppendFormat(b, "2006")
	case step >= 30*86400:
		if d != nil && d.ShortMonth != nil {
			return append(b, d.ShortMonth(t)...)
		}
		return t.AppendFormat(b, "Jan 2006")
	case step >= 86400:
		if d != nil && d.MonthDay != nil {
			return append(b, d.MonthDay(t)...)
		}
		return t.AppendFormat(b, "Jan 2")
	case step >= 60:
		return t.AppendFormat(b, "15:04")
	}
	return t.AppendFormat(b, "15:04:05")
}
