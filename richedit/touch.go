// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/internal/touchsel"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/system"
	"github.com/Poseidoncode/loaves/layout"
)

// touchText is the Editor as the handles of a finger's selection see it,
// with points relative to the text in view.
type touchText struct{ *Editor }

// Hit returns the position nearest pt.
func (t touchText) Hit(pt image.Point) int { return t.hit(pt) }

// CaretBounds returns where the caret at pos stands.
func (t touchText) CaretBounds(pos int) image.Rectangle {
	x, top, height, _ := t.caretAt(pos)
	top -= t.view.scrollY
	return image.Rect(x, top, x, top+height)
}

// touch adds the handles and the bar of a finger's selection to the text,
// just drawn at the current offset in a view of the given size.
func (e *Editor) touch(gtx layout.Context, th *fish.Theme, view image.Point, focused bool) {
	if !gtx.Enabled() {
		return
	}
	sc := &th.Scheme
	spec := th.Type[fish.LabelText]
	st := touchsel.Style{
		Handle: sc.Primary.Base, Panel: sc.Surface, Border: sc.Border, Text: sc.Text,
		Shaper: th.Shaper, Size: spec.Size,
		Cut: th.Strings.Cut, Copy: th.Strings.Copy, Paste: th.Strings.Paste, SelectAll: th.Strings.SelectAll,
		RTL: gtx.Locale.Direction.Progression() == system.TowardOrigin,
	}
	st.Font.Typeface, st.Font.Weight = th.Face, spec.Weight
	// The shortcuts do the same work.
	shortcut := func(name key.Name) func(layout.Context) {
		return func(gtx layout.Context) { e.command(gtx, key.Event{Name: name, Modifiers: key.ModShortcut}) }
	}
	e.input.touch.Layout(gtx, touchText{e}, view, focused, th, st, touchsel.Commands{
		Cut: shortcut("X"), Copy: shortcut("C"), Paste: shortcut("V"), SelectAll: shortcut("A"),
		Focus: func(gtx layout.Context) {
			gtx.Execute(key.FocusCmd{Tag: e})
			gtx.Execute(key.SoftKeyboardCmd{Show: true})
		},
		Word: func(pos int) (int, int) {
			pi, off := e.locate(pos)
			a, b := touchsel.Word(string(e.paras[pi].text), off)
			return e.position(pi, a), e.position(pi, b)
		},
	})
}
