// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"reflect"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
)

// Route is a page in a Navigator: a name and an optional argument.
type Route struct {
	Name string
	Arg  any
}

// Navigator is a stack of pages with animated transitions between them.
type Navigator struct {
	stack []Route
	prev  Route
	dir   int // 1 push, -1 pop, 0 replace
	start time.Time
	moved bool
}

// NewNavigator returns a navigator showing the route named home.
func NewNavigator(home string) *Navigator { return &Navigator{stack: []Route{{Name: home}}} }

// Current returns the page on top.
func (n *Navigator) Current() Route {
	if len(n.stack) == 0 {
		return Route{}
	}
	return n.stack[len(n.stack)-1]
}

// Depth returns the number of pages on the stack.
func (n *Navigator) Depth() int { return len(n.stack) }

// CanPop reports whether there is a page to go back to.
func (n *Navigator) CanPop() bool { return len(n.stack) > 1 }

func (n *Navigator) begin(dir int) {
	n.prev = n.Current()
	n.dir = dir
	n.moved = true
}

// Push shows a new page on top.
func (n *Navigator) Push(name string, arg any) {
	n.begin(1)
	n.stack = append(n.stack, Route{name, arg})
}

// Pop goes back one page and reports whether it did.
func (n *Navigator) Pop() bool {
	if !n.CanPop() {
		return false
	}
	n.begin(-1)
	n.stack = n.stack[:len(n.stack)-1]
	return true
}

// Replace swaps the top page, for example when switching sections.
func (n *Navigator) Replace(name string, arg any) {
	if c := n.Current(); c.Name == name && reflect.DeepEqual(c.Arg, arg) {
		return
	}
	n.begin(0)
	if len(n.stack) == 0 {
		n.stack = append(n.stack, Route{})
	}
	n.stack[len(n.stack)-1] = Route{name, arg}
}

// Reset clears the stack and shows home.
func (n *Navigator) Reset(home string) {
	n.begin(-1)
	n.stack = append(n.stack[:0], Route{Name: home})
}

// Transition selects how pages animate.
type Transition uint8

const (
	// SharedAxis slides pages sideways a little while cross-fading.
	SharedAxis Transition = iota
	// Fade cross-fades pages in place.
	Fade
	// SlideOver slides new pages over old ones from the end edge, as on
	// phones.
	SlideOver
	// NoTransition switches instantly.
	NoTransition
)

// NavigatorStyle draws the current page of a Navigator.
type NavigatorStyle struct {
	State      *Navigator
	Page       func(gtx layout.Context, r Route) layout.Dimensions
	Transition Transition
	th         *Theme
}

// NavigatorView returns a view of n; page draws a route.
func NavigatorView(th *Theme, n *Navigator, page func(gtx layout.Context, r Route) layout.Dimensions) NavigatorStyle {
	return NavigatorStyle{State: n, Page: page, th: th}
}

// Layout draws the page, animating changes. Alt+Left and the Android back
// button pop the stack.
func (s NavigatorStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	n := s.State
	// On the first page, leave the Android back button to the system, which
	// closes the app.
	// While an overlay is open, the key belongs to the overlay.
	for n.CanPop() && !th.overlayActive(gtx) {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameBack},
			key.Filter{Name: key.NameLeftArrow, Required: key.ModAlt},
		)
		if !ok {
			break
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			n.Pop()
		}
	}
	if n.moved {
		n.moved = false
		n.start = gtx.Now
	}
	dur := th.Motion.Slow
	t := float32(1)
	if s.Transition != NoTransition && !n.start.IsZero() && dur > 0 {
		t = clamp01(float32(gtx.Now.Sub(n.start)) / float32(dur))
		if t < 1 {
			s.th.invalidate(gtx, op.InvalidateCmd{})
		}
	}
	size := gtx.Constraints.Max
	if t >= 1 {
		return s.Page(gtx, n.Current())
	}
	e := EaseInOutCubic(t)
	w := float32(size.X)
	dir, side := float32(n.dir), float32(1)
	if isRTL(gtx) {
		dir, side = -dir, -1
	}
	layer := func(r Route, dx, opacity float32, shadow bool) {
		st := op.Offset(image.Pt(int(dx), 0)).Push(gtx.Ops)
		o := paint.PushOpacity(gtx.Ops, clamp01(opacity))
		if shadow {
			Shadow(gtx, th, image.Rectangle{Max: size}, 0, High)
			paint.FillShape(gtx.Ops, th.Scheme.Background, clip.Rect{Max: size}.Op())
		}
		cg := gtx
		cg.Constraints = layout.Exact(size)
		s.Page(cg, r)
		o.Pop()
		st.Pop()
	}
	cl := clip.Rect{Max: size}.Push(gtx.Ops)
	defer cl.Pop()
	switch s.Transition {
	case Fade:
		layer(n.prev, 0, 1-e, false)
		layer(n.Current(), 0, e, false)
	case SlideOver:
		if n.dir >= 0 {
			layer(n.prev, -0.25*w*e*side, 1, false)
			layer(n.Current(), w*(1-e)*side, 1, true)
		} else {
			layer(n.Current(), -0.25*w*(1-e)*side, 1, false)
			layer(n.prev, w*e*side, 1, true)
		}
	default:
		d := float32(gtx.Dp(30))
		if n.dir == 0 {
			d = 0
		}
		// Outgoing fades out in the first half, incoming in the second.
		out := clamp01(1 - t*2)
		in := clamp01(t*2 - 1)
		in = EaseOutCubic(in)
		layer(n.prev, -d*dir*e, out, false)
		sc := 0.98 + 0.02*in
		if n.dir == 0 {
			c := f32.Pt(w/2, float32(size.Y)/2)
			tr := op.Affine(f32.Affine2D{}.Scale(c, f32.Pt(sc, sc))).Push(gtx.Ops)
			layer(n.Current(), 0, in, false)
			tr.Pop()
		} else {
			layer(n.Current(), d*dir*(1-e), in, false)
		}
	}
	return layout.Dimensions{Size: size}
}

// ScaffoldStyle is an app frame that adapts navigation to the window
// width: a bottom bar on phones, a rail on tablets and a sidebar on
// desktops.
type ScaffoldStyle struct {
	State        *Tabs
	Destinations []Destination
	// Title heads the sidebar.
	Title string
	// TopBar, if set, is drawn above the content.
	TopBar layout.Widget
	// Content draws the selected destination.
	Content layout.Widget
	// SidebarWidth is the width of the expanded sidebar.
	SidebarWidth unit.Dp
	// Force, if not nil, picks a layout regardless of width.
	Force *WindowClass
	th    *Theme
}

// Scaffold returns an adaptive app frame.
func Scaffold(th *Theme, state *Tabs, content layout.Widget, items ...Destination) ScaffoldStyle {
	return ScaffoldStyle{State: state, Destinations: items, Content: content, SidebarWidth: 240, th: th}
}

// Layout fills the available space.
func (s ScaffoldStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	class := Breakpoint(gtx)
	if s.Force != nil {
		class = *s.Force
	}
	size := gtx.Constraints.Max
	paint.FillShape(gtx.Ops, sc.Background, clip.Rect{Max: size}.Op())
	main := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if s.TopBar == nil {
					return layout.Dimensions{}
				}
				return s.TopBar(gtx)
			}),
			layout.Flexed(1, s.Content),
		)
	}
	switch class {
	case CompactWindow:
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Flexed(1, main),
			layout.Rigid(NavigationBar(th, s.State, s.Destinations...).Layout),
		)
	case MediumWindow:
		return flexRow(gtx, layout.Flex{},
			layout.Rigid(NavigationRail(th, s.State, s.Destinations...).Layout),
			layout.Flexed(1, main),
		)
	}
	return flexRow(gtx, layout.Flex{},
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			w := gtx.Dp(s.SidebarWidth)
			h := gtx.Constraints.Max.Y
			paint.FillShape(gtx.Ops, sc.Surface, clip.Rect{Max: image.Pt(w, h)}.Op())
			paint.FillShape(gtx.Ops, sc.Border, endLine(gtx, w, h).Op())
			s.State.update(gtx, len(s.Destinations))
			cg := gtx
			cg.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, h)}
			layout.UniformInset(12).Layout(cg, func(gtx layout.Context) layout.Dimensions {
				var rows []layout.Widget
				if s.Title != "" {
					rows = append(rows, func(gtx layout.Context) layout.Dimensions {
						return startInset(gtx, layout.Inset{Left: 8, Top: 6, Bottom: 14}).Layout(gtx, Text(th, Heading, s.Title).Layout)
					})
				}
				for i, d := range s.Destinations {
					i, d := i, d
					rows = append(rows, func(gtx layout.Context) layout.Dimensions {
						ni := NavItem(th, &s.State.clicks[i], d.Icon, d.Label, i == s.State.Selected)
						ni.Badge = d.Badge
						return ni.Layout(gtx)
					})
				}
				return Column(gtx, 2, rows...)
			})
			return layout.Dimensions{Size: image.Pt(w, h)}
		}),
		layout.Flexed(1, main),
	)
}
