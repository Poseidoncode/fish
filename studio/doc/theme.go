// SPDX-License-Identifier: Apache-2.0

package doc

import (
	"fmt"
	"strings"

	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// Theme is a screen's theme, as the gallery's theme editor makes it: a
// built-in accent, light or dark, corner radius, type scale, density.
type Theme struct {
	Dark, HighContrast bool
	// Accent names one of fish.Accents.
	Accent string
	// Radius is the medium corner radius in dp.
	Radius float32
	// Scale multiplies every size of the type scale.
	Scale   float32
	Compact bool
}

// DefaultTheme is fish.NewTheme's look.
var DefaultTheme = Theme{Accent: "Indigo", Radius: 8, Scale: 1}

func (t Theme) accent() fish.Accent {
	for _, a := range fish.Accents {
		if a.Name == t.Accent {
			return a.Accent
		}
	}
	return fish.Accents[0].Accent
}

func (t Theme) radii() fish.Radii {
	r := t.Radius
	if r <= 0 {
		r = 8
	}
	return fish.Radii{Sm: unit.Dp(r * 0.75), Md: unit.Dp(r), Lg: unit.Dp(r * 1.5), XL: unit.Dp(r * 2)}
}

// Build returns the theme.
func (t Theme) Build() *fish.Theme {
	th := fish.NewTheme(fish.WithDark(t.Dark), fish.WithAccent(t.accent()), fish.WithHighContrast(t.HighContrast))
	th.Radius = t.radii()
	if t.Compact {
		th.Density = fish.Compact
	}
	if t.Scale > 0 && t.Scale != 1 {
		for i := range th.Type {
			th.Type[i].Size *= unit.Sp(t.Scale)
		}
	}
	return th
}

// code writes the newTheme function, the same function the gallery's
// theme editor shows.
func (t Theme) code(doc string) string {
	var b strings.Builder
	b.WriteString(doc)
	b.WriteString("func newTheme() *fish.Theme {\n\tth := fish.NewTheme(\n")
	fmt.Fprintf(&b, "\t\tfish.WithDark(%v),\n", t.Dark)
	acc := t.Accent
	if acc == "" {
		acc = fish.Accents[0].Name
	}
	fmt.Fprintf(&b, "\t\tfish.WithAccent(fish.%s),\n", acc)
	if t.HighContrast {
		b.WriteString("\t\tfish.WithHighContrast(true),\n")
	}
	b.WriteString("\t)\n")
	r := t.radii()
	fmt.Fprintf(&b, "\tth.Radius = fish.Radii{Sm: %v, Md: %v, Lg: %v, XL: %v}\n", float32(r.Sm), float32(r.Md), float32(r.Lg), float32(r.XL))
	if t.Compact {
		b.WriteString("\tth.Density = fish.Compact\n")
	}
	if t.Scale > 0 && t.Scale != 1 {
		fmt.Fprintf(&b, "\tfor i := range th.Type {\n\t\tth.Type[i].Size *= %v\n\t}\n", t.Scale)
	}
	b.WriteString("\treturn th\n}\n")
	return b.String()
}
