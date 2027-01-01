// SPDX-License-Identifier: Apache-2.0

package richedit

import (
	"image"

	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
)

// Toolbar is the state of an editor's toolbar.
type Toolbar struct {
	buttons [18]widget.Clickable
}

// ToolbarLabels are the names screen readers read for the toolbar's
// buttons, and their tooltips.
type ToolbarLabels struct {
	Bold, Italic, Underline, Strike, Code string
	Heading1, Heading2, Heading3          string
	Bullets, Numbers, Quote, Undo, Redo   string
	Table                                 string
	// These four show while the caret is in a table.
	AddRow, AddColumn, DeleteRow, DeleteColumn string
}

// EnglishToolbar and ChineseToolbar are built-in ToolbarLabels.
var (
	EnglishToolbar = ToolbarLabels{"Bold", "Italic", "Underline", "Strikethrough", "Code",
		"Heading 1", "Heading 2", "Heading 3", "Bulleted list", "Numbered list", "Quote", "Undo", "Redo",
		"Table", "Add row", "Add column", "Delete row", "Delete column"}
	ChineseToolbar = ToolbarLabels{"粗體", "斜體", "底線", "刪除線", "程式碼",
		"標題 1", "標題 2", "標題 3", "項目清單", "編號清單", "引言", "復原", "重做",
		"表格", "新增列", "新增欄", "刪除列", "刪除欄"}
)

// ToolbarStyle draws buttons that style an editor's text.
type ToolbarStyle struct {
	State  *Toolbar
	Editor *Editor
	Labels ToolbarLabels
	th     *fish.Theme
}

// ToolbarOf returns a toolbar for e.
func ToolbarOf(th *fish.Theme, t *Toolbar, e *Editor) ToolbarStyle {
	return ToolbarStyle{State: t, Editor: e, Labels: EnglishToolbar, th: th}
}

type tool struct {
	face   string
	weight font.Weight
	glyph  fish.GlyphKind
	icon   bool
}

var tools = [18]tool{
	{"B", font.Bold, 0, false}, {"I", font.Normal, 0, false}, {"U", font.Normal, 0, false},
	{"S", font.Normal, 0, false}, {"</>", font.Normal, 0, false},
	{"H1", font.SemiBold, 0, false}, {"H2", font.SemiBold, 0, false}, {"H3", font.SemiBold, 0, false},
	{"•", font.Normal, 0, false}, {"1.", font.Normal, 0, false}, {"“", font.Normal, 0, false},
	{"", font.Normal, fish.GlyphArrowBack, true}, {"", font.Normal, fish.GlyphArrowForward, true},
	{"╬", font.Normal, 0, false},
	{"+↓", font.Normal, 0, false}, {"+→", font.Normal, 0, false},
	{"−↓", font.Normal, 0, false}, {"−→", font.Normal, 0, false},
}

// Layout draws the toolbar. Its buttons keep the focus in the editor.
func (s ToolbarStyle) Layout(gtx layout.Context) layout.Dimensions {
	t := s.State
	e := s.Editor
	e.init()
	for i := range t.buttons {
		if !t.buttons[i].Clicked(gtx) {
			continue
		}
		switch i {
		case 0:
			e.ToggleStyle(Bold)
		case 1:
			e.ToggleStyle(Italic)
		case 2:
			e.ToggleStyle(Underline)
		case 3:
			e.ToggleStyle(Strike)
		case 4:
			e.ToggleStyle(Code)
		case 5:
			e.SetBlock(Heading1)
		case 6:
			e.SetBlock(Heading2)
		case 7:
			e.SetBlock(Heading3)
		case 8:
			e.SetBlock(Bullet)
		case 9:
			e.SetBlock(Numbered)
		case 10:
			e.SetBlock(Quote)
		case 11:
			e.Undo()
		case 12:
			e.Redo()
		case 13:
			e.InsertTable(3, 3)
		case 14:
			e.InsertRow()
		case 15:
			e.InsertColumn()
		case 16:
			e.DeleteRow()
		case 17:
			e.DeleteColumn()
		}
		gtx.Execute(key.FocusCmd{Tag: e})
	}
	styles, block := e.Styles(), e.BlockAt()
	l := s.Labels
	names := [18]string{l.Bold, l.Italic, l.Underline, l.Strike, l.Code, l.Heading1, l.Heading2, l.Heading3, l.Bullets, l.Numbers, l.Quote, l.Undo, l.Redo,
		l.Table, l.AddRow, l.AddColumn, l.DeleteRow, l.DeleteColumn}
	on := [18]bool{styles&Bold != 0, styles&Italic != 0, styles&Underline != 0, styles&Strike != 0, styles&Code != 0,
		block == Heading1, block == Heading2, block == Heading3, block == Bullet, block == Numbered, block == Quote}
	x, y, width := 0, 0, 0
	h := gtx.Dp(32)
	gap := gtx.Dp(2)
	shown := len(t.buttons)
	if block != TableCell {
		shown = 14
	}
	for i := range shown {
		if i == 5 || i == 8 || i == 11 || i == 13 {
			x += gtx.Dp(10) // groups
		}
		bw := h
		if i == 4 {
			bw = gtx.Dp(40)
		}
		if x > 0 && x+bw > gtx.Constraints.Max.X {
			x, y = 0, y+h+gap
		}
		off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
		cg := gtx
		if i == 11 && !e.CanUndo() || i == 12 && !e.CanRedo() {
			cg = cg.Disabled()
		}
		if i == 13 && block == TableCell {
			cg = cg.Disabled() // no table inside a table
		}
		cg.Constraints = layout.Exact(image.Pt(bw, h))
		s.button(cg, &t.buttons[i], tools[i], names[i], on[i], i < 11)
		off.Pop()
		x += bw + gap
		width = max(width, x)
	}
	return layout.Dimensions{Size: image.Pt(min(width, gtx.Constraints.Max.X), y+h)}
}

func (s ToolbarStyle) button(gtx layout.Context, c *widget.Clickable, t tool, name string, on, toggle bool) {
	th := s.th
	sc := &th.Scheme
	c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.LabelOp(name).Add(gtx.Ops)
		if toggle {
			semantic.SelectedOp(on).Add(gtx.Ops)
		}
		size := gtx.Constraints.Min
		rr := gtx.Dp(th.Radius.Sm)
		r := image.Rectangle{Max: size}
		switch {
		case on:
			paint.FillShape(gtx.Ops, sc.Primary.Soft, clip.UniformRRect(r, rr).Op(gtx.Ops))
		case c.Hovered():
			paint.FillShape(gtx.Ops, fish.WithAlpha(sc.Text, 0.06), clip.UniformRRect(r, rr).Op(gtx.Ops))
		}
		if gtx.Focused(c) {
			fish.FocusRing(gtx, th, r, rr)
		}
		if t.icon {
			col := sc.Text
			if !gtx.Enabled() {
				col = sc.TextDisabled
			}
			return layout.Center.Layout(gtx, fish.Glyph(t.glyph, 18, col))
		}
		l := fish.Text(th, fish.LabelText, t.face)
		l.Weight = t.weight
		l.MaxLines = 1
		switch {
		case !gtx.Enabled():
			l.Color = sc.TextDisabled
		case on:
			l.Color = sc.Primary.OnSoft
		}
		return layout.Center.Layout(gtx, l.Layout)
	})
}
