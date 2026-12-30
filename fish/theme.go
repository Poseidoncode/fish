// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"os"
	"reflect"
	"runtime"
	"time"

	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish/fonts"
)

// TextRole selects a step of the type scale.
type TextRole uint8

// The steps of the type scale, from the largest; Theme.Type holds the
// size, weight and line height of each.
const (
	Display TextRole = iota
	Title
	Heading
	Subheading
	Body
	BodyStrong
	LabelText
	Caption
	Overline
	numRoles
)

// TextSpec describes one step of the type scale.
type TextSpec struct {
	Size   unit.Sp
	Weight font.Weight
	// LineHeight is a multiple of Size.
	LineHeight float32
}

// Radii are the corner radius tokens.
type Radii struct {
	Sm, Md, Lg, XL unit.Dp
}

// Motion holds animation durations.
type Motion struct {
	Fast, Normal, Slow time.Duration
}

// Spacing tokens, on a 4dp grid.
const (
	S1  unit.Dp = 4
	S2  unit.Dp = 8
	S3  unit.Dp = 12
	S4  unit.Dp = 16
	S5  unit.Dp = 20
	S6  unit.Dp = 24
	S8  unit.Dp = 32
	S10 unit.Dp = 40
	S12 unit.Dp = 48
)

// Elevation levels for Shadow.
const (
	Flat unit.Dp = 0
	Low  unit.Dp = 2
	Mid  unit.Dp = 8
	High unit.Dp = 20
)

// Theme is the design system of a window: its colors, type scale, shapes,
// motion and text shaper. Use one Theme per window.
type Theme struct {
	Shaper *text.Shaper
	Scheme Scheme
	Accent Accent
	// Face is the typeface used for text.
	Face font.Typeface
	Type [numRoles]TextSpec
	// Radius tokens; components use Md unless stated otherwise.
	Radius Radii
	Motion Motion
	// FingerSize is the minimum size of touch targets.
	FingerSize unit.Dp
	// HighContrast strengthens text, borders and focus rings.
	HighContrast bool

	// Strings are the words components show, such as placeholders.
	Strings Strings
	// Density scales the height of controls.
	Density Density
	// RTL lays out rows and text right to left. It takes effect inside
	// Theme.Root.
	RTL bool
	// CrispText draws text one weight heavier on low-density screens,
	// where thin strokes look faint. On by default.
	CrispText bool
	// PerfOverlay shows a small panel in the bottom right corner of Root
	// with the frame rate, the time spent laying the window out, heap
	// allocations per frame, and how many sections and labels were drawn
	// from caches. The FISH_PERF environment variable turns it on as
	// well. Theme.Perf returns the same numbers.
	PerfOverlay bool
	// DebugBoundaries outlines every Boundary: green while it replays
	// its last drawing, orange while it lays its content out. The
	// FISH_DEBUG_BOUNDARIES environment variable turns it on as well.
	DebugBoundaries bool
	// NoTextCache turns off the label cache, which replays labels that
	// look the same as in an earlier frame instead of drawing them again.
	NoTextCache bool

	fallback    []font.FontFace
	noSystem    bool         // the shaper leaves out the system's fonts
	focus       map[any]bool // focused tags: whether focus came from a pointer
	labels      labelCache
	chromes     chromeCache
	anims       animStore
	root        rootState
	overlays    overlays
	boundary    *boundaryRec
	tooltips    interned[tooltipID]
	radioKeys   interned[radioID]
	appBarKeys  interned[appBarID]
	richKeys    interned[richPanelID]
	divider     func(gtx layout.Context) layout.Dimensions
	initials    map[string]string
	isoDates    map[time.Time]string
	touch       bool
	shadows     shadowCache
	states      map[any]*gestures
	statesSwept time.Time
	perf        perfState
	styles      map[themeStyle]uint64
	styleNext   uint64
	typing      bool // a text field had focus this frame, for Shortcuts
}

// themeStyle holds the theme fields that change drawing and are not
// otherwise part of a cache key, so that setting one directly redraws
// cached content.
type themeStyle struct {
	face   font.Typeface
	typ    [numRoles]TextSpec
	radius Radii
	finger unit.Dp
	hc     bool
	crisp  bool
	str    [23]string
	days   [7]string
	month  uintptr
	day    uintptr
	mday   uintptr
	smonth uintptr
	nums   NumberFormat
}

// styleVersion returns a number that identifies the fields in themeStyle.
func (th *Theme) styleVersion() uint64 {
	s := &th.Strings
	cur := themeStyle{
		face: th.Face, typ: th.Type, radius: th.Radius, finger: th.FingerSize,
		hc: th.HighContrast, crisp: th.CrispText,
		str: [23]string{s.Select, s.PickDate, s.PickTime, s.Done, s.Close, s.Search, s.NoResults,
			s.AM, s.PM, s.Required, s.TooShort, s.InvalidEmail, s.Invalid,
			s.PreviousMonth, s.NextMonth, s.Hue, s.SaturationBrightness,
			s.Reorder, s.Actions, s.Previous, s.Next, s.Expand, s.Collapse},
		days: s.Dates.Weekdays,
		nums: s.Numbers,
	}
	if s.Dates.Month != nil {
		cur.month = reflect.ValueOf(s.Dates.Month).Pointer()
	}
	if s.Dates.Day != nil {
		cur.day = reflect.ValueOf(s.Dates.Day).Pointer()
	}
	if s.Dates.MonthDay != nil {
		cur.mday = reflect.ValueOf(s.Dates.MonthDay).Pointer()
	}
	if s.Dates.ShortMonth != nil {
		cur.smonth = reflect.ValueOf(s.Dates.ShortMonth).Pointer()
	}
	// Each look gets a lasting number, so that Theme.Override can switch
	// looks every frame without making caches lay their content out again.
	id, ok := th.styles[cur]
	if !ok {
		if th.styles == nil || len(th.styles) > 256 {
			th.styles = make(map[themeStyle]uint64)
		}
		// Numbers are never reused, so a cache cannot mistake a new look
		// for one it saw before the map was cleared.
		th.styleNext++
		id = th.styleNext
		th.styles[cur] = id
	}
	return id
}

// Option configures NewTheme.
type Option func(*themeConfig)

type themeConfig struct {
	dark     bool
	hc       bool
	str      *Strings
	accent   Accent
	extra    []font.FontFace
	shaper   *text.Shaper
	noSystem bool
}

// WithDark selects the dark color scheme.
func WithDark(dark bool) Option { return func(c *themeConfig) { c.dark = dark } }

// WithAccent sets the accent color.
func WithAccent(a Accent) Option { return func(c *themeConfig) { c.accent = a } }

// WithSystemFonts(false) leaves the fonts installed on the system out of
// the theme's shaper, so text renders the same on every machine: only
// the embedded fonts and those added with WithFallbackFonts or
// AddFallbackFonts are used. Screenshot tests want this. By default the
// system's fonts are used for characters the other fonts lack.
func WithSystemFonts(on bool) Option { return func(c *themeConfig) { c.noSystem = !on } }

func newShaper(fallback []font.FontFace, noSystem bool) *text.Shaper {
	coll := append([]font.FontFace{}, fallback...)
	coll = append(coll, fonts.Collection()...)
	if noSystem {
		return text.NewShaper(text.NoSystemFonts(), text.WithCollection(coll))
	}
	return text.NewShaper(text.WithCollection(coll))
}

// AddFallbackFonts adds faces for scripts that Inter does not cover after
// the theme was made, for example from a font loaded in the background
// so the window can open without waiting for it. Call it from the
// goroutine that lays out the window, between frames. Do not use it on a
// theme made WithShaper.
func (th *Theme) AddFallbackFonts(faces ...font.FontFace) {
	th.fallback = append(append([]font.FontFace{}, faces...), th.fallback...)
	th.Shaper = newShaper(th.fallback, th.noSystem)
}

// WithFallbackFonts adds faces used for scripts that Inter does not cover,
// such as Chinese or Japanese. See fonts.Load.
func WithFallbackFonts(faces ...font.FontFace) Option {
	return func(c *themeConfig) { c.extra = append(c.extra, faces...) }
}

// WithHighContrast selects a high-contrast scheme for low vision.
func WithHighContrast(on bool) Option { return func(c *themeConfig) { c.hc = on } }

// WithStrings sets the words components show, for example ChineseStrings.
func WithStrings(s Strings) Option { return func(c *themeConfig) { c.str = &s } }

// WithShaper uses a caller-provided text shaper.
func WithShaper(s *text.Shaper) Option { return func(c *themeConfig) { c.shaper = s } }

// NewTheme returns a theme with the light scheme, the Indigo accent and the
// embedded Inter typeface, modified by opts.
func NewTheme(opts ...Option) *Theme {
	cfg := themeConfig{accent: Indigo}
	for _, o := range opts {
		o(&cfg)
	}
	th := &Theme{
		Shaper: cfg.shaper,
		Accent: cfg.accent,
		Face:   fonts.Typeface,
		Radius: Radii{Sm: 6, Md: 8, Lg: 12, XL: 16},
		Motion: Motion{
			Fast:   120 * time.Millisecond,
			Normal: 200 * time.Millisecond,
			Slow:   320 * time.Millisecond,
		},
		FingerSize: 40,
		Strings:    EnglishStrings,
		CrispText:  true,
		// Phones and tablets use touch from the first tap.
		touch:           runtime.GOOS == "android" || runtime.GOOS == "ios",
		Density:         defaultDensity(),
		DebugBoundaries: os.Getenv("FISH_DEBUG_BOUNDARIES") != "",
		PerfOverlay:     os.Getenv("FISH_PERF") != "",
	}
	if cfg.str != nil {
		th.Strings = *cfg.str
	}
	th.HighContrast = cfg.hc
	if th.Shaper == nil {
		// Fallback faces go first: Gio's font matching only falls back to
		// them for missing glyphs when they are registered before Inter.
		// Text still uses Inter wherever it has the glyphs, because
		// components always ask for Inter by name.
		th.fallback = append([]font.FontFace{}, cfg.extra...)
		th.noSystem = cfg.noSystem
		th.Shaper = newShaper(th.fallback, th.noSystem)
	}
	th.Type = [numRoles]TextSpec{
		Display:    {Size: 34, Weight: font.Bold, LineHeight: 1.15},
		Title:      {Size: 26, Weight: font.Bold, LineHeight: 1.25},
		Heading:    {Size: 18, Weight: font.SemiBold, LineHeight: 1.3},
		Subheading: {Size: 15, Weight: font.SemiBold, LineHeight: 1.4},
		Body:       {Size: 14, Weight: font.Normal, LineHeight: 1.5},
		BodyStrong: {Size: 14, Weight: font.Medium, LineHeight: 1.5},
		LabelText:  {Size: 13, Weight: font.Medium, LineHeight: 1.3},
		Caption:    {Size: 12, Weight: font.Normal, LineHeight: 1.4},
		Overline:   {Size: 11, Weight: font.SemiBold, LineHeight: 1.3},
	}
	th.SetDark(cfg.dark)
	return th
}

// SetDark switches between the light and dark schemes, keeping the accent.
// Components animate to the new colors where they already animate state.
func (th *Theme) SetDark(dark bool) {
	if dark {
		th.Scheme = DarkScheme(th.Accent)
	} else {
		th.Scheme = LightScheme(th.Accent)
	}
	if th.HighContrast {
		th.Scheme = HighContrast(th.Scheme)
	}
}

// SetHighContrast turns the high-contrast scheme on or off.
func (th *Theme) SetHighContrast(on bool) {
	th.HighContrast = on
	th.SetDark(th.Scheme.Dark)
}

// SetAccent changes the accent color and rebuilds the scheme.
func (th *Theme) SetAccent(a Accent) {
	th.Accent = a
	th.SetDark(th.Scheme.Dark)
}

// Dark reports whether the dark scheme is active.
func (th *Theme) Dark() bool { return th.Scheme.Dark }

func (th *Theme) font(w font.Weight) font.Font {
	return font.Font{Typeface: th.Face, Weight: w}
}

// defaultDensity is Touch on phones and tablets, where fingers press the
// controls.
func defaultDensity() Density {
	if runtime.GOOS == "android" || runtime.GOOS == "ios" {
		return Touch
	}
	return Comfortable
}
