// SPDX-License-Identifier: Apache-2.0

package raster

// History is undo and redo for a layer. Commit after each step, such as a
// brush stroke; Undo and Redo move between the committed states. States
// share the tiles they have in common, so a step costs the tiles it
// changed. When the tiles kept for undo pass Limit, the oldest steps are
// forgotten.
type History struct {
	// Limit is the most memory, in bytes, kept for undo beyond what the
	// layer itself holds; zero means 512 MiB.
	Limit int64

	layer  *Layer
	states []state
	at     int
	// count is how many states hold each tile.
	count map[*tile]int
}

type state struct {
	name string
	snap *Snapshot
}

// NewHistory starts the history of l with its present state.
func NewHistory(l *Layer) *History {
	h := &History{layer: l, count: make(map[*tile]int)}
	h.push("", l.Snapshot())
	return h
}

func (h *History) push(name string, s *Snapshot) {
	h.states = append(h.states, state{name, s})
	for _, t := range s.tiles {
		if t != nil {
			h.count[t]++
		}
	}
}

func (h *History) drop(s state) {
	for _, t := range s.snap.tiles {
		if t == nil {
			continue
		}
		if h.count[t]--; h.count[t] == 0 {
			delete(h.count, t)
		}
	}
	s.snap.Release()
}

// Commit records the layer's present state as a step named name, and
// forgets the steps that were undone.
func (h *History) Commit(name string) {
	for _, s := range h.states[h.at+1:] {
		h.drop(s)
	}
	h.states = h.states[:h.at+1]
	h.push(name, h.layer.Snapshot())
	h.at++
	h.trim()
}

// trim forgets the oldest steps while the history holds too much.
func (h *History) trim() {
	limit := h.Limit
	if limit == 0 {
		limit = 512 << 20
	}
	for h.at > 0 && h.Bytes() > limit {
		h.drop(h.states[0])
		h.states = h.states[1:]
		h.at--
	}
}

// Undo goes back one step. It reports false when there is none.
func (h *History) Undo() bool {
	if h.at == 0 {
		return false
	}
	h.at--
	h.layer.Restore(h.states[h.at].snap)
	return true
}

// Redo goes forward one undone step. It reports false when there is none.
func (h *History) Redo() bool {
	if h.at+1 >= len(h.states) {
		return false
	}
	h.at++
	h.layer.Restore(h.states[h.at].snap)
	return true
}

// CanUndo reports whether Undo would do something.
func (h *History) CanUndo() bool { return h.at > 0 }

// CanRedo reports whether Redo would do something.
func (h *History) CanRedo() bool { return h.at+1 < len(h.states) }

// Steps returns the names of the committed steps, oldest first, and the
// index of the present one.
func (h *History) Steps() ([]string, int) {
	names := make([]string, len(h.states))
	for i, s := range h.states {
		names[i] = s.name
	}
	return names, h.at
}

// Bytes returns the memory of tiles the history keeps that the layer no
// longer has.
func (h *History) Bytes() int64 {
	inLayer := make(map[*tile]bool, len(h.layer.tiles))
	for _, t := range h.layer.tiles {
		if t != nil {
			inLayer[t] = true
		}
	}
	n := int64(0)
	for t := range h.count {
		if !inLayer[t] {
			n += TileBytes
		}
	}
	return n
}

// Release forgets every step. The layer keeps its present state.
func (h *History) Release() {
	for _, s := range h.states {
		h.drop(s)
	}
	h.states, h.at = nil, 0
}
