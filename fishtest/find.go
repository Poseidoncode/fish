// SPDX-License-Identifier: Apache-2.0

package fishtest

import (
	"fmt"
	"image"
	"strings"

	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/semantic"
)

// Matcher selects nodes of the semantic tree.
type Matcher interface {
	match(n *input.SemanticNode) bool
	String() string
}

type matcherFunc struct {
	f    func(n *input.SemanticNode) bool
	desc string
}

func (m matcherFunc) match(n *input.SemanticNode) bool { return m.f(n) }
func (m matcherFunc) String() string                   { return m.desc }

// Name matches nodes whose accessible name is exactly name.
func Name(name string) Matcher {
	return matcherFunc{func(n *input.SemanticNode) bool { return n.Desc.Label == name }, fmt.Sprintf("name %q", name)}
}

// Contains matches nodes whose name contains s.
func Contains(s string) Matcher {
	return matcherFunc{func(n *input.SemanticNode) bool { return strings.Contains(n.Desc.Label, s) }, fmt.Sprintf("name containing %q", s)}
}

// Description matches nodes whose accessible description contains s,
// such as an icon button's.
func Description(s string) Matcher {
	return matcherFunc{func(n *input.SemanticNode) bool { return strings.Contains(n.Desc.Description, s) }, fmt.Sprintf("description containing %q", s)}
}

// Role matches nodes of a role: "button", "checkbox", "editor",
// "radio", "switch" or "" for other nodes.
func Role(role string) Matcher {
	return matcherFunc{func(n *input.SemanticNode) bool { return roleOf(n.Desc.Class) == role }, fmt.Sprintf("role %q", role)}
}

// Selected matches selected or checked nodes.
func Selected() Matcher {
	return matcherFunc{func(n *input.SemanticNode) bool { return n.Desc.Selected }, "selected"}
}

// Enabled matches nodes that are not disabled.
func Enabled() Matcher {
	return matcherFunc{func(n *input.SemanticNode) bool { return !n.Desc.Disabled }, "enabled"}
}

// All matches nodes that every m matches.
func All(m ...Matcher) Matcher {
	var desc []string
	for _, x := range m {
		desc = append(desc, x.String())
	}
	return matcherFunc{func(n *input.SemanticNode) bool {
		for _, x := range m {
			if !x.match(n) {
				return false
			}
		}
		return true
	}, strings.Join(desc, ", ")}
}

func roleOf(c semantic.ClassOp) string {
	switch c {
	case semantic.Button:
		return "button"
	case semantic.CheckBox:
		return "checkbox"
	case semantic.Editor:
		return "editor"
	case semantic.RadioButton:
		return "radio"
	case semantic.Switch:
		return "switch"
	}
	return ""
}

// tree returns the semantic tree of the last frame.
func (w *Window) tree() []input.SemanticNode {
	if w.stale || w.nodes == nil {
		w.nodes = w.router.AppendSemantics(w.nodes[:0])
		w.stale = false
		w.treeGen++
	}
	return w.nodes
}

// walk visits the nodes below root in reading order: depth first, in the
// order the widgets were laid out.
func walk(nodes []input.SemanticNode, root *input.SemanticNode, visit func(n *input.SemanticNode) bool) bool {
	for i := range root.Children {
		c := &root.Children[i]
		if !visit(c) || !walk(nodes, c, visit) {
			return false
		}
	}
	return true
}

func (w *Window) search(within input.SemanticID, m Matcher, all bool) []input.SemanticNode {
	return w.searchIn(within, m, all, true)
}

// searchIn finds nodes; with visibleOnly false it includes nodes laid
// out outside the window, such as the rest of a long page.
func (w *Window) searchIn(within input.SemanticID, m Matcher, all, visibleOnly bool) []input.SemanticNode {
	nodes := w.tree()
	if len(nodes) == 0 {
		return nil
	}
	root := &nodes[0]
	if within != 0 {
		root = nil
		walk(nodes, &nodes[0], func(n *input.SemanticNode) bool {
			if n.ID == within {
				root = n
				return false
			}
			return true
		})
		if root == nil {
			return nil
		}
	}
	var found []input.SemanticNode
	visible := image.Rectangle{Max: w.Size()}
	walk(nodes, root, func(n *input.SemanticNode) bool {
		if m.match(n) && (!visibleOnly || !n.Desc.Bounds.Intersect(visible).Empty()) {
			found = append(found, *n)
			return all
		}
		return true
	})
	return found
}

// Element is a control found by a Matcher. It finds its node again
// before each action, so it stays valid while the window changes, as
// long as the match does.
type Element struct {
	w      *Window
	within input.SemanticID
	m      Matcher
	index  int
	// all, if set, is shared by the elements of one FindAll: the matches
	// of the tree it was made from, so reading every element doesn't
	// search the tree once per element.
	all *matches
}

// matches are the nodes a search found in one version of the tree.
type matches struct {
	gen   uint64
	found []input.SemanticNode
}

// Find waits for a visible control named name and returns it. It fails
// the test when none appears within the timeout.
func (w *Window) Find(name string) *Element {
	w.t.Helper()
	return w.FindBy(Name(name))
}

// WaitFor waits until a control named name is visible.
func (w *Window) WaitFor(name string) {
	w.t.Helper()
	w.Find(name)
}

// FindBy waits for the first visible control that m matches.
func (w *Window) FindBy(m Matcher) *Element {
	w.t.Helper()
	e := &Element{w: w, m: m}
	w.Wait(m.String(), func() bool { _, ok := e.node(); return ok })
	return e
}

// Query returns the first visible control that m matches, without
// waiting and without failing the test.
func (w *Window) Query(m Matcher) (*Element, bool) {
	e := &Element{w: w, m: m}
	_, ok := e.node()
	return e, ok
}

// Has reports whether a control named name is visible now.
func (w *Window) Has(name string) bool {
	_, ok := w.Query(Name(name))
	return ok
}

// WaitGone waits until no visible control is named name.
func (w *Window) WaitGone(name string) {
	w.t.Helper()
	w.Wait(fmt.Sprintf("%q to go away", name), func() bool { return !w.Has(name) })
}

// FindAll returns every visible control that m matches now, in reading
// order.
func (w *Window) FindAll(m Matcher) []*Element {
	return findAll(w, 0, m)
}

func findAll(w *Window, within input.SemanticID, m Matcher) []*Element {
	found := w.search(within, m, true)
	all := &matches{gen: w.treeGen, found: found}
	els := make([]*Element, len(found))
	for i := range els {
		els[i] = &Element{w: w, within: within, m: m, index: i, all: all}
	}
	return els
}

func (e *Element) node() (input.SemanticNode, bool) {
	var found []input.SemanticNode
	if a := e.all; a != nil {
		e.w.tree() // rebuilt if a frame ran since
		if a.gen != e.w.treeGen {
			a.found, a.gen = e.w.search(e.within, e.m, true), e.w.treeGen
		}
		found = a.found
	} else {
		found = e.w.search(e.within, e.m, e.index > 0)
	}
	if e.index >= len(found) {
		return input.SemanticNode{}, false
	}
	return found[e.index], true
}

func (e *Element) must() input.SemanticNode {
	e.w.t.Helper()
	n, ok := e.node()
	if !ok {
		e.w.Wait(e.m.String(), func() bool { _, ok := e.node(); return ok })
		n, _ = e.node()
	}
	return n
}

// Find waits for a control inside e named name.
func (e *Element) Find(name string) *Element {
	e.w.t.Helper()
	return e.FindBy(Name(name))
}

// FindBy waits for the first control inside e that m matches.
func (e *Element) FindBy(m Matcher) *Element {
	e.w.t.Helper()
	inner := &Element{w: e.w, within: e.must().ID, m: m}
	e.w.Wait(m.String()+" inside "+e.m.String(), func() bool { _, ok := inner.node(); return ok })
	return inner
}

// FindAll returns the controls inside e that m matches.
func (e *Element) FindAll(m Matcher) []*Element {
	return findAll(e.w, e.must().ID, m)
}

// Exists reports whether the element is visible now.
func (e *Element) Exists() bool { _, ok := e.node(); return ok }

// Name returns the accessible name.
func (e *Element) Name() string { e.w.t.Helper(); return e.must().Desc.Label }

// Description returns the accessible description, such as a slider's
// value.
func (e *Element) Description() string { e.w.t.Helper(); return e.must().Desc.Description }

// Role returns "button", "checkbox", "editor", "radio", "switch" or "".
func (e *Element) Role() string { e.w.t.Helper(); return roleOf(e.must().Desc.Class) }

// Selected reports whether the control is selected or checked.
func (e *Element) Selected() bool { e.w.t.Helper(); return e.must().Desc.Selected }

// Disabled reports whether the control is disabled.
func (e *Element) Disabled() bool { e.w.t.Helper(); return e.must().Desc.Disabled }

// Bounds returns the control's area in pixels.
func (e *Element) Bounds() image.Rectangle { e.w.t.Helper(); return e.must().Desc.Bounds }

// Center returns the middle of the control, in pixels.
func (e *Element) Center() image.Point {
	e.w.t.Helper()
	b := e.Bounds()
	return b.Min.Add(b.Max).Div(2)
}

// signature changes when the semantic tree or its layout does.
func (w *Window) signature() string {
	var b strings.Builder
	nodes := w.tree()
	if len(nodes) == 0 {
		return ""
	}
	walk(nodes, &nodes[0], func(n *input.SemanticNode) bool {
		fmt.Fprintf(&b, "%s%v;", n.Desc.Label, n.Desc.Bounds)
		return true
	})
	return b.String()
}

// Dump returns the visible semantic tree as indented text, one node per
// line, for test failures and debugging.
func (w *Window) Dump() string {
	nodes := w.tree()
	if len(nodes) == 0 {
		return "(empty)"
	}
	var b strings.Builder
	var rec func(n *input.SemanticNode, depth int)
	rec = func(n *input.SemanticNode, depth int) {
		d := n.Desc
		if d.Label != "" || d.Description != "" || d.Class != semantic.Unknown {
			fmt.Fprintf(&b, "%s- ", strings.Repeat("  ", depth))
			if r := roleOf(d.Class); r != "" {
				b.WriteString(r + " ")
			}
			fmt.Fprintf(&b, "%q", d.Label)
			if d.Description != "" {
				fmt.Fprintf(&b, " (%s)", d.Description)
			}
			if d.Selected {
				b.WriteString(" selected")
			}
			if d.Disabled {
				b.WriteString(" disabled")
			}
			b.WriteByte('\n')
			depth++
		}
		for i := range n.Children {
			rec(&n.Children[i], depth)
		}
	}
	rec(&nodes[0], 0)
	return b.String()
}

// ScrollTo scrolls the area in the middle of the window down, then up,
// until a control named name shows, and returns it. Lists draw only
// the rows they show, so a control further down isn't found until then.
func (w *Window) ScrollTo(name string) *Element {
	w.t.Helper()
	return w.scrollTo(image.Rectangle{Max: w.Size()}, Name(name))
}

// ScrollTo scrolls the area under e, such as a list, until a control
// named name shows.
func (e *Element) ScrollTo(name string) *Element {
	e.w.t.Helper()
	return e.w.scrollTo(e.Bounds(), Name(name))
}

// ScrollToBy is ScrollTo for any Matcher.
func (w *Window) ScrollToBy(m Matcher) *Element {
	w.t.Helper()
	return w.scrollTo(image.Rectangle{Max: w.Size()}, m)
}

func (w *Window) scrollTo(area image.Rectangle, m Matcher) *Element {
	w.t.Helper()
	at := area.Intersect(image.Rectangle{Max: w.Size()})
	mid := at.Min.Add(at.Max).Div(2)
	step := float32(max(at.Dy()/3, 1))
	for _, dir := range []float32{1, -1} {
		for range 200 {
			if found := w.searchIn(0, m, false, false); len(found) > 0 {
				// Laid out, perhaps outside the window.
				e := &Element{w: w, m: m}
				for range 50 {
					if _, ok := e.node(); ok {
						break
					}
					b := found[0].Desc.Bounds
					dy := float32(b.Min.Y - at.Max.Y + 1)
					if b.Max.Y <= 0 {
						dy = float32(b.Max.Y - 1)
					}
					w.ScrollAt(mid, 0, dy)
					if found = w.searchIn(0, m, false, false); len(found) == 0 {
						break
					}
				}
				if e.Exists() {
					e.ScrollIntoView()
					return e
				}
			}
			before := w.signature()
			w.ScrollAt(mid, 0, dir*step)
			if w.signature() == before {
				break
			}
		}
	}
	w.t.Fatalf("fishtest: scrolled the whole area without finding %s\n%s", m, w.Dump())
	return nil
}
