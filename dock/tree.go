// SPDX-License-Identifier: Apache-2.0

package dock

import (
	"errors"
	"slices"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
)

// Node is one part of a workspace: either a split of two nodes, side by
// side or stacked, or a group of panels shown as tabs. Nodes marshal to
// JSON, so a program can save the user's layout and restore it.
type Node struct {
	// A split has First and Second; Axis is layout.Horizontal for side
	// by side and layout.Vertical for stacked, and Ratio is First's share
	// of the space.
	Axis          layout.Axis `json:"axis,omitempty"`
	Ratio         float32     `json:"ratio,omitempty"`
	First, Second *Node       `json:",omitempty"`
	// A group has Panels, by ID, and shows the one at Active.
	Panels []string `json:"panels,omitempty"`
	Active int      `json:"active,omitempty"`

	split fish.Split
	tags  []tabTag // one per panel, kept with the group
	zones [zoneCount]zoneTag
}

// IsSplit reports whether n is a split, not a group.
func (n *Node) IsSplit() bool { return n.First != nil && n.Second != nil }

// Group returns a group of panels shown as tabs, the first in front.
func Group(panels ...string) *Node { return &Node{Panels: slices.Clone(panels)} }

// Row returns a split of a and b side by side, a taking ratio of the
// width; a ratio of 0 means half.
func Row(ratio float32, a, b *Node) *Node {
	return &Node{Axis: layout.Horizontal, Ratio: ratio, First: a, Second: b}
}

// Column returns a split of a above b, a taking ratio of the height; a
// ratio of 0 means half.
func Column(ratio float32, a, b *Node) *Node {
	return &Node{Axis: layout.Vertical, Ratio: ratio, First: a, Second: b}
}

// walk calls f for n and every node below it, parents first, with the
// node's parent.
func (n *Node) walk(parent *Node, f func(n, parent *Node) bool) bool {
	if n == nil {
		return true
	}
	if !f(n, parent) {
		return false
	}
	if n.IsSplit() {
		return n.First.walk(n, f) && n.Second.walk(n, f)
	}
	return true
}

// find returns the group that holds panel id, and its parent.
func (n *Node) find(id string) (group, parent *Node) {
	n.walk(nil, func(m, p *Node) bool {
		if !m.IsSplit() && slices.Contains(m.Panels, id) {
			group, parent = m, p
			return false
		}
		return true
	})
	return group, parent
}

// groups returns every group, in reading order.
func (n *Node) groups() []*Node {
	var out []*Node
	n.walk(nil, func(m, _ *Node) bool {
		if !m.IsSplit() {
			out = append(out, m)
		}
		return true
	})
	return out
}

// clean removes empty groups, replacing a split that lost a side with
// its other side, and clamps Active. It returns the new root, which is
// nil when no panel is left.
func clean(n *Node) *Node {
	if n == nil {
		return nil
	}
	if n.IsSplit() || n.First != nil || n.Second != nil {
		a, b := clean(n.First), clean(n.Second)
		switch {
		case a == nil:
			return b
		case b == nil:
			return a
		}
		n.First, n.Second = a, b
		n.Panels = nil
		return n
	}
	if len(n.Panels) == 0 {
		return nil
	}
	n.Active = max(0, min(n.Active, len(n.Panels)-1))
	return n
}

// Side is where a panel goes relative to a group when it is dropped.
type Side uint8

const (
	// Center adds the panel to the group's tabs.
	Center Side = iota
	// Left, Right, Top and Bottom split the group and put the panel on
	// that side.
	Left
	Right
	Top
	Bottom
)

// move takes panel id out of its group and puts it into target: as a
// tab before index at (or at the end, for a negative at) for Center, or
// in a new group beside target for the other sides. It returns the new
// root, or root unchanged when the move makes no sense.
func move(root *Node, id string, target *Node, side Side, at int) *Node {
	src, _ := root.find(id)
	if src == nil || target == nil || target.IsSplit() {
		return root
	}
	if src == target && side != Center && len(src.Panels) == 1 {
		return root // splitting a group by its only panel changes nothing
	}
	// Take the panel out.
	i := slices.Index(src.Panels, id)
	activeID := ""
	if len(src.Panels) > 0 {
		activeID = src.Panels[min(src.Active, len(src.Panels)-1)]
	}
	src.Panels = slices.Delete(src.Panels, i, i+1)
	src.tags = nil
	if j := slices.Index(src.Panels, activeID); j >= 0 {
		src.Active = j
	} else {
		src.Active = min(i, max(0, len(src.Panels)-1))
	}
	if side == Center {
		if src == target && i < at {
			at-- // at counted the panel taken out
		}
		if at < 0 || at > len(target.Panels) {
			at = len(target.Panels)
		}
		target.Panels = slices.Insert(target.Panels, at, id)
		target.Active = at
		target.tags = nil
		return clean(root)
	}
	// A new group beside target: target's node becomes a split.
	moved := Group(id)
	old := &Node{Panels: target.Panels, Active: target.Active}
	*target = Node{Ratio: 0.5}
	switch side {
	case Left:
		target.Axis, target.First, target.Second, target.Ratio = layout.Horizontal, moved, old, 0.3
	case Right:
		target.Axis, target.First, target.Second, target.Ratio = layout.Horizontal, old, moved, 0.7
	case Top:
		target.Axis, target.First, target.Second, target.Ratio = layout.Vertical, moved, old, 0.3
	case Bottom:
		target.Axis, target.First, target.Second, target.Ratio = layout.Vertical, old, moved, 0.7
	}
	return clean(root)
}

// Save returns the layout as JSON.
func (w *Workspace) Save() ([]byte, error) {
	w.syncRatios()
	return w.marshal()
}

// Load replaces the layout with one that Save returned. Panels whose IDs
// are not in known are dropped, so a layout saved by an older version of
// the program can't show a panel that is gone; with no known IDs, every
// panel is kept.
func (w *Workspace) Load(data []byte, known ...string) error {
	root, floating, err := unmarshal(data)
	if err != nil {
		return err
	}
	if root == nil && len(floating) == 0 {
		return errors.New("dock: empty layout")
	}
	seen := map[string]bool{}
	ok := true
	keepKnown := func(n, _ *Node) bool {
		if (n.First == nil) != (n.Second == nil) {
			ok = false
		}
		if n.Ratio < 0 || n.Ratio > 1 {
			n.Ratio = 0
		}
		keep := n.Panels[:0]
		for _, id := range n.Panels {
			if seen[id] || len(known) > 0 && !slices.Contains(known, id) {
				continue // twice, or unknown
			}
			seen[id] = true
			keep = append(keep, id)
		}
		n.Panels = keep
		return true
	}
	root.walk(nil, keepKnown)
	if !ok {
		return errors.New("dock: a split with one side")
	}
	w.Root = clean(root)
	w.Floating = w.Floating[:0]
	for _, f := range floating {
		keepKnown(f.Group, nil)
		if len(f.Group.Panels) > 0 {
			f.Group.Active = max(0, min(f.Group.Active, len(f.Group.Panels)-1))
			w.Floating = append(w.Floating, f)
		}
	}
	w.changed = true
	return nil
}

// syncRatios copies the dividers' positions into the nodes.
func (w *Workspace) syncRatios() {
	w.Root.walk(nil, func(n, _ *Node) bool {
		if n.IsSplit() && n.split.Ratio > 0 {
			n.Ratio = n.split.Ratio
		}
		return true
	})
}
