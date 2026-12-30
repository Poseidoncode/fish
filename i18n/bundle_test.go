// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"sync"
	"testing"
	"testing/fstest"
)

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"zh_TW.UTF-8": "zh-TW", "zh-Hant": "zh-TW", "zh-hans": "zh-CN", "zh-Hant-HK": "zh-HK",
		"pt_br": "pt-BR", "en_US.UTF-8@euro": "en-US", "C": "en", "sr-Latn-RS": "sr-Latn-RS",
		"es-419": "es-419", " DE ": "de", "": "",
	} {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMatch(t *testing.T) {
	avail := []string{"en", "de", "pt-BR", "zh-TW", "zh-CN", "ar"}
	for _, c := range []struct {
		prefs []string
		want  string
	}{
		{[]string{"de-AT"}, "de"},
		{[]string{"pt"}, "pt-BR"},
		{[]string{"pt-PT"}, "pt-BR"},
		{[]string{"zh-HK"}, "zh-TW"},
		{[]string{"zh-SG"}, "zh-CN"},
		{[]string{"zh_TW.UTF-8"}, "zh-TW"},
		{[]string{"fr", "ar-EG"}, "ar"},
		{[]string{"fr"}, ""},
	} {
		if got := Match(avail, c.prefs...); got != c.want {
			t.Errorf("Match(%v) = %q, want %q", c.prefs, got, c.want)
		}
	}
	if Match([]string{"zh-TW"}, "zh-CN") != "" {
		t.Error("simplified matched traditional")
	}
}

const jaPO = `msgid ""
msgstr ""
"Language: ja\n"
"X-Language-Name: 日本語 (テスト)\n"

msgid "Save"
msgstr "保存"

msgctxt "door"
msgid "Open"
msgstr "開ける"

msgid "Open"
msgstr "開く"

msgid "%d file"
msgid_plural "%d files"
msgstr[0] "%d 個のファイル"

msgid "%[2]s has %[1]d rows"
msgstr "%[2]s は %[1]d 行"
`

func TestBundle(t *testing.T) {
	b := NewBundle("en")
	err := b.LoadFS(fstest.MapFS{
		"locales/ja.po":    {Data: []byte(jaPO)},
		"locales/notes.md": {Data: []byte("not a catalog")},
		"locales/ar.po":    {Data: []byte("msgid \"\"\nmsgstr \"\"\n\nmsgid \"Save\"\nmsgstr \"حفظ\"\n\nmsgid \"%d file\"\nmsgid_plural \"%d files\"\nmsgstr[0] \"لا ملفات\"\nmsgstr[1] \"ملف واحد\"\nmsgstr[2] \"ملفان\"\nmsgstr[3] \"%d ملفات\"\nmsgstr[4] \"%d ملفًا\"\nmsgstr[5] \"%d ملف\"\n")},
	}, "locales")
	if err != nil {
		t.Fatal(err)
	}
	if got := b.Languages(); len(got) != 3 || got[0] != "en" {
		t.Fatalf("languages %v", got)
	}
	if b.Name("ja") != "日本語 (テスト)" || b.Name("ar") != "العربية" {
		t.Errorf("names %q %q", b.Name("ja"), b.Name("ar"))
	}
	// The source language.
	if b.T("Save") != "Save" || b.N("%d file", "%d files", 1) != "1 file" || b.N("%d file", "%d files", 2) != "2 files" {
		t.Error("source language")
	}
	var changes []string
	b.OnChange(func(l string) { changes = append(changes, l) })
	if got := b.SetLanguage("ja-JP"); got != "ja" {
		t.Fatalf("SetLanguage = %q", got)
	}
	if b.T("Save") != "保存" || b.T("Open") != "開く" || b.C("door", "Open") != "開ける" || b.T("Missing") != "Missing" {
		t.Error("ja lookups")
	}
	if got := b.N("%d file", "%d files", 3); got != "3 個のファイル" {
		t.Errorf("ja N = %q", got)
	}
	if got := b.Tf("%[2]s has %[1]d rows", 5, "Orders"); got != "Orders は 5 行" {
		t.Errorf("Tf = %q", got)
	}
	if b.RTL() {
		t.Error("ja is not RTL")
	}
	b.SetLanguage("ar")
	if !b.RTL() || b.T("Save") != "حفظ" {
		t.Error("ar")
	}
	for n, want := range map[int]string{0: "لا ملفات", 1: "ملف واحد", 2: "ملفان", 3: "3 ملفات", 11: "11 ملفًا", 100: "100 ملف"} {
		if got := b.N("%d file", "%d files", n); got != want {
			t.Errorf("ar N(%d) = %q, want %q", n, got, want)
		}
	}
	b.SetLanguage("ar")
	b.SetLanguage("fr")
	if b.Language() != "en" || b.T("Save") != "Save" {
		t.Error("unknown language should use the source")
	}
	if len(changes) != 3 || changes[0] != "ja" || changes[1] != "ar" || changes[2] != "en" {
		t.Errorf("changes %v", changes)
	}
	if err := b.LoadDir("does-not-exist"); err != nil {
		t.Error(err)
	}
	if err := b.LoadFS(fstest.MapFS{"x/bad.po": {Data: []byte("msgid \"a")}}, "x"); err == nil {
		t.Error("bad file loaded")
	}
}

// TestBundleRace switches languages while other goroutines translate;
// run with -race.
func TestBundleRace(t *testing.T) {
	b := NewBundle("en")
	c, _ := ParseCatalog([]byte(jaPO), "")
	b.Add(c)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 2000; j++ {
				s := b.T("Save")
				if s != "Save" && s != "保存" {
					t.Errorf("T = %q", s)
					return
				}
				b.N("%d file", "%d files", j)
			}
		}()
	}
	for j := 0; j < 200; j++ {
		b.SetLanguage([]string{"ja", "en"}[j%2])
	}
	wg.Wait()
}

func TestCountVerbs(t *testing.T) {
	for s, want := range map[string]int{
		"plain": 0, "%d files": 1, "100%% done": 0, "%s: %d of %d": 3, "%[2]s %[1]d": 2, "%*d": 2, "%-8.2f%%": 1,
	} {
		if got := countVerbs(s); got != want {
			t.Errorf("countVerbs(%q) = %d, want %d", s, got, want)
		}
	}
	if got := sprintf("one file", []any{1}); got != "one file" {
		t.Errorf("sprintf = %q", got)
	}
}

func TestAllocs(t *testing.T) {
	b := NewBundle("en")
	c, _ := ParseCatalog([]byte(jaPO), "")
	b.Add(c)
	b.SetLanguage("ja")
	if n := testing.AllocsPerRun(100, func() { _ = b.T("Save"); _ = b.C("door", "Open") }); n > 1 {
		t.Errorf("T allocates %v times", n)
	}
}

func TestFill(t *testing.T) {
	type words struct {
		Normal, Fault string
		Other         string
		n             string
		Count         int
	}
	b := NewBundle("en")
	c, _ := ParseCatalog([]byte("msgid \"\"\nmsgstr \"Language: ja\\n\"\n\nmsgctxt \"fish controls\"\nmsgid \"Fault\"\nmsgstr \"異常\"\n"), "")
	b.Add(c)
	b.SetLanguage("ja")
	w := words{Normal: "Normal", Fault: "Fault", Other: "Other", n: "Normal"}
	b.Fill(&w, ControlsContext)
	// The program's word comes first, then Fish's built-in one.
	if w.Fault != "異常" || w.Normal != "正常" || w.Other != "Other" || w.n != "Normal" {
		t.Errorf("Fill = %+v", w)
	}
}
