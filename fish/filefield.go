// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"

	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/widget"
)

// FileFieldStyle is a drop-zone style button that shows the chosen file.
// Open the system dialog from its Clickable, for example with the
// github.com/Poseidoncode/fish/fish/files package.
type FileFieldStyle struct {
	Clickable *widget.Clickable
	Label     string
	// Prompt is shown when FileName is empty.
	Prompt string
	// Hint is a second line, such as accepted types.
	Hint     string
	FileName string
	Folder   bool
	th       *Theme
}

// FileField returns a file field.
func FileField(th *Theme, c *widget.Clickable, label, prompt string) FileFieldStyle {
	return FileFieldStyle{Clickable: c, Label: label, Prompt: prompt, th: th}
}

// Layout draws the field across the available width.
func (f FileFieldStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := f.th
	sc := &th.Scheme
	return Column(gtx, 6,
		func(gtx layout.Context) layout.Dimensions {
			if f.Label == "" {
				return layout.Dimensions{}
			}
			return Text(th, LabelText, f.Label).Muted().Layout(gtx)
		},
		func(gtx layout.Context) layout.Dimensions {
			return f.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				semantic.Button.Add(gtx.Ops)
				st := clickState(gtx, th, f.Clickable)
				w := gtx.Constraints.Max.X
				m := op.Record(gtx.Ops)
				cg := gtx
				cg.Constraints = layout.Constraints{Max: image.Pt(w-gtx.Dp(32), gtx.Constraints.Max.Y)}
				d := flexRow(cg, layout.Flex{Alignment: layout.Middle},
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						s := gtx.Dp(40)
						fillRRect(gtx, image.Rectangle{Max: image.Pt(s, s)}, gtx.Dp(th.Radius.Md), sc.Primary.Soft)
						k := GlyphUpload
						switch {
						case f.FileName != "" && f.Folder:
							k = GlyphFolder
						case f.FileName != "":
							k = GlyphFile
						}
						o := opOffset(gtx, image.Pt((s-gtx.Dp(20))/2, (s-gtx.Dp(20))/2))
						Glyph(k, 20, sc.Primary.OnSoft)(gtx)
						o.Pop()
						return layout.Dimensions{Size: image.Pt(s, s)}
					}),
					layout.Rigid(Gap(12)),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						title := f.Prompt
						if f.FileName != "" {
							title = f.FileName
						}
						return Column(gtx, 2,
							func(gtx layout.Context) layout.Dimensions {
								l := Text(th, BodyStrong, title)
								l.MaxLines = 1
								return l.Layout(gtx)
							},
							func(gtx layout.Context) layout.Dimensions {
								if f.Hint == "" {
									return layout.Dimensions{}
								}
								return Text(th, Caption, f.Hint).Layout(gtx)
							},
						)
					}),
				)
				call := m.Stop()
				h := d.Size.Y + gtx.Dp(28)
				rect := image.Rectangle{Max: image.Pt(w, h)}
				rr := gtx.Dp(th.Radius.Lg)
				fillRRect(gtx, rect, rr, Mix(sc.Surface, sc.Primary.Soft, 0.35*st.hover))
				dashedRRect(gtx, rect, rr, Mix(sc.BorderStrong, sc.Primary.Base, st.hover))
				o := opOffset(gtx, image.Pt(gtx.Dp(16), gtx.Dp(14)))
				call.Add(gtx.Ops)
				o.Pop()
				area := clip.Rect(rect).Push(gtx.Ops)
				pointer.CursorPointer.Add(gtx.Ops)
				area.Pop()
				focusRingInside(gtx, th, rect, rr, st.focus)
				return layout.Dimensions{Size: rect.Max}
			})
		},
	)
}
