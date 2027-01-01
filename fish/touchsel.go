// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"io"
	"strings"
	"time"

	"github.com/Poseidoncode/fish/internal/touchsel"
	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/clipboard"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/widget"
)

func init() {
	touchsel.Window = func(theme any, now time.Time) (f32.Point, image.Point, bool) {
		th, ok := theme.(*Theme)
		if !ok || !th.root.active || !th.root.lastPress.Equal(now) {
			return f32.Point{}, image.Point{}, false
		}
		return th.root.pointer, th.root.size, true
	}
}

func (th *Theme) touchStyle(gtx layout.Context) touchsel.Style {
	sc := &th.Scheme
	spec := th.Type[LabelText]
	return touchsel.Style{
		Handle: sc.Primary.Base, Panel: sc.Surface, Border: sc.Border, Text: sc.Text,
		Shaper: th.Shaper, Font: th.font(spec.Weight), Size: spec.Size,
		Cut: th.Strings.Cut, Copy: th.Strings.Copy, Paste: th.Strings.Paste, SelectAll: th.Strings.SelectAll,
		RTL: isRTL(gtx),
	}
}

func copyText(gtx layout.Context, s string) {
	if s != "" {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(s))})
	}
}

// editorTouch adds the handles and the bar of a finger's selection to e,
// just laid out at the current offset with the given size.
func (th *Theme) editorTouch(gtx layout.Context, e *widget.Editor, size image.Point) {
	if !gtx.Enabled() {
		return
	}
	g := th.gestures(gtx, e)
	if g.touch == nil {
		g.touch = new(touchsel.State)
	}
	cmd := touchsel.Commands{
		SelectAll: func(layout.Context) { e.SetCaret(0, e.Len()) },
		Focus: func(gtx layout.Context) {
			gtx.Execute(key.FocusCmd{Tag: e})
			if !e.ReadOnly {
				gtx.Execute(key.SoftKeyboardCmd{Show: true})
			}
		},
		// A password gives nothing away, not even where its words end.
		Word: func(pos int) (int, int) {
			if e.Mask != 0 {
				return 0, e.Len()
			}
			return touchsel.Word(e.Text(), pos)
		},
	}
	if e.Mask == 0 {
		cmd.Copy = func(gtx layout.Context) { copyText(gtx, e.SelectedText()) }
	}
	if !e.ReadOnly {
		cmd.Paste = func(gtx layout.Context) { gtx.Execute(clipboard.ReadCmd{Tag: e}) }
		// The editor's own cut reports the change to the program.
		if e.Mask == 0 {
			cmd.Cut = e.Cut
		}
	}
	g.touch.Layout(gtx, e, size, gtx.Focused(e), th, th.touchStyle(gtx), cmd)
}

// selectableTouch is editorTouch for text that can only be copied.
func (th *Theme) selectableTouch(gtx layout.Context, s *widget.Selectable, size image.Point) {
	if !gtx.Enabled() {
		return
	}
	g := th.gestures(gtx, s)
	if g.touch == nil {
		g.touch = new(touchsel.State)
	}
	g.touch.Layout(gtx, s, size, gtx.Focused(s), th, th.touchStyle(gtx), touchsel.Commands{
		Copy:      func(gtx layout.Context) { copyText(gtx, s.SelectedText()) },
		SelectAll: func(layout.Context) { s.SetCaret(0, len([]rune(s.Text()))) },
		Focus:     func(gtx layout.Context) { gtx.Execute(key.FocusCmd{Tag: s}) },
		Word:      func(pos int) (int, int) { return touchsel.Word(s.Text(), pos) },
	})
}
