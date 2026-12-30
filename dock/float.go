// SPDX-License-Identifier: Apache-2.0

package dock

import (
	"encoding/json"
	"errors"
	"slices"

	"github.com/Poseidoncode/loaves/unit"
)

// Float is a group of panels in a window of its own.
type Float struct {
	// Group holds the panels, as tabs.
	Group *Node `json:"group"`
	// Width and Height are the window's size the last time it was shown;
	// zero means a size of the panel's choosing.
	Width  unit.Dp `json:"width,omitempty"`
	Height unit.Dp `json:"height,omitempty"`
}

// findAny returns the group that holds id, in the layout or floating,
// and the float it is in, if any.
func (w *Workspace) findAny(id string) (*Node, *Float) {
	if g, _ := w.Root.find(id); g != nil {
		return g, nil
	}
	for _, f := range w.Floating {
		if slices.Contains(f.Group.Panels, id) {
			return f.Group, f
		}
	}
	return nil, nil
}

// Floats reports whether panel id is in a window of its own.
func (w *Workspace) Floats(id string) bool {
	_, f := w.findAny(id)
	return f != nil
}

// Float takes panel id out of the layout and puts it in a window of its
// own, shown by FloatWindows.
func (w *Workspace) Float(id string) {
	g, f := w.findAny(id)
	if g == nil || f != nil {
		return
	}
	w.Root = removePanel(w.Root, g, id)
	w.Floating = append(w.Floating, &Float{Group: Group(id)})
	w.changed = true
}

// Dock puts a floating panel back into the layout, in the group used
// last.
func (w *Workspace) Dock(id string) {
	g, f := w.findAny(id)
	if f == nil {
		return
	}
	g.Panels = slices.DeleteFunc(g.Panels, func(p string) bool { return p == id })
	g.tags = nil
	g.Active = max(0, min(g.Active, len(g.Panels)-1))
	if len(g.Panels) == 0 {
		w.Floating = slices.DeleteFunc(w.Floating, func(o *Float) bool { return o == f })
	}
	w.Show(id)
	w.changed = true
}

// removePanel takes id out of group g of root and returns the cleaned
// layout.
func removePanel(root, g *Node, id string) *Node {
	i := slices.Index(g.Panels, id)
	g.Panels = slices.Delete(g.Panels, i, i+1)
	g.tags = nil
	if g.Active > i || g.Active >= len(g.Panels) {
		g.Active = max(0, g.Active-1)
	}
	return clean(root)
}

// saved is the form Save writes: the layout and the floating groups.
type saved struct {
	Root     *Node    `json:"root"`
	Floating []*Float `json:"floating,omitempty"`
}

func (w *Workspace) marshal() ([]byte, error) {
	return json.Marshal(saved{Root: w.Root, Floating: w.Floating})
}

// unmarshal reads what Save wrote, or the layout alone, as Save wrote it
// before v1.16.
func unmarshal(data []byte) (*Node, []*Float, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, nil, err
	}
	if _, ok := probe["root"]; !ok {
		var root *Node
		err := json.Unmarshal(data, &root)
		return root, nil, err
	}
	var s saved
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, nil, err
	}
	for _, f := range s.Floating {
		if f == nil || f.Group == nil || f.Group.IsSplit() || f.Group.First != nil || f.Group.Second != nil {
			return nil, nil, errors.New("dock: a floating group that is not a group")
		}
	}
	return s.Root, s.Floating, nil
}
