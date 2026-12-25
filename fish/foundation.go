// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"sync"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"
)

// rootState is what Theme.Root learns about the window each frame.
type rootState struct {
	active    bool
	size      image.Point
	pointer   f32.Point
	lastPress time.Time
	presses   uint64
	tag       int
}

// Root lays out the window content w. It is optional but recommended: it
// applies the theme's text direction, lets popups flip when they would
// leave the window, and lets focus rings show only for keyboard focus.
// Call it once per frame with the window's full constraints.
func (th *Theme) Root(gtx layout.Context, w layout.Widget) layout.Dimensions {
	r := &th.root
	r.active = true
	r.size = gtx.Constraints.Max
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &r.tag, Kinds: pointer.Press | pointer.Move | pointer.Drag})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok {
			r.pointer = e.Position
			if e.Kind == pointer.Press {
				r.lastPress = gtx.Now
				r.presses++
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
	Dates                                                      DateLabels
}

// Built-in Strings.
var (
	EnglishStrings = Strings{
		Select: "Select…", PickDate: "Pick a date", PickTime: "Pick a time", Done: "Done",
		Close: "Close", Search: "Search", NoResults: "No results", AM: "AM", PM: "PM",
		Required: "This field is required.", TooShort: "Use at least %d characters.",
		InvalidEmail: "Enter a valid email address.", Invalid: "This value is not valid.",
		PreviousMonth: "Previous month", NextMonth: "Next month",
		Hue: "Hue", SaturationBrightness: "Saturation and brightness",
		Reorder: "Reorder", Actions: "Actions", Previous: "Previous", Next: "Next",
		Dates: EnglishDates,
	}
	ChineseStrings = Strings{
		Select: "請選擇…", PickDate: "選擇日期", PickTime: "選擇時間", Done: "完成",
		Close: "關閉", Search: "搜尋", NoResults: "沒有結果", AM: "上午", PM: "下午",
		Required: "此欄位為必填。", TooShort: "請至少輸入 %d 個字元。",
		InvalidEmail: "請輸入有效的電子郵件地址。", Invalid: "此值無效。",
		PreviousMonth: "上個月", NextMonth: "下個月",
		Hue: "色相", SaturationBrightness: "飽和度與亮度",
		Reorder: "重新排序", Actions: "動作", Previous: "上一個", Next: "下一個",
		Dates: ChineseDates,
	}
)

// Density scales the height of controls.
type Density uint8

const (
	// Comfortable is the default spacing.
	Comfortable Density = iota
	// Compact shrinks controls for dense, data-heavy screens.
	Compact
)

func (th *Theme) dense(v unit.Dp) unit.Dp {
	if th.Density == Compact {
		return v * 0.84
	}
	return v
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
