// SPDX-License-Identifier: Apache-2.0

package richedit

import "github.com/Poseidoncode/typesetting/segmenter"

// clusterBefore returns the start of the user-perceived character that
// ends at or before off in text: a whole flag, family emoji, letter with
// its accents or Hangul syllable, not one code point of it. This is what
// Backspace and the Left arrow move over.
func clusterBefore(text []rune, off int) int {
	start, _ := clusterAround(text, off, false)
	return start
}

// clusterAfter returns the end of the user-perceived character that
// starts at or after off in text, for Delete and the Right arrow.
func clusterAfter(text []rune, off int) int {
	_, end := clusterAround(text, off, true)
	return end
}

// clusterAround finds the grapheme cluster that ends at off (forward is
// false) or starts at off (forward is true). Text is cut to the
// neighborhood of off first, so a long paragraph costs no more than a
// short one: a cluster is never longer than a few dozen code points, and
// a cut at a line feed or at a safe distance cannot change a boundary.
func clusterAround(text []rune, off int, forward bool) (start, end int) {
	const window = 64
	lo, hi := max(0, off-window), min(len(text), off+window)
	var seg segmenter.Segmenter
	seg.Init(text[lo:hi])
	it := seg.GraphemeIterator()
	start, end = off, off
	for it.Next() {
		g := it.Grapheme()
		gs, ge := lo+g.Offset, lo+g.Offset+len(g.Text)
		switch {
		case forward && gs >= off:
			return gs, ge
		case !forward && ge >= off:
			return gs, ge
		}
	}
	return start, end
}
