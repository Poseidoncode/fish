// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"slices"

	"golang.org/x/text/unicode/bidi"
)

// bidiLevels returns the embedding level of each rune of a paragraph, as
// Unicode's bidirectional algorithm (UAX #9) gives it, and the level of
// the paragraph: 0 if its first letter of a direction reads left to right,
// 1 if right to left. Odd levels read right to left. A paragraph that
// reads left to right throughout has no levels.
//
// Explicit embeddings nested more than one deep are not told apart.
func bidiLevels(text []rune) (levels []uint8, base uint8) {
	// Most text, Chinese too, needs none of what follows.
	if !slices.ContainsFunc(text, canBeRTL) {
		return nil, 0
	}
	class := make([]bidi.Class, len(text))
	clean := make([]rune, len(text))
	strong := false
	for i, r := range text {
		p, _ := bidi.LookupRune(r)
		class[i], clean[i] = p.Class(), r
		switch class[i] {
		case bidi.L:
			strong = true
		case bidi.R, bidi.AL:
			if !strong {
				strong, base = true, 1
			}
		case bidi.B:
			// The library would stop here.
			clean[i] = ' '
		}
	}
	var opts []bidi.Option
	if base == 1 {
		opts = append(opts, bidi.DefaultDirection(bidi.RightToLeft))
	}
	var p bidi.Paragraph
	if _, err := p.SetString(string(clean), opts...); err != nil {
		return nil, 0
	}
	order, err := p.Order()
	if err != nil {
		return nil, 0
	}
	// The library tells only the direction of each rune, which is the
	// level's lowest bit.
	levels = make([]uint8, len(text))
	for i := range levels {
		levels[i] = 2 * base
	}
	for i := range order.NumRuns() {
		r := order.Run(i)
		if r.Direction() != bidi.RightToLeft {
			continue
		}
		start, end := r.Pos()
		for j := max(0, start); j <= end && j < len(levels); j++ {
			levels[j] = 1
		}
	}
	if base == 0 {
		raiseNumbers(levels, class)
	}
	for _, l := range levels {
		if l != 0 {
			return levels, base
		}
	}
	return nil, 0
}

// canBeRTL reports whether r can make text read right to left: a letter
// or number of the scripts that do, or a control that says so.
func canBeRTL(r rune) bool {
	switch {
	case r < 0x590:
		return false
	case r <= 0x8ff, r >= 0xfb1d && r <= 0xfdff, r >= 0xfe70 && r <= 0xfeff:
		return true
	case r >= 0x10800 && r <= 0x10fff, r >= 0x1e800 && r <= 0x1efff:
		return true
	}
	return r == 0x200f || r == 0x202b || r == 0x202e || r == 0x2067
}

// raiseNumbers gives level 2 to the numbers of a left-to-right paragraph
// that belong to right-to-left text: they read left to right, but stand
// left of the words before them.
func raiseNumbers(levels []uint8, class []bidi.Class) {
	rtl := false // the last letter of a direction
	for i, c := range class {
		switch c {
		case bidi.L:
			rtl = false
		case bidi.R, bidi.AL:
			rtl = true
		case bidi.AN, bidi.EN:
			if levels[i] == 0 && (rtl || c == bidi.AN) {
				levels[i] = 2
			}
		}
	}
	// What belongs to a number goes with it: a sign or unit next to it, a
	// separator inside it, and marks.
	number := func(i int) bool { return i >= 0 && i < len(levels) && levels[i] == 2 }
	for i, c := range class {
		if levels[i] != 0 {
			continue
		}
		switch c {
		case bidi.ET, bidi.NSM, bidi.BN:
			if number(i - 1) {
				levels[i] = 2
			}
		case bidi.ES, bidi.CS:
			if number(i-1) && number(i+1) {
				levels[i] = 2
			}
		}
	}
	for i := len(class) - 2; i >= 0; i-- {
		if levels[i] == 0 && class[i] == bidi.ET && number(i+1) {
			levels[i] = 2
		}
	}
}

// visualOrder puts the indices of a line's pieces, given in the order of
// the text, into the order from left to right (rule L2).
func visualOrder(order []int, level func(int) uint8) {
	top := uint8(0)
	for i := range order {
		order[i] = i
		top = max(top, level(i))
	}
	for l := top; l > 0; l-- {
		for i := 0; i < len(order); i++ {
			j := i
			for j < len(order) && level(order[j]) >= l {
				j++
			}
			for a, b := i, j-1; a < b; a, b = a+1, b-1 {
				order[a], order[b] = order[b], order[a]
			}
			i = j
		}
	}
}
