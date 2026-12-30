// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"os"
	"os/exec"
	"strings"
)

var getenv = os.Getenv

// systemLanguages reads AppleLanguages, the order set in System
// Settings → General → Language & Region.
func systemLanguages() []string {
	out, err := exec.Command("defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		return nil
	}
	return parseAppleLanguages(string(out))
}

func parseAppleLanguages(s string) []string {
	var langs []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.Trim(strings.TrimSpace(line), `",()`)
		if line != "" {
			langs = addLang(langs, line)
		}
	}
	return langs
}
