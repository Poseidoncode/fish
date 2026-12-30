// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
)

// Catalog holds the translations of one language.
type Catalog struct {
	// Lang is the language's tag, such as "ja" or "zh-TW".
	Lang string
	// Name is the language's own name, for a language menu.
	Name string
	// Plural picks the plural form.
	Plural PluralRule
	msgs   map[string]*Message
	file   *File
}

// NewCatalog makes a catalog from a parsed PO file. lang is used when
// the file has no Language header. The file's Plural-Forms header picks
// plural forms; without one, CLDR's rule for the language does.
func NewCatalog(f *File, lang string) (*Catalog, error) {
	if h := f.Header("Language"); h != "" {
		lang = h
	}
	lang = Normalize(lang)
	if lang == "" {
		return nil, errors.New("i18n: catalog without a language")
	}
	c := &Catalog{Lang: lang, Name: LanguageName(lang), msgs: map[string]*Message{}, file: f}
	if n := f.Header("X-Language-Name"); n != "" {
		c.Name = n
	}
	if pf := f.Header("Plural-Forms"); pf != "" {
		r, err := ParsePluralForms(pf)
		if err != nil {
			return nil, err
		}
		c.Plural = r
	} else {
		c.Plural = CLDRPlural(lang)
	}
	for _, m := range f.Messages {
		if m.Translated() {
			c.msgs[m.Key()] = m
		}
	}
	return c, nil
}

// ParseCatalog parses a PO file's bytes into a catalog.
func ParseCatalog(data []byte, lang string) (*Catalog, error) {
	f, err := ParsePO(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return NewCatalog(f, lang)
}

// File returns the PO file the catalog was made from.
func (c *Catalog) File() *File { return c.file }

func (c *Catalog) lookup(ctx, id string) *Message {
	if c == nil {
		return nil
	}
	return c.msgs[key(ctx, id)]
}

// Bundle holds the catalogs of a program and the language in use. Its
// methods may be called from any goroutine.
type Bundle struct {
	source string
	srcRul PluralRule

	mu        sync.Mutex
	cats      map[string]*Catalog
	listeners []func(lang string)
	cur       atomic.Pointer[Catalog] // nil while the source language is used
	lang      atomic.Pointer[string]
}

// NewBundle returns a bundle for a program written in the source
// language, usually "en". The source language needs no catalog.
func NewBundle(source string) *Bundle {
	source = Normalize(source)
	if source == "" {
		source = "en"
	}
	b := &Bundle{source: source, srcRul: CLDRPlural(source), cats: map[string]*Catalog{}}
	b.lang.Store(&source)
	return b
}

// Add adds or replaces a catalog. A catalog for the language in use
// takes effect at once.
func (b *Bundle) Add(c *Catalog) {
	b.mu.Lock()
	b.cats[c.Lang] = c
	if *b.lang.Load() == c.Lang {
		b.cur.Store(c)
	}
	b.mu.Unlock()
}

// LoadFS adds every .po file in dir of fsys. A file's language comes
// from its Language header, or else from its name: ja.po, zh-TW.po.
func (b *Bundle) LoadFS(fsys fs.FS, dir string) error {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".po") {
			continue
		}
		data, err := fs.ReadFile(fsys, path.Join(dir, e.Name()))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		c, err := ParseCatalog(data, strings.TrimSuffix(e.Name(), ".po"))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", e.Name(), err))
			continue
		}
		b.Add(c)
	}
	return errors.Join(errs...)
}

// LoadDir adds the .po files of a folder on disk, as LoadFS does, so
// translators can add or fix a language next to an installed program.
// A missing folder is not an error.
func (b *Bundle) LoadDir(dir string) error {
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return b.LoadFS(os.DirFS(dir), ".")
}

// Source returns the language the program is written in.
func (b *Bundle) Source() string { return b.source }

// Languages returns the source language and every loaded language.
func (b *Bundle) Languages() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := []string{b.source}
	for _, l := range sortedKeys(b.cats) {
		if l != b.source {
			out = append(out, l)
		}
	}
	return out
}

// Name returns the own name of a language of the bundle.
func (b *Bundle) Name(lang string) string {
	b.mu.Lock()
	c := b.cats[Normalize(lang)]
	b.mu.Unlock()
	if c != nil {
		return c.Name
	}
	return LanguageName(lang)
}

// Language returns the language in use.
func (b *Bundle) Language() string { return *b.lang.Load() }

// SetLanguage switches to the loaded language that best fits the
// preferred tags (see Match), or to the source language if none fits,
// and returns the language now in use. Functions given to OnChange are
// called when the language changes.
func (b *Bundle) SetLanguage(preferred ...string) string {
	b.mu.Lock()
	lang := Match(append(b.languagesLocked(), b.source), preferred...)
	if lang == "" {
		lang = b.source
	}
	changed := *b.lang.Load() != lang
	b.lang.Store(&lang)
	if c := b.cats[lang]; c != nil && lang != b.source {
		b.cur.Store(c)
	} else {
		b.cur.Store(nil)
	}
	ls := append([]func(string){}, b.listeners...)
	b.mu.Unlock()
	if changed {
		for _, f := range ls {
			f(lang)
		}
	}
	return lang
}

func (b *Bundle) languagesLocked() []string {
	return sortedKeys(b.cats)
}

// OnChange registers f to be called, on the goroutine that called
// SetLanguage, after the language changes.
func (b *Bundle) OnChange(f func(lang string)) {
	b.mu.Lock()
	b.listeners = append(b.listeners, f)
	b.mu.Unlock()
}

// RTL reports whether the language in use is written from right to
// left.
func (b *Bundle) RTL() bool { return RTL(b.Language()) }

// T returns the translation of msg, or msg itself when the language in
// use has none.
func (b *Bundle) T(msg string) string {
	if m := b.cur.Load().lookup("", msg); m != nil {
		return m.Str[0]
	}
	return msg
}

// C returns the translation of msg in a context, which tells apart
// equal words with different meanings, such as "Open" for a file and
// "Open" for a door.
func (b *Bundle) C(context, msg string) string {
	if m := b.cur.Load().lookup(context, msg); m != nil {
		return m.Str[0]
	}
	return msg
}

// Tf translates format and formats it with args, as fmt.Sprintf does.
func (b *Bundle) Tf(format string, args ...any) string {
	return sprintf(b.T(format), args)
}

// N translates a message with a count, picking the plural form the
// language uses for n, and formats it with n followed by args:
//
//	tr.N("%d file", "%d files", n)
//	tr.N("%d file in %s", "%d files in %s", n, folder)
//
// A form may leave out the count, as in "one file".
func (b *Bundle) N(singular, plural string, n int, args ...any) string {
	return b.CN("", singular, plural, n, args...)
}

// CN is N with a context.
func (b *Bundle) CN(context, singular, plural string, n int, args ...any) string {
	form := plural
	c := b.cur.Load()
	if m := c.lookup(context, singular); m != nil && m.Plural != "" {
		i := c.Plural.Form(n)
		if i < len(m.Str) {
			form = m.Str[i]
		}
	} else if b.srcRul.Form(n) == 0 {
		form = singular
	}
	return sprintf(form, append([]any{n}, args...))
}

// Mark returns msg unchanged. It marks words for "fish i18n extract"
// that are kept in a variable and translated later with T, such as the
// entries of a table at package level.
func Mark(msg string) string { return msg }

// sprintf formats with only as many arguments as format uses, so a
// translation may drop one, as "one file" drops the count.
func sprintf(format string, args []any) string {
	if len(args) == 0 {
		return format
	}
	n := countVerbs(format)
	if n == 0 {
		return format
	}
	if n < len(args) {
		args = args[:n]
	}
	return fmt.Sprintf(format, args...)
}

// countVerbs returns how many arguments format uses, counting explicit
// indexes such as %[2]s.
func countVerbs(format string) int {
	n, next := 0, 0
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i < len(format) && format[i] == '%' {
			continue
		}
		for i < len(format) && strings.IndexByte("+-# 0123456789.*[]", format[i]) >= 0 {
			if format[i] == '[' {
				j := strings.IndexByte(format[i:], ']')
				if j > 0 {
					var idx int
					fmt.Sscanf(format[i+1:i+j], "%d", &idx)
					next = idx - 1
					i += j
				}
			} else if format[i] == '*' {
				next++
				n = max(n, next)
			}
			i++
		}
		next++
		n = max(n, next)
	}
	return n
}

// Fill translates the string fields of the struct dst points to, in
// place: each field's text is looked up in context, first in the
// program's catalog and then in Fish's built-in ones. It suits structs of
// words such as controls.Words:
//
//	w := controls.EnglishWords
//	tr.Fill(&w, i18n.ControlsContext)
//	alarms.Words = &w
func (b *Bundle) Fill(dst any, context string) {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		panic("i18n: Fill needs a pointer to a struct")
	}
	cats := []*Catalog{b.cur.Load(), builtinCatalog(b.Language())}
	v = v.Elem()
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		if f.Kind() != reflect.String || !f.CanSet() {
			continue
		}
		for _, c := range cats {
			if m := c.lookup(context, f.String()); m != nil {
				f.SetString(m.Str[0])
				break
			}
		}
	}
}
