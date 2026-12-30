// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"os"

	"golang.org/x/sys/windows"
)

var getenv = os.Getenv

func systemLanguages() []string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range langs {
		out = addLang(out, l)
	}
	return out
}
