// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image/color"
	"math"
	"testing"
)

func TestColorHelpers(t *testing.T) {
	black, white := RGB(0x000000), RGB(0xffffff)
	if got := Mix(black, white, 0.5); got != RGB(0x808080) {
		t.Errorf("Mix(black, white, 0.5) = %v", got)
	}
	if got := Mix(black, white, 2); got != white {
		t.Errorf("Mix clamps t: got %v", got)
	}
	if got := WithAlpha(white, 0.5).A; got != 128 {
		t.Errorf("WithAlpha(0.5).A = %d", got)
	}
	if got := ARGB(0x80102030); got.A != 0x80 || got.R != 0x10 || got.G != 0x20 || got.B != 0x30 {
		t.Errorf("ARGB = %v", got)
	}
	if c := Contrast(black, white); math.Abs(c-21) > 0.01 {
		t.Errorf("Contrast(black, white) = %v, want 21", c)
	}
	if c := Contrast(white, white); math.Abs(c-1) > 0.01 {
		t.Errorf("Contrast(white, white) = %v, want 1", c)
	}
	if OnColor(RGB(0x1e3a8a)) != white {
		t.Error("OnColor(dark blue) should be white")
	}
	if OnColor(RGB(0xfde047)) == white {
		t.Error("OnColor(yellow) should be dark")
	}
}

// TestSchemeContrast checks the WCAG AA ratios of every built-in scheme.
func TestSchemeContrast(t *testing.T) {
	for _, a := range Accents {
		for _, s := range []Scheme{LightScheme(a.Accent), DarkScheme(a.Accent)} {
			mode := "light"
			if s.Dark {
				mode = "dark"
			}
			check := func(what string, fg, bg colorPair, min float64) {
				t.Helper()
				if c := Contrast(fg.c, bg.c); c < min {
					t.Errorf("%s %s: %s on %s contrast %.2f < %.1f", a.Name, mode, fg.name, bg.name, c, min)
				}
			}
			surface := colorPair{"Surface", s.Surface}
			check("text", colorPair{"Text", s.Text}, surface, 7)
			check("muted", colorPair{"TextMuted", s.TextMuted}, surface, 4.5)
			check("subtle", colorPair{"TextSubtle", s.TextSubtle}, surface, 4.5)
			check("subtle", colorPair{"TextSubtle", s.TextSubtle}, colorPair{"Background", s.Background}, 4.5)
			for _, tone := range []struct {
				name string
				t    Tone
			}{{"Primary", s.Primary}, {"Danger", s.Danger}, {"Success", s.Success}, {"Warning", s.Warning}} {
				check("on", colorPair{tone.name + ".On", tone.t.On}, colorPair{tone.name + ".Base", tone.t.Base}, 4.5)
				check("onsoft", colorPair{tone.name + ".OnSoft", tone.t.OnSoft}, colorPair{tone.name + ".Soft", tone.t.Soft}, 4.5)
			}
		}
	}
}

type colorPair struct {
	name string
	c    color.NRGBA
}
