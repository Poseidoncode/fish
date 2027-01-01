// SPDX-License-Identifier: Apache-2.0

package po

import (
	_ "embed"
	"strconv"
	"strings"
)

// pluralforms.txt is written by the i18n package's tests from CLDR's
// rules (go test ./i18n -run CLICopy -update).
//
//go:embed pluralforms.txt
var pluralTable string

// PluralForms returns the Plural-Forms header for a language tag and its
// number of forms. Languages missing from the table have one form.
func PluralForms(lang string) (header string, nplurals int) {
	lang = strings.ReplaceAll(lang, "_", "-")
	base, _, _ := strings.Cut(lang, "-")
	found := ""
	for _, line := range strings.Split(pluralTable, "\n") {
		// A checkout on Windows may have given the table \r\n.
		tag, h, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "\t")
		if !ok {
			continue
		}
		if strings.EqualFold(tag, lang) {
			found = h
			break
		}
		if strings.EqualFold(tag, base) && found == "" {
			found = h
		}
	}
	if found == "" {
		found = "nplurals=1; plural=0;"
	}
	n := 1
	if i := strings.Index(found, "nplurals="); i >= 0 {
		rest := found[i+len("nplurals="):]
		if j := strings.IndexByte(rest, ';'); j > 0 {
			n, _ = strconv.Atoi(rest[:j])
		}
	}
	return found, n
}
