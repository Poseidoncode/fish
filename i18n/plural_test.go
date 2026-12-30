// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"strings"
	"testing"
)

func TestCLDRPlural(t *testing.T) {
	cases := []struct {
		lang string
		want map[int]string
	}{
		{"en", map[int]string{0: "other", 1: "one", 2: "other", 11: "other"}},
		{"ja", map[int]string{0: "other", 1: "other", 2: "other"}},
		{"zh-TW", map[int]string{1: "other"}},
		{"fr", map[int]string{0: "one", 1: "one", 2: "other"}},
		{"pt-BR", map[int]string{0: "one", 1: "one", 2: "other"}},
		{"pt-PT", map[int]string{0: "other", 1: "one"}},
		{"ar", map[int]string{0: "zero", 1: "one", 2: "two", 3: "few", 10: "few", 11: "many", 99: "many", 100: "other", 102: "other", 103: "few", 111: "many"}},
		{"ru", map[int]string{1: "one", 2: "few", 5: "many", 11: "many", 12: "many", 21: "one", 22: "few", 111: "many"}},
		{"pl", map[int]string{1: "one", 2: "few", 5: "many", 12: "many", 21: "many", 22: "few"}},
		{"cs", map[int]string{1: "one", 3: "few", 5: "other"}},
		{"he", map[int]string{1: "one", 2: "two", 3: "other", 20: "other"}},
		{"cy", map[int]string{0: "zero", 1: "one", 2: "two", 3: "few", 6: "many", 7: "other"}},
		{"lv", map[int]string{0: "zero", 1: "one", 11: "zero", 21: "one", 2: "other"}},
		{"ro", map[int]string{0: "few", 1: "one", 2: "few", 19: "few", 20: "other", 101: "few"}},
		{"sl", map[int]string{1: "one", 2: "two", 3: "few", 5: "other", 101: "one"}},
	}
	for _, c := range cases {
		r := CLDRPlural(c.lang)
		for n, want := range c.want {
			if got := r.Categories[r.Form(n)]; got != want {
				t.Errorf("%s: %d is %q, want %q", c.lang, n, got, want)
			}
		}
	}
}

// TestPluralFormsMatchCLDR checks that the Plural-Forms header written
// for each language picks the same forms as the CLDR rule.
func TestPluralFormsMatchCLDR(t *testing.T) {
	for lang := range cldrRules {
		r := CLDRPlural(lang)
		h, err := ParsePluralForms(r.PluralForms())
		if err != nil {
			t.Fatalf("%s: %v: %s", lang, err, r.PluralForms())
		}
		if h.Forms != r.Forms {
			t.Errorf("%s: %d forms, header says %d", lang, r.Forms, h.Forms)
		}
		for n := 0; n <= 2000; n++ {
			if h.Form(n) != r.Form(n) {
				t.Errorf("%s: %d: header gives %d, CLDR %d (%s)", lang, n, h.Form(n), r.Form(n), r.PluralForms())
				break
			}
		}
	}
	if got := CLDRPlural("en").PluralForms(); got != "nplurals=2; plural=(n != 1);" {
		t.Errorf("en: %s", got)
	}
	if got := CLDRPlural("ja").PluralForms(); got != "nplurals=1; plural=0;" {
		t.Errorf("ja: %s", got)
	}
	if got := CLDRPlural("fr").PluralForms(); got != "nplurals=2; plural=(n > 1);" {
		t.Errorf("fr: %s", got)
	}
}

func TestBuiltinPluralFormsAreCLDR(t *testing.T) {
	for _, lang := range []string{"ja", "ar"} {
		c := builtinCatalog(lang)
		if got, want := c.File().Header("Plural-Forms"), CLDRPlural(lang).PluralForms(); got != want {
			t.Errorf("%s.po: %s, want %s", lang, got, want)
		}
	}
}

// TestGettextHeaders reads Plural-Forms headers as other tools write
// them.
func TestGettextHeaders(t *testing.T) {
	cases := map[string]map[int]int{
		"nplurals=2; plural=n != 1;": {0: 1, 1: 0, 2: 1},
		"nplurals=3; plural=(n%10==1 && n%100!=11 ? 0 : n%10>=2 && n%10<=4 && (n%100<10 || n%100>=20) ? 1 : 2);": {1: 0, 2: 1, 5: 2, 12: 2, 22: 1},
		"nplurals=6; plural=n==0 ? 0 : n==1 ? 1 : n==2 ? 2 : n%100>=3 && n%100<=10 ? 3 : n%100>=11 ? 4 : 5;":     {0: 0, 1: 1, 2: 2, 5: 3, 50: 4, 100: 5},
		"nplurals=4; plural=(n%100==1 ? 0 : n%100==2 ? 1 : n%100==3 || n%100==4 ? 2 : 3);":                       {1: 0, 102: 1, 4: 2, 5: 3},
		"nplurals=2; plural=!(n == 1);":                           {1: 0, 7: 1},
		"nplurals=3; plural=(n==1) ? 0 : (n>=2 && n<=4) ? 1 : 2;": {1: 0, 3: 1, 9: 2},
		"nplurals=1; plural=0":                                    {5: 0},
	}
	for h, want := range cases {
		r, err := ParsePluralForms(h)
		if err != nil {
			t.Errorf("%s: %v", h, err)
			continue
		}
		for n, f := range want {
			if r.Form(n) != f {
				t.Errorf("%s: %d gives %d, want %d", h, n, r.Form(n), f)
			}
		}
	}
	for _, bad := range []string{"plural=n;", "nplurals=2; plural=n !;", "nplurals=2; plural=(n;", "nplurals=0; plural=0;", "nplurals=2; plural=" + strings.Repeat("(", 500) + "n" + strings.Repeat(")", 500) + ";"} {
		if _, err := ParsePluralForms(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
	// A form out of range picks the last one.
	r, _ := ParsePluralForms("nplurals=2; plural=n;")
	if r.Form(7) != 1 {
		t.Error("out of range form")
	}
}

func FuzzPluralForms(f *testing.F) {
	f.Add("nplurals=3; plural=(n%10==1 && n%100!=11 ? 0 : n%10>=2 && n%10<=4 && (n%100<10 || n%100>=20) ? 1 : 2);", 21)
	f.Fuzz(func(t *testing.T, h string, n int) {
		r, err := ParsePluralForms(h)
		if err != nil {
			return
		}
		if f := r.Form(n); f < 0 || f >= r.Forms {
			t.Fatalf("form %d of %d", f, r.Forms)
		}
	})
}
