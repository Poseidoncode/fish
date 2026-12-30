// SPDX-License-Identifier: Apache-2.0

// Package studio is the painting program of examples/paint: a canvas,
// a brush and an eraser, the hand, rotate and zoom tools with
// spring-loaded keys, number fields for the brush, and undo.
package studio

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/canvas"
	"github.com/Poseidoncode/fish/dock"
	"github.com/Poseidoncode/fish/fish"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// Tool is what the primary button does on the canvas.
type Tool int

const (
	BrushTool Tool = iota
	EraserTool
	HandTool
	RotateTool
	ZoomTool
)

var toolNames = []string{"Brush", "Erase", "Hand", "Turn", "Zoom"}

// Studio is the program's state.
type Studio struct {
	th    *fish.Theme
	Image *canvas.Image
	View  canvas.View
	Keys  fish.Shortcuts
	Brush Brush
	Tool  Tool

	tools  widget.Enum // the tool, by name
	size   fish.NumberField
	flow   fish.NumberField
	hard   fish.NumberField
	zoom   fish.NumberField
	rotate fish.NumberField
	color  fish.ColorField
	lists  [4]widget.List
	// Dock holds the panels' layout; save it with Dock.Save.
	Dock dock.Workspace

	fitBtn, undoBtn, redoBtn widget.Clickable
	pSize, pFlow             widget.Bool
	penIn                    bool    // the last input came from a pen
	noPenNote                bool    // for screenshots that match on both Gios
	penPressure              float32 // and its pressure

	stroke  Stroke
	drawing bool
	erasing bool // the pen's eraser end began the stroke
	saved   map[image.Point]bool
	snaps   []*canvas.Snapshot
	undo    [][]*canvas.Snapshot
	redo    [][]*canvas.Snapshot

	pointer f32.Point // last pointer position in the view
	over    bool
	spring  string // the spring key held, if any
	status  string
	statusK statusKey
	unknown []string
}

type statusKey struct {
	zoom, x, y, pressure float32
	used                 int
	pen                  bool
}

// New returns a studio with a blank, white image of w by h pixels.
func New(th *fish.Theme, w, h int) *Studio {
	s := &Studio{th: th, Image: canvas.NewImage(w, h)}
	s.Image.Fill(s.Image.Bounds(), color.RGBA{255, 255, 255, 255})
	s.Brush = Brush{Size: 24, Flow: 0.6, Hardness: 0.5, Color: color.NRGBA{0x22, 0x3a, 0xb8, 0xff}, PressureSize: true}
	s.size.Value, s.flow.Value, s.hard.Value = 24, 60, 50
	s.color.Picker.SetColor(s.Brush.Color)
	s.Dock.Root = DefaultLayout()
	s.tools.Value = toolNames[BrushTool]
	for i := range s.lists {
		s.lists[i].Axis = layout.Vertical
	}
	s.pSize.Value = true

	k := &s.Keys
	k.Add("brush", fish.Shortcut{Name: "B"})
	k.Add("eraser", fish.Shortcut{Name: "E"})
	k.Add("hand", fish.Shortcut{Name: "H"})
	k.AddSpring("pan", fish.Shortcut{Name: key.NameSpace})
	k.AddSpring("rotate", fish.Shortcut{Name: "R"})
	k.AddSpring("zoom", fish.Shortcut{Name: "Z"})
	k.Add("undo", fish.Shortcut{Modifiers: key.ModShortcut, Name: "Z"})
	k.Add("redo", fish.Shortcut{Modifiers: key.ModShortcut | key.ModShift, Name: "Z"}, fish.Shortcut{Modifiers: key.ModShortcut, Name: "Y"})
	k.Add("fit", fish.Shortcut{Modifiers: key.ModShortcut, Name: "0"})
	k.Add("actual", fish.Shortcut{Modifiers: key.ModShortcut, Name: "1"})
	k.Add("zoomIn", fish.Shortcut{Modifiers: key.ModShortcut, Name: "="}, fish.Shortcut{Modifiers: key.ModShortcut | key.ModShift, Name: "="})
	k.Add("zoomOut", fish.Shortcut{Modifiers: key.ModShortcut, Name: "-"})
	k.Add("smaller", fish.Shortcut{Name: "["})
	k.Add("bigger", fish.Shortcut{Name: "]"})
	return s
}

// CanUndo and CanRedo report whether there is a stroke to undo or redo.
func (s *Studio) CanUndo() bool { return len(s.undo) > 0 }
func (s *Studio) CanRedo() bool { return len(s.redo) > 0 }

// Undo takes back the last stroke.
func (s *Studio) Undo() {
	if len(s.undo) == 0 {
		return
	}
	last := s.undo[len(s.undo)-1]
	s.undo = s.undo[:len(s.undo)-1]
	s.redo = append(s.redo, s.restore(last))
}

// Redo puts back the last undone stroke.
func (s *Studio) Redo() {
	if len(s.redo) == 0 {
		return
	}
	last := s.redo[len(s.redo)-1]
	s.redo = s.redo[:len(s.redo)-1]
	s.undo = append(s.undo, s.restore(last))
}

func (s *Studio) restore(snaps []*canvas.Snapshot) []*canvas.Snapshot {
	back := make([]*canvas.Snapshot, len(snaps))
	for i := len(snaps) - 1; i >= 0; i-- {
		back[i] = s.Image.Restore(snaps[i])
	}
	return back
}

// navigate returns what the primary button does now.
func (s *Studio) navigate() canvas.Navigate {
	switch s.spring {
	case "pan":
		return canvas.Pan
	case "rotate":
		return canvas.Rotate
	case "zoom":
		return canvas.Zoom
	}
	switch s.Tool {
	case HandTool:
		return canvas.Pan
	case RotateTool:
		return canvas.Rotate
	case ZoomTool:
		return canvas.Zoom
	}
	return canvas.Draw
}

func (s *Studio) setTool(t Tool) {
	s.Tool = t
	s.tools.Value = toolNames[t]
}

func (s *Studio) shortcut(e fish.ShortcutEvent) {
	switch e.Kind {
	case fish.ShortcutHold:
		if s.drawing {
			return // finish the stroke first
		}
		s.spring = e.ID
		return
	case fish.ShortcutRelease:
		if s.spring == e.ID {
			s.spring = ""
		}
		return
	case fish.ShortcutTap:
		if s.spring == e.ID {
			s.spring = ""
		}
		// A quick press chooses the tool for good, except Space.
		switch e.ID {
		case "rotate":
			s.setTool(RotateTool)
		case "zoom":
			s.setTool(ZoomTool)
		}
		return
	}
	switch e.ID {
	case "brush":
		s.setTool(BrushTool)
	case "eraser":
		s.setTool(EraserTool)
	case "hand":
		s.setTool(HandTool)
	case "undo":
		s.Undo()
	case "redo":
		s.Redo()
	case "fit":
		s.View.Fit()
	case "actual":
		s.View.SetZoom(1)
	case "zoomIn":
		s.View.SetZoom(s.View.Zoom * 1.25)
	case "zoomOut":
		s.View.SetZoom(s.View.Zoom / 1.25)
	case "smaller":
		s.size.Value = max(1, math.Round(s.size.Value/1.2))
	case "bigger":
		s.size.Value = min(1000, math.Round(s.size.Value*1.2+0.5))
	default:
		s.unknown = append(s.unknown, e.ID)
	}
}

// Commands returns the shortcuts of this frame that the program added to
// Keys itself, such as saving.
func (s *Studio) Commands() []string {
	u := s.unknown
	s.unknown = s.unknown[:0]
	return u
}

// paintEvent draws with the brush or the eraser.
func (s *Studio) paintEvent(e canvas.Event) {
	s.pointer, s.over = e.Screen, true
	s.penIn, s.penPressure = e.Pen, e.Pressure
	switch e.Kind {
	case pointer.Press:
		if !e.Buttons.Contain(pointer.ButtonPrimary) && e.Source == pointer.Mouse {
			return
		}
		s.drawing = true
		s.stroke = Stroke{}
		s.saved = make(map[image.Point]bool)
		s.snaps = nil
		s.erasing = e.Eraser
		s.dabTo(e.Pos, e.Pressure)
	case pointer.Drag:
		if s.drawing {
			s.dabTo(e.Pos, e.Pressure)
		}
	case pointer.Release:
		s.endStroke()
	case pointer.Cancel:
		// A pinch began: take the stroke's start back.
		if s.drawing {
			s.restore(s.snaps)
			s.drawing, s.snaps = false, nil
		}
	}
}

func (s *Studio) endStroke() {
	if !s.drawing {
		return
	}
	s.drawing = false
	if len(s.snaps) > 0 {
		s.undo = append(s.undo, s.snaps)
		if len(s.undo) > 50 {
			s.undo = s.undo[1:]
		}
		s.redo = nil
	}
	s.snaps = nil
}

func (s *Studio) dabTo(p f32.Point, pressure float32) {
	b := s.Brush
	b.Erase = s.Tool == EraserTool || s.erasing
	s.stroke.To(p, pressure, b.Size, func(at f32.Point, pressure float32) {
		// Copy each tile before the stroke first touches it, for undo.
		r := image.Rect(int(at.X-b.Size/2)-1, int(at.Y-b.Size/2)-1, int(at.X+b.Size/2)+2, int(at.Y+b.Size/2)+2).Intersect(s.Image.Bounds())
		for ty := r.Min.Y / canvas.TileSize; ty <= (r.Max.Y-1)/canvas.TileSize && !r.Empty(); ty++ {
			for tx := r.Min.X / canvas.TileSize; tx <= (r.Max.X-1)/canvas.TileSize; tx++ {
				k := image.Pt(tx, ty)
				if !s.saved[k] {
					s.saved[k] = true
					const n = canvas.TileSize
					tr := image.Rect(tx*n, ty*n, (tx+1)*n, (ty+1)*n)
					s.snaps = append(s.snaps, s.Image.Snapshot(tr))
				}
			}
		}
		b.Dab(s.Image, at, pressure)
	})
}

// Layout draws the window.
func (s *Studio) Layout(gtx C) D {
	th := s.th
	return th.Root(gtx, func(gtx C) D {
		// Panel values into the brush.
		s.Brush.Size = float32(s.size.Value)
		s.Brush.Flow = float32(s.flow.Value / 100)
		s.Brush.Hardness = float32(s.hard.Value / 100)
		s.Brush.Color = s.color.Picker.Color()
		s.Brush.PressureSize, s.Brush.PressureFlow = s.pSize.Value, s.pFlow.Value
		d := s.Workspace().Layout(gtx)
		for _, e := range s.Keys.Update(gtx, th) {
			s.shortcut(e)
		}
		return d
	})
}

func (s *Studio) canvas(gtx C) D {
	s.View.Navigate = s.navigate()
	for {
		e, ok := s.View.Update(gtx)
		if !ok {
			break
		}
		if s.View.Navigate == canvas.Draw || e.Kind == pointer.Release || e.Kind == pointer.Cancel {
			s.paintEvent(e)
		}
	}
	if s.zoom.Changed() {
		s.View.SetZoom(float32(s.zoom.Value / 100))
	}
	if s.rotate.Changed() {
		s.View.SetRotation(float32(s.rotate.Value * math.Pi / 180))
	}
	return fish.Column(gtx, 0,
		func(gtx C) D {
			gtx.Constraints.Max.Y -= gtx.Dp(28)
			gtx.Constraints.Min = gtx.Constraints.Max
			d := canvas.ViewOf(s.th, &s.View, s.Image).Layout(gtx)
			s.brushOutline(gtx)
			return d
		},
		s.statusBar,
	)
}

// brushOutline circles the area the brush covers, at the pointer.
func (s *Studio) brushOutline(gtx C) {
	if !s.over || s.View.Navigate != canvas.Draw || s.View.Zoom == 0 {
		return
	}
	r := s.Brush.Size / 2 * s.View.Zoom
	if r < 2 {
		return
	}
	c := s.pointer
	ell := clip.Ellipse{Min: image.Pt(int(c.X-r), int(c.Y-r)), Max: image.Pt(int(c.X+r), int(c.Y+r))}
	st := clip.Stroke{Path: ell.Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op().Push(gtx.Ops)
	paint.Fill(gtx.Ops, color.NRGBA{0x80, 0x80, 0x80, 0xc0})
	st.Pop()
}

func (s *Studio) statusBar(gtx C) D {
	th := s.th
	p := s.View.ToImage(s.pointer)
	used, _ := s.Image.Tiles()
	k := statusKey{s.View.Zoom, float32(math.Floor(float64(p.X))), float32(math.Floor(float64(p.Y))), float32(math.Round(float64(s.penPressure) * 100)), used, s.penIn}
	if s.status == "" || k != s.statusK {
		sz := s.Image.Size()
		s.status = fmt.Sprintf("%d × %d px   %.0f%%   %.0f, %.0f   %d tiles in use", sz.X, sz.Y, s.View.Zoom*100, k.x, k.y, used)
		if s.penIn {
			s.status += fmt.Sprintf("   pen %.0f%%", s.penPressure*100)
		}
		s.statusK = k
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Max.Y = gtx.Dp(28)
	paint.FillShape(gtx.Ops, th.Scheme.Surface, clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Dp(28))}.Op())
	return layout.Inset{Left: 12, Top: 6}.Layout(gtx, fish.Text(th, fish.Caption, s.status).Muted().Layout)
}

// syncViewFields keeps the view's number fields in step with the view,
// unless they are being used.
func (s *Studio) syncViewFields() {
	if !s.zoom.Dragging() && !s.zoom.Editing() {
		s.zoom.Value = math.Round(float64(s.View.Zoom)*1000) / 10
	}
	if !s.rotate.Dragging() && !s.rotate.Editing() {
		s.rotate.Value = math.Round(float64(s.View.Rotation)*1800/math.Pi) / 10
	}
}

// pad lays out a panel's content with a margin and a scrolling list.
func (s *Studio) pad(list *widget.List, children ...layout.Widget) layout.Widget {
	return func(gtx C) D {
		s.controls(gtx)
		return fish.List(s.th, list).Layout(gtx, 1, func(gtx C, _ int) D {
			return layout.UniformInset(16).Layout(gtx, func(gtx C) D {
				return fish.Column(gtx, 12, children...)
			})
		})
	}
}

func (s *Studio) label(title string) layout.Widget {
	return fish.Text(s.th, fish.LabelText, title).Muted().Layout
}

// Workspace returns the style of the studio's workspace, for its window
// and for the windows of floating panels (dock.FloatWindows).
func (s *Studio) Workspace() dock.WorkspaceStyle {
	ws := dock.WorkspaceOf(s.th, &s.Dock, s.panels()...)
	ws.MinPanel = 160
	return ws
}

// controls handles the panels' buttons and tool choice. It runs in the
// frame of the window that shows them: the main one, or a floating one.
func (s *Studio) controls(gtx C) {
	if s.tools.Update(gtx) {
		for i, n := range toolNames {
			if n == s.tools.Value {
				s.Tool = Tool(i)
			}
		}
	}
	if s.fitBtn.Clicked(gtx) {
		s.View.Fit()
	}
	if s.undoBtn.Clicked(gtx) {
		s.Undo()
	}
	if s.redoBtn.Clicked(gtx) {
		s.Redo()
	}
}

// panels returns the workspace's panels.
func (s *Studio) panels() []dock.Panel {
	th := s.th
	s.syncViewFields()
	size := fish.NumberInput(th, &s.size, "Size")
	size.Min, size.Max, size.Unit = 1, 1000, "px"
	flow := fish.NumberInput(th, &s.flow, "Flow")
	flow.Min, flow.Max, flow.Unit = 1, 100, "%"
	hard := fish.NumberInput(th, &s.hard, "Hardness")
	hard.Min, hard.Max, hard.Unit = 0, 100, "%"
	zoom := fish.NumberInput(th, &s.zoom, "Zoom")
	zoom.Min, zoom.Max, zoom.Unit, zoom.Decimals, zoom.Step = canvas.MinZoom*100, canvas.MaxZoom*100, "%", 1, 10
	rot := fish.NumberInput(th, &s.rotate, "Angle")
	rot.Min, rot.Max, rot.Unit, rot.Decimals = -180, 180, "°", 1
	undo := fish.GhostButton(th, &s.undoBtn, "Undo")
	redo := fish.GhostButton(th, &s.redoBtn, "Redo")
	return []dock.Panel{
		{ID: "canvas", Title: "Canvas", Content: s.canvas},
		{ID: "brush", Title: "Brush", Floatable: true, Content: s.pad(&s.lists[0],
			s.label("Tool"),
			func(gtx C) D {
				radios := make([]layout.Widget, len(toolNames))
				for i, n := range toolNames {
					radios[i] = fish.Radio(th, &s.tools, n, n).Layout
				}
				return fish.Wrap(gtx, 12, radios...)
			},
			s.label("Brush"),
			size.Layout, flow.Layout, hard.Layout,
			fish.Switch(th, &s.pSize, "Pen pressure sets the size").Layout,
			fish.Switch(th, &s.pFlow, "Pen pressure sets the flow").Layout,
			func(gtx C) D {
				if canvas.PenPressure() || s.noPenNote {
					return D{}
				}
				return fish.Text(th, fish.Caption, "This build doesn't read pen pressure.").Muted().Layout(gtx)
			},
			fish.ColorFieldOf(th, &s.color, "Color",
				color.NRGBA{0x22, 0x3a, 0xb8, 0xff}, color.NRGBA{0xd6, 0x33, 0x3a, 0xff}, color.NRGBA{0x1f, 0x9d, 0x55, 0xff},
				color.NRGBA{0xf2, 0xb1, 0x2c, 0xff}, color.NRGBA{0x11, 0x11, 0x11, 0xff}, color.NRGBA{0xff, 0xff, 0xff, 0xff}).Layout,
		)},
		{ID: "view", Title: "View", Floatable: true, Content: s.pad(&s.lists[1],
			zoom.Layout, rot.Layout,
			fish.OutlineButton(th, &s.fitBtn, "Fit on screen").WithSize(fish.Small).Layout,
		)},
		{ID: "history", Title: "History", Closable: true, Floatable: true, Content: s.pad(&s.lists[2],
			func(gtx C) D {
				return fish.Row(gtx, layout.Middle, 8,
					func(gtx C) D {
						if !s.CanUndo() {
							gtx = gtx.Disabled()
						}
						return undo.Layout(gtx)
					},
					func(gtx C) D {
						if !s.CanRedo() {
							gtx = gtx.Disabled()
						}
						return redo.Layout(gtx)
					},
				)
			},
			fish.Text(th, fish.Caption, fmt.Sprintf("%d strokes to undo", len(s.undo))).Muted().Layout,
		)},
		{ID: "keys", Title: "Keys", Closable: true, Floatable: true, Content: s.pad(&s.lists[3],
			fish.Text(th, fish.Caption, "Hold Space to pan, R to turn, Z to zoom; tap R or Z to keep the tool.\nB brush, E eraser, H hand, [ and ] brush size.\n"+
				s.Keys.Label("undo")+" undo, "+s.Keys.Label("redo")+" redo, "+s.Keys.Label("fit")+" fit, "+s.Keys.Label("actual")+" 100%.\nDrag a tab to move its panel, or out of the window to give it a window of its own.").Muted().Layout,
		)},
	}
}

// PanelIDs are the IDs of the studio's panels, for Workspace.Load.
var PanelIDs = []string{"canvas", "brush", "view", "history", "keys"}

// DefaultLayout returns the workspace's first layout.
func DefaultLayout() *dock.Node {
	return dock.Row(0.26, dock.Column(0.68, dock.Group("brush"), dock.Group("view", "history", "keys")), dock.Group("canvas"))
}
