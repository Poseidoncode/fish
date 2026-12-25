// SPDX-License-Identifier: Apache-2.0

package fish

import "image/color"

// Accent is a brand color, with a variant tuned for each color scheme.
type Accent struct {
	Light color.NRGBA
	Dark  color.NRGBA
}

// Built-in accents.
var (
	Indigo  = Accent{Light: RGB(0x4f46e5), Dark: RGB(0x5b5ef0)}
	Blue    = Accent{Light: RGB(0x2563eb), Dark: RGB(0x2f6fed)}
	Violet  = Accent{Light: RGB(0x7c3aed), Dark: RGB(0x7c4bf0)}
	Emerald = Accent{Light: RGB(0x059669), Dark: RGB(0x10b981)}
	Rose    = Accent{Light: RGB(0xe11d48), Dark: RGB(0xe11d48)}
	Amber   = Accent{Light: RGB(0xd97706), Dark: RGB(0xf59e0b)}
)

// Accents lists the built-in accents in display order.
var Accents = []struct {
	Name   string
	Accent Accent
}{
	{"Indigo", Indigo}, {"Blue", Blue}, {"Violet", Violet},
	{"Emerald", Emerald}, {"Rose", Rose}, {"Amber", Amber},
}

// Tone is a semantic color with the colors that sit on and around it.
type Tone struct {
	// Base is the solid color, for example a filled button.
	Base color.NRGBA
	// On is the content color on top of Base.
	On color.NRGBA
	// Soft is a quiet tinted background, for example a tonal button or a
	// badge.
	Soft color.NRGBA
	// OnSoft is the content color on top of Soft.
	OnSoft color.NRGBA
}

// Scheme holds the color tokens of a theme. Components only read colors
// from here, so a custom Scheme restyles everything.
type Scheme struct {
	Dark bool

	// Background is the window background.
	Background color.NRGBA
	// Surface is the color of cards, fields and sheets.
	Surface color.NRGBA
	// SurfaceRaised is used for popovers, dialogs and menus.
	SurfaceRaised color.NRGBA
	// SurfaceSunken is used for tracks, wells and inactive areas.
	SurfaceSunken color.NRGBA
	// SurfaceHover is the background of hovered rows and ghost controls.
	SurfaceHover color.NRGBA

	Border       color.NRGBA
	BorderStrong color.NRGBA

	Text         color.NRGBA
	TextMuted    color.NRGBA
	TextSubtle   color.NRGBA
	TextDisabled color.NRGBA

	Primary Tone
	Danger  Tone
	Success Tone
	Warning Tone

	// Focus is the color of keyboard focus rings.
	Focus color.NRGBA
	// Scrim dims the content behind dialogs.
	Scrim color.NRGBA
	// Shadow is the darkest color of elevation shadows.
	Shadow color.NRGBA
	// Inverse is used for tooltips and toasts, which contrast with the
	// scheme.
	Inverse   color.NRGBA
	OnInverse color.NRGBA
}

// LightScheme returns a light scheme built around accent.
func LightScheme(accent Accent) Scheme {
	s := Scheme{
		Background:    RGB(0xf6f6f8),
		Surface:       RGB(0xffffff),
		SurfaceRaised: RGB(0xffffff),
		SurfaceSunken: RGB(0xececf0),
		SurfaceHover:  RGB(0xf1f1f4),
		Border:        RGB(0xe3e3e8),
		BorderStrong:  RGB(0xcfcfd6),
		Text:          RGB(0x18181b),
		TextMuted:     RGB(0x4f4f58),
		TextSubtle:    RGB(0x6a6a73),
		TextDisabled:  RGB(0xa8a8b1),
		Scrim:         ARGB(0x660b0b12),
		Shadow:        ARGB(0x2a0f1020),
		Inverse:       RGB(0x1d1d22),
		OnInverse:     RGB(0xf4f4f5),
	}
	s.Primary = lightTone(accent.Light, s.Surface)
	s.Danger = lightTone(RGB(0xdc2626), s.Surface)
	s.Success = lightTone(RGB(0x16a34a), s.Surface)
	s.Warning = lightTone(RGB(0xd97706), s.Surface)
	s.Focus = WithAlpha(accent.Light, 0.55)
	return s
}

// DarkScheme returns a dark scheme built around accent.
func DarkScheme(accent Accent) Scheme {
	s := Scheme{
		Dark:          true,
		Background:    RGB(0x0c0c10),
		Surface:       RGB(0x15151a),
		SurfaceRaised: RGB(0x1d1d24),
		SurfaceSunken: RGB(0x26262e),
		SurfaceHover:  RGB(0x22222a),
		Border:        RGB(0x2a2a33),
		BorderStrong:  RGB(0x3b3b46),
		Text:          RGB(0xf4f4f6),
		TextMuted:     RGB(0xb4b4bd),
		TextSubtle:    RGB(0x8c8c97),
		TextDisabled:  RGB(0x55555f),
		Scrim:         ARGB(0x99000000),
		Shadow:        ARGB(0x80000000),
		Inverse:       RGB(0xf4f4f6),
		OnInverse:     RGB(0x18181b),
	}
	s.Primary = darkTone(accent.Dark, s.Surface)
	s.Danger = darkTone(RGB(0xdc2626), s.Surface)
	s.Success = darkTone(RGB(0x22c55e), s.Surface)
	s.Warning = darkTone(RGB(0xf59e0b), s.Surface)
	s.Focus = WithAlpha(Lighten(accent.Dark, 0.2), 0.6)
	return s
}

func lightTone(base, surface color.NRGBA) Tone {
	return Tone{
		Base:   base,
		On:     OnColor(base),
		Soft:   Mix(surface, base, 0.11),
		OnSoft: ensureContrast(Darken(base, 0.18), Mix(surface, base, 0.11), false),
	}
}

func darkTone(base, surface color.NRGBA) Tone {
	return Tone{
		Base:   base,
		On:     OnColor(base),
		Soft:   Mix(surface, base, 0.2),
		OnSoft: ensureContrast(Lighten(base, 0.38), Mix(surface, base, 0.2), true),
	}
}

// ensureContrast darkens (or lightens) fg until it reaches the WCAG AA
// ratio of 4.5:1 against bg.
func ensureContrast(fg, bg color.NRGBA, lighten bool) color.NRGBA {
	for i := 0; i < 20 && Contrast(fg, bg) < 4.5; i++ {
		if lighten {
			fg = Lighten(fg, 0.08)
		} else {
			fg = Darken(fg, 0.08)
		}
	}
	return fg
}

// HighContrast returns s with maximal text contrast, strong borders and a
// solid focus color, for people with low vision.
func HighContrast(s Scheme) Scheme {
	if s.Dark {
		s.Background, s.Surface, s.SurfaceRaised = RGB(0x000000), RGB(0x000000), RGB(0x0a0a0a)
		s.Text, s.TextMuted, s.TextSubtle = RGB(0xffffff), RGB(0xf0f0f0), RGB(0xdedede)
		s.Border, s.BorderStrong = RGB(0xbdbdbd), RGB(0xffffff)
		s.TextDisabled = RGB(0x9a9a9a)
	} else {
		s.Background, s.Surface, s.SurfaceRaised = RGB(0xffffff), RGB(0xffffff), RGB(0xffffff)
		s.Text, s.TextMuted, s.TextSubtle = RGB(0x000000), RGB(0x111111), RGB(0x2a2a2a)
		s.Border, s.BorderStrong = RGB(0x5a5a5a), RGB(0x000000)
		s.TextDisabled = RGB(0x6b6b6b)
	}
	s.Primary.OnSoft = ensureContrast(s.Primary.OnSoft, s.Primary.Soft, s.Dark)
	s.Focus = s.Primary.Base
	return s
}
