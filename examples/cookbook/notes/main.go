// SPDX-License-Identifier: Apache-2.0

// Command notes is the cookbook recipe for documents: notebooks in a
// tree table, a rich text editor with its toolbar, a print preview,
// printing to one of the system's printers and saving a PDF. See
// docs/cookbook/notes.md.
//
//	go run ./examples/cookbook/notes
//	go test ./examples/cookbook/notes
package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/text"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/printing"
	"github.com/Poseidoncode/fish/richedit"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Notes"), app.Size(unit.Dp(1000), unit.Dp(680)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := fish.NewTheme()
	ui := newUI(th, w.Invalidate)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			th.Root(gtx, ui.Layout)
			e.Frame(gtx.Ops)
		}
	}
}

// note is one note: its title, its text as Markdown, when it changed.
type note struct {
	Title    string
	Markdown string
	Changed  time.Time
}

type ui struct {
	th         *fish.Theme
	invalidate func()

	tree    fish.Tree
	roots   []*fish.TreeNode
	open    *fish.TreeNode // the note in the editor
	editor  richedit.Editor
	toolbar richedit.Toolbar
	split   fish.Split

	previewing        bool
	preview           printing.Preview
	previewBtn, back  widget.Clickable
	printBtn, savePDF widget.Clickable
	printer           fish.Select
	printers          []printing.Printer
	printerNames      []string
	doc               printing.Document
	toasts            fish.Toaster
	// done carries work finished in the background to the window's
	// goroutine.
	done chan func()
}

func newUI(th *fish.Theme, invalidate func()) *ui {
	day := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	n := func(title, md string, ago int) *fish.TreeNode {
		return &fish.TreeNode{Label: title, Icon: fish.GlyphFile, HasIcon: true,
			Value: &note{Title: title, Markdown: md, Changed: day.Add(-time.Duration(ago) * time.Hour)}}
	}
	book := func(title string, notes ...*fish.TreeNode) *fish.TreeNode {
		return &fish.TreeNode{Label: title, Icon: fish.GlyphFolder, HasIcon: true, Children: notes}
	}
	u := &ui{th: th, invalidate: invalidate, done: make(chan func(), 4)}
	u.roots = []*fish.TreeNode{
		book("Plant",
			n("Shift notes", "# Shift notes\n\nThe **oven** ran *hot* in the morning; see `oven.log`.\n\n- Check the **fan**\n- Call *Ada* about the sensors\n\n> Stay below 180 °C.", 2),
			n("Maintenance", "# Maintenance\n\n1. Clean the filters\n2. Grease the conveyor\n3. Test the alarms", 30),
		),
		book("Ideas", n("Dashboard", "# Dashboard\n\nShow the **last hour** by default, with the day one click away.", 80)),
	}
	u.roots[0].Open = true
	u.split.Ratio = 0.32
	u.printer.Selected = -1
	u.show(u.roots[0].Children[0])
	return u
}

// show puts a note in the editor, keeping the text of the one before.
func (u *ui) show(n *fish.TreeNode) {
	u.keep()
	u.open = n
	u.tree.Selected = n
	u.editor.SetMarkdown(n.Value.(*note).Markdown)
}

// keep stores the editor's text in its note.
func (u *ui) keep() {
	if u.open == nil {
		return
	}
	nt := u.open.Value.(*note)
	if md := u.editor.Markdown(); md != nt.Markdown {
		nt.Markdown, nt.Changed = md, time.Now()
	}
}

// document is the open note, ready to print: its text as rich text on
// paper.
func (u *ui) document() printing.Document {
	var pr richedit.Editor
	pr.SetMarkdown(u.editor.Markdown())
	return printing.Document{
		Page:  printing.Page{Paper: printing.A4, Margins: printing.UniformMargins(54)},
		Pages: printing.Paginate(0, richedit.Blocks(u.th, &pr)...),
	}
}

func (u *ui) Layout(gtx layout.Context) layout.Dimensions {
	th := u.th
	paint.Fill(gtx.Ops, th.Scheme.Background)
	if u.tree.SelectionChanged() {
		if n := u.tree.Selected; n != nil && n.Value != nil && n != u.open {
			u.show(n)
		}
	}
	if u.editor.Changed() {
		u.keep()
	}
	if u.previewBtn.Clicked(gtx) {
		u.previewing = true
		u.doc = u.document()
		u.preview.Refresh()
		go u.listPrinters()
	}
	if u.back.Clicked(gtx) {
		u.previewing = false
	}
	if u.printBtn.Clicked(gtx) {
		job := printing.Job{Title: u.open.Label}
		if i := u.printer.Selected; i >= 0 && i < len(u.printers) {
			job.Printer = u.printers[i].Name
		}
		doc := u.document()
		go func() {
			err := printing.Print(context.Background(), doc, job)
			u.finish(func() { u.report(err, "Sent to the printer", job.Printer) })
		}()
	}
	if u.savePDF.Clicked(gtx) {
		doc, title := u.document(), u.open.Label
		go func() {
			name := strings.ReplaceAll(title, " ", "-") + ".pdf"
			f, err := os.Create(name)
			if err == nil {
				err = doc.WritePDF(f, title)
				if cerr := f.Close(); err == nil {
					err = cerr
				}
			}
			u.finish(func() { u.report(err, "Saved", name) })
		}()
	}
	for len(u.done) > 0 {
		(<-u.done)()
	}
	full := gtx.Constraints.Max
	var d layout.Dimensions
	if u.previewing {
		d = u.previewPage(gtx)
	} else {
		d = fish.SplitOf(th, &u.split, u.notebooks, u.page).Layout(gtx)
	}
	gtx.Constraints = layout.Exact(full)
	fish.Toasts(th, &u.toasts).Layout(gtx)
	return d
}

// finish runs f on the window's goroutine, in its next frame.
func (u *ui) finish(f func()) {
	u.done <- f
	u.invalidate()
}

func (u *ui) report(err error, title, message string) {
	if err != nil {
		u.toasts.Push(fish.Critical, "Didn't work", err.Error())
		return
	}
	u.toasts.Push(fish.Positive, title, message)
}

// listPrinters asks the system for its printers, for the dropdown.
func (u *ui) listPrinters() {
	ps, err := printing.Printers(context.Background())
	u.finish(func() {
		if err != nil {
			// Without a print system the list stays empty; Print says
			// why when it is pressed.
			return
		}
		u.printers = ps
		u.printerNames = make([]string, len(ps))
		for i, p := range ps {
			u.printerNames[i] = p.Name
			if p.Default {
				u.printer.Selected = i
			}
		}
	})
}

var columns = []fish.TableColumn{{Title: "Notebook", Weight: 2}, {Title: "Changed", Align: text.End}}

func (u *ui) notebooks(gtx layout.Context) layout.Dimensions {
	th := u.th
	return fish.TreeTable(th, &u.tree, columns, func(gtx layout.Context, n *fish.TreeNode, col int) layout.Dimensions {
		nt, ok := n.Value.(*note)
		if !ok {
			return layout.Dimensions{}
		}
		l := fish.Text(th, fish.Body, nt.Changed.Format("Jan 2"))
		l.Alignment = text.End
		return l.Muted().Layout(gtx)
	}, u.roots...).Layout(gtx)
}

func (u *ui) page(gtx layout.Context) layout.Dimensions {
	th := u.th
	return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, richedit.ToolbarOf(th, &u.toolbar, &u.editor).Layout),
					layout.Rigid(fish.OutlineButton(th, &u.previewBtn, "Print…").Layout),
				)
			}),
			layout.Rigid(fish.Gap(8)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
				return richedit.RichEditor(th, &u.editor, "Note").Layout(gtx)
			}),
		)
	})
}

func (u *ui) previewPage(gtx layout.Context) layout.Dimensions {
	th := u.th
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return fish.Row(gtx, layout.Middle, 8,
					fish.GhostButton(th, &u.back, "Back").Layout,
					func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Max.X = gtx.Dp(260)
						return fish.SelectField(th, &u.printer, "", u.printerNames...).Layout(gtx)
					},
					fish.Button(th, &u.printBtn, "Print").Layout,
					fish.OutlineButton(th, &u.savePDF, "Save PDF").Layout,
				)
			})
		}),
		layout.Flexed(1, printing.PreviewOf(th, &u.preview, u.doc).Layout),
	)
}
