// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const i18nSrc = `package ui

import "fmt"

type tr struct{}

func (tr) T(s string) string                                     { return s }
func (tr) Tf(s string, a ...any) string                          { return fmt.Sprintf(s, a...) }
func (tr) C(ctx, s string) string                                { return s }
func (tr) N(s, p string, n int, a ...any) string                 { return p }
func Mark(s string) string                                       { return s }

var pages = []string{Mark("Overview"), Mark("Settings")}

func draw(t tr, n int, name string) {
	// TRANSLATORS: the button that keeps the changes.
	_ = t.T("Save")
	_ = t.T("Save") // used twice
	_ = t.C("door", "Open")
	_ = t.T("Open")
	_ = t.Tf("Hello, %s", name)
	_ = t.N("%d row", "%d rows", n)
	_ = t.T("Long " + "words")
	_ = t.T(name) // a variable: marked elsewhere
	_ = t.T(pages[0])
}
`

func TestI18nWorkflow(t *testing.T) {
	dir := t.TempDir()
	ui := filepath.Join(dir, "internal", "ui")
	os.MkdirAll(ui, 0o755)
	os.WriteFile(filepath.Join(ui, "ui.go"), []byte(i18nSrc), 0o644)
	os.WriteFile(filepath.Join(ui, "ui_test.go"), []byte("package ui\n\nvar _ = Mark(\"only in a test\")\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "fish.json"), []byte(`{"name": "Plant Monitor", "id": "com.example.plant", "version": "0.1.0"}`), 0o644)
	locales := filepath.Join(dir, "locales")
	run := func(args ...string) (string, error) {
		var out, errb bytes.Buffer
		err := runMain(append([]string{"i18n"}, args...), &out, &errb)
		return out.String() + errb.String(), err
	}
	if out, err := run("extract", "-dir", locales, dir); err != nil {
		t.Fatal(err, out)
	}
	pot, _ := os.ReadFile(filepath.Join(locales, "messages.pot"))
	for _, want := range []string{
		"Project-Id-Version: Plant Monitor",
		"#. TRANSLATORS: the button that keeps the changes.\n#: internal/ui/ui.go:17 internal/ui/ui.go:18\nmsgid \"Save\"",
		"msgctxt \"door\"\nmsgid \"Open\"",
		"#, go-format\nmsgid \"Hello, %s\"",
		"msgid \"%d row\"\nmsgid_plural \"%d rows\"\nmsgstr[0] \"\"\nmsgstr[1] \"\"",
		"msgid \"Long words\"",
		"msgid \"Overview\"", "msgid \"Settings\"",
	} {
		if !strings.Contains(string(pot), want) {
			t.Errorf("messages.pot lacks %q:\n%s", want, pot)
		}
	}
	if strings.Contains(string(pot), "only in a test") || strings.Count(string(pot), "msgid \"Open\"") != 2 {
		t.Errorf("messages.pot:\n%s", pot)
	}

	if out, err := run("new", "-dir", locales, "ar"); err != nil || !strings.Contains(out, "6 plural forms") {
		t.Fatal(err, out)
	}
	if _, err := run("new", "-dir", locales, "ar"); err == nil {
		t.Error("new overwrote ar.po")
	}
	ar, _ := os.ReadFile(filepath.Join(locales, "ar.po"))
	if !strings.Contains(string(ar), "Language: ar") || !strings.Contains(string(ar), "msgstr[5] \"\"") {
		t.Fatalf("ar.po:\n%s", ar)
	}
	// A translator translates two messages, one of them wrongly.
	tr := strings.Replace(string(ar), "msgid \"Save\"\nmsgstr \"\"", "msgid \"Save\"\nmsgstr \"حفظ\"", 1)
	tr = strings.Replace(tr, "msgid \"Hello, %s\"\nmsgstr \"\"", "msgid \"Hello, %s\"\nmsgstr \"مرحبًا %d\"", 1)
	os.WriteFile(filepath.Join(locales, "ar.po"), []byte(tr), 0o644)
	out, err := run("check", "-dir", locales)
	if err == nil || !strings.Contains(out, "2 translated") || !strings.Contains(out, "%d for argument 1, the source has %s") {
		t.Errorf("check: %v\n%s", err, out)
	}

	// The program changes: Save goes, Delete comes.
	src := strings.ReplaceAll(i18nSrc, `"Save"`, `"Delete"`)
	os.WriteFile(filepath.Join(ui, "ui.go"), []byte(src), 0o644)
	if out, err := run("update", "-dir", locales, dir); err != nil {
		t.Fatal(err, out)
	}
	ar, _ = os.ReadFile(filepath.Join(locales, "ar.po"))
	if !strings.Contains(string(ar), "#~ msgid \"Save\"\n#~ msgstr \"حفظ\"") || !strings.Contains(string(ar), "msgid \"Delete\"\nmsgstr \"\"") {
		t.Errorf("updated ar.po:\n%s", ar)
	}
	if _, err := run("check", "-dir", locales, "-strict"); err == nil {
		t.Error("check -strict passed with untranslated messages")
	}
}

func TestVerbMismatch(t *testing.T) {
	for _, c := range []struct {
		src, tr string
		plural  bool
		bad     bool
	}{
		{"%d files", "%d Dateien", true, false},
		{"%d file", "eine Datei", true, false},
		{"%d file", "eine Datei", false, true},
		{"%s has %d rows", "%[2]d 行: %[1]s", false, false},
		{"%s has %d rows", "%d 行", false, true},
		{"100%% done", "100%% fertig", false, false},
		{"Save", "%s", false, true},
	} {
		if got := verbMismatch(c.src, c.tr, c.plural) != ""; got != c.bad {
			t.Errorf("verbMismatch(%q, %q) = %v, want %v", c.src, c.tr, got, c.bad)
		}
	}
}

// BenchmarkI18nCheck checks a catalog of 2,000 and 16,000 messages
// against its template. The time should grow with the messages, not
// with their square, as it did when each template message was looked
// up by going through the file.
func BenchmarkI18nCheck(b *testing.B) {
	for _, n := range []int{2_000, 16_000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			dir := b.TempDir()
			var pot, po strings.Builder
			head := "msgid \"\"\nmsgstr \"\"\n\"Content-Type: text/plain; charset=UTF-8\\n\"\n"
			pot.WriteString(head + "\n")
			po.WriteString(head + "\"Language: de\\n\"\n\"Plural-Forms: nplurals=2; plural=(n != 1);\\n\"\n\n")
			for i := range n {
				fmt.Fprintf(&pot, "msgid \"Message %d\"\nmsgstr \"\"\n\n", i)
				fmt.Fprintf(&po, "msgid \"Message %d\"\nmsgstr \"Nachricht %d\"\n\n", i, i)
			}
			os.WriteFile(filepath.Join(dir, "messages.pot"), []byte(pot.String()), 0o644)
			os.WriteFile(filepath.Join(dir, "de.po"), []byte(po.String()), 0o644)
			for b.Loop() {
				var out, errb bytes.Buffer
				if err := runMain([]string{"i18n", "check", "-dir", dir}, &out, &errb); err != nil {
					b.Fatal(err, out.String(), errb.String())
				}
			}
		})
	}
}
