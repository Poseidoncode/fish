// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"strings"

	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/io/clipboard"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/fonts"
	"github.com/Poseidoncode/fish/i18n"
)

// ThemeSettings are the choices of the theme editor page. Theme builds
// the theme they describe and Code writes the Go code that builds it.
type ThemeSettings struct {
	Dark, HighContrast bool
	// Accent is one of fish.Accents by name, or "" for Custom.
	Accent string
	// Custom is the accent color used when Accent is "".
	Custom color.NRGBA
	// Radius is the medium corner radius in dp; the other radii follow.
	Radius float32
	// Scale multiplies every size of the type scale.
	Scale   float32
	Compact bool
}

// DefaultThemeSettings are the settings of fish.NewTheme().
var DefaultThemeSettings = ThemeSettings{Accent: "Indigo", Radius: 8, Scale: 1}

func (s ThemeSettings) accent() fish.Accent {
	for _, a := range fish.Accents {
		if a.Name == s.Accent {
			return a.Accent
		}
	}
	c := s.Custom
	c.A = 0xff
	return fish.Accent{Light: c, Dark: fish.Lighten(c, 0.2)}
}

func (s ThemeSettings) radii() fish.Radii {
	r := func(f float32) float32 { return float32(math.Round(float64(s.Radius * f))) }
	return fish.Radii{Sm: dp(r(0.75)), Md: dp(r(1)), Lg: dp(r(1.5)), XL: dp(r(2))}
}

// Theme returns the theme the settings describe.
func (s ThemeSettings) Theme() *fish.Theme {
	th := fish.NewTheme(fish.WithDark(s.Dark), fish.WithAccent(s.accent()), fish.WithHighContrast(s.HighContrast))
	th.Radius = s.radii()
	if s.Compact {
		th.Density = fish.Compact
	}
	if s.Scale != 1 && s.Scale > 0 {
		for i := range th.Type {
			th.Type[i].Size *= spOf(s.Scale)
		}
	}
	return th
}

// Code returns a Go function, newTheme, that builds the same theme as
// Theme. It needs only the fish package.
func (s ThemeSettings) Code() string {
	var b strings.Builder
	b.WriteString("// newTheme returns the theme made in the Fish gallery's theme editor.\n")
	b.WriteString("func newTheme() *fish.Theme {\n\tth := fish.NewTheme(\n")
	fmt.Fprintf(&b, "\t\tfish.WithDark(%v),\n", s.Dark)
	if a := s.accent(); s.isBuiltIn() {
		fmt.Fprintf(&b, "\t\tfish.WithAccent(fish.%s),\n", s.Accent)
	} else {
		fmt.Fprintf(&b, "\t\tfish.WithAccent(fish.Accent{Light: fish.RGB(%#06x), Dark: fish.RGB(%#06x)}),\n", rgb(a.Light), rgb(a.Dark))
	}
	if s.HighContrast {
		b.WriteString("\t\tfish.WithHighContrast(true),\n")
	}
	b.WriteString("\t)\n")
	r := s.radii()
	fmt.Fprintf(&b, "\tth.Radius = fish.Radii{Sm: %v, Md: %v, Lg: %v, XL: %v}\n", float32(r.Sm), float32(r.Md), float32(r.Lg), float32(r.XL))
	if s.Compact {
		b.WriteString("\tth.Density = fish.Compact\n")
	}
	if s.Scale != 1 && s.Scale > 0 {
		fmt.Fprintf(&b, "\tfor i := range th.Type {\n\t\tth.Type[i].Size *= %v\n\t}\n", s.Scale)
	}
	b.WriteString("\treturn th\n}\n")
	return b.String()
}

func (s ThemeSettings) isBuiltIn() bool {
	for _, a := range fish.Accents {
		if a.Name == s.Accent {
			return true
		}
	}
	return false
}

func rgb(c color.NRGBA) uint32 { return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B) }

// themeEditor is the state of the theme editor page.
type themeEditor struct {
	tr             *i18n.Bundle
	dark, contrast widget.Bool
	accent         []widget.Bool
	accentIdx      int
	picker         fish.ColorPicker
	radius         widget.Float
	scale          widget.Float
	density        fish.ButtonGroup
	copyBtn        widget.Clickable
	reset          widget.Clickable

	inited   bool
	settings ThemeSettings
	applied  ThemeSettings
	preview  *fish.Theme
	code     string

	pBtn    [2]widget.Clickable
	pField  widget.Editor
	pSwitch widget.Bool
	pCheck  widget.Bool
	pSlider widget.Float
}

var (
	accentNames = append(func() []string {
		var n []string
		for _, a := range fish.Accents {
			n = append(n, a.Name)
		}
		return n
	}(), i18n.Mark("Custom"))
	densityNames = []string{i18n.Mark("Comfortable"), i18n.Mark("Compact")}
)

// The sliders' ranges.
const (
	minRadius, maxRadius = 0, 20
	minScale, maxScale   = 0.85, 1.3
)

func (e *themeEditor) init(th *fish.Theme) {
	if e.inited {
		return
	}
	e.inited = true
	e.accent = make([]widget.Bool, len(accentNames))
	e.settings = DefaultThemeSettings
	e.settings.Dark = th.Dark()
	e.load()
	e.picker.SetColor(fish.RGB(0x0ea5e9))
	e.pField.SingleLine = true
	e.pSlider.Value = 0.6
}

// load sets the controls from e.settings.
func (e *themeEditor) load() {
	s := e.settings
	e.dark.Value, e.contrast.Value = s.Dark, s.HighContrast
	e.accentIdx = len(accentNames) - 1
	for j, a := range fish.Accents {
		if a.Name == s.Accent {
			e.accentIdx = j
		}
	}
	e.density.Selected = []bool{!s.Compact, s.Compact}
	e.radius.Value = (s.Radius - minRadius) / (maxRadius - minRadius)
	e.scale.Value = (s.Scale - minScale) / (maxScale - minScale)
}

// update reads the controls into e.settings and rebuilds the preview
// theme and the code when they changed.
func (e *themeEditor) update(gtx C) {
	if e.reset.Clicked(gtx) {
		d := e.settings.Dark
		e.settings = DefaultThemeSettings
		e.settings.Dark = d
		e.load()
	}
	s := &e.settings
	s.Dark, s.HighContrast = e.dark.Value, e.contrast.Value
	// The accent chips act as one choice.
	for i := range e.accent {
		if e.accent[i].Update(gtx) && e.accent[i].Value {
			e.accentIdx = i
		}
	}
	for i := range e.accent {
		e.accent[i].Value = i == e.accentIdx
	}
	if i := e.accentIdx; i < len(fish.Accents) {
		s.Accent = fish.Accents[i].Name
	} else {
		s.Accent = ""
	}
	s.Custom = e.picker.Color()
	s.Compact = e.density.Index() == 1
	s.Radius = float32(math.Round(float64(minRadius + e.radius.Value*(maxRadius-minRadius))))
	s.Scale = float32(math.Round(float64(minScale+e.scale.Value*(maxScale-minScale))*20) / 20)
	if e.copyBtn.Clicked(gtx) {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(e.code))})
	}
	if e.preview == nil || *s != e.applied {
		e.applied = *s
		e.preview = s.Theme()
		e.code = s.Code()
	}
}

func (a *App) themeEditor(gtx C) D {
	e := &a.editor
	e.init(a.Theme)
	return a.stack(gtx,
		func(gtx C) D {
			th := a.Theme
			e.update(gtx)
			return a.section(gtx, a.T("Theme editor"), a.T("Change the theme and see it on a few components. The code below builds the same theme."), func(gtx C) D {
				return layout.Flex{}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D { return e.controls(gtx, th) }),
					layout.Rigid(fish.Gap(fish.S6)),
					layout.Flexed(1, func(gtx C) D { return e.previewPane(gtx) }),
				)
			})
		},
		func(gtx C) D {
			th := a.Theme
			return a.section(gtx, a.T("Code"), a.T("Paste it into your program; it needs only the fish package."), func(gtx C) D {
				return fish.Column(gtx, fish.S3,
					func(gtx C) D {
						gtx.Constraints.Min = image.Point{}
						return fish.Row(gtx, layout.Middle, fish.S2,
							fish.SecondaryButton(th, &e.copyBtn, a.T("Copy code")).Layout,
							fish.GhostButton(th, &e.reset, a.T("Reset")).Layout,
						)
					},
					func(gtx C) D { return codeBlock(gtx, th, e.code) },
				)
			})
		},
	)
}

func (e *themeEditor) controls(gtx C, th *fish.Theme) D {
	row := func(name string, w layout.Widget) layout.Widget {
		return func(gtx C) D {
			return fish.Column(gtx, fish.S1, fish.Text(th, fish.LabelText, name).Muted().Layout, w)
		}
	}
	return fish.Column(gtx, fish.S4,
		fish.Switch(th, &e.dark, e.T("Dark")).Layout,
		fish.Switch(th, &e.contrast, e.T("High contrast")).Layout,
		row(e.T("Accent"), func(gtx C) D {
			return fish.WrapFunc(gtx, fish.S2, len(e.accent), func(gtx C, i int) (D, bool) {
				return fish.Chip(th, &e.accent[i], e.T(accentNames[i])).Layout(gtx), true
			})
		}),
		func(gtx C) D {
			if e.accentIdx != len(accentNames)-1 {
				return D{}
			}
			return fish.ColorPickerOf(th, &e.picker).Layout(gtx)
		},
		row(fmt.Sprintf(e.T("Corner radius: %v dp"), e.settings.Radius), fish.Slider(th, &e.radius).WithLabel(e.T("Corner radius")).Layout),
		row(fmt.Sprintf(e.T("Type scale: %v%%"), int(e.settings.Scale*100+0.5)), func(gtx C) D {
			s := fish.Slider(th, &e.scale).WithLabel(e.T("Type scale"))
			s.Steps = 9
			return s.Layout(gtx)
		}),
		row(e.T("Density"), func(gtx C) D {
			gtx.Constraints.Min = image.Point{}
			return fish.ButtonGroupOf(th, &e.density, e.T(densityNames[0]), e.T(densityNames[1])).Layout(gtx)
		}),
	)
}

// previewPane draws a few components with the edited theme.
func (e *themeEditor) previewPane(gtx C) D {
	pt := e.preview
	m := op.Record(gtx.Ops)
	dims := layout.UniformInset(fish.S5).Layout(gtx, func(gtx C) D {
		return fish.Column(gtx, fish.S4,
			fish.Text(pt, fish.Heading, e.T("Preview")).Layout,
			func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				return fish.Row(gtx, layout.Middle, fish.S2,
					fish.Button(pt, &e.pBtn[0], e.T("Save")).Layout,
					fish.OutlineButton(pt, &e.pBtn[1], e.T("Cancel")).Layout,
					fish.Badge(pt, fish.Positive, e.T("Active")).Layout,
				)
			},
			fish.TextField(pt, &e.pField, e.T("Project name"), e.T("Fish")).Layout,
			fish.Switch(pt, &e.pSwitch, e.T("Notifications")).Layout,
			fish.Checkbox(pt, &e.pCheck, e.T("Remember me")).Layout,
			fish.Slider(pt, &e.pSlider).Layout,
			func(gtx C) D {
				return fish.Card(pt).Layout(gtx, fish.Text(pt, fish.Body, e.T("Cards, fields and buttons follow the radius and type scale.")).Layout)
			},
		)
	})
	call := m.Stop()
	r := image.Rectangle{Max: dims.Size}
	rr := gtx.Dp(pt.Radius.Lg)
	paint.FillShape(gtx.Ops, pt.Scheme.Background, clipRRect(gtx, r, rr))
	call.Add(gtx.Ops)
	return dims
}

// codeBlock draws code in the monospaced font on a sunken background.
func codeBlock(gtx C, th *fish.Theme, code string) D {
	m := op.Record(gtx.Ops)
	dims := layout.UniformInset(fish.S4).Layout(gtx, func(gtx C) D {
		col := op.Record(gtx.Ops)
		paint.ColorOp{Color: th.Scheme.Text}.Add(gtx.Ops)
		mat := col.Stop()
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return widget.Label{}.Layout(gtx, th.Shaper, font.Font{Typeface: fonts.Mono}, th.Type[fish.Caption].Size, code, mat)
	})
	call := m.Stop()
	r := image.Rectangle{Max: dims.Size}
	paint.FillShape(gtx.Ops, th.Scheme.SurfaceSunken, clipRRect(gtx, r, gtx.Dp(th.Radius.Md)))
	call.Add(gtx.Ops)
	return dims
}
