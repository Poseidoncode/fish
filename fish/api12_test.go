// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"reflect"
	"testing"
	"time"
)

// TestBuiltInStringsComplete keeps every built-in language complete: a
// new field of Strings needs a value in each.
func TestBuiltInStringsComplete(t *testing.T) {
	for name, s := range map[string]Strings{"English": EnglishStrings, "Chinese": ChineseStrings, "German": GermanStrings} {
		v := reflect.ValueOf(s)
		for i := 0; i < v.NumField(); i++ {
			if f := v.Field(i); f.Kind() == reflect.String && f.String() == "" {
				t.Errorf("%sStrings.%s is empty", name, v.Type().Field(i).Name)
			}
		}
		d := s.Dates
		if d.Month == nil || d.Day == nil || d.MonthDay == nil || d.ShortMonth == nil {
			t.Errorf("%sStrings.Dates lacks a format", name)
		}
		if s.Numbers.Decimal == 0 || s.Numbers.Group == 0 || s.Numbers.Decimal == s.Numbers.Group {
			t.Errorf("%sStrings.Numbers = %q", name, []rune{s.Numbers.Decimal, s.Numbers.Group})
		}
	}
	day := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct{ got, want string }{
		{GermanDates.Month(day), "März 2026"},
		{GermanDates.Day(day), "05.03.2026"},
		{GermanDates.MonthDay(day), "5. März"},
		{GermanDates.ShortMonth(day), "März 2026"},
		{ChineseDates.MonthDay(day), "3 月 5 日"},
		{EnglishDates.ShortMonth(day), "Mar 2026"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func TestNumberFormatDefaults(t *testing.T) {
	if d, g := (NumberFormat{}).Marks(); d != '.' || g != ',' {
		t.Errorf("zero NumberFormat marks %q %q, want . and ,", d, g)
	}
	if d, g := GermanStrings.Numbers.Marks(); d != ',' || g != '.' {
		t.Errorf("German marks %q %q", d, g)
	}
}

// TestNumberFormatRedraws makes a change of number format a new look, so
// cached drawings that show numbers draw again.
func TestNumberFormatRedraws(t *testing.T) {
	th := NewTheme()
	a := th.styleVersion()
	th.Strings.Numbers = GermanStrings.Numbers
	b := th.styleVersion()
	th.Strings.Dates.MonthDay = GermanDates.MonthDay
	c := th.styleVersion()
	if a == b || b == c {
		t.Errorf("style versions %d, %d, %d: changing number or date formats kept the look", a, b, c)
	}
}

func TestThemeTone(t *testing.T) {
	th := NewTheme()
	s := &th.Scheme
	for _, c := range []struct {
		i    Intent
		want Tone
	}{{Info, s.Primary}, {Positive, s.Success}, {Caution, s.Warning}, {Critical, s.Danger}} {
		if got := th.Tone(c.i); got != c.want {
			t.Errorf("Tone(%d) = %v, want %v", c.i, got, c.want)
		}
	}
}
