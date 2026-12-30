// SPDX-License-Identifier: Apache-2.0

// Package fonts embeds the Inter typeface (SIL Open Font License 1.1, see
// OFL.txt) and exposes it as a Gio font collection.
package fonts

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/font/opentype"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
)

// Typeface is the name under which Inter is registered.
const Typeface font.Typeface = "Inter"

// Mono is the typeface of the embedded monospaced font (Go Mono, BSD
// license), used for code.
const Mono font.Typeface = "Go Mono"

var (
	//go:embed Inter-Regular.otf
	regular []byte
	//go:embed Inter-Medium.otf
	medium []byte
	//go:embed Inter-SemiBold.otf
	semibold []byte
	//go:embed Inter-Bold.otf
	bold []byte
)

var (
	once       sync.Once
	collection []font.FontFace
)

// Collection returns Inter in the Regular, Medium, SemiBold and Bold weights.
// The result is parsed once and shared.
func Collection() []font.FontFace {
	once.Do(func() {
		for _, f := range []struct {
			data   []byte
			weight font.Weight
		}{
			{regular, font.Normal},
			{medium, font.Medium},
			{semibold, font.SemiBold},
			{bold, font.Bold},
		} {
			face, err := opentype.Parse(f.data)
			if err != nil {
				panic(fmt.Errorf("github.com/Poseidoncode/fish/fonts: parse Inter: %w", err))
			}
			collection = append(collection, font.FontFace{
				Font: font.Font{Typeface: Typeface, Weight: f.weight},
				Face: face,
			})
		}
		for _, f := range []struct {
			data   []byte
			weight font.Weight
		}{{gomono.TTF, font.Normal}, {gomonobold.TTF, font.Bold}} {
			face, err := opentype.Parse(f.data)
			if err != nil {
				panic(fmt.Errorf("github.com/Poseidoncode/fish/fonts: parse Go Mono: %w", err))
			}
			collection = append(collection, font.FontFace{
				Font: font.Font{Typeface: Mono, Weight: f.weight},
				Face: face,
			})
		}
	})
	return collection
}

// Load parses an OpenType/TrueType font file (or every font of a .ttc
// collection) from disk, so it can be added to a theme as a fallback, for
// example a CJK font such as Noto Sans TC. Every face is registered under
// typeface. For a fallback font, LoadOne usually needs a third of the
// memory.
func Load(path string, typeface font.Typeface) ([]font.FontFace, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	faces, err := opentype.ParseCollection(data)
	if err != nil {
		return nil, fmt.Errorf("github.com/Poseidoncode/fish/fonts: %s: %w", path, err)
	}
	return withWeights(faces, typeface), nil
}

// LoadOne parses only the first font of a file. CJK fonts are often
// collections of several near-identical fonts (regular, mono, sharp), and
// each parsed font takes tens of megabytes, so a fallback should load just
// one.
func LoadOne(path string, typeface font.Typeface) ([]font.FontFace, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if sub, ok := firstOfCollection(data); ok {
		data = sub
	}
	face, err := opentype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("github.com/Poseidoncode/fish/fonts: %s: %w", path, err)
	}
	return withWeights([]font.FontFace{{Font: face.Font(), Face: face}}, typeface), nil
}

// withWeights renames faces to typeface and registers each font for the
// weights fish uses that the file lacks, so bold labels fall back to the
// nearest real face instead of missing glyphs. Most CJK fonts ship one
// weight.
func withWeights(faces []font.FontFace, typeface font.Typeface) []font.FontFace {
	have := map[font.Weight]bool{}
	for _, f := range faces {
		have[f.Font.Weight] = true
	}
	var out []font.FontFace
	for i, f := range faces {
		f.Font.Typeface = typeface
		out = append(out, f)
		if i > 0 {
			continue
		}
		for _, w := range []font.Weight{font.Normal, font.Medium, font.SemiBold, font.Bold} {
			if !have[w] {
				g := f
				g.Font.Weight = w
				out = append(out, g)
			}
		}
	}
	return out
}

// firstOfCollection copies the first font of a TrueType collection (.ttc)
// into a standalone font file.
func firstOfCollection(data []byte) ([]byte, bool) {
	be := binary.BigEndian
	if len(data) < 16 || string(data[:4]) != "ttcf" || be.Uint32(data[8:]) == 0 {
		return nil, false
	}
	off := int(be.Uint32(data[12:]))
	if off+12 > len(data) {
		return nil, false
	}
	n := int(be.Uint16(data[off+4:]))
	recs := off + 12
	if recs+16*n > len(data) {
		return nil, false
	}
	head := 12 + 16*n
	size := head
	for i := 0; i < n; i++ {
		l := int(be.Uint32(data[recs+16*i+12:]))
		size += (l + 3) &^ 3
	}
	out := make([]byte, head, size)
	copy(out, data[off:off+12])
	for i := 0; i < n; i++ {
		r := data[recs+16*i : recs+16*i+16]
		to, l := int(be.Uint32(r[8:])), int(be.Uint32(r[12:]))
		if to < 0 || l < 0 || to+l > len(data) {
			return nil, false
		}
		dst := out[12+16*i : 12+16*i+16]
		copy(dst, r)
		be.PutUint32(dst[8:], uint32(len(out)))
		out = append(out, data[to:to+l]...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	return out, true
}

// cjkCandidates are common locations of fonts with Chinese, Japanese and
// Korean glyphs on Windows, macOS and Linux. A path with a * is a pattern:
// newer versions of macOS keep PingFang in a folder with a generated name.
var cjkCandidates = []string{
	`C:\Windows\Fonts\msjh.ttc`,
	`C:\Windows\Fonts\msyh.ttc`,
	`C:\Windows\Fonts\YuGothM.ttc`,
	"/System/Library/Fonts/PingFang.ttc",
	"/System/Library/AssetsV2/com_apple_MobileAsset_Font*/*/AssetData/PingFang.ttc",
	"/System/Library/Fonts/STHeiti Medium.ttc",
	"/System/Library/Fonts/Hiragino Sans GB.ttc",
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/google-noto-cjk/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
	"/usr/share/fonts/wenquanyi/wqy-zenhei/wqy-zenhei.ttc",
}

// FindCJK returns the path of a CJK font installed on this computer, or ""
// if none of the usual ones is present. The font is read from the user's
// system and not bundled.
func FindCJK() string {
	return findFont(cjkCandidates)
}

// arabicCandidates are common fonts with Arabic letters. DejaVu Sans
// covers Arabic and comes with most Linux desktops.
var arabicCandidates = []string{
	`C:\Windows\Fonts\segoeui.ttf`,
	`C:\Windows\Fonts\tahoma.ttf`,
	"/System/Library/Fonts/SFArabic.ttf",
	"/System/Library/Fonts/GeezaPro.ttc",
	"/System/Library/Fonts/Supplemental/GeezaPro.ttc",
	"/usr/share/fonts/truetype/noto/NotoSansArabic-Regular.ttf",
	"/usr/share/fonts/opentype/noto/NotoSansArabic-Regular.ttf",
	"/usr/share/fonts/noto/NotoSansArabic-Regular.ttf",
	"/usr/share/fonts/google-noto/NotoSansArabic-Regular.ttf",
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	"/usr/share/fonts/dejavu/DejaVuSans.ttf",
	"/usr/share/fonts/dejavu-sans-fonts/DejaVuSans.ttf",
}

// FindArabic returns the path of an installed font with Arabic letters,
// or "" if none of the usual ones is present. Like FindCJK, it reads the
// user's system and bundles nothing.
func FindArabic() string {
	return findFont(arabicCandidates)
}

// ForLanguage returns the path of an installed font for a language whose
// letters Inter lacks, such as Chinese, Japanese, Korean or Arabic, or ""
// when Inter covers it or no font was found. lang is a tag such as "ja"
// or "ar-EG".
func ForLanguage(lang string) string {
	base, _, _ := strings.Cut(strings.ToLower(strings.ReplaceAll(lang, "_", "-")), "-")
	switch base {
	case "zh", "ja", "ko":
		return FindCJK()
	case "ar", "fa", "ur", "ps", "ckb", "ug", "sd":
		return FindArabic()
	}
	return ""
}

func findFont(candidates []string) string {
	for _, c := range candidates {
		paths := []string{c}
		if strings.Contains(c, "*") {
			paths, _ = filepath.Glob(c)
		}
		for _, p := range paths {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}
