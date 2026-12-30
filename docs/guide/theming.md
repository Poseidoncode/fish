# Theming guide

[繁體中文](theming.zh-TW.md)

A `fish.Theme` holds every token a component reads: colors, type scale,
corner radii, motion, density and the words components show themselves.
Make one per window and pass it to every component.

## Make a theme

```go
th := fish.NewTheme(
	fish.WithDark(true),           // dark scheme
	fish.WithAccent(fish.Emerald), // accent for primary actions and focus
	fish.WithHighContrast(false),
	fish.WithStrings(fish.ChineseStrings),
)
```

Options run once, when the theme is made. To change the look while the
program runs, use the setters below; components pick up the change in the
next frame.

## Change it at run time

```go
th.SetDark(!th.Dark())
th.SetAccent(fish.Rose)
th.SetHighContrast(true)
th.Strings = fish.ChineseStrings // language of Fish's own words
```

Call them from the goroutine that lays out the window, between or during
frames, never from another goroutine: a `Theme` is not safe for
concurrent use. The dashboard example (`examples/dashboard`) switches
dark mode, accent, contrast and language from its settings page this way.

Validation rules made with `th.Required()`, `th.MinLength(n)` and
`th.EmailRule()` read their messages when they check a value, so a form
shows the new language as soon as `th.Strings` changes.

## Accents and colors

`fish.Accents` lists the built-in accents (Indigo, Blue, Violet, Emerald,
Rose, Amber) with their names, for a settings page. An accent has a light
and a dark color:

```go
brand := fish.Accent{Light: fish.RGB(0x0f766e), Dark: fish.RGB(0x14b8a6)}
th.SetAccent(brand)
```

`th.Scheme` holds the colors that components read: surfaces, borders,
text levels and the tones `Primary`, `Success`, `Warning` and `Danger`,
each with a soft tint and readable content colors. Read them in your own
widgets so they follow dark mode and the accent:

```go
paint.FillShape(gtx.Ops, th.Scheme.Surface, clip.Rect{Max: size}.Op())
```

## Restyle one part of the window

`th.Override` lays out a widget with some tokens changed, then puts them
back, like a CSS class on one element or variables on a container:

```go
danger := fish.Tweaks(fish.PrimaryColor(fish.RGB(0xdc2626)), fish.Rounded(0))
th.Override(gtx, fish.Button(th, &del, "Delete").Layout, danger)
th.Override(gtx, sidebar, fish.DarkMode(true), fish.Dense())
```

Built-in tweaks: `Rounded`, `PrimaryColor`, `DangerColor`, `SuccessColor`,
`WarningColor`, `AccentTweak`, `DarkMode`, `Colors`, `TextScale`,
`Typeface` and `Dense`. Any `func(*fish.Theme)` is a tweak too. Put
`DarkMode` and `AccentTweak` first, because they rebuild the whole scheme.
Make tweaks once, outside the frame, so frames don't allocate.

## Density

`th.Density = fish.Compact` shrinks controls for data-heavy screens;
`fish.Dense()` does the same inside an `Override`.

## Fonts and Chinese, Japanese and Korean text

Fish embeds Inter for Latin text. For CJK text, load a font and add it as a
fallback. Loading a CJK font takes a moment, so open the window first:

```go
go func() {
	path := fonts.FindCJK() // searches the system
	faces, err := fonts.LoadOne(path, "CJK")
	if err == nil {
		cjk <- faces
		w.Invalidate()
	}
}()
// In the frame loop:
select {
case faces := <-cjk:
	th.AddFallbackFonts(faces...)
default:
}
```

`fish.WithFallbackFonts(faces...)` does the same when the theme is made.
The theme's shaper also uses the fonts installed on the system, so text
can look different on another machine; screenshot tests should use text
that the embedded fonts cover.

## Words that components show

`th.Strings` holds the words components show on their own, such as
"Select…", "No results" and validation messages. `fish.EnglishStrings` and
`fish.ChineseStrings` are built in; copy one and change fields for another
language. Your own words are yours to translate; the dashboard example
keeps them in a struct per language.

## Layout note

Gio passes the minimum size of a container to its children. A page whose
content fills the window therefore stretches a button placed directly in
a `fish.Column`. Wrap such a widget in `fish.Start` (or `layout.W`) to give
it its natural width, as the dashboard's delete button does.
