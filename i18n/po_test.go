// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestPORoundTrip(t *testing.T) {
	data, err := os.ReadFile("testdata/roundtrip.po")
	if err != nil {
		t.Fatal(err)
	}
	f, err := ParsePO(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	f.WriteTo(&b)
	if b.String() != string(data) {
		t.Errorf("written file differs:\n%s", b.String())
	}
	if f.Header("language") != "ru" || len(f.Messages) != 7 {
		t.Fatalf("header %q, %d messages", f.Header("Language"), len(f.Messages))
	}
	save := f.Lookup("", "Save")
	if save.Str[0] != "Сохранить" || len(save.References) != 2 || save.Extracted[0] != "TRANSLATORS: the button that saves the form." {
		t.Errorf("Save = %+v", save)
	}
	if f.Lookup("door", "Open") == nil || f.Lookup("", "Open") != nil {
		t.Error("context lost")
	}
	if m := f.Lookup("", "Line one\nline \"two\"\t\\ end\n"); m == nil || m.Str[0] != "Строка один\nстрока «два»\t\\ конец\n" {
		t.Errorf("escapes: %+v", m)
	}
	if !f.Lookup("", "Quit").Fuzzy() || f.Lookup("", "Quit").Translated() {
		t.Error("fuzzy message counts as translated")
	}
	if !f.Messages[6].Obsolete || f.Lookup("", "Old") != nil {
		t.Error("obsolete message")
	}
	c, err := NewCatalog(f, "")
	if err != nil {
		t.Fatal(err)
	}
	b2 := NewBundle("en")
	b2.Add(c)
	b2.SetLanguage("ru")
	for n, want := range map[int]string{1: "1 файл", 3: "3 файла", 5: "5 файлов", 11: "11 файлов", 21: "21 файл", 104: "104 файла"} {
		if got := b2.N("%d file", "%d files", n); got != want {
			t.Errorf("N(%d) = %q, want %q", n, got, want)
		}
	}
	if b2.T("Quit") != "Quit" || b2.T("Untranslated") != "Untranslated" {
		t.Error("fuzzy or empty translation used")
	}
}

func TestPOErrors(t *testing.T) {
	for _, s := range []string{
		"msgid \"a\"\nmsgstr \"b",
		"msgid \"a\"\nmsgstr[x] \"b\"",
		"\"stray\"",
		"msgid \"a\\q\"\nmsgstr \"\"",
		"msgfoo \"a\"",
		"msgctxt \"c\"\nmsgid \"\"\nmsgstr \"x\"",
	} {
		if _, err := ParsePO(strings.NewReader(s)); err == nil {
			t.Errorf("%q parsed", s)
		}
	}
}

func TestMerge(t *testing.T) {
	po, _ := ParsePO(strings.NewReader(`msgid ""
msgstr "Language: de\n"

#: old.go:1
msgid "Save"
msgstr "Speichern"

msgid "Gone"
msgstr "Weg"

msgid "Empty"
msgstr ""

msgid "file"
msgstr "Datei"
`))
	pot, _ := ParsePO(strings.NewReader(`msgid ""
msgstr ""

#: new.go:3
msgid "Save"
msgstr ""

#. a new one
msgid "Open"
msgstr ""

msgid "file"
msgid_plural "files"
msgstr[0] ""
msgstr[1] ""
`))
	out := Merge(po, pot, 2)
	var b bytes.Buffer
	out.WriteTo(&b)
	want := `msgid ""
msgstr "Language: de\n"

#: new.go:3
msgid "Save"
msgstr "Speichern"

#. a new one
msgid "Open"
msgstr ""

#, fuzzy
msgid "file"
msgid_plural "files"
msgstr[0] "Datei"
msgstr[1] ""

#~ msgid "Gone"
#~ msgstr "Weg"
`
	if b.String() != want {
		t.Errorf("merged:\n%s\nwant:\n%s", b.String(), want)
	}
}

func FuzzParsePO(f *testing.F) {
	data, _ := os.ReadFile("testdata/roundtrip.po")
	f.Add(string(data))
	f.Add("msgid \"a\"\nmsgstr \"b\"\n")
	f.Fuzz(func(t *testing.T, s string) {
		p, err := ParsePO(strings.NewReader(s))
		if err != nil {
			return
		}
		var b bytes.Buffer
		p.WriteTo(&b)
		q, err := ParsePO(&b)
		if err != nil {
			t.Fatalf("written file does not parse: %v\n%s", err, b.String())
		}
		if len(q.Messages) != len(p.Messages) {
			t.Fatalf("%d messages became %d", len(p.Messages), len(q.Messages))
		}
		for i := range p.Messages {
			a, b := p.Messages[i], q.Messages[i]
			// An untranslated message may come back with empty forms.
			if a.ID != b.ID || a.Context != b.Context || a.Plural != b.Plural || strings.Trim(strings.Join(a.Str, "\x00"), "\x00") != strings.Trim(strings.Join(b.Str, "\x00"), "\x00") {
				t.Fatalf("message %d changed: %+v -> %+v", i, a, b)
			}
		}
	})
}

// TestCLICopy keeps the fish command's copy of the PO code and plural
// table (cmd/fish/internal/po, a module that doesn't import this one)
// the same as this package's.
func TestCLICopy(t *testing.T) {
	cli, err := os.ReadFile("../cmd/fish/internal/po/po.go")
	if os.IsNotExist(err) {
		t.Skip("not in a Fish checkout")
	}
	src, _ := os.ReadFile("po.go")
	if strings.Replace(string(src), "package i18n\n", "package po\n", 1) != string(cli) {
		t.Error("cmd/fish/internal/po/po.go differs from po.go; copy it again")
	}
	var b strings.Builder
	for _, l := range sortedKeys(cldrRules) {
		b.WriteString(l + "\t" + CLDRPlural(l).PluralForms() + "\n")
	}
	if *update {
		os.WriteFile("../cmd/fish/internal/po/pluralforms.txt", []byte(b.String()), 0o644)
	}
	a, _ := os.ReadFile("testdata/roundtrip.po")
	b2, _ := os.ReadFile("../cmd/fish/internal/po/testdata/roundtrip.po")
	if !bytes.Equal(a, b2) {
		t.Error("cmd/fish/internal/po/testdata/roundtrip.po differs from testdata/roundtrip.po")
	}
	table, _ := os.ReadFile("../cmd/fish/internal/po/pluralforms.txt")
	if string(table) != b.String() {
		t.Error("cmd/fish/internal/po/pluralforms.txt is out of date; run go test ./i18n -run CLICopy -update")
	}
}
