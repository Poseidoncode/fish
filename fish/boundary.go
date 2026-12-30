// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"time"

	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/widget"
)

// Versioned is anything whose Version changes when its contents change,
// such as a Value.
type Versioned interface {
	Version() uint64
}

// Boundary is a Cache that decides by itself when to replay. It keeps the
// drawing of its content and replays it while nothing it depends on has
// changed, and lays the content out live whenever it must:
//
//   - a Value or other Versioned passed to Layout changed;
//   - the constraints, screen density, theme colors, density, direction,
//     fonts or enabled state changed;
//   - the pointer is over the boundary, so hover, presses, drags and
//     scrolling inside work as usual;
//   - a Fish widget inside has keyboard focus, or a tag passed to Track
//     does;
//   - a Fish widget inside is animating or asked for a later frame;
//   - the content has focusable widgets and touch input is in use, since
//     a tap reaches the content before it could start listening. The same
//     holds after a mouse press that arrived together with the pointer,
//     as from remote desktops or test tools; that one press is lost.
//
// A boundary starts replaying only after its content stayed the same for
// a few frames in a row, so content that changes often costs nothing
// extra. This is the repaint boundary idea from Flutter and gogpu/ui,
// applied to Gio's operation lists.
//
// When the window is laid out with Theme.Root, every press anywhere also
// refreshes all boundaries, so a button in one place can change what is
// shown in another. Presses inside Theme.IsolatePresses, such as on a
// canvas being painted on, are the exception. Other state that is not a Value and changes without
// the pointer inside, for example from a timer, a key press or another
// goroutine, must call Invalidate, or be read through a Value.
type Boundary struct {
	// PromoteAfter is the number of unchanged frames before the boundary
	// starts replaying. Zero means 3.
	PromoteAfter int

	cache   Cache
	key     cacheKey
	deps    []Versioned
	vers    []uint64
	tags    []event.Tag
	manual  []event.Tag
	ndeps   int
	stable  int
	cached  bool
	hovered bool
	dims    layout.Dimensions
	rec     boundaryRec
	input   boundaryInput
}

// boundaryRec collects, while a boundary's content is laid out, what the
// boundary must watch.
type boundaryRec struct {
	parent    *boundaryRec
	deps      []Versioned
	tags      []event.Tag
	animating bool
	input     boundaryInput
}

// boundaryInput lists the widgets inside a boundary that follow the
// pointer. While the boundary replays its drawing, the widgets don't run,
// so the boundary asks for their pointer events instead. Gio counts the
// pointer as entered into a widget's area even when the widget asked for
// no events that frame, and then never sends it Enter, so a widget that
// came under a still pointer, as when scrolling, would miss its hover.
type boundaryInput struct {
	hovers []any
	clicks []*widget.Clickable
	bools  []*widget.Bool
	enums  []*widget.Enum
	// nested boundaries, whose drawings are part of this one's.
	nested []*Boundary
}

func (in *boundaryInput) reset() {
	in.hovers = in.hovers[:0]
	in.clicks = in.clicks[:0]
	in.bools = in.bools[:0]
	in.enums = in.enums[:0]
	in.nested = in.nested[:0]
}

func (in *boundaryInput) copy(from *boundaryInput) {
	in.hovers = append(in.hovers[:0], from.hovers...)
	in.clicks = append(in.clicks[:0], from.clicks...)
	in.bools = append(in.bools[:0], from.bools...)
	in.enums = append(in.enums[:0], from.enums...)
	in.nested = append(in.nested[:0], from.nested...)
}

func (in *boundaryInput) add(from *boundaryInput) {
	in.hovers = append(in.hovers, from.hovers...)
	in.clicks = append(in.clicks, from.clicks...)
	in.bools = append(in.bools, from.bools...)
	in.enums = append(in.enums, from.enums...)
	in.nested = append(in.nested, from.nested...)
}

// poll asks for the pointer events of the widgets, as they would if they
// ran, and reports whether any of them changed, so that the boundary must
// lay its content out live. A click is put back for the widget to see.
func (in *boundaryInput) poll(gtx layout.Context, th *Theme) bool {
	changed := false
	for _, id := range in.hovers {
		g := th.states[id]
		if g == nil {
			continue
		}
		if h := g.hover.Update(gtx.Source); h != g.hovered {
			g.hovered, g.since = h, gtx.Now
			changed = true
		}
	}
	for _, c := range in.clicks {
		was := c.Hovered()
		clicks := 0
		for {
			if _, ok := c.Update(gtx); !ok {
				break
			}
			clicks++
		}
		for ; clicks > 0; clicks-- {
			c.Click()
			changed = true
		}
		if c.Hovered() != was || c.Pressed() {
			changed = true
		}
	}
	for _, b := range in.bools {
		was := b.Hovered()
		if b.Update(gtx) || b.Hovered() != was || b.Pressed() {
			changed = true
		}
	}
	for _, e := range in.enums {
		wk, was := e.Hovered()
		if e.Update(gtx) {
			changed = true
		}
		if k, h := e.Hovered(); h != was || k != wk {
			changed = true
		}
	}
	if changed {
		// The events are used up, so nested boundaries would not notice.
		for _, n := range in.nested {
			n.Invalidate()
		}
	}
	return changed
}

// Track adds tags whose keyboard focus makes the boundary lay its content
// out live, for focusable widgets that are not Fish widgets.
func (b *Boundary) Track(tags ...event.Tag) { b.manual = append(b.manual[:0], tags...) }

// Invalidate makes the next Layout lay the content out live.
func (b *Boundary) Invalidate() {
	b.cached = false
	b.stable = 0
}

// Replaying reports whether the last Layout replayed a drawing.
func (b *Boundary) Replaying() bool { return b.cached }

// Hits counts the frames that replayed the last drawing.
func (b *Boundary) Hits() int { return b.cache.Hits }

// Misses counts the frames that laid the content out.
func (b *Boundary) Misses() int { return b.cache.Misses }

// Layout lays out w, or replays its drawing. deps are the Values, or other
// Versioned data, that w reads.
func (b *Boundary) Layout(gtx layout.Context, th *Theme, w layout.Widget, deps ...Versioned) layout.Dimensions {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: b, Kinds: pointer.Enter | pointer.Leave | pointer.Cancel | pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok {
			switch e.Kind {
			case pointer.Enter, pointer.Press:
				b.hovered = true
			default:
				b.hovered = false
			}
			if e.Kind == pointer.Press && b.cached && (len(b.tags) > 0 || len(b.manual) > 0) {
				// The pointer arrived and pressed at once, before the
				// content could start listening, so that press is lost.
				// Treat the device like touch from now on.
				th.touch = true
			}
			if e.Source == pointer.Touch {
				// A touch arrives together with its press, before the
				// content could start listening, so interactive content
				// stays live once touch is in use.
				th.touch = true
				b.hovered = false
			}
		}
	}
	k := cacheKey{
		cs:      gtx.Constraints,
		metric:  gtx.Metric,
		scheme:  th.Scheme,
		density: th.Density,
		rtl:     isRTL(gtx),
		shaper:  th.Shaper,
		enabled: gtx.Enabled(),
		presses: th.root.presses,
		style:   th.styleVersion(),
	}
	interactive := len(b.tags) > 0 || len(b.manual) > 0
	same := k == b.key && b.depsSame(deps) && !b.hovered && !b.focusInside(gtx) && !(interactive && th.touch)
	parent := th.boundary
	if same && b.cached {
		// Widgets inside are not laid out, so keep them in the focus
		// order; focus moving in makes the next frame live.
		for _, tags := range [2][]event.Tag{b.tags, b.manual} {
			for _, t := range tags {
				for {
					ev, ok := gtx.Event(key.FocusFilter{Target: t})
					if !ok {
						break
					}
					if _, ok := ev.(key.FocusEvent); ok {
						b.cached = false
						b.stable = 0
						gtx.Execute(op.InvalidateCmd{})
					}
				}
				// Stock Gio drops the screen reader node of an area whose
				// handler asked for no clicks this frame, even when the
				// area has a label of its own; the content isn't laid out
				// to ask, so ask for it. A press can't reach the content
				// in a replayed frame anyway: it goes live first.
				for {
					ev, ok := gtx.Event(pointer.Filter{Target: t, Kinds: pointer.Press | pointer.Release})
					if !ok {
						break
					}
					if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press {
						b.cached = false
						b.stable = 0
						gtx.Execute(op.InvalidateCmd{})
					}
				}
			}
		}
		if b.input.poll(gtx, th) {
			b.cached = false
			b.stable = 0
			gtx.Execute(op.InvalidateCmd{})
		}
		b.cache.Hits++
		th.perf.boundaryHits++
		b.cache.call.Add(gtx.Ops)
		b.report(parent, false)
		b.hoverArea(gtx, b.dims)
		b.debug(gtx, th, true)
		return b.dims
	}
	if same {
		b.stable++
	} else {
		b.stable = 0
	}
	b.cached = false
	limit := b.PromoteAfter
	if limit <= 0 {
		limit = 3
	}
	record := b.stable >= limit
	b.key = k

	// Lay the content out, collecting what it depends on.
	b.rec = boundaryRec{parent: parent, deps: b.rec.deps[:0], tags: b.rec.tags[:0], input: b.rec.input}
	b.rec.input.reset()
	th.boundary = &b.rec
	var dims layout.Dimensions
	if record {
		b.cache.ops.Reset()
		cg := gtx
		cg.Ops = &b.cache.ops
		m := op.Record(&b.cache.ops)
		dims = w(cg)
		b.cache.call = m.Stop()
		b.cache.call.Add(gtx.Ops)
	} else {
		dims = w(gtx)
	}
	th.boundary = parent
	b.cache.Misses++
	th.perf.boundaryMisses++
	b.dims = dims
	b.tags = append(b.tags[:0], b.rec.tags...)
	b.input.copy(&b.rec.input)
	b.deps = append(append(b.deps[:0], deps...), b.rec.deps...)
	b.vers = b.vers[:0]
	for _, d := range b.deps {
		b.vers = append(b.vers, d.Version())
	}
	b.ndeps = len(deps)
	if b.rec.animating {
		b.stable = 0
	} else if record {
		b.cached = true
	}
	b.report(parent, b.rec.animating)
	b.hoverArea(gtx, dims)
	b.debug(gtx, th, false)
	return dims
}

// debug outlines the boundary when Theme.DebugBoundaries is set: green
// while it replays its drawing, orange while it lays its content out.
func (b *Boundary) debug(gtx layout.Context, th *Theme, replayed bool) {
	if !th.DebugBoundaries {
		return
	}
	col := color.NRGBA{R: 0xf5, G: 0x9e, B: 0x0b, A: 0xff} // live
	tag := "live"
	if replayed {
		col = color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}
		tag = "cached"
	}
	r := image.Rectangle{Max: b.dims.Size}
	w := float32(max(1, gtx.Dp(2)))
	strokeRRect(gtx, r, 0, w, col)
	l := Text(th, Caption, tag)
	l.Color = col
	l.MaxLines = 1
	cg := gtx
	cg.Constraints = layout.Constraints{Max: b.dims.Size}
	m := op.Record(gtx.Ops)
	d := l.Layout(cg)
	call := m.Stop()
	// In the top right corner, where headings rarely are.
	off := op.Offset(image.Pt(b.dims.Size.X-d.Size.X-gtx.Dp(6), gtx.Dp(2))).Push(gtx.Ops)
	call.Add(gtx.Ops)
	off.Pop()
}

// report passes what the boundary watches to the enclosing boundary.
func (b *Boundary) report(parent *boundaryRec, animating bool) {
	if parent == nil {
		return
	}
	parent.deps = append(parent.deps, b.deps...)
	parent.tags = append(parent.tags, b.tags...)
	parent.tags = append(parent.tags, b.manual...)
	parent.input.add(&b.input)
	parent.input.nested = append(parent.input.nested, b)
	parent.animating = parent.animating || animating
}

func (b *Boundary) hoverArea(gtx layout.Context, dims layout.Dimensions) {
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect(image.Rectangle{Max: dims.Size}).Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, b)
}

func (b *Boundary) depsSame(deps []Versioned) bool {
	if len(deps) != b.ndeps {
		return false
	}
	for i, d := range deps {
		if b.deps[i] != d {
			return false
		}
	}
	for i, d := range b.deps {
		if d.Version() != b.vers[i] {
			return false
		}
	}
	return true
}

func (b *Boundary) focusInside(gtx layout.Context) bool {
	for _, t := range b.tags {
		if gtx.Focused(t) {
			return true
		}
	}
	for _, t := range b.manual {
		if gtx.Focused(t) {
			return true
		}
	}
	return false
}

// noteFocusable tells the boundary being laid out that tag can take
// keyboard focus.
func (th *Theme) noteFocusable(tag event.Tag) {
	if th.boundary != nil {
		th.boundary.tags = append(th.boundary.tags, tag)
	}
}

// noteHover tells the boundary being laid out about a hover gesture of
// the theme, keyed by id.
func (th *Theme) noteHover(id any) {
	if th.boundary != nil {
		th.boundary.input.hovers = append(th.boundary.input.hovers, id)
	}
}

// noteClickable tells the boundary being laid out about a clickable whose
// hover a widget shows.
func (th *Theme) noteClickable(c *widget.Clickable) {
	if th.boundary != nil {
		th.boundary.input.clicks = append(th.boundary.input.clicks, c)
	}
}

func (th *Theme) noteBool(b *widget.Bool) {
	if th.boundary != nil {
		th.boundary.input.bools = append(th.boundary.input.bools, b)
	}
}

func (th *Theme) noteEnum(e *widget.Enum) {
	if th.boundary != nil {
		th.boundary.input.enums = append(th.boundary.input.enums, e)
	}
}

// InvalidateAt asks for a frame at t, and tells the Boundary being laid
// out that its content changes over time, so it lays the content out
// then instead of replaying it. Components that change at set moments,
// such as a blinking light, use it; a zero t asks for the next frame.
func (th *Theme) InvalidateAt(gtx layout.Context, t time.Time) {
	th.invalidate(gtx, op.InvalidateCmd{At: t})
}

// invalidate asks for another frame, and tells the boundary being laid
// out that its content is animating.
func (th *Theme) invalidate(gtx layout.Context, c op.InvalidateCmd) {
	if th.boundary != nil {
		th.boundary.animating = true
	}
	if c.At.IsZero() {
		gtx.Execute(op.InvalidateCmd{}) // a zero command needs no allocation
		return
	}
	gtx.Execute(c)
}
