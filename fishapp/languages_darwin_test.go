// SPDX-License-Identifier: Apache-2.0

package fishapp

import "testing"

func TestParseAppleLanguages(t *testing.T) {
	got := parseAppleLanguages("(\n    \"zh-Hant-TW\",\n    \"en-US\"\n)\n")
	if len(got) != 2 || got[0] != "zh-Hant-TW" || got[1] != "en-US" {
		t.Errorf("got %v", got)
	}
}
