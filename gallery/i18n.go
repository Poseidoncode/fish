// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"embed"
	"sync"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/i18n"
)

// The gallery's translations: "fish i18n update" in this folder keeps
// locales/messages.pot and the PO files in step with the code.
//
//go:embed locales/*.po
var locales embed.FS

var (
	bundleOnce sync.Once
	catalogs   []*i18n.Catalog
)

// newBundle returns a bundle with the gallery's languages.
func newBundle() *i18n.Bundle {
	bundleOnce.Do(func() {
		probe := i18n.NewBundle("en")
		if err := probe.LoadFS(locales, "locales"); err != nil {
			panic("gallery: " + err.Error())
		}
		for _, l := range probe.Languages()[1:] {
			c, _ := i18n.ParseCatalog(mustRead("locales/"+l+".po"), l)
			catalogs = append(catalogs, c)
		}
	})
	b := i18n.NewBundle("en")
	for _, c := range catalogs {
		b.Add(c)
	}
	return b
}

func mustRead(name string) []byte {
	data, err := locales.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}

// T translates the gallery's words into its language.
func (a *App) T(s string) string { return a.tr.T(s) }

// Ts translates a list, keeping the result until the language changes
// so frames don't allocate.
func (a *App) Ts(list []string) []string {
	if len(list) == 0 {
		return list
	}
	a.checkLang()
	if out, ok := a.tsCache[&list[0]]; ok && len(out) == len(list) {
		return out
	}
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = a.tr.T(s)
	}
	a.tsCache[&list[0]] = out
	return out
}

// Languages returns the gallery's languages as tags, such as "ja".
func (a *App) Languages() []string { return a.tr.Languages() }

// Language returns the language in use.
func (a *App) Language() string { return a.tr.Language() }

// SetLanguage switches the gallery and Fish's own words to the language
// that best fits lang, lays out right to left for Arabic, and returns
// the language now in use.
func (a *App) SetLanguage(lang string) string {
	got := a.tr.SetLanguage(lang)
	th := a.Theme
	th.Strings = a.tr.FishStrings()
	th.RTL = a.tr.RTL()
	a.refreshRules()
	for i, l := range a.tr.Languages() {
		if l == got {
			a.more.lang.Selected = i
		}
	}
	return got
}

// T translates the theme editor's words.
func (e *themeEditor) T(s string) string {
	if e.tr == nil {
		return s
	}
	return e.tr.T(s)
}

// languageLabels names the languages for the language control: in their
// own script when a font for it is loaded, else in English.
func (a *App) languageLabels() []string {
	langs := a.tr.Languages()
	if len(a.langLabels) == len(langs) && a.langLabelsCJK == a.CJK && a.langLabelsArabic == a.Arabic {
		return a.langLabels
	}
	english := map[string]string{"en": "English", "ar": "Arabic", "de": "Deutsch", "ja": "Japanese", "zh-TW": "Chinese"}
	out := make([]string, len(langs))
	for i, l := range langs {
		out[i] = a.tr.Name(l)
		cjk := l == "ja" || l == "zh-TW" || l == "zh-CN" || l == "ko"
		if (cjk && !a.CJK) || (i18n.RTL(l) && !a.Arabic) {
			if n, ok := english[l]; ok {
				out[i] = n
			} else {
				out[i] = l
			}
		}
	}
	a.langLabels, a.langLabelsCJK, a.langLabelsArabic = out, a.CJK, a.Arabic
	return out
}

// menuT translates the labels of menu items, keeping the result until
// the language changes.
func (a *App) menuT(items []fish.MenuItem) []fish.MenuItem {
	a.checkLang()
	if out, ok := a.menuCache[&items[0]]; ok {
		return out
	}
	out := append([]fish.MenuItem(nil), items...)
	for i := range out {
		out[i].Label = a.tr.T(out[i].Label)
	}
	a.menuCache[&items[0]] = out
	return out
}

// fabT translates the labels of a FAB menu's items.
func (a *App) fabT(items []fish.FabMenuItem) []fish.FabMenuItem {
	a.checkLang()
	if out, ok := a.fabCache[&items[0]]; ok {
		return out
	}
	out := append([]fish.FabMenuItem(nil), items...)
	for i := range out {
		out[i].Label = a.tr.T(out[i].Label)
	}
	a.fabCache[&items[0]] = out
	return out
}

// checkLang empties the caches of translated lists when the language
// changed.
func (a *App) checkLang() {
	if a.tsLang != a.tr.Language() || a.tsCache == nil {
		a.tsCache, a.tsLang = map[*string][]string{}, a.tr.Language()
		a.menuCache = map[*fish.MenuItem][]fish.MenuItem{}
		a.fabCache = map[*fish.FabMenuItem][]fish.FabMenuItem{}
	}
}

// Tf translates format and formats it.
func (a *App) Tf(format string, args ...any) string { return a.tr.Tf(format, args...) }
