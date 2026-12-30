// SPDX-License-Identifier: Apache-2.0

package po

import (
	"bytes"
	"os"
	"testing"
)

// The same file as the i18n package's testdata/roundtrip.po; that
// package's tests keep the code here the same as its own.
func TestRoundTrip(t *testing.T) {
	data, err := os.ReadFile("testdata/roundtrip.po")
	if err != nil {
		t.Fatal(err)
	}
	f, err := ParsePO(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	f.WriteTo(&b)
	if b.String() != string(data) {
		t.Errorf("written file differs:\n%s", b.String())
	}
}

func TestPluralForms(t *testing.T) {
	for lang, want := range map[string]int{"ja": 1, "en": 2, "de-AT": 2, "ar": 6, "ru": 3, "pt_BR": 2, "xx": 1} {
		if _, n := PluralForms(lang); n != want {
			t.Errorf("%s: %d forms, want %d", lang, n, want)
		}
	}
	if h, _ := PluralForms("fr"); h != "nplurals=2; plural=(n > 1);" {
		t.Errorf("fr: %s", h)
	}
}
