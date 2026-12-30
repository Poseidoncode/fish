// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"os"
	"sort"
	"strings"
)

// Normalize turns a language tag or a POSIX locale into the form this
// package uses: "zh_TW.UTF-8" and "zh-hant" become "zh-TW", "pt_br"
// becomes "pt-BR", "C" and "POSIX" become "en".
func Normalize(tag string) string {
	tag = strings.TrimSpace(tag)
	if i := strings.IndexAny(tag, ".@"); i >= 0 {
		tag = tag[:i]
	}
	tag = strings.ReplaceAll(tag, "_", "-")
	if tag == "" {
		return ""
	}
	if tag == "C" || tag == "POSIX" {
		return "en"
	}
	parts := strings.Split(tag, "-")
	lang := strings.ToLower(parts[0])
	script, region := "", ""
	for _, p := range parts[1:] {
		switch {
		case len(p) == 4:
			script = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		case len(p) == 2 || len(p) == 3 && p[0] >= '0' && p[0] <= '9':
			region = strings.ToUpper(p)
		}
	}
	if lang == "zh" {
		switch {
		case script == "Hant" && region == "":
			region = "TW"
		case script == "Hans" && region == "":
			region = "CN"
		case region == "HK" || region == "MO" || region == "TW":
		case region == "SG" || region == "CN" || region == "MY":
		}
		script = ""
	}
	out := lang
	if script != "" {
		out += "-" + script
	}
	if region != "" {
		out += "-" + region
	}
	return out
}

func baseLang(tag string) string {
	b, _, _ := strings.Cut(tag, "-")
	return b
}

// traditional reports whether a Chinese tag is written in traditional
// characters.
func traditional(tag string) bool {
	return tag == "zh-TW" || tag == "zh-HK" || tag == "zh-MO" || strings.HasPrefix(tag, "zh-Hant")
}

// Match returns the tag in available that best fits the preferred tags,
// tried in order, or "" if none fits. A tag fits exactly, by its
// language alone (de-AT finds de), or by another region of the same
// language (pt finds pt-BR); Chinese keeps traditional and simplified
// apart.
func Match(available []string, preferred ...string) string {
	norm := make([]string, len(available))
	for i, a := range available {
		norm[i] = Normalize(a)
	}
	for _, p := range preferred {
		p = Normalize(p)
		if p == "" {
			continue
		}
		for i, a := range norm {
			if a == p {
				return available[i]
			}
		}
		base := baseLang(p)
		if base == "zh" {
			for i, a := range norm {
				if baseLang(a) == "zh" && (a == "zh" || traditional(a) == traditional(p)) {
					return available[i]
				}
			}
			continue
		}
		for i, a := range norm {
			if a == base {
				return available[i]
			}
		}
		for i, a := range norm {
			if baseLang(a) == base {
				return available[i]
			}
		}
	}
	return ""
}

// EnvLanguages returns the languages the environment asks for, from
// LANGUAGE, LC_ALL, LC_MESSAGES and LANG, in that order. On Windows and
// macOS these are usually unset; the fishapp module's Languages reads the
// system's setting there.
func EnvLanguages() []string {
	var out []string
	add := func(t string) {
		t = Normalize(t)
		if t == "" {
			return
		}
		for _, o := range out {
			if o == t {
				return
			}
		}
		out = append(out, t)
	}
	for _, l := range strings.Split(os.Getenv("LANGUAGE"), ":") {
		add(l)
	}
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if s := os.Getenv(v); s != "" {
			add(s)
			break
		}
	}
	return out
}

// RTL reports whether a language is written from right to left.
func RTL(tag string) bool {
	switch baseLang(Normalize(tag)) {
	case "ar", "he", "fa", "ur", "ps", "sd", "ug", "yi", "dv", "ckb":
		return true
	}
	return false
}

// languageNames are the names of languages in their own language, for
// a language menu.
var languageNames = map[string]string{
	"ar": "العربية", "bg": "Български", "bn": "বাংলা", "ca": "Català",
	"cs": "Čeština", "da": "Dansk", "de": "Deutsch", "el": "Ελληνικά",
	"en": "English", "es": "Español", "et": "Eesti", "fa": "فارسی",
	"fi": "Suomi", "fil": "Filipino", "fr": "Français", "he": "עברית",
	"hi": "हिन्दी", "hr": "Hrvatski", "hu": "Magyar", "id": "Bahasa Indonesia",
	"it": "Italiano", "ja": "日本語", "ko": "한국어", "lt": "Lietuvių",
	"lv": "Latviešu", "ms": "Bahasa Melayu", "nb": "Norsk bokmål", "nl": "Nederlands",
	"pl": "Polski", "pt": "Português", "pt-BR": "Português (Brasil)",
	"pt-PT": "Português (Portugal)", "ro": "Română", "ru": "Русский",
	"sk": "Slovenčina", "sl": "Slovenščina", "sr": "Српски", "sv": "Svenska",
	"th": "ไทย", "tr": "Türkçe", "uk": "Українська", "ur": "اردو",
	"vi": "Tiếng Việt", "zh": "中文", "zh-CN": "简体中文", "zh-TW": "繁體中文",
	"zh-HK": "繁體中文（香港）",
}

// LanguageName returns a language's name in that language, such as
// "日本語" for "ja", or the tag itself if it is not known. A PO file's
// "X-Language-Name" header overrides it for loaded languages.
func LanguageName(tag string) string {
	t := Normalize(tag)
	if n, ok := languageNames[t]; ok {
		return n
	}
	if n, ok := languageNames[baseLang(t)]; ok && !strings.HasPrefix(t, "zh") {
		return n + " (" + strings.TrimPrefix(t, baseLang(t)+"-") + ")"
	}
	return tag
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
