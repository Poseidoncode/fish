// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"image/color"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
)

// Toaster holds the queue of transient notifications of a window.
type Toaster struct {
	toasts  []*toast
	actions []string
}

type toast struct {
	intent   Intent
	title    string
	message  string
	duration time.Duration
	born     time.Time
	closing  bool
	shown    bool
	close    widget.Clickable
	action   string
	key      string
	act      widget.Clickable
}

// Push queues a notification that disappears after four seconds.
func (t *Toaster) Push(intent Intent, title, message string) {
	t.PushFor(intent, title, message, 4*time.Second)
}

// PushFor queues a notification shown for d; d <= 0 keeps it until the
// user closes it.
func (t *Toaster) PushFor(intent Intent, title, message string, d time.Duration) {
	t.toasts = append(t.toasts, &toast{intent: intent, title: title, message: message, duration: d})
}

// PushAction queues a snackbar-style notification with an action button,
// such as Undo. When the user presses it, the notification closes and
// Action reports key.
func (t *Toaster) PushAction(intent Intent, title, message, action, key string) {
	t.toasts = append(t.toasts, &toast{intent: intent, title: title, message: message,
		duration: 6 * time.Second, action: action, key: key})
}

// Action reports the key of an action button pressed since the last call.
func (t *Toaster) Action() (string, bool) {
	if len(t.actions) == 0 {
		return "", false
	}
	k := t.actions[0]
	t.actions = t.actions[1:]
	return k, true
}

// Len returns the number of notifications on screen.
func (t *Toaster) Len() int { return len(t.toasts) }

// ToastsStyle draws a Toaster's notifications in the bottom right corner.
type ToastsStyle struct {
	Toaster *Toaster
	Width   unit.Dp
	th      *Theme
}

// Toasts returns the style for t.
func Toasts(th *Theme, t *Toaster) ToastsStyle {
	return ToastsStyle{Toaster: t, Width: 340, th: th}
}

// Layout draws the notifications over the area offered by gtx. Call it
// after the rest of the window.
func (s ToastsStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	tq := s.Toaster
	full := gtx.Constraints.Max
	margin := gtx.Dp(S6)
	gap := gtx.Dp(S2)
	w := min(gtx.Dp(s.Width), full.X-2*margin)
	y := full.Y - margin
	kept := make([]*toast, 0, len(tq.toasts))
	for i := len(tq.toasts) - 1; i >= 0; i-- {
		t := tq.toasts[i]
		if t.born.IsZero() {
			t.born = gtx.Now
		}
		if t.close.Clicked(gtx) {
			t.closing = true
		}
		if t.act.Clicked(gtx) && !t.closing {
			t.closing = true
			tq.actions = append(tq.actions, t.key)
		}
		if t.duration > 0 && !t.closing {
			end := t.born.Add(t.duration)
			if !gtx.Now.Before(end) {
				t.closing = true
			} else {
				s.th.invalidate(gtx, op.InvalidateCmd{At: end})
			}
		}
		if !t.shown {
			// Start hidden, so that the toast slides in.
			t.shown = true
			th.AnimateBool(gtx, t, slotOpen, false, th.Motion.Normal)
		}
		a := th.AnimateBool(gtx, t, slotOpen, !t.closing, th.Motion.Normal)
		if t.closing && a <= 0 {
			continue
		}
		m := op.Record(gtx.Ops)
		tg := gtx
		tg.Constraints = layout.Exact(image.Pt(w, 0))
		tg.Constraints.Max.Y = full.Y
		d := s.layoutToast(tg, t)
		call := m.Stop()
		h := int(float32(d.Size.Y+gap) * a)
		y -= h
		ty := th.Animate(gtx, t, slotValue, float32(y), th.Motion.Normal)
		x := startX(gtx, full.X, full.X-margin-w+int((1-a)*float32(gtx.Dp(24))), w)
		st := op.Offset(image.Pt(x, int(ty))).Push(gtx.Ops)
		o := paint.PushOpacity(gtx.Ops, a)
		call.Add(gtx.Ops)
		o.Pop()
		st.Pop()
		kept = append(kept, t)
	}
	// kept is newest first; restore the original order.
	for i, j := 0, len(kept)-1; i < j; i, j = i+1, j-1 {
		kept[i], kept[j] = kept[j], kept[i]
	}
	tq.toasts = kept
	return layout.Dimensions{Size: full}
}

func (s ToastsStyle) layoutToast(gtx layout.Context, t *toast) layout.Dimensions {
	th := s.th
	sc := &th.Scheme
	tone := th.tone(t.intent)
	w := gtx.Constraints.Max.X
	pad := gtx.Dp(S4)
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints = layout.Constraints{Min: image.Pt(w-2*pad, 0), Max: image.Pt(w-2*pad, gtx.Constraints.Max.Y)}
	dims := flexRow(cg, layout.Flex{Alignment: layout.Start},
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d := gtx.Dp(20)
			fillCircle(gtx, image.Pt(d/2, d/2), d/2, tone.Soft)
			fillCircle(gtx, image.Pt(d/2, d/2), gtx.Dp(4), tone.Base)
			return startInset(gtx, layout.Inset{Right: 12}).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(d, d)}
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return Column(gtx, 2,
				func(gtx layout.Context) layout.Dimensions {
					return Text(th, BodyStrong, t.title).Layout(gtx)
				},
				func(gtx layout.Context) layout.Dimensions {
					if t.message == "" {
						return layout.Dimensions{}
					}
					return Text(th, Caption, t.message).Muted().Layout(gtx)
				},
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if t.action == "" {
				return layout.Dimensions{}
			}
			return startInset(gtx, layout.Inset{Left: 8, Top: -5}).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				b := GhostButton(th, &t.act, t.action)
				b.Size = Small
				b.selected = 1
				return b.Layout(gtx)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return startInset(gtx, layout.Inset{Left: 8}).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return closeButton(gtx, th, &t.close, 22)
			})
		}),
	)
	call := m.Stop()
	size := image.Pt(w, dims.Size.Y+2*pad)
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(th.Radius.Lg)
	Shadow(gtx, th, rect, rr, Mid)
	fillRRect(gtx, rect, rr, sc.SurfaceRaised)
	strokeRRect(gtx, rect, rr, float32(gtx.Dp(1)), sc.Border)
	area := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, t)
	area.Pop()
	off := op.Offset(image.Pt(pad, pad)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	off.Pop()
	return layout.Dimensions{Size: size}
}

// closeButton draws a small round button with a cross.
func closeButton(gtx layout.Context, th *Theme, c *widget.Clickable, size unit.Dp) layout.Dimensions {
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.DescriptionOp(th.Strings.Close).Add(gtx.Ops)
		st := clickState(gtx, th, c)
		s := gtx.Dp(size)
		// In Touch density the target grows; the cross stays its size.
		t := gtx.Dp(th.dense(size))
		o := op.Offset(image.Pt((t-s)/2, (t-s)/2)).Push(gtx.Ops)
		fillCircle(gtx, image.Pt(s/2, s/2), s/2, stateOverlay(th.Scheme.Text, st.hover, st.press))
		drawCross(gtx, float32(s), float32(gtx.Dp(1.5)), Mix(th.Scheme.TextSubtle, th.Scheme.Text, st.hover))
		o.Pop()
		return layout.Dimensions{Size: image.Pt(t, t)}
	})
}

func drawCross(gtx layout.Context, s, width float32, c color.NRGBA) {
	a, b := s*0.32, s*0.68
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(a, a))
	p.LineTo(f32.Pt(b, b))
	p.MoveTo(f32.Pt(b, a))
	p.LineTo(f32.Pt(a, b))
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: width}.Op())
}
