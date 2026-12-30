// SPDX-License-Identifier: Apache-2.0

package canvas

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// Navigate says what a primary-button drag, one finger or the pen does
// in a View.
type Navigate uint8

const (
	// Draw passes the pointer to the program as Events.
	Draw Navigate = iota
	// Pan moves the image with the pointer, as the hand tool does.
	Pan
	// Rotate turns the view about its center.
	Rotate
	// Zoom zooms in when the pointer moves right and out when it moves
	// left, about the point where the drag started.
	Zoom
)

// Event is pointer input over the image, for drawing.
type Event struct {
	Kind pointer.Kind // Press, Drag, Release, Cancel or Move
	// Pos is the position in image pixels; (0.5, 0.5) is the center of
	// the top left pixel.
	Pos f32.Point
	// Screen is the position in the view, in pixels.
	Screen f32.Point
	// Pressure is from 0 to 1. Devices that don't report it, and every
	// device on Gio, give 1 while pressed and 0 otherwise; see
	// PenPressure.
	Pressure float32
	// Tilt is a pen's angle from upright toward +X and +Y of the view,
	// in degrees from -90 to 90, and Twist its turn about its axis in
	// degrees; zero where not reported.
	Tilt  f32.Point
	Twist float32
	// Pen reports input from a pen, and Eraser that its eraser end is in
	// use. Both need PenPressure.
	Pen, Eraser bool
	Source      pointer.Source
	Buttons     pointer.Buttons
	Modifiers   key.Modifiers
	PointerID   pointer.ID
	Time        time.Duration
}

// View is the state of a canvas view: where the image is, how large and
// how turned, and the gestures under way. The zero View fits the image
// in the window the first time it is laid out.
type View struct {
	// Zoom is screen pixels per image pixel; zero fits the image in the
	// view at the next layout.
	Zoom float32
	// Rotation turns the image clockwise, in radians.
	Rotation float32
	// Offset is where the image's top left corner is in the view, in
	// pixels.
	Offset f32.Point
	// Navigate says what the primary button, one finger and the pen do.
	// The middle button always pans and two fingers always pan, pinch
	// to zoom and twist to rotate.
	Navigate Navigate
	// WheelZoom makes the wheel zoom. Otherwise it scrolls, and zooms
	// while Ctrl or Cmd is held, as trackpads expect.
	WheelZoom bool

	size     image.Point // view size in the last frame
	imgSize  image.Point
	changed  bool
	focusKey int

	// The navigation drag: which pointer, and the view when it began.
	nav      bool
	navID    pointer.ID
	navStart f32.Point
	navFrom  viewPose
	navMode  Navigate

	drawing bool // the program's stroke is under way
	drawID  pointer.ID

	touches []touch // fingers down, for two-finger gestures
	pinch   bool
	pinchA  [2]f32.Point // finger positions at the pinch's start
	pinchV  viewPose
}

type viewPose struct {
	zoom, rot float32
	off       f32.Point
}

type touch struct {
	id  pointer.ID
	pos f32.Point
}

// Zoom limits.
const (
	MinZoom = 1.0 / 64
	MaxZoom = 256
)

// Changed reports whether the user zoomed, panned or rotated the view
// since the last call.
func (v *View) Changed() bool {
	c := v.changed
	v.changed = false
	return c
}

// Navigating reports whether a pan, zoom, rotation or two-finger gesture
// is under way.
func (v *View) Navigating() bool { return v.nav || v.pinch }

// Fit zooms so the whole image shows, centered and upright, at the next
// layout.
func (v *View) Fit() { v.Zoom, v.Rotation = 0, 0 }

// Transform returns the mapping from image pixels to view pixels.
func (v *View) Transform() f32.Affine2D {
	return f32.AffineId().Scale(f32.Point{}, f32.Pt(v.Zoom, v.Zoom)).Rotate(f32.Point{}, v.Rotation).Offset(v.Offset)
}

// ToImage maps a point in the view to image pixels.
func (v *View) ToImage(p f32.Point) f32.Point { return v.Transform().Invert().Transform(p) }

// ToView maps a point in image pixels to the view.
func (v *View) ToView(p f32.Point) f32.Point { return v.Transform().Transform(p) }

// ZoomAt multiplies the zoom by factor, keeping the image point under
// at, in view pixels, where it is.
func (v *View) ZoomAt(factor float32, at f32.Point) {
	if v.Zoom == 0 || factor <= 0 {
		return
	}
	q := v.ToImage(at)
	z := clampZoom(v.Zoom * factor)
	if z == v.Zoom {
		return
	}
	v.Zoom = z
	v.keep(q, at)
}

// SetZoom sets the zoom, keeping the image point under the view's
// center where it is.
func (v *View) SetZoom(z float32) {
	if v.Zoom == 0 {
		v.Zoom = clampZoom(z)
		return
	}
	v.ZoomAt(z/v.Zoom, v.center())
}

// RotateAt turns the view by angle radians about at, in view pixels.
func (v *View) RotateAt(angle float32, at f32.Point) {
	q := v.ToImage(at)
	v.Rotation = normAngle(v.Rotation + angle)
	v.keep(q, at)
}

// SetRotation sets the rotation about the view's center.
func (v *View) SetRotation(angle float32) {
	v.RotateAt(normAngle(angle-v.Rotation), v.center())
}

// PanBy moves the image by d view pixels.
func (v *View) PanBy(d f32.Point) { v.Offset = v.Offset.Add(d) }

func (v *View) center() f32.Point { return f32.Pt(float32(v.size.X)/2, float32(v.size.Y)/2) }

// keep moves the image so that its point q is at the view point at.
func (v *View) keep(q, at f32.Point) {
	v.Offset = v.Offset.Add(at.Sub(v.ToView(q)))
}

func (v *View) fit() {
	if v.imgSize.X == 0 || v.size.X == 0 || v.size.Y == 0 {
		return
	}
	margin := float32(0.92)
	z := min(float32(v.size.X)/float32(v.imgSize.X), float32(v.size.Y)/float32(v.imgSize.Y)) * margin
	v.Zoom, v.Rotation = clampZoom(z), 0
	v.Offset = f32.Pt(
		(float32(v.size.X)-float32(v.imgSize.X)*v.Zoom)/2,
		(float32(v.size.Y)-float32(v.imgSize.Y)*v.Zoom)/2,
	)
}

func (v *View) pose() viewPose     { return viewPose{v.Zoom, v.Rotation, v.Offset} }
func (v *View) setPose(p viewPose) { v.Zoom, v.Rotation, v.Offset = p.zoom, p.rot, p.off }

func clampZoom(z float32) float32 { return max(MinZoom, min(MaxZoom, z)) }

func normAngle(a float32) float32 {
	a = float32(math.Remainder(float64(a), 2*math.Pi))
	return a
}

// Update handles this frame's input and returns the next event for the
// program to draw with: pointer input that is not navigation, mapped to
// image pixels. Call it until it returns false, before Layout.
func (v *View) Update(gtx layout.Context) (Event, bool) {
	for {
		ev, ok := gtx.Event(
			pointer.Filter{
				Target:  v,
				Kinds:   pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Move | pointer.Scroll,
				ScrollX: pointer.ScrollRange{Min: -1e6, Max: 1e6},
				ScrollY: pointer.ScrollRange{Min: -1e6, Max: 1e6},
			},
			key.FocusFilter{Target: &v.focusKey},
		)
		if !ok {
			return Event{}, false
		}
		e, ok := ev.(pointer.Event)
		if !ok || v.Zoom == 0 {
			continue
		}
		if out, ok := v.pointer(gtx, e); ok {
			return out, true
		}
	}
}

// pointer handles one pointer event and returns what the program gets.
func (v *View) pointer(gtx layout.Context, e pointer.Event) (Event, bool) {
	switch e.Kind {
	case pointer.Scroll:
		v.scroll(gtx, e)
		return Event{}, false
	case pointer.Press:
		gtx.Execute(key.FocusCmd{Tag: &v.focusKey})
		if e.Source == pointer.Touch {
			v.touches = append(v.touches, touch{e.PointerID, e.Position})
			if len(v.touches) == 2 {
				return v.startPinch(gtx)
			}
			if len(v.touches) > 2 {
				return Event{}, false
			}
		}
		if v.nav || v.pinch {
			return Event{}, false
		}
		mode := v.Navigate
		if e.Buttons.Contain(pointer.ButtonTertiary) {
			mode = Pan
		}
		if mode != Draw {
			v.nav, v.navID, v.navStart, v.navFrom, v.navMode = true, e.PointerID, e.Position, v.pose(), mode
			gtx.Execute(pointer.GrabCmd{Tag: v, ID: e.PointerID})
			return Event{}, false
		}
		if v.drawing {
			return Event{}, false // a second pointer while drawing
		}
		v.drawing, v.drawID = true, e.PointerID
		gtx.Execute(pointer.GrabCmd{Tag: v, ID: e.PointerID})
		return v.event(e), true
	case pointer.Drag:
		if e.Source == pointer.Touch {
			for i := range v.touches {
				if v.touches[i].id == e.PointerID {
					v.touches[i].pos = e.Position
				}
			}
			if v.pinch {
				v.movePinch()
				return Event{}, false
			}
		}
		if v.nav && e.PointerID == v.navID {
			v.moveNav(e)
			return Event{}, false
		}
		if v.drawing && e.PointerID == v.drawID {
			return v.event(e), true
		}
		return Event{}, false
	case pointer.Release, pointer.Cancel:
		if e.Source == pointer.Touch {
			for i := range v.touches {
				if v.touches[i].id == e.PointerID {
					v.touches = append(v.touches[:i], v.touches[i+1:]...)
					break
				}
			}
			if v.pinch {
				if len(v.touches) < 2 {
					v.pinch = false
					v.touches = v.touches[:0] // the finger left waits for a new press
				}
				return Event{}, false
			}
		}
		if v.nav && e.PointerID == v.navID {
			v.nav = false
			return Event{}, false
		}
		if v.drawing && e.PointerID == v.drawID {
			v.drawing = false
			return v.event(e), true
		}
		return Event{}, false
	case pointer.Move:
		if v.nav || v.pinch || v.drawing {
			return Event{}, false
		}
		return v.event(e), true
	}
	return Event{}, false
}

func (v *View) event(e pointer.Event) Event {
	p := float32(0)
	if e.Kind == pointer.Press || e.Kind == pointer.Drag {
		p = 1
	}
	pressure, tilt, twist, eraser, pen := penFields(e)
	if pen {
		p = pressure
		if e.Kind == pointer.Release || e.Kind == pointer.Cancel {
			p = 0
		}
	}
	return Event{
		Kind:      e.Kind,
		Pos:       v.ToImage(e.Position),
		Screen:    e.Position,
		Pressure:  p,
		Tilt:      tilt,
		Twist:     twist,
		Pen:       pen,
		Eraser:    eraser,
		Source:    e.Source,
		Buttons:   e.Buttons,
		Modifiers: e.Modifiers,
		PointerID: e.PointerID,
		Time:      e.Time,
	}
}

func (v *View) scroll(gtx layout.Context, e pointer.Event) {
	zoom := v.WheelZoom || e.Modifiers.Contain(key.ModShortcut) || e.Modifiers.Contain(key.ModCtrl)
	if zoom {
		d := e.Scroll.Y
		if d == 0 {
			d = e.Scroll.X
		}
		// One wheel notch is 10 to 50 pixels of scroll on most systems;
		// about 20 px doubles or halves the zoom over five notches.
		v.ZoomAt(float32(math.Exp2(float64(-d/float32(gtx.Dp(50))))), e.Position)
	} else {
		v.PanBy(f32.Pt(-e.Scroll.X, -e.Scroll.Y))
	}
	v.changed = true
}

func (v *View) moveNav(e pointer.Event) {
	v.setPose(v.navFrom)
	switch v.navMode {
	case Pan:
		v.PanBy(e.Position.Sub(v.navStart))
	case Zoom:
		dx := e.Position.X - v.navStart.X
		v.ZoomAt(float32(math.Exp2(float64(dx/150))), v.navStart)
	case Rotate:
		c := v.center()
		a0 := angleOf(v.navStart.Sub(c))
		a1 := angleOf(e.Position.Sub(c))
		turn := a1 - a0
		if e.Modifiers.Contain(key.ModShift) {
			// Snap the result to 15 degrees.
			step := float32(math.Pi / 12)
			target := float32(math.Round(float64((v.navFrom.rot+turn)/step))) * step
			turn = target - v.navFrom.rot
		}
		v.RotateAt(turn, c)
	}
	v.changed = true
}

func (v *View) startPinch(gtx layout.Context) (Event, bool) {
	v.pinch = true
	v.nav = false
	v.pinchA = [2]f32.Point{v.touches[0].pos, v.touches[1].pos}
	v.pinchV = v.pose()
	if v.drawing && v.drawID == v.touches[0].id {
		// The first finger began a stroke; it was the start of a pinch.
		v.drawing = false
		return Event{Kind: pointer.Cancel, Source: pointer.Touch, PointerID: v.drawID}, true
	}
	return Event{}, false
}

func (v *View) movePinch() {
	if len(v.touches) < 2 {
		return
	}
	a0, b0 := v.pinchA[0], v.pinchA[1]
	a1, b1 := v.touches[0].pos, v.touches[1].pos
	v.setPose(v.pinchV)
	mid0 := a0.Add(b0).Mul(0.5)
	mid1 := a1.Add(b1).Mul(0.5)
	q := v.ToImage(mid0)
	d0, d1 := length(b0.Sub(a0)), length(b1.Sub(a1))
	if d0 > 1 && d1 > 1 {
		v.Zoom = clampZoom(v.Zoom * d1 / d0)
		v.Rotation = normAngle(v.Rotation + angleOf(b1.Sub(a1)) - angleOf(b0.Sub(a0)))
	}
	v.keep(q, mid1)
	v.changed = true
}

func angleOf(p f32.Point) float32 { return float32(math.Atan2(float64(p.Y), float64(p.X))) }
func length(p f32.Point) float32  { return float32(math.Hypot(float64(p.X), float64(p.Y))) }

// ViewStyle draws an Image in a View.
type ViewStyle struct {
	View  *View
	Image *Image
	// Checker is the size of the squares under transparent pixels, in
	// dp; zero means 8. They stay the same size at every zoom.
	Checker float32
	// GridZoom is the zoom from which a line is drawn around every
	// pixel; zero means 8, and a negative value never.
	GridZoom float32
	// Smooth draws magnified pixels blended instead of as squares.
	Smooth bool
	// Cursor is shown over the image while the pointer draws; zero means
	// a crosshair.
	Cursor pointer.Cursor
	// Label names the canvas for screen readers.
	Label string
	// SharePresses lets a press on the canvas refresh the window's
	// fish.Boundary widgets, as presses elsewhere do. By default the
	// canvas isolates its presses (fish.Theme.IsolatePresses), so panels
	// around it keep replaying while the user paints; set it when a press
	// on the canvas changes what a cached panel shows and that panel reads
	// no fish.Value.
	SharePresses bool
	th           *fish.Theme
}

// ViewOf returns a view of img.
func ViewOf(th *fish.Theme, v *View, img *Image) ViewStyle {
	return ViewStyle{View: v, Image: img, th: th}
}

// Layout fills the space offered by gtx with the view.
func (s ViewStyle) Layout(gtx layout.Context) layout.Dimensions {
	if s.SharePresses {
		return s.layout(gtx)
	}
	return s.th.IsolatePresses(gtx, s.layout)
}

func (s ViewStyle) layout(gtx layout.Context) layout.Dimensions {
	v, img, th := s.View, s.Image, s.th
	size := gtx.Constraints.Max
	if v.size != size && v.size != (image.Point{}) && v.Zoom != 0 {
		// Keep the image point at the center in the center.
		old := f32.Pt(float32(v.size.X)/2, float32(v.size.Y)/2)
		q := v.ToImage(old)
		v.size = size
		v.keep(q, v.center())
	}
	v.size = size
	v.imgSize = img.Size()
	if v.Zoom == 0 {
		v.fit()
		if v.Zoom != 0 {
			// Whatever shows the zoom was laid out with the old one.
			v.changed = true
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	bg := th.Scheme.SurfaceSunken
	if v.Zoom == 0 {
		paint.Fill(gtx.Ops, bg)
		return layout.Dimensions{Size: size}
	}

	tr := v.Transform()
	is := img.Size()
	corners := [4]f32.Point{
		tr.Transform(f32.Pt(0, 0)),
		tr.Transform(f32.Pt(float32(is.X), 0)),
		tr.Transform(f32.Pt(float32(is.X), float32(is.Y))),
		tr.Transform(f32.Pt(0, float32(is.Y))),
	}
	upright := v.Rotation == 0
	view := image.Rectangle{Max: size}

	// The background, around the image only when that is simple: on a
	// software renderer each layer over the whole view costs.
	if upright {
		ir := image.Rectangle{Min: corners[0].Round(), Max: corners[2].Round()}.Intersect(view)
		for _, r := range [...]image.Rectangle{
			{Max: image.Pt(size.X, ir.Min.Y)},
			{Min: image.Pt(0, ir.Max.Y), Max: size},
			{Min: image.Pt(0, ir.Min.Y), Max: image.Pt(ir.Min.X, ir.Max.Y)},
			{Min: image.Pt(ir.Max.X, ir.Min.Y), Max: image.Pt(size.X, ir.Max.Y)},
		} {
			if ir.Empty() {
				paint.Fill(gtx.Ops, bg)
				break
			}
			if !r.Empty() {
				paint.FillShape(gtx.Ops, bg, clip.Rect(r).Op())
			}
		}
	} else {
		paint.Fill(gtx.Ops, bg)
	}

	// The tiles of the level that suits the zoom: each level halves the
	// size, and the GPU's own smoothing covers the rest. A checkerboard,
	// in screen pixels, shows under tiles with transparent pixels.
	lv := 0
	for lv+1 < len(img.levels) && v.Zoom*float32(int(1)<<(lv+1)) <= 1 {
		lv++
	}
	scale := float32(int(1) << lv)
	vis := s.visible(tr, size, lv)
	filter := paint.FilterLinear
	if !s.Smooth && v.Zoom >= 2 {
		filter = paint.FilterNearest
	}
	img.beginFrame(gtx.Now)
	l := &img.levels[lv]
	// Under a turn, tile edges are smoothed, and two smoothed edges side
	// by side let the background through. Opaque tiles inside the image
	// are drawn with their one-pixel border, which covers the
	// neighbor's edge; the others are clipped, and reach about one
	// screen pixel into their right and bottom neighbors. (One clip of
	// the whole image's outline would cost a pass over the whole image
	// on a software renderer.)
	reach := float32(0)
	if !upright {
		reach = min(1, 1/(v.Zoom*scale))
	}
	// Two passes: the checkerboard under every tile first, so no tile's
	// checkerboard covers a neighbor's reach.
	for pass := 0; pass < 2; pass++ {
		for ty := vis.Min.Y; ty < vis.Max.Y; ty++ {
			for tx := vis.Min.X; tx < vis.Max.X; tx++ {
				o, opaque, ok := img.tileOp(lv, tx, ty)
				if pass == 0 && opaque || pass == 1 && !ok {
					continue
				}
				r := img.tileRect(lv, tx, ty)
				t := tr.Mul(f32.AffineId().Offset(f32.Pt(float32(r.Min.X-1), float32(r.Min.Y-1))).Scale(f32.Point{}, f32.Pt(scale, scale)))
				inner := tx > 0 && ty > 0 && tx+1 < l.cols && ty+1 < l.rows
				clipped := upright || !opaque || !inner
				var cl clip.Stack
				if upright {
					// Whole screen pixels, shared exactly by neighbors.
					a := tr.Transform(f32.Pt(float32(r.Min.X)*scale, float32(r.Min.Y)*scale))
					b := tr.Transform(f32.Pt(float32(r.Max.X)*scale, float32(r.Max.Y)*scale))
					cl = clip.Rect{Min: a.Round(), Max: b.Round()}.Push(gtx.Ops)
				} else if clipped {
					ex, ey := float32(0), float32(0)
					if tx+1 < l.cols {
						ex = reach
					}
					if ty+1 < l.rows {
						ey = reach
					}
					a := op.Affine(t).Push(gtx.Ops)
					cl = clip.Outline{Path: rectPath(gtx.Ops, f32.Pt(1, 1), f32.Pt(1+float32(r.Dx())+ex, 1+float32(r.Dy())+ey))}.Op().Push(gtx.Ops)
					a.Pop()
				}
				if pass == 0 {
					q := [4]f32.Point{
						t.Transform(f32.Pt(0, 0)), t.Transform(f32.Pt(float32(r.Dx()+2), 0)),
						t.Transform(f32.Pt(float32(r.Dx()+2), float32(r.Dy()+2))), t.Transform(f32.Pt(0, float32(r.Dy()+2))),
					}
					s.checker(gtx, boundsOf(q[:]).Intersect(view))
				} else {
					o.Filter = filter
					a := op.Affine(t).Push(gtx.Ops)
					o.Add(gtx.Ops)
					paint.PaintOp{}.Add(gtx.Ops)
					a.Pop()
				}
				if clipped {
					cl.Pop()
				}
			}
		}
	}

	// A line around every pixel, when they are large.
	gz := s.GridZoom
	if gz == 0 {
		gz = 8
	}
	if gz > 0 && v.Zoom >= gz {
		s.grid(gtx, tr, size)
	}

	// The image's edge, as four thin rectangles: a stroked path would
	// cost a pass over the whole image on a software renderer. A turned
	// image shows its edge against the background without one.
	if upright {
		ir := image.Rectangle{Min: corners[0].Round(), Max: corners[2].Round()}
		e := max(1, gtx.Dp(1))
		for _, r := range [...]image.Rectangle{
			{Min: image.Pt(ir.Min.X-e, ir.Min.Y-e), Max: image.Pt(ir.Max.X+e, ir.Min.Y)},
			{Min: image.Pt(ir.Min.X-e, ir.Max.Y), Max: image.Pt(ir.Max.X+e, ir.Max.Y+e)},
			{Min: image.Pt(ir.Min.X-e, ir.Min.Y), Max: image.Pt(ir.Min.X, ir.Max.Y)},
			{Min: image.Pt(ir.Max.X, ir.Min.Y), Max: image.Pt(ir.Max.X+e, ir.Max.Y)},
		} {
			if r = r.Intersect(view); !r.Empty() {
				paint.FillShape(gtx.Ops, th.Scheme.Border, clip.Rect(r).Op())
			}
		}
	}

	// Input over the whole view.
	in := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, v)
	event.Op(gtx.Ops, &v.focusKey)
	cur := s.Cursor
	switch {
	case v.nav && v.navMode == Pan, v.pinch:
		cur = pointer.CursorGrabbing
	case v.Navigate == Pan:
		cur = pointer.CursorGrab
	case v.Navigate == Zoom:
		cur = pointer.CursorEastWestResize
	case v.Navigate == Rotate:
		cur = pointer.CursorAllScroll
	case cur == pointer.CursorDefault:
		cur = pointer.CursorCrosshair
	}
	cur.Add(gtx.Ops)
	if s.Label != "" {
		semantic.LabelOp(s.Label).Add(gtx.Ops)
	}
	in.Pop()
	return layout.Dimensions{Size: size}
}

// visible returns the range of tiles of level lv that the view shows,
// as tile columns and rows.
func (s ViewStyle) visible(tr f32.Affine2D, size image.Point, lv int) image.Rectangle {
	inv := tr.Invert()
	pts := [4]f32.Point{
		inv.Transform(f32.Pt(0, 0)),
		inv.Transform(f32.Pt(float32(size.X), 0)),
		inv.Transform(f32.Pt(float32(size.X), float32(size.Y))),
		inv.Transform(f32.Pt(0, float32(size.Y))),
	}
	b := boundsOf(pts[:]).Intersect(s.Image.Bounds())
	if b.Empty() {
		return image.Rectangle{}
	}
	span := TileSize << lv
	l := &s.Image.levels[lv]
	return image.Rect(b.Min.X/span, b.Min.Y/span, min(l.cols, (b.Max.X+span-1)/span), min(l.rows, (b.Max.Y+span-1)/span))
}

func rectPath(ops *op.Ops, a, b f32.Point) clip.PathSpec {
	var p clip.Path
	p.Begin(ops)
	p.MoveTo(a)
	p.LineTo(f32.Pt(b.X, a.Y))
	p.LineTo(b)
	p.LineTo(f32.Pt(a.X, b.Y))
	p.Close()
	return p.End()
}

func boundsOf(pts []f32.Point) image.Rectangle {
	minX, minY := float32(math.Inf(1)), float32(math.Inf(1))
	maxX, maxY := float32(math.Inf(-1)), float32(math.Inf(-1))
	for _, p := range pts {
		minX, minY = min(minX, p.X), min(minY, p.Y)
		maxX, maxY = max(maxX, p.X), max(maxY, p.Y)
	}
	return image.Rect(int(math.Floor(float64(minX))), int(math.Floor(float64(minY))), int(math.Ceil(float64(maxX))), int(math.Ceil(float64(maxY))))
}

// checker covers r with squares that stay the same size on screen.
func (s ViewStyle) checker(gtx layout.Context, r image.Rectangle) {
	if r.Empty() {
		return
	}
	sq := s.Checker
	if sq <= 0 {
		sq = 8
	}
	px := max(2, gtx.Dp(unit.Dp(sq)))
	light, dark := checkerColors(s.th)
	paint.FillShape(gtx.Ops, light, clip.Rect(r).Op())
	// One small image with two dark squares, repeated across r.
	pat := checkerTile(dark)
	o := paint.NewImageOp(pat)
	o.Filter = paint.FilterNearest
	step := 2 * px
	// Squares line up across tiles: the pattern starts at the view's
	// origin.
	x0 := r.Min.X - ((r.Min.X%step)+step)%step
	y0 := r.Min.Y - ((r.Min.Y%step)+step)%step
	// The pattern is 16 squares wide; a 4K view needs a few dozen draws
	// of it, which Gio merges.
	big := 16 * px
	for y := y0; y < r.Max.Y; y += big {
		for x := x0; x < r.Max.X; x += big {
			a := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(float32(px), float32(px))).Offset(f32.Pt(float32(x), float32(y)))).Push(gtx.Ops)
			o.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			a.Pop()
		}
	}
}

// checkerTile returns a 16 by 16 pattern of squares, transparent and
// dark, cached by color.
func checkerTile(dark color.NRGBA) *image.RGBA {
	if checkerCache.img != nil && checkerCache.c == dark {
		return checkerCache.img
	}
	const n = 16
	m := image.NewRGBA(image.Rect(0, 0, n, n))
	pc := color.RGBAModel.Convert(dark).(color.RGBA)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if (x+y)%2 == 1 {
				m.SetRGBA(x, y, pc)
			}
		}
	}
	checkerCache.img, checkerCache.c = m, dark
	return m
}

var checkerCache struct {
	img *image.RGBA
	c   color.NRGBA
}

func checkerColors(th *fish.Theme) (light, dark color.NRGBA) {
	if th.Dark() {
		return color.NRGBA{0x3a, 0x3a, 0x3e, 0xff}, color.NRGBA{0x2c, 0x2c, 0x30, 0xff}
	}
	return color.NRGBA{0xff, 0xff, 0xff, 0xff}, color.NRGBA{0xd8, 0xd8, 0xdc, 0xff}
}

// grid draws a hairline along every pixel edge in view.
func (s ViewStyle) grid(gtx layout.Context, tr f32.Affine2D, size image.Point) {
	inv := tr.Invert()
	pts := [4]f32.Point{
		inv.Transform(f32.Pt(0, 0)),
		inv.Transform(f32.Pt(float32(size.X), 0)),
		inv.Transform(f32.Pt(float32(size.X), float32(size.Y))),
		inv.Transform(f32.Pt(0, float32(size.Y))),
	}
	b := boundsOf(pts[:]).Intersect(s.Image.Bounds())
	if b.Empty() {
		return
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	for x := b.Min.X; x <= b.Max.X; x++ {
		p.MoveTo(tr.Transform(f32.Pt(float32(x), float32(b.Min.Y))))
		p.LineTo(tr.Transform(f32.Pt(float32(x), float32(b.Max.Y))))
	}
	for y := b.Min.Y; y <= b.Max.Y; y++ {
		p.MoveTo(tr.Transform(f32.Pt(float32(b.Min.X), float32(y))))
		p.LineTo(tr.Transform(f32.Pt(float32(b.Max.X), float32(y))))
	}
	st := clip.Stroke{Path: p.End(), Width: 1}.Op().Push(gtx.Ops)
	c := s.th.Scheme.Text
	c.A = 0x30
	paint.Fill(gtx.Ops, c)
	st.Pop()
}
