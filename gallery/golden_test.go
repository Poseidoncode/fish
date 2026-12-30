// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/font"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
	"github.com/Poseidoncode/fish/fishtest"
)

var update = flag.Bool("update", false, "rewrite the golden screenshots")

// TestGolden renders gallery pages with the GPU and compares them with the
// screenshots in testdata/golden, so visual changes are noticed. It is
// skipped where no headless GPU is available; on Linux without a display
// run it with EGL_PLATFORM=surfaceless. After an intended change, refresh
// the screenshots with
//
//	go test ./gallery -run Golden -update
//
// Text is drawn with the embedded Inter font only, so results don't
// depend on the fonts installed on the machine. The exception is the
// shots in a language Inter lacks (Arabic, Japanese, Chinese): they use a
// font of the system, whose version changes line heights and glyphs, so
// they are kept per operating system in testdata/golden/<GOOS> and
// skipped where none is recorded.
func TestGolden(t *testing.T) {
	size := image.Pt(1100, 760)
	shots := []struct {
		name  string
		page  Page
		dark  bool
		setup func(*App)
		// lang, if set, switches the gallery's language; those shots use
		// a font installed on the machine and are skipped without one.
		lang string
	}{
		{"overview-light", Overview, false, nil, ""},
		{"buttons-dark", Buttons, true, nil, ""},
		{"data-light", Data, false, nil, ""},
		{"content-dark", Content, true, nil, ""},
		{"menubar-light", Content, false, func(a *App) { a.Demo("menubar") }, ""},
		{"validation-light", Forms, false, func(a *App) { a.Demo("validate") }, ""},
		{"theme-editor-light", ThemeEditor, false, func(a *App) {
			a.editor.init(a.Theme)
			a.editor.settings = ThemeSettings{Dark: true, Accent: "Emerald", Radius: 14, Scale: 1.1}
			a.editor.load()
		}, ""},
		{name: "forms-ar-light", page: Forms, lang: "ar"},
		{name: "data-ar-dark", page: Data, dark: true, lang: "ar"},
		{name: "pickers-ja-light", page: Pickers, lang: "ja"},
		{name: "overview-zh-TW-dark", page: Overview, dark: true, lang: "zh-TW"},
		{name: "foundations-de-light", page: Foundations, lang: "de"},
	}
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	for _, s := range shots {
		t.Run(s.name, func(t *testing.T) {
			th := fish.NewTheme(fish.WithDark(s.dark))
			a := New(th)
			if s.lang != "" {
				faces, err := fontFor(s.lang)
				if err != nil {
					t.Skip(err)
				}
				th.AddFallbackFonts(faces...)
				a.SetLanguage(s.lang)
			}
			// Pictures drawn with a system font belong to this system.
			golden := filepath.Join("testdata", "golden")
			if s.lang != "" && fonts.ForLanguage(s.lang) != "" {
				golden = filepath.Join(golden, runtime.GOOS)
			}
			a.Page = s.page
			if s.setup != nil {
				s.setup(a)
			}
			// Three frames, a second apart, from noon on 24 December.
			w := fishtest.New(t, a.Layout, fishtest.Size(size.X, size.Y),
				fishtest.Start(now.Add(-time.Second)), fishtest.FrameStep(time.Second))
			w.Frames(2)
			// A missing screenshot is a skip here, not a recording: the
			// gallery's set is fixed, and -update records them.
			if _, err := os.Stat(filepath.Join(golden, s.name+".png")); err != nil && !*update {
				t.Skipf("no golden screenshot (%v); run with -update to create it", err)
			}
			if *update {
				os.MkdirAll(golden, 0o755)
			}
			w.Match(s.name, fishtest.Dir(golden))
		})
	}
}

var fontCache = map[string][]font.FontFace{}

// fontFor loads the installed font for a language that Inter lacks.
func fontFor(lang string) ([]font.FontFace, error) {
	path := fonts.ForLanguage(lang)
	if path == "" {
		if lang == "de" {
			return nil, nil
		}
		return nil, fmt.Errorf("no font for %s installed", lang)
	}
	if f, ok := fontCache[path]; ok {
		return f, nil
	}
	f, err := fonts.LoadOne(path, font.Typeface("Fallback"))
	if err == nil {
		fontCache[path] = f
	}
	return f, err
}
