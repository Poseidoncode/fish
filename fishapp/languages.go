// SPDX-License-Identifier: Apache-2.0

package fishapp

import "strings"

// Languages returns the languages the user prefers, most preferred first,
// as tags such as "zh-TW" or "de-AT": from LANGUAGE, LC_ALL, LC_MESSAGES
// and LANG when they are set, and otherwise from the system's settings
// (the display languages on Windows, AppleLanguages on macOS). Pass them
// to i18n.Bundle.SetLanguage.
func Languages() []string {
	if l := envLanguages(); len(l) > 0 {
		return l
	}
	return systemLanguages()
}

func envLanguages() []string {
	var out []string
	for _, l := range strings.Split(getenv("LANGUAGE"), ":") {
		out = addLang(out, l)
	}
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if s := getenv(v); s != "" {
			out = addLang(out, s)
			break
		}
	}
	return out
}

// addLang appends a POSIX locale or tag as a tag, once.
func addLang(list []string, s string) []string {
	if i := strings.IndexAny(s, ".@"); i >= 0 {
		s = s[:i]
	}
	s = strings.ReplaceAll(strings.TrimSpace(s), "_", "-")
	if s == "" || s == "C" || s == "POSIX" {
		return list
	}
	for _, l := range list {
		if l == s {
			return list
		}
	}
	return append(list, s)
}
