// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"fmt"
	"image"
	"regexp"
	"strings"
	"unicode/utf8"

	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

// Rule checks a value and returns an error message, or "" if it is valid.
type Rule func(value string) string

// Required rejects empty values.
func (th *Theme) Required() Rule {
	msg := th.Strings.Required
	return func(v string) string {
		if strings.TrimSpace(v) == "" {
			return msg
		}
		return ""
	}
}

// MinLength rejects values shorter than n characters.
func (th *Theme) MinLength(n int) Rule {
	msg := fmt.Sprintf(th.Strings.TooShort, n)
	return func(v string) string {
		if v != "" && utf8.RuneCountInString(v) < n {
			return msg
		}
		return ""
	}
}

var emailRE = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// EmailRule rejects values that do not look like an email address.
func (th *Theme) EmailRule() Rule {
	msg := th.Strings.InvalidEmail
	return func(v string) string {
		if v != "" && !emailRE.MatchString(strings.TrimSpace(v)) {
			return msg
		}
		return ""
	}
}

// Pattern rejects values that do not match re, with message msg.
func Pattern(re *regexp.Regexp, msg string) Rule {
	return func(v string) string {
		if v != "" && !re.MatchString(v) {
			return msg
		}
		return ""
	}
}

// Field is a text field that validates its value. Errors appear once the
// user leaves the field, or when the form is validated, and then update
// as they type.
type Field struct {
	Editor widget.Editor
	Rules  []Rule

	touched bool
	focused bool
	err     string
}

// Error returns the current error message, or "" if the value is valid.
func (f *Field) Error() string { return f.check() }

func (f *Field) check() string {
	v := f.Editor.Text()
	for _, r := range f.Rules {
		if msg := r(v); msg != "" {
			return msg
		}
	}
	return ""
}

// Validate shows the field's error, if any, and reports whether it is
// valid.
func (f *Field) Validate() bool {
	f.touched = true
	f.err = f.check()
	return f.err == ""
}

// Reset clears the value and hides errors.
func (f *Field) Reset() {
	f.Editor.SetText("")
	f.touched, f.err = false, ""
}

// Form groups fields so they can be validated together.
type Form struct {
	Fields []*Field
}

// Validate validates every field, focuses the first invalid one, and
// reports whether all are valid. gtx may be the zero Context when called
// outside a frame; then nothing is focused.
func (f *Form) Validate(gtx layout.Context) bool {
	ok := true
	for _, fl := range f.Fields {
		if !fl.Validate() && ok {
			ok = false
			if gtx.Source.Enabled() {
				gtx.Execute(key.FocusCmd{Tag: &fl.Editor})
			}
		}
	}
	return ok
}

// FieldStyle draws a validated Field.
type FieldStyle struct {
	TextFieldStyle
	State *Field
}

// FormField returns a text field for f.
func FormField(th *Theme, f *Field, label, placeholder string) FieldStyle {
	return FieldStyle{TextFieldStyle: TextField(th, &f.Editor, label, placeholder), State: f}
}

// Layout draws the field, showing its error once relevant.
func (s FieldStyle) Layout(gtx layout.Context) layout.Dimensions {
	f := s.State
	s.th.noteFocusable(&f.Editor)
	foc := gtx.Focused(&f.Editor)
	if f.focused && !foc {
		f.touched = true // left the field
	}
	f.focused = foc
	if f.touched {
		f.err = f.check()
	}
	if f.err != "" {
		s.TextFieldStyle.Error = f.err
	}
	return s.TextFieldStyle.Layout(gtx)
}

// Autocomplete is the state of a text field that suggests completions.
type Autocomplete struct {
	Editor widget.Editor
	Popup  Popup
	// Highlight is the suggestion picked by the arrow keys, or -1.
	Highlight int

	rows   []widget.Clickable
	chosen string
	has    bool
	init   bool
}

// Chosen reports a suggestion the user accepted since the last call.
func (a *Autocomplete) Chosen() (string, bool) {
	v, ok := a.chosen, a.has
	a.has = false
	return v, ok
}

// AutocompleteStyle draws a labeled text field with a list of matching
// suggestions under it. Up and Down pick a suggestion, Enter accepts it
// and Escape closes the list. Use it as a combo box by setting
// ShowAll, which lists every option until the user types.
type AutocompleteStyle struct {
	State       *Autocomplete
	Label       string
	Placeholder string
	Options     []string
	MaxResults  int
	ShowAll     bool
	th          *Theme
}

// AutocompleteField returns an autocomplete field over options.
func AutocompleteField(th *Theme, a *Autocomplete, label, placeholder string, options ...string) AutocompleteStyle {
	return AutocompleteStyle{State: a, Label: label, Placeholder: placeholder, Options: options, MaxResults: 6, th: th}
}

func (s AutocompleteStyle) matches() []string {
	q := strings.ToLower(strings.TrimSpace(s.State.Editor.Text()))
	if q == "" && !s.ShowAll {
		return nil
	}
	var prefix, inner []string
	for _, o := range s.Options {
		lo := strings.ToLower(o)
		switch {
		case lo == q:
			continue
		case strings.HasPrefix(lo, q):
			prefix = append(prefix, o)
		case strings.Contains(lo, q):
			inner = append(inner, o)
		}
	}
	out := append(prefix, inner...)
	if s.MaxResults > 0 && len(out) > s.MaxResults {
		out = out[:s.MaxResults]
	}
	return out
}

func (s AutocompleteStyle) accept(v string) {
	a := s.State
	a.Editor.SetText(v)
	a.Editor.SetCaret(a.Editor.Len(), a.Editor.Len())
	a.chosen, a.has = v, true
	a.Popup.Close()
	a.Highlight = -1
}

// Layout draws the field across the available width.
func (s AutocompleteStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	a := s.State
	e := &a.Editor
	if !a.init {
		a.init = true
		e.SingleLine, e.Submit = true, true
		a.Highlight = -1
	}
	results := s.matches()
	// Arrow keys move the highlight before the editor sees them.
	for {
		ev, ok := gtx.Event(
			key.Filter{Focus: e, Name: key.NameUpArrow},
			key.Filter{Focus: e, Name: key.NameDownArrow},
		)
		if !ok {
			break
		}
		ke, ok := ev.(key.Event)
		if !ok || ke.State != key.Press || len(results) == 0 {
			continue
		}
		a.Popup.Open()
		if ke.Name == key.NameDownArrow {
			a.Highlight = (a.Highlight + 1) % len(results)
		} else {
			a.Highlight = (a.Highlight - 1 + len(results)) % len(results)
		}
	}
	for {
		ev, ok := e.Update(gtx)
		if !ok {
			break
		}
		switch ev := ev.(type) {
		case widget.SubmitEvent:
			if a.Popup.IsOpen() && a.Highlight >= 0 && a.Highlight < len(results) {
				s.accept(results[a.Highlight])
			} else {
				a.chosen, a.has = ev.Text, true
				a.Popup.Close()
			}
		case widget.ChangeEvent:
			a.Popup.Open()
			a.Highlight = -1
		}
	}
	results = s.matches()
	if len(a.rows) < len(results) {
		a.rows = append(a.rows, make([]widget.Clickable, len(results)-len(a.rows))...)
	}
	for i, r := range results {
		if a.rows[i].Clicked(gtx) {
			s.accept(r)
			gtx.Execute(key.FocusCmd{Tag: e})
		}
	}
	tf := TextField(th, e, s.Label, s.Placeholder)
	tf.Trailing = func(gtx layout.Context) layout.Dimensions {
		if !s.ShowAll {
			return layout.Dimensions{}
		}
		t := th.AnimateBool(gtx, &a.Popup, slotExtra, a.Popup.IsOpen(), th.Motion.Fast)
		return rotated(gtx, 180*t, Glyph(GlyphChevronDown, 16, th.Scheme.TextSubtle))
	}
	return Column(gtx, 6,
		func(gtx layout.Context) layout.Dimensions {
			if s.Label == "" {
				return layout.Dimensions{}
			}
			return Text(th, LabelText, s.Label).Muted().Layout(gtx)
		},
		func(gtx layout.Context) layout.Dimensions {
			if gtx.Focused(e) && s.ShowAll && len(results) > 0 && e.Len() == 0 && !a.Popup.IsOpen() {
				// Combo boxes open on focus.
				a.Popup.Open()
			}
			d := tf.box(gtx)
			if len(results) == 0 {
				a.Popup.Close()
				return d
			}
			th.layoutPopup(gtx, &a.Popup, d.Size, popupPlacement{MatchWidth: true, Gap: 4}, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = max(0, gtx.Constraints.Min.X-gtx.Dp(8))
				return layout.UniformInset(4).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var rows []layout.Widget
					for i, r := range results {
						i, r := i, r
						rows = append(rows, func(gtx layout.Context) layout.Dimensions {
							return s.row(gtx, &a.rows[i], r, i == a.Highlight)
						})
					}
					return Column(gtx, 0, rows...)
				})
			})
			return d
		},
	)
}

func (s AutocompleteStyle) row(gtx layout.Context, c *widget.Clickable, txt string, hl bool) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.SelectedOp(hl).Add(gtx.Ops)
		st := clickState(gtx, th, c)
		w := gtx.Constraints.Min.X
		if w == 0 {
			w = gtx.Constraints.Max.X
		}
		h := gtx.Dp(th.dense(36))
		size := image.Pt(w, h)
		rr := gtx.Dp(th.Radius.Sm)
		if hl {
			fillRRect(gtx, image.Rectangle{Max: size}, rr, sc.Primary.Soft)
		}
		fillRRect(gtx, image.Rectangle{Max: size}, rr, stateOverlay(sc.Text, st.hover, st.press))
		q := strings.TrimSpace(s.State.Editor.Text())
		l := Text(th, Body, txt)
		l.MaxLines = 1
		if hl {
			l.Color = sc.Primary.OnSoft
		}
		m := op.Record(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Constraints{Max: image.Pt(w-gtx.Dp(24), h)}
		var d layout.Dimensions
		if i := strings.Index(strings.ToLower(txt), strings.ToLower(q)); q != "" && i >= 0 {
			// Bold the typed part.
			d = layout.Flex{}.Layout(cg,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { l.Text = txt[:i]; return l.Layout(gtx) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := l
					b.Text = txt[i : i+len(q)]
					b.Weight += 200
					return b.Layout(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { l.Text = txt[i+len(q):]; return l.Layout(gtx) }),
			)
		} else {
			d = l.Layout(cg)
		}
		call := m.Stop()
		off := opOffset(gtx, image.Pt(gtx.Dp(12), (h-d.Size.Y)/2))
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: size}
	})
}
