// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image/color"

	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/unit"
)

// A Tweak changes theme tokens, such as colors, corner radii or text
// sizes, for the content of Theme.Override. Any func(*Theme) is a Tweak,
// so a program can write its own:
//
//	square := func(t *fish.Theme) { t.Radius = fish.Radii{} }
type Tweak func(th *Theme)

// Override lays out w with the theme's tokens changed by tweaks, then puts
// them back. Tweaks apply in order, and DarkMode and AccentTweak rebuild
// the whole color scheme, so put them before tweaks that change single
// colors. Wrap one component to restyle just that component, as a class
// name does in CSS:
//
//	th.Override(gtx, fish.Button(th, &del, "Delete").Layout, fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(0))
//
// or wrap a whole section to give it its own look, as CSS variables set on
// a container do:
//
//	th.Override(gtx, sidebar, fish.DarkMode(true), fish.Dense())
//
// Focus, animations and other widget state stay shared with the rest of
// the window, and Boundary caches notice the changed tokens. Make tweaks
// once, outside the frame, to keep frames free of allocations.
func (th *Theme) Override(gtx layout.Context, w layout.Widget, tweaks ...Tweak) layout.Dimensions {
	saved := th.tokens()
	defer th.restore(&saved)
	for _, t := range tweaks {
		t(th)
	}
	return w(gtx)
}

// themeTokens are the theme fields a Tweak may change.
type themeTokens struct {
	scheme    Scheme
	accent    Accent
	face      font.Typeface
	typ       [numRoles]TextSpec
	radius    Radii
	motion    Motion
	finger    unit.Dp
	hc        bool
	strings   Strings
	density   Density
	crispText bool
}

func (th *Theme) tokens() themeTokens {
	return themeTokens{
		scheme: th.Scheme, accent: th.Accent, face: th.Face, typ: th.Type,
		radius: th.Radius, motion: th.Motion, finger: th.FingerSize,
		hc: th.HighContrast, strings: th.Strings, density: th.Density,
		crispText: th.CrispText,
	}
}

func (th *Theme) restore(t *themeTokens) {
	th.Scheme, th.Accent, th.Face, th.Type = t.scheme, t.accent, t.face, t.typ
	th.Radius, th.Motion, th.FingerSize = t.radius, t.motion, t.finger
	th.HighContrast, th.Strings, th.Density = t.hc, t.strings, t.density
	th.CrispText = t.crispText
}

// Rounded sets every corner radius to r; Rounded(0) gives square corners.
func Rounded(r unit.Dp) Tweak {
	return func(th *Theme) { th.Radius = Radii{Sm: r, Md: r, Lg: r, XL: r} }
}

// PrimaryColor makes c the primary color: filled buttons, switches,
// sliders, selection and links. Its tints and the text on top of it are
// derived from c, as for the built-in accents.
func PrimaryColor(c color.NRGBA) Tweak {
	return func(th *Theme) { th.Scheme.Primary = toneFor(th.Scheme, c) }
}

// DangerColor makes c the color of destructive actions and errors.
func DangerColor(c color.NRGBA) Tweak {
	return func(th *Theme) { th.Scheme.Danger = toneFor(th.Scheme, c) }
}

// SuccessColor makes c the color of success states.
func SuccessColor(c color.NRGBA) Tweak {
	return func(th *Theme) { th.Scheme.Success = toneFor(th.Scheme, c) }
}

// WarningColor makes c the color of warnings.
func WarningColor(c color.NRGBA) Tweak {
	return func(th *Theme) { th.Scheme.Warning = toneFor(th.Scheme, c) }
}

func toneFor(s Scheme, c color.NRGBA) Tone {
	if s.Dark {
		return darkTone(c, s.Surface)
	}
	return lightTone(c, s.Surface)
}

// AccentTweak switches to another accent, such as Emerald, keeping the
// light or dark scheme.
func AccentTweak(a Accent) Tweak {
	return func(th *Theme) { th.SetAccent(a) }
}

// DarkMode switches to the dark or the light scheme, keeping the accent.
func DarkMode(dark bool) Tweak {
	return func(th *Theme) { th.SetDark(dark) }
}

// Colors edits the color scheme directly, for example the surface or the
// border color.
func Colors(edit func(s *Scheme)) Tweak {
	return func(th *Theme) { edit(&th.Scheme) }
}

// TextScale multiplies every text size by f.
func TextScale(f float32) Tweak {
	return func(th *Theme) {
		for i := range th.Type {
			th.Type[i].Size = unit.Sp(float32(th.Type[i].Size) * f)
		}
	}
}

// Typeface draws text in face; register its fonts with the shaper first,
// for example with WithFallbackFonts.
func Typeface(face font.Typeface) Tweak {
	return func(th *Theme) { th.Face = face }
}

// Dense makes controls compact, for data-heavy areas.
func Dense() Tweak {
	return func(th *Theme) { th.Density = Compact }
}

// ForTouch makes targets big enough for a finger, as on phones; see
// Touch.
func ForTouch() Tweak {
	return func(th *Theme) { th.Density = Touch }
}

// Tweaks combines several tweaks into one, so a look can be named and
// reused:
//
//	var pill = fish.Tweaks(fish.Rounded(999), fish.TextScale(0.9))
func Tweaks(ts ...Tweak) Tweak {
	return func(th *Theme) {
		for _, t := range ts {
			t(th)
		}
	}
}
