// SPDX-License-Identifier: Apache-2.0

package fonts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Poseidoncode/loaves/font"
)

func TestCollection(t *testing.T) {
	seen := map[font.Typeface]int{}
	for _, f := range Collection() {
		seen[f.Font.Typeface]++
	}
	if seen[Typeface] < 4 || seen[Mono] < 2 {
		t.Errorf("faces: %v", seen)
	}
}

func TestFindFont(t *testing.T) {
	dir := t.TempDir()
	want := filepath.Join(dir, "x1", "a.ttc")
	if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(want, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "a.ttc")
	// Folders are not fonts, and patterns match generated names.
	if got := findFont([]string{missing, dir, filepath.Join(dir, "x*", "a.ttc")}); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := findFont([]string{missing}); got != "" {
		t.Errorf("got %q for a missing font", got)
	}
}

func TestLoadOneInstalled(t *testing.T) {
	p := FindCJK()
	if p == "" {
		t.Skip("no CJK font installed")
	}
	faces, err := LoadOne(p, "CJK")
	if err != nil || len(faces) == 0 {
		t.Errorf("%s: %d faces, %v", p, len(faces), err)
	}
}

func TestLoadMissing(t *testing.T) {
	if _, err := LoadOne(filepath.Join(t.TempDir(), "none.ttc"), "CJK"); err == nil {
		t.Error("no error for a missing file")
	}
}

func TestForLanguage(t *testing.T) {
	if ForLanguage("de") != "" || ForLanguage("en-US") != "" {
		t.Error("Inter covers German and English")
	}
	if got := ForLanguage("ja-JP"); got != FindCJK() {
		t.Errorf("ja: %q", got)
	}
	if got := ForLanguage("ar_EG"); got != FindArabic() {
		t.Errorf("ar: %q", got)
	}
}
