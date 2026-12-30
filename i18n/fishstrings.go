// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"embed"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Poseidoncode/fish/fish"
)

// Contexts of the words Fish's own components show. A program's PO file
// may translate them too; its translations come first.
const (
	// FishContext holds the fields of fish.Strings, by their English text.
	FishContext = "fish"
	// FishDateContext holds date patterns: "{month} {year}" for a
	// calendar's title, "{mon} {day}, {year}" for a picked day,
	// "{mon} {day}" and "{mon} {year}" for chart axes. Patterns may use
	// {year}, {month} (full name), {mon} (short name), {m} and {mm}
	// (month number), {day} and {dd}.
	FishDateContext = "fish date"
	// FishMonthContext and FishShortMonthContext hold month names,
	// "January" and "Jan"; FishWeekdayContext holds the short day names
	// "Su" to "Sa".
	FishMonthContext      = "fish month"
	FishShortMonthContext = "fish month short"
	FishWeekdayContext    = "fish weekday"
	// ControlsContext holds the words of the controls package
	// (controls.EnglishWords), for Fill.
	ControlsContext = "fish controls"
	// FishNumberContext translates "." and "," into the language's
	// decimal and group marks.
	FishNumberContext = "fish number"
)

//go:embed locales/*.po
var fishLocales embed.FS

var (
	builtinOnce sync.Once
	builtin     map[string]*Catalog
)

// builtinCatalog returns the catalog of Fish's own words for lang, from
// the files in locales.
func builtinCatalog(lang string) *Catalog {
	builtinOnce.Do(func() {
		builtin = map[string]*Catalog{}
		entries, _ := fishLocales.ReadDir("locales")
		for _, e := range entries {
			data, _ := fishLocales.ReadFile("locales/" + e.Name())
			c, err := ParseCatalog(data, strings.TrimSuffix(e.Name(), ".po"))
			if err != nil {
				panic("i18n: " + e.Name() + ": " + err.Error())
			}
			builtin[c.Lang] = c
		}
	})
	if c := builtin[lang]; c != nil {
		return c
	}
	if m := Match(sortedKeys(builtin), lang); m != "" {
		return builtin[m]
	}
	return nil
}

// FishLanguages returns the languages Fish's own words come in: those
// with a built-in fish.Strings and those in this package's catalogs.
func FishLanguages() []string {
	builtinCatalog("")
	seen := map[string]bool{"en": true, "zh-TW": true, "de": true}
	for l := range builtin {
		seen[l] = true
	}
	return sortedKeys(seen)
}

var months = [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

// FishStrings returns the words for Fish's components in the language in
// use: the program's own translations with the "fish" contexts first,
// then Fish's built-in ones, then English.
func (b *Bundle) FishStrings() fish.Strings {
	return fishStrings(b.Language(), b.cur.Load())
}

// FishStringsFor is FishStrings for any language, without a program's
// catalog.
func FishStringsFor(lang string) fish.Strings {
	return fishStrings(Normalize(lang), nil)
}

func fishStrings(lang string, app *Catalog) fish.Strings {
	s := fish.EnglishStrings
	switch {
	case baseLang(lang) == "de":
		s = fish.GermanStrings
	case lang == "zh-TW" || traditional(lang) || lang == "zh":
		s = fish.ChineseStrings
	}
	cats := []*Catalog{app, builtinCatalog(lang)}
	tr := func(ctx, id string) (string, bool) {
		for _, c := range cats {
			if m := c.lookup(ctx, id); m != nil {
				return m.Str[0], true
			}
		}
		return id, false
	}
	en := reflect.ValueOf(fish.EnglishStrings)
	out := reflect.ValueOf(&s).Elem()
	for i := 0; i < en.NumField(); i++ {
		if en.Field(i).Kind() != reflect.String {
			continue
		}
		if t, ok := tr(FishContext, en.Field(i).String()); ok {
			out.Field(i).SetString(t)
		}
	}
	if d, ok := tr(FishNumberContext, "."); ok {
		s.Numbers.Decimal, _ = utf8.DecodeRuneInString(d)
	}
	if g, ok := tr(FishNumberContext, ","); ok {
		s.Numbers.Group, _ = utf8.DecodeRuneInString(g)
	}
	if _, ok := tr(FishDateContext, "{month} {year}"); ok {
		s.Dates = datesFrom(tr)
	}
	return s
}

func datesFrom(tr func(ctx, id string) (string, bool)) fish.DateLabels {
	var full, short [12]string
	for i, m := range months {
		full[i], _ = tr(FishMonthContext, m)
		short[i], _ = tr(FishShortMonthContext, m[:3])
	}
	var d fish.DateLabels
	for i, w := range fish.EnglishDates.Weekdays {
		d.Weekdays[i], _ = tr(FishWeekdayContext, w)
	}
	pattern := func(id string) func(time.Time) string {
		p, _ := tr(FishDateContext, id)
		return func(t time.Time) string {
			m := int(t.Month())
			r := strings.NewReplacer(
				"{year}", strconv.Itoa(t.Year()),
				"{month}", full[m-1], "{mon}", short[m-1],
				"{mm}", twoDigits(m), "{m}", strconv.Itoa(m),
				"{dd}", twoDigits(t.Day()), "{day}", strconv.Itoa(t.Day()),
			)
			return r.Replace(p)
		}
	}
	d.Month = pattern("{month} {year}")
	d.Day = pattern("{mon} {day}, {year}")
	d.MonthDay = pattern("{mon} {day}")
	d.ShortMonth = pattern("{mon} {year}")
	return d
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// FishTemplate returns a template (POT) of Fish's own words, for
// translating them into a new language.
func FishTemplate() *File {
	f := &File{HeaderComments: []string{"Fish's own words: copy to <lang>.po and translate, or add the", "entries to a program's own PO file."}}
	f.SetHeader("Project-Id-Version", "Fish")
	f.SetHeader("MIME-Version", "1.0")
	f.SetHeader("Content-Type", "text/plain; charset=UTF-8")
	f.SetHeader("Content-Transfer-Encoding", "8bit")
	add := func(ctx, id, comment string) {
		m := &Message{Context: ctx, ID: id, Str: []string{""}}
		if comment != "" {
			m.Extracted = []string{comment}
		}
		if strings.Contains(id, "%") {
			m.Flags = []string{"go-format"}
		}
		f.Messages = append(f.Messages, m)
	}
	en := reflect.ValueOf(fish.EnglishStrings)
	ty := en.Type()
	for i := 0; i < en.NumField(); i++ {
		if en.Field(i).Kind() == reflect.String {
			add(FishContext, en.Field(i).String(), "fish.Strings."+ty.Field(i).Name)
		}
	}
	add(FishNumberContext, ".", "The decimal mark, as in 3.5.")
	add(FishNumberContext, ",", "The mark between groups of digits, as in 12,345.")
	add(FishDateContext, "{month} {year}", "A calendar's title. {month} is the full name, {m} and {mm} the number.")
	add(FishDateContext, "{mon} {day}, {year}", "A picked day. {mon} is the short month name, {dd} the day with two digits.")
	add(FishDateContext, "{mon} {day}", "A day on a chart's time axis.")
	add(FishDateContext, "{mon} {year}", "A month on a chart's time axis.")
	for _, m := range months {
		add(FishMonthContext, m, "")
	}
	for _, m := range months {
		add(FishShortMonthContext, m[:3], "")
	}
	for _, w := range fish.EnglishDates.Weekdays {
		add(FishWeekdayContext, w, "A short day name above a calendar's column, starting with Sunday.")
	}
	return f
}
