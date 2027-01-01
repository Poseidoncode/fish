// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"slices"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/unit"
)

// rootState is what Theme.Root learns about the window each frame.
type rootState struct {
	active    bool
	size      image.Point
	pointer   f32.Point
	lastPress time.Time
	presses   uint64
	tag       int
	// isolated are the tags of the areas IsolatePresses added in the last
	// frame; used counts those added in this frame.
	isolated []*isolatedTag
	used     int
}

// isolatedTag is a distinct pointer target, never of size zero.
type isolatedTag struct{ _ byte }

// Root lays out the window content w. It is optional but recommended: it
// applies the theme's text direction, lets popups flip when they would
// leave the window, and lets focus rings show only for keyboard focus.
// Call it once per frame with the window's full constraints.
func (th *Theme) Root(gtx layout.Context, w layout.Widget) layout.Dimensions {
	r := &th.root
	r.active = true
	r.size = gtx.Constraints.Max
	// Presses that landed in an area of IsolatePresses, by pointer and
	// time, so the same press seen below doesn't refresh boundaries.
	var quiet [4]pressID
	nquiet := 0
	for _, t := range r.isolated[:r.used] {
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: t, Kinds: pointer.Press})
			if !ok {
				break
			}
			if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && nquiet < len(quiet) {
				quiet[nquiet] = pressID{e.PointerID, e.Time}
				nquiet++
			}
		}
	}
	r.used = 0
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &r.tag, Kinds: pointer.Press | pointer.Move | pointer.Drag})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok {
			r.pointer = e.Position
			if e.Kind == pointer.Press {
				r.lastPress = gtx.Now
				if !slices.Contains(quiet[:nquiet], pressID{e.PointerID, e.Time}) {
					r.presses++
				}
			}
		}
	}
	if th.RTL {
		gtx.Locale.Direction = system.RTL
	}
	var dims layout.Dimensions
	if th.PerfOverlay {
		start, allocs := th.perfBegin()
		dims = w(gtx)
		th.perfEnd(gtx, start, allocs)
	} else {
		dims = w(gtx)
	}
	// A pass-through area on top of everything observes the pointer.
	st := clip.Rect{Max: r.size}.Push(gtx.Ops)
	pt := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &r.tag)
	pt.Pop()
	st.Pop()
	return dims
}

// pressID tells one press apart from others in the same frame.
type pressID struct {
	id pointer.ID
	at time.Duration
}

// IsolatePresses lays out w and marks its area as one whose presses
// concern only itself, such as a canvas being painted on: with Theme.Root,
// a press there doesn't refresh the window's Boundary widgets, so panels
// around it keep replaying while the user draws. Everything else about
// the press is unchanged; w receives it as usual.
//
// Experimental: it may change or be removed in any minor release of Fish
// v1; see docs/rfc/creative-tools.md.
func (th *Theme) IsolatePresses(gtx layout.Context, w layout.Widget) layout.Dimensions {
	dims := w(gtx)
	r := &th.root
	if !r.active {
		return dims
	}
	if r.used == len(r.isolated) {
		r.isolated = append(r.isolated, new(isolatedTag))
	}
	t := r.isolated[r.used]
	r.used++
	st := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	pt := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, t)
	pt.Pop()
	st.Pop()
	return dims
}

// focusVisible reports whether a focused widget should show its focus
// ring: only when the focus did not come from a pointer press.
func (th *Theme) focusVisible(gtx layout.Context, id any, focused bool) bool {
	f, seen := th.focus[id]
	if !focused {
		if seen {
			delete(th.focus, id)
		}
		return false
	}
	if !seen {
		if th.focus == nil {
			th.focus = make(map[any]bool)
		}
		if len(th.focus) > 64 {
			clear(th.focus) // widgets that vanished while focused
		}
		f = th.root.active && gtx.Now.Sub(th.root.lastPress) < 200*time.Millisecond
		th.focus[id] = f
	}
	return !f
}

// keyFocus reports whether tag has focus that came from the keyboard.
func (th *Theme) keyFocus(gtx layout.Context, tag event.Tag) bool {
	th.noteFocusable(tag)
	focused := gtx.Focused(tag)
	return th.focusVisible(gtx, tag, th.guardFocus(gtx, tag, focused) && focused)
}

// editorFocus reports whether the text editor tag has focus.
func (th *Theme) editorFocus(gtx layout.Context, tag event.Tag) bool {
	th.noteFocusable(tag)
	focused := gtx.Focused(tag)
	if focused {
		th.typing = true
	}
	return th.guardFocus(gtx, tag, focused) && focused
}

func isRTL(gtx layout.Context) bool { return gtx.Locale.Direction == system.RTL }

// Strings holds the words that components show on their own.
type Strings struct {
	Select, PickDate, PickTime, Done, Close, Search, NoResults string
	AM, PM                                                     string
	Required, TooShort, InvalidEmail, Invalid                  string
	PreviousMonth, NextMonth, Hue, SaturationBrightness        string
	Reorder, Actions, Previous, Next                           string
	Expand, Collapse                                           string
	// The buttons over a text selected with a finger.
	Cut, Copy, Paste, SelectAll string
	Dates                       DateLabels
	// Numbers says how to write numbers, for example on chart axes.
	Numbers NumberFormat
}

// NumberFormat holds the marks that numbers are written with.
type NumberFormat struct {
	// Decimal separates the whole part from the fraction; zero means '.'.
	Decimal rune
	// Group separates groups of three digits in large numbers; zero
	// means ','.
	Group rune
}

// Append appends v with decimals digits after the decimal mark. Whole
// parts of five digits and more get group marks, so 12,345.5 is grouped
// and 1234.5 is not, keeping four-digit numbers short in tables and on
// axes.
func (f NumberFormat) Append(b []byte, v float64, decimals int) []byte {
	var tmp [40]byte
	num := strconv.AppendFloat(tmp[:0], v, 'f', max(0, decimals), 64)
	dec, grp := f.Marks()
	start := 0
	if len(num) > 0 && num[0] == '-' {
		b = append(b, '-')
		start = 1
	}
	end := start
	for end < len(num) && num[end] >= '0' && num[end] <= '9' {
		end++
	}
	digits := end - start
	for i := start; i < end; i++ {
		if digits >= 5 && i > start && (end-i)%3 == 0 {
			b = utf8.AppendRune(b, grp)
		}
		b = append(b, num[i])
	}
	for _, ch := range num[end:] {
		if ch == '.' {
			b = utf8.AppendRune(b, dec)
		} else {
			b = append(b, ch)
		}
	}
	return b
}

// Marks returns the decimal and group marks, with the defaults for zero.
func (f NumberFormat) Marks() (decimal, group rune) {
	decimal, group = f.Decimal, f.Group
	if decimal == 0 {
		decimal = '.'
	}
	if group == 0 {
		group = ','
	}
	return decimal, group
}

// Built-in Strings: English, Chinese (Traditional) and German.
var (
	EnglishStrings = Strings{
		Select: "Select…", PickDate: "Pick a date", PickTime: "Pick a time", Done: "Done",
		Close: "Close", Search: "Search", NoResults: "No results", AM: "AM", PM: "PM",
		Required: "This field is required.", TooShort: "Use at least %d characters.",
		InvalidEmail: "Enter a valid email address.", Invalid: "This value is not valid.",
		PreviousMonth: "Previous month", NextMonth: "Next month",
		Hue: "Hue", SaturationBrightness: "Saturation and brightness",
		Reorder: "Reorder", Actions: "Actions", Previous: "Previous", Next: "Next",
		Expand: "Expand", Collapse: "Collapse", Cut: "Cut", Copy: "Copy", Paste: "Paste", SelectAll: "Select all",
		Dates:   EnglishDates,
		Numbers: NumberFormat{Decimal: '.', Group: ','},
	}
	ChineseStrings = Strings{
		Select: "請選擇…", PickDate: "選擇日期", PickTime: "選擇時間", Done: "完成",
		Close: "關閉", Search: "搜尋", NoResults: "沒有結果", AM: "上午", PM: "下午",
		Required: "此欄位為必填。", TooShort: "請至少輸入 %d 個字元。",
		InvalidEmail: "請輸入有效的電子郵件地址。", Invalid: "此值無效。",
		PreviousMonth: "上個月", NextMonth: "下個月",
		Hue: "色相", SaturationBrightness: "飽和度與亮度",
		Reorder: "重新排序", Actions: "動作", Previous: "上一個", Next: "下一個",
		Expand: "展開", Collapse: "收合",
		Cut: "剪下", Copy: "複製", Paste: "貼上", SelectAll: "全選",
		Dates:   ChineseDates,
		Numbers: NumberFormat{Decimal: '.', Group: ','},
	}
	GermanStrings = Strings{
		Select: "Auswählen…", PickDate: "Datum wählen", PickTime: "Uhrzeit wählen", Done: "Fertig",
		Close: "Schließen", Search: "Suchen", NoResults: "Keine Ergebnisse", AM: "AM", PM: "PM",
		Required: "Dieses Feld ist erforderlich.", TooShort: "Mindestens %d Zeichen eingeben.",
		InvalidEmail: "Gültige E-Mail-Adresse eingeben.", Invalid: "Dieser Wert ist ungültig.",
		PreviousMonth: "Vorheriger Monat", NextMonth: "Nächster Monat",
		Hue: "Farbton", SaturationBrightness: "Sättigung und Helligkeit",
		Reorder: "Neu anordnen", Actions: "Aktionen", Previous: "Zurück", Next: "Weiter",
		Expand: "Aufklappen", Collapse: "Zuklappen",
		Cut: "Ausschneiden", Copy: "Kopieren", Paste: "Einfügen", SelectAll: "Alles auswählen",
		Dates:   GermanDates,
		Numbers: NumberFormat{Decimal: ',', Group: '.'},
	}
)

// Density scales the height of controls.
type Density uint8

const (
	// Comfortable is the default spacing.
	Comfortable Density = iota
	// Compact shrinks controls for dense, data-heavy screens.
	Compact
	// Touch makes buttons, rows, check boxes, switches and other targets
	// at least TouchTarget high, so a finger hits them; it is the default
	// on Android and iOS.
	Touch
)

// TouchTarget is the smallest height of a control in Touch density,
// between the 44pt Apple and the 48dp Android guidelines ask for.
const TouchTarget unit.Dp = 48

// dense scales the height of a control.
func (th *Theme) dense(v unit.Dp) unit.Dp {
	switch th.Density {
	case Compact:
		return v * 0.84
	case Touch:
		return max(v, TouchTarget)
	}
	return v
}

// densePad scales padding inside a control, which Touch leaves alone.
func (th *Theme) densePad(v unit.Dp) unit.Dp {
	if th.Density == Compact {
		return v * 0.84
	}
	return v
}

// touchRow makes w at least TouchTarget high in Touch density, centred
// in the extra height, so the whole height takes taps.
func (th *Theme) touchRow(gtx layout.Context, w layout.Widget) layout.Dimensions {
	if th.Density != Touch {
		return w(gtx)
	}
	h := gtx.Dp(TouchTarget)
	m := op.Record(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints.Min.Y = 0
	d := w(cgtx)
	call := m.Stop()
	if d.Size.Y >= h {
		call.Add(gtx.Ops)
		return d
	}
	off := (h - d.Size.Y) / 2
	t := op.Offset(image.Pt(0, off)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	t.Pop()
	d.Baseline += h - d.Size.Y - off
	d.Size.Y = h
	return d
}

// WindowClass is a window size class, following Material's breakpoints.
type WindowClass uint8

const (
	// CompactWindow is narrower than 600dp, typically a phone.
	CompactWindow WindowClass = iota
	// MediumWindow is 600 to 840dp wide.
	MediumWindow
	// ExpandedWindow is wider than 840dp.
	ExpandedWindow
)

// Breakpoint classifies the width offered by gtx.
func Breakpoint(gtx layout.Context) WindowClass {
	w := float32(gtx.Constraints.Max.X) / gtx.Metric.PxPerDp
	if gtx.Metric.PxPerDp == 0 {
		w = float32(gtx.Constraints.Max.X)
	}
	switch {
	case w < 600:
		return CompactWindow
	case w < 840:
		return MediumWindow
	}
	return ExpandedWindow
}

// Value is an observable value for data binding: set it from anywhere,
// including other goroutines, and widgets bound to it update on the next
// frame.
type Value[T comparable] struct {
	mu       sync.Mutex
	v        T
	version  uint64
	watchers []func(T)
}

// NewValue returns a Value holding v.
func NewValue[T comparable](v T) *Value[T] { return &Value[T]{v: v, version: 1} }

// Get returns the current value.
func (v *Value[T]) Get() T {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.v
}

// Set stores x and notifies watchers if it changed.
func (v *Value[T]) Set(x T) {
	v.mu.Lock()
	if v.v == x {
		v.mu.Unlock()
		return
	}
	v.v = x
	v.version++
	ws := append([]func(T){}, v.watchers...)
	v.mu.Unlock()
	for _, w := range ws {
		w(x)
	}
}

// snapshot returns the value together with its version.
func (v *Value[T]) snapshot() (T, uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.v, v.version
}

// Version increases with every change.
func (v *Value[T]) Version() uint64 {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.version
}

// Watch calls f after every change, for example to invalidate a window:
//
//	v.Watch(func(T) { w.Invalidate() })
func (v *Value[T]) Watch(f func(T)) {
	v.mu.Lock()
	v.watchers = append(v.watchers, f)
	v.mu.Unlock()
}

// Binding keeps a widget field, such as widget.Bool.Value, in sync with a
// Value in both directions.
type Binding[T comparable] struct {
	Value   *Value[T]
	version uint64
	last    T
}

// Sync copies a changed Value into *field, or a changed *field into the
// Value. Call it once per frame after laying out the widget. It reports
// whether anything changed.
func (b *Binding[T]) Sync(field *T) bool {
	if ver := b.Value.Version(); ver != b.version {
		*field, b.version = b.Value.snapshot()
		b.last = *field
		return true
	}
	if *field != b.last {
		b.Value.Set(*field)
		// A watcher may have replaced the value, for example to limit it.
		*field, b.version = b.Value.snapshot()
		b.last = *field
		return true
	}
	return false
}

// EditorBinding keeps a widget.Editor's text in sync with a Value.
type EditorBinding struct {
	Value   *Value[string]
	version uint64
	last    string
}

// Sync copies changes in either direction; call it once per frame.
func (b *EditorBinding) Sync(e interface {
	Text() string
	SetText(string)
}) bool {
	if ver := b.Value.Version(); ver != b.version {
		b.last, b.version = b.Value.snapshot()
		if e.Text() != b.last {
			e.SetText(b.last)
		}
		return true
	}
	if t := e.Text(); t != b.last {
		b.Value.Set(t)
		b.last, b.version = b.Value.snapshot()
		if b.last != t {
			e.SetText(b.last)
		}
		return true
	}
	return false
}
