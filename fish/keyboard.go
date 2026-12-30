// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
)

// navMove is one navigation key press.
type navMove struct {
	X, Y     int  // arrow direction, not mirrored for right-to-left
	Page     int  // PageUp is -1, PageDown is 1
	Big      bool // Shift held
	Home     bool
	End      bool
	Activate bool // Enter or Space
}

// navKeys returns the navigation keys pressed while tag has focus. The
// tag also becomes focusable.
func navKeys(gtx layout.Context, tag event.Tag) []navMove {
	return navKeysOpt(gtx, tag, true)
}

// enterKeys is navKeys with Enter but not Space, which stays free for
// shortcuts such as a spring-loaded hand tool.
func enterKeys(gtx layout.Context, tag event.Tag) []navMove {
	return navKeysFilter(gtx, tag, true, false)
}

// arrowKeys is navKeys without Enter and Space, for widgets such as
// buttons that handle those themselves.
func arrowKeys(gtx layout.Context, tag event.Tag) []navMove {
	return navKeysOpt(gtx, tag, false)
}

func navKeysOpt(gtx layout.Context, tag event.Tag, activate bool) []navMove {
	return navKeysFilter(gtx, tag, activate, activate)
}

func navKeysFilter(gtx layout.Context, tag event.Tag, activate, space bool) []navMove {
	if !gtx.Focused(tag) {
		// Keys only reach the focused tag, so an unfocused one needs just
		// to stay focusable. This keeps unfocused widgets allocation-free.
		if activate {
			for {
				if _, ok := gtx.Event(key.FocusFilter{Target: tag}); !ok {
					break
				}
			}
		}
		return nil
	}
	var out []navMove
	filters := []event.Filter{
		key.Filter{Focus: tag, Name: key.NameLeftArrow, Optional: key.ModShift},
		key.Filter{Focus: tag, Name: key.NameRightArrow, Optional: key.ModShift},
		key.Filter{Focus: tag, Name: key.NameUpArrow, Optional: key.ModShift},
		key.Filter{Focus: tag, Name: key.NameDownArrow, Optional: key.ModShift},
		key.Filter{Focus: tag, Name: key.NameHome},
		key.Filter{Focus: tag, Name: key.NameEnd},
		key.Filter{Focus: tag, Name: key.NamePageUp},
		key.Filter{Focus: tag, Name: key.NamePageDown},
	}
	if activate {
		// The tag is ours alone, so make it focusable too.
		filters = append(filters,
			key.FocusFilter{Target: tag},
			key.Filter{Focus: tag, Name: key.NameReturn},
			key.Filter{Focus: tag, Name: key.NameEnter},
		)
		if space {
			filters = append(filters, key.Filter{Focus: tag, Name: key.NameSpace})
		}
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return out
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		m := navMove{Big: e.Modifiers.Contain(key.ModShift)}
		switch e.Name {
		case key.NameLeftArrow:
			m.X = -1
		case key.NameRightArrow:
			m.X = 1
		case key.NameUpArrow:
			m.Y = -1
		case key.NameDownArrow:
			m.Y = 1
		case key.NameHome:
			m.Home = true
		case key.NameEnd:
			m.End = true
		case key.NamePageUp:
			m.Page = -1
		case key.NamePageDown:
			m.Page = 1
		default:
			m.Activate = true
		}
		out = append(out, m)
	}
}

// valueStep applies a navigation move to a value in [0, 1]. Right and Up
// increase it.
func valueStep(v float32, m navMove, steps int) float32 {
	step := float32(0.01)
	if steps > 1 {
		step = 1 / float32(steps)
	}
	if m.Big || m.Page != 0 {
		step = max(step, 0.1)
	}
	switch {
	case m.Home:
		return 0
	case m.End:
		return 1
	case m.X > 0, m.Y < 0, m.Page < 0:
		return clamp01(v + step)
	case m.X < 0, m.Y > 0, m.Page > 0:
		return clamp01(v - step)
	}
	return v
}
