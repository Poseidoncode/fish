// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"bytes"
	"flag"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/fish/fish"
)

var update = flag.Bool("update", false, "rewrite locales/fish.pot")

// TestFishTemplate keeps locales/fish.pot in step with fish.Strings.
func TestFishTemplate(t *testing.T) {
	var b bytes.Buffer
	FishTemplate().WriteTo(&b)
	if *update {
		if err := os.WriteFile("locales/fish.pot", b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.ReadFile("locales/fish.pot")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(old, b.Bytes()) {
		t.Fatal("locales/fish.pot is out of date; run go test ./i18n -run FishTemplate -update")
	}
}

// TestBuiltinCatalogsComplete checks that every built-in language
// translates every word of fish.pot.
func TestBuiltinCatalogsComplete(t *testing.T) {
	tmpl := FishTemplate()
	for _, lang := range FishLanguages() {
		c := builtinCatalog(lang)
		if c == nil {
			continue // a language with a built-in fish.Strings
		}
		for _, m := range tmpl.Messages {
			if c.lookup(m.Context, m.ID) == nil && m.Context != FishNumberContext {
				t.Errorf("%s: %q (%s) is not translated", lang, m.ID, m.Context)
			}
		}
	}
}

func TestFishStrings(t *testing.T) {
	ja := FishStringsFor("ja-JP")
	if ja.Done != "完了" || ja.Dates.Weekdays[1] != "月" {
		t.Errorf("ja: %q %q", ja.Done, ja.Dates.Weekdays)
	}
	day := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	if got := ja.Dates.Day(day); got != "2026年12月28日" {
		t.Errorf("ja day = %q", got)
	}
	ar := FishStringsFor("ar")
	if ar.Close != "إغلاق" || ar.Dates.Month(day) != "ديسمبر 2026" {
		t.Errorf("ar: %q %q", ar.Close, ar.Dates.Month(day))
	}
	if de := FishStringsFor("de-AT"); de.Done != fish.GermanStrings.Done || de.Numbers.Decimal != ',' {
		t.Errorf("de-AT = %q %q", de.Done, de.Numbers.Decimal)
	}
	if zh := FishStringsFor("zh-Hant-HK"); zh.Done != fish.ChineseStrings.Done {
		t.Errorf("zh-HK = %q", zh.Done)
	}
	if en := FishStringsFor("xx"); en.Done != "Done" {
		t.Errorf("unknown = %q", en.Done)
	}
	// A program's own catalog comes first.
	c, err := ParseCatalog([]byte(`msgid ""
msgstr "Language: ja\n"

msgctxt "fish"
msgid "Done"
msgstr "OK"
`), "")
	if err != nil {
		t.Fatal(err)
	}
	b := NewBundle("en")
	b.Add(c)
	b.SetLanguage("ja")
	if s := b.FishStrings(); s.Done != "OK" || s.Close != "閉じる" {
		t.Errorf("program catalog: %q %q", s.Done, s.Close)
	}
	if !strings.Contains(b.FishStrings().TooShort, "%d") {
		t.Error("TooShort lost its count")
	}
}
