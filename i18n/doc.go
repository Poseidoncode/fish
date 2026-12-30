// SPDX-License-Identifier: Apache-2.0

// Package i18n translates a Fish program's words. Translations live in
// gettext PO files, one per language (ja.po, zh-TW.po, ar.po), so a
// translator can add a language with any PO editor and without changing
// the program. Plural forms follow CLDR's rules for the language, or the
// file's Plural-Forms header when it has one.
//
// A Bundle holds the loaded languages and the current one. Change the
// language while the program runs with SetLanguage; widgets that call T
// show the new words on the next frame:
//
//	//go:embed locales
//	var locales embed.FS
//
//	tr := i18n.NewBundle("en")
//	tr.LoadFS(locales, "locales")
//	tr.SetLanguage(i18n.Preferred(tr.Languages()...)) // the user's language, if loaded
//	th.Strings = tr.FishStrings()                     // Fish's own words
//	th.RTL = tr.RTL()
//	...
//	fish.Button(th, &save, tr.T("Save"))
//	fish.Text(th, fish.Body, tr.N("%d file", "%d files", n))
//
// "fish i18n extract" collects the words passed to T, Tf, N, C and Mark
// into a template (messages.pot), and "fish i18n update" merges it into
// the PO files. See docs/i18n.md.
//
// The package is Experimental (docs/support-policy.md).
package i18n
