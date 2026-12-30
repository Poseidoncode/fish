// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"fmt"
	"image"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/widget"
)

// Rule checks a value and returns an error message, or "" if it is valid.
type Rule func(value string) string

// Required rejects empty values. Its message comes from th.Strings when
// the value is checked, so it follows a change of language.
func (th *Theme) Required() Rule {
	return func(v string) string {
		if strings.TrimSpace(v) == "" {
			return th.Strings.Required
		}
		return ""
	}
}

// MinLength rejects values shorter than n characters. Its message comes
// from th.Strings when the value is checked.
func (th *Theme) MinLength(n int) Rule {
	return func(v string) string {
		if v != "" && utf8.RuneCountInString(v) < n {
			return fmt.Sprintf(th.Strings.TooShort, n)
		}
		return ""
	}
}

var emailRE = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// EmailRule rejects values that do not look like an email address. Its
// message comes from th.Strings when the value is checked.
func (th *Theme) EmailRule() Rule {
	return func(v string) string {
		if v != "" && !emailRE.MatchString(strings.TrimSpace(v)) {
			return th.Strings.InvalidEmail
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

	rows    []widget.Clickable
	chosen  string
	has     bool
	init    bool
	focused bool
	press   int // tag for presses on the field
	list    layout.List
	reveal  int // row to scroll into view + 1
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
			a.Highlight = (max(a.Highlight, 0) - 1 + len(results)) % len(results)
		}
		a.reveal = a.Highlight + 1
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
			a.list.Position = layout.Position{}
		}
	}
	results = s.matches()
	// Combo boxes open when they get focus or are pressed. They stay
	// closed after Escape or a click outside.
	open := gtx.Focused(e) && !a.focused
	a.focused = gtx.Focused(e)
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &a.press, Kinds: pointer.Press})
		if !ok {
			break
		}
		if pe, ok := ev.(pointer.Event); ok && pe.Kind == pointer.Press {
			open = true
		}
	}
	if open && s.ShowAll && e.Len() == 0 && len(results) > 0 {
		a.Popup.Open()
	}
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
			d := tf.box(gtx)
			if s.ShowAll {
				area := clip.Rect{Max: d.Size}.Push(gtx.Ops)
				pass := pointer.PassOp{}.Push(gtx.Ops)
				event.Op(gtx.Ops, &a.press)
				pass.Pop()
				area.Pop()
			}
			if len(results) == 0 {
				a.Popup.Close()
				return d
			}
			// Combo boxes close when their field is pressed again; plain
			// suggestions don't get in the way of the text.
			place := popupPlacement{MatchWidth: true, Scroll: true, LiveAnchor: !s.ShowAll, Gap: 4}
			th.layoutPopup(gtx, &a.Popup, d.Size, place, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = max(0, gtx.Constraints.Min.X-gtx.Dp(8))
				return layout.UniformInset(4).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					w := gtx.Constraints.Min.X
					gtx.Constraints.Min.Y = 0
					return th.menuList(gtx, &a.list, len(results), &a.reveal, func(gtx layout.Context, i int) layout.Dimensions {
						gtx.Constraints.Min.X = w
						return s.row(gtx, &a.rows[i], results[i], i == a.Highlight)
					})
				})
			})
			return d
		},
	)
}

// foldIndex returns the start and end of the first q in s, ignoring case,
// or -1. Changing the case of a letter can change its length in bytes, so
// positions in a lower-case copy of s do not fit s itself.
func foldIndex(s, q string) (start, end int) {
	for i := range s {
		rest := s[i:]
		match := true
		for _, want := range q {
			r, n := utf8.DecodeRuneInString(rest)
			if n == 0 || unicode.ToLower(r) != unicode.ToLower(want) {
				match = false
				break
			}
			rest = rest[n:]
		}
		if match {
			return i, len(s) - len(rest)
		}
	}
	return -1, -1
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
		if i, j := foldIndex(txt, q); q != "" && i >= 0 && !hasRTL(txt) {
			// Bold the typed part. The pieces are laid out left to right,
			// which would break words of right-to-left scripts.
			cg.Locale.Direction = system.LTR
			d = layout.Flex{}.Layout(cg,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { l.Text = txt[:i]; return l.Layout(gtx) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := l
					b.Text = txt[i:j]
					b.Weight += 200
					return b.Layout(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { l.Text = txt[j:]; return l.Layout(gtx) }),
			)
		} else {
			d = l.Layout(cg)
		}
		call := m.Stop()
		off := opOffset(gtx, image.Pt(startX(gtx, w, gtx.Dp(12), d.Size.X), (h-d.Size.Y)/2))
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: size}
	})
}

// hasRTL reports whether s has letters of a right-to-left script, such as
// Hebrew or Arabic.
func hasRTL(s string) bool {
	for _, r := range s {
		switch {
		case r >= 0x0590 && r <= 0x08ff, r >= 0xfb1d && r <= 0xfdff, r >= 0xfe70 && r <= 0xfeff,
			r >= 0x10800 && r <= 0x10fff, r >= 0x1e800 && r <= 0x1efff:
			return true
		}
	}
	return false
}
