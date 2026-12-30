// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"strings"
	"time"

	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
)

// Shortcut is a key together with the modifiers held with it, such as
// Ctrl+S. Letters are named in upper case, as Gio names them: "S", not
// "s". Use key.ModShortcut for the platform's command modifier, Ctrl or
// Cmd.
//
// Experimental, like Shortcuts.
type Shortcut struct {
	Modifiers key.Modifiers
	Name      key.Name
}

// String writes the shortcut as menus show it: "Ctrl+Shift+S", or "⇧⌘S"
// where the command modifier is Cmd.
func (s Shortcut) String() string {
	apple := key.ModShortcut == key.ModCommand
	var b strings.Builder
	type mod struct {
		m          key.Modifiers
		word, sign string
	}
	for _, m := range [...]mod{
		{key.ModCtrl, "Ctrl", "⌃"},
		{key.ModAlt, "Alt", "⌥"},
		{key.ModShift, "Shift", "⇧"},
		{key.ModSuper, "Super", "◆"},
		{key.ModCommand, "Cmd", "⌘"},
	} {
		if s.Modifiers&m.m == 0 {
			continue
		}
		if apple {
			b.WriteString(m.sign)
		} else {
			b.WriteString(m.word)
			b.WriteByte('+')
		}
	}
	name := string(s.Name)
	if !apple {
		switch s.Name {
		case key.NameReturn, key.NameEnter:
			name = "Enter"
		case key.NameEscape:
			name = "Esc"
		case key.NameDeleteBackward:
			name = "Backspace"
		case key.NameDeleteForward:
			name = "Delete"
		case key.NameHome:
			name = "Home"
		case key.NameEnd:
			name = "End"
		case key.NamePageUp:
			name = "PageUp"
		case key.NamePageDown:
			name = "PageDown"
		}
	}
	b.WriteString(name)
	return b.String()
}

// ShortcutKind says what happened to a shortcut. Experimental, like
// Shortcuts.
type ShortcutKind uint8

const (
	// ShortcutPress: a command's key was pressed. Holding the key
	// repeats it at the keyboard's repeat rate.
	ShortcutPress ShortcutKind = iota
	// ShortcutHold: a spring key went down. Switch to its tool, for now.
	ShortcutHold
	// ShortcutTap: a spring key came up soon after it went down. Keep its
	// tool, as if a plain key had chosen it.
	ShortcutTap
	// ShortcutRelease: a spring key came up after being held. Switch
	// back to the tool from before ShortcutHold.
	ShortcutRelease
)

// ShortcutEvent is one use of a shortcut. Experimental, like Shortcuts.
type ShortcutEvent struct {
	ID   string
	Kind ShortcutKind
}

// Shortcuts holds the keyboard shortcuts of a window: command keys, such
// as Ctrl+Z for undo, and spring keys, which choose a tool while held,
// such as Space for the hand tool. The zero value is empty; Add and
// AddSpring fill it.
//
// Experimental: Shortcut, Shortcuts, ShortcutEvent, ShortcutKind and
// Theme.TakesText may change or be removed in any minor release of Fish
// v1; the v1 compatibility promise does not cover them. See
// docs/rfc/creative-tools.md.
//
// Call Update once per frame, inside Theme.Root and after laying out the
// window's content, so a focused widget that uses a key itself, such as
// a button that Space presses, keeps it. While a text field has focus,
// keys without Ctrl, Cmd, Alt or Super are typing, not shortcuts.
type Shortcuts struct {
	// TapTime is how quickly a spring key must come up to count as a tap.
	// Zero means 250 ms.
	TapTime time.Duration

	binds   []shortcutBind
	events  []ShortcutEvent
	filters []event.Filter
}

type shortcutBind struct {
	id     string
	keys   []Shortcut
	spring bool
	down   bool      // spring key held
	since  time.Time // when it went down
	upAt   time.Time // when it came up, while the release is pending
	reset  bool      // Reset ended the hold
}

// shortcutRepeatGap is how long a released spring key waits before it
// counts as up. X11 repeats a held key as release-press pairs that
// arrive together, and the wait hides them.
const shortcutRepeatGap = 30 * time.Millisecond

// Add binds a command to one or more shortcuts, replacing the shortcuts
// it had. Update reports ShortcutPress for each press.
func (s *Shortcuts) Add(id string, keys ...Shortcut) {
	s.set(id, keys, false)
}

// AddSpring binds a spring-loaded tool to one or more keys, replacing
// the keys it had. Holding the key reports ShortcutHold and, when it
// comes up, ShortcutRelease; pressing and releasing it quickly reports
// ShortcutHold and then ShortcutTap. Modifiers pressed while it is held
// do not end the hold.
func (s *Shortcuts) AddSpring(id string, keys ...Shortcut) {
	s.set(id, keys, true)
}

func (s *Shortcuts) set(id string, keys []Shortcut, spring bool) {
	keys = append([]Shortcut(nil), keys...)
	for i := range s.binds {
		if s.binds[i].id == id {
			b := &s.binds[i]
			b.keys, b.spring = keys, spring
			return
		}
	}
	s.binds = append(s.binds, shortcutBind{id: id, keys: keys, spring: spring})
}

// Remove drops a command or spring key.
func (s *Shortcuts) Remove(id string) {
	for i := range s.binds {
		if s.binds[i].id == id {
			s.binds = append(s.binds[:i], s.binds[i+1:]...)
			return
		}
	}
}

// Keys returns the shortcuts bound to id.
func (s *Shortcuts) Keys(id string) []Shortcut {
	if b := s.bind(id); b != nil {
		return b.keys
	}
	return nil
}

// Label returns the first shortcut of id as menus show it, for
// MenuItem.Shortcut, or "" when id has none.
func (s *Shortcuts) Label(id string) string {
	if b := s.bind(id); b != nil && len(b.keys) > 0 {
		return b.keys[0].String()
	}
	return ""
}

// Held reports whether the spring key id is held down.
func (s *Shortcuts) Held(id string) bool {
	b := s.bind(id)
	return b != nil && b.down
}

// Reset ends every hold, as if the spring keys came up after being
// held; the next Update reports ShortcutRelease for each. Call it when
// the window loses focus, from app.ConfigEvent, since a key that comes
// up in another window never reaches this one.
func (s *Shortcuts) Reset() {
	for i := range s.binds {
		if b := &s.binds[i]; b.down {
			b.reset = true
		}
	}
}

func (s *Shortcuts) bind(id string) *shortcutBind {
	for i := range s.binds {
		if s.binds[i].id == id {
			return &s.binds[i]
		}
	}
	return nil
}

// commandMods are the modifiers that make a key a command even while a
// text field has focus.
const commandMods = key.ModCtrl | key.ModCommand | key.ModAlt | key.ModSuper

// Update handles this frame's shortcut keys and returns what happened,
// in order. The slice is reused by the next call.
func (s *Shortcuts) Update(gtx layout.Context, th *Theme) []ShortcutEvent {
	s.events = s.events[:0]
	typing := false
	if th != nil {
		typing, th.typing = th.typing, false
	}
	tap := s.TapTime
	if tap <= 0 {
		tap = 250 * time.Millisecond
	}
	s.filters = s.filters[:0]
	for i := range s.binds {
		b := &s.binds[i]
		for _, k := range b.keys {
			if typing && k.Modifiers&commandMods == 0 && !b.down {
				continue
			}
			f := key.Filter{Name: k.Name, Required: k.Modifiers}
			if b.spring {
				// Shift, Ctrl and the rest may come and go while the
				// key is held, and the release carries them.
				f.Optional = ^k.Modifiers
			}
			s.filters = append(s.filters, f)
		}
	}
	for len(s.filters) > 0 {
		ev, ok := gtx.Event(s.filters...)
		if !ok {
			break
		}
		e, ok := ev.(key.Event)
		if !ok {
			continue
		}
		b := s.match(e, typing)
		if b == nil {
			continue
		}
		switch {
		case !b.spring:
			if e.State == key.Press {
				s.events = append(s.events, ShortcutEvent{ID: b.id, Kind: ShortcutPress})
			}
		case e.State == key.Press:
			switch {
			case !b.upAt.IsZero():
				// A repeat, or pressed again at once: still held.
				b.upAt = time.Time{}
			case !b.down:
				b.down, b.since, b.reset = true, gtx.Now, false
				s.events = append(s.events, ShortcutEvent{ID: b.id, Kind: ShortcutHold})
			}
			// Other presses while held are the keyboard's repeats.
		case b.down && b.upAt.IsZero():
			b.upAt = gtx.Now
		}
	}
	// Finish the releases that waited out the repeat gap, and the holds
	// that Reset ended.
	for i := range s.binds {
		b := &s.binds[i]
		if !b.down {
			continue
		}
		switch {
		case b.reset:
			b.down, b.reset, b.upAt = false, false, time.Time{}
			s.events = append(s.events, ShortcutEvent{ID: b.id, Kind: ShortcutRelease})
		case !b.upAt.IsZero():
			due := b.upAt.Add(shortcutRepeatGap)
			if gtx.Now.Before(due) {
				gtx.Execute(op.InvalidateCmd{At: due})
				continue
			}
			kind := ShortcutRelease
			if b.upAt.Sub(b.since) < tap {
				kind = ShortcutTap
			}
			b.down, b.upAt = false, time.Time{}
			s.events = append(s.events, ShortcutEvent{ID: b.id, Kind: kind})
		}
	}
	return s.events
}

// match finds the binding of a key event: the command or spring key with
// exactly these modifiers, or a held spring key coming up.
func (s *Shortcuts) match(e key.Event, typing bool) *shortcutBind {
	var loose *shortcutBind
	for i := range s.binds {
		b := &s.binds[i]
		for _, k := range b.keys {
			if k.Name != e.Name {
				continue
			}
			if typing && k.Modifiers&commandMods == 0 && !b.down {
				continue
			}
			if e.Modifiers == k.Modifiers {
				if !b.spring || e.State == key.Press || b.down {
					return b
				}
			}
			if b.spring && e.Modifiers&k.Modifiers == k.Modifiers && (b.down || e.State == key.Press) && loose == nil {
				loose = b
			}
		}
	}
	return loose
}

// TakesText tells the Theme that tag takes typed text, such as your own
// widget.Editor, and has focus if gtx says so. Call it each frame while
// laying the editor out; Fish's own text fields do. While such a tag has
// focus, Shortcuts leave keys without Ctrl, Cmd, Alt or Super alone.
//
// Experimental, like Shortcuts: it may change or be removed in any minor
// release of Fish v1.
func (th *Theme) TakesText(gtx layout.Context, tag event.Tag) {
	if gtx.Focused(tag) {
		th.typing = true
	}
}
