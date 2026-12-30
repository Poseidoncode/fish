// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"bytes"
	"testing"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/i18n"
)

func catalogFile(t *testing.T, lang string) *i18n.File {
	f, err := i18n.ParsePO(bytes.NewReader(mustRead("locales/" + lang + ".po")))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestLanguages(t *testing.T) {
	th := fish.NewTheme()
	a := New(th)
	want := []string{"en", "ar", "de", "ja", "zh-TW"}
	got := a.Languages()
	if len(got) != len(want) {
		t.Fatalf("languages %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("languages %v, want %v", got, want)
		}
	}
	cases := []struct{ lang, save, done string }{
		{"ar", "حفظ", "تم"},
		{"de-CH", "Speichern", "Fertig"},
		{"ja", "保存", "完了"},
		{"zh-Hant", "儲存", "完成"},
	}
	for _, c := range cases {
		a.SetLanguage(c.lang)
		if a.T("Save") != c.save || th.Strings.Done != c.done {
			t.Errorf("%s: Save=%q Done=%q", c.lang, a.T("Save"), th.Strings.Done)
		}
		if th.RTL != (c.lang == "ar") {
			t.Errorf("%s: RTL=%v", c.lang, th.RTL)
		}
		// Lists translated for a frame follow the language.
		if a.Ts(modeLabels)[0] != a.T("Light") || a.menuT(menuItems)[0].Label != a.T("Edit") {
			t.Errorf("%s: cached lists did not follow", c.lang)
		}
	}
	if got := a.SetLanguage("en"); got != "en" || a.T("Save") != "Save" || th.RTL {
		t.Error("back to English")
	}
}

// TestTranslationsComplete keeps every language translating every
// message that is meant to change (names and brands are left as they
// are).
func TestTranslationsComplete(t *testing.T) {
	keep := map[string]bool{"Ada Lovelace": true, "Fish UI": true, "Fish": true, "Markdown": true, "$%d – $%d": true, "Wi-Fi": true, "Bluetooth": true, "Fish Mail": true, "中文日期": true}
	for _, l := range newBundle().Languages()[1:] {
		f := catalogFile(t, l)
		for _, m := range f.Messages {
			if !m.Translated() && !keep[m.ID] && !m.Obsolete {
				t.Errorf("%s: %q is not translated", l, m.ID)
			}
		}
	}
}
