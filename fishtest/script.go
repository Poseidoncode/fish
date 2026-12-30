// SPDX-License-Identifier: Apache-2.0

package fishtest

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/f32"
	"github.com/Poseidoncode/loaves/io/event"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/key"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"
)

var recordFlag = flag.Bool("fishtest.record", false, "Replay records a session in a live window instead of replaying it")

// Script is a recorded session: steps that Run performs in order. It is
// stored as JSON and meant to be read and edited by hand.
type Script struct {
	Version int `json:"version"`
	// Size is the window's size in dp when the session was recorded.
	Size  [2]int `json:"size,omitempty"`
	Steps []Step `json:"steps"`
}

// Step is one action of a Script. Do names it:
//
//	click, doubleclick, rightclick  Target (or Desc) and At, or At alone in dp
//	drag      from Target and At (or At in dp) by To, in dp
//	scroll    over Target by Scroll, in pixels
//	type      Text into the focused editor
//	key       Keys, as for Window.Press
//	wait      Wait, a duration such as "1.5s"
//	find      wait for Target to be visible
//	gone      wait for Target to go away
//	match     compare a screenshot with Name, as Window.Match
type Step struct {
	Do     string `json:"do"`
	Target string `json:"target,omitempty"`
	// Desc names a target by its accessible description instead, for
	// controls without a name, such as icon buttons.
	Desc string `json:"desc,omitempty"`
	// Nth picks among controls with the same name, from 0.
	Nth    int       `json:"nth,omitempty"`
	At     []float32 `json:"at,omitempty"`
	To     []float32 `json:"to,omitempty"`
	Scroll []float32 `json:"scroll,omitempty"`
	Text   string    `json:"text,omitempty"`
	Keys   string    `json:"keys,omitempty"`
	Wait   string    `json:"wait,omitempty"`
	Name   string    `json:"name,omitempty"`
}

// ReadScript reads a Script from a JSON file.
func ReadScript(path string) (Script, error) {
	var s Script
	b, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s: %w", path, err)
	}
	if s.Version != 1 {
		return s, fmt.Errorf("%s: version %d; this fishtest reads version 1", path, s.Version)
	}
	return s, nil
}

// WriteScript writes s as indented JSON.
func WriteScript(path string, s Script) error {
	s.Version = 1
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// Replay runs the session recorded in path in a window without a
// display, and returns the window for further checks.
//
// With -fishtest.record it opens a live window instead and records what
// a person does in it into path, until they close the window. F12 adds
// a screenshot comparison at that point of the session.
func Replay(t testing.TB, path string, w layout.Widget, opts ...Option) *Window {
	t.Helper()
	if *recordFlag {
		win := Live(t, w, opts...)
		s := win.Record()
		if err := WriteScript(path, s); err != nil {
			t.Fatal(err)
		}
		t.Logf("fishtest: recorded %d steps in %s", len(s.Steps), path)
		return win
	}
	s, err := ReadScript(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Size != [2]int{} {
		opts = append([]Option{Size(s.Size[0], s.Size[1])}, opts...)
	}
	win := New(t, w, opts...)
	win.Run(s)
	return win
}

// Run performs the steps of s.
func (w *Window) Run(s Script) {
	w.t.Helper()
	for i, st := range s.Steps {
		w.runStep(i, st)
	}
}

func (w *Window) dp(v []float32) image.Point {
	m := w.Metric()
	return image.Pt(int(v[0]*m.PxPerDp+.5), int(v[1]*m.PxPerDp+.5))
}

func (w *Window) target(st Step) *Element {
	w.t.Helper()
	m := Name(st.Target)
	if st.Desc != "" {
		m = descIs(st.Desc)
	}
	e := &Element{w: w, m: m, index: st.Nth}
	w.Wait(fmt.Sprintf("control %d with %s", st.Nth, m), e.Exists)
	return e
}

func descIs(d string) Matcher {
	return matcherFunc{func(n *input.SemanticNode) bool { return n.Desc.Description == d }, fmt.Sprintf("description %q", d)}
}

func (st Step) hasTarget() bool { return st.Target != "" || st.Desc != "" }

// point returns where a step acts: a fraction of its target, or a dp
// position in the window.
func (w *Window) point(i int, st Step) image.Point {
	w.t.Helper()
	if st.hasTarget() {
		e := w.target(st)
		if len(st.At) == 2 {
			return e.at(st.At[0], st.At[1])
		}
		return e.Center()
	}
	if len(st.At) != 2 {
		w.t.Fatalf("fishtest: step %d (%s) has neither a target nor a position", i+1, st.Do)
	}
	return w.dp(st.At)
}

func (w *Window) runStep(i int, st Step) {
	w.t.Helper()
	switch st.Do {
	case "click":
		w.ClickAt(w.point(i, st))
	case "doubleclick":
		w.clickAt(w.point(i, st), pointer.ButtonPrimary, 2)
	case "rightclick":
		w.clickAt(w.point(i, st), pointer.ButtonSecondary, 1)
	case "drag":
		from := w.point(i, st)
		if len(st.To) != 2 {
			w.t.Fatalf("fishtest: step %d (drag) has no \"to\"", i+1)
		}
		w.DragFrom(from, from.Add(w.dp(st.To)))
	case "scroll":
		if len(st.Scroll) != 2 {
			w.t.Fatalf("fishtest: step %d (scroll) has no \"scroll\"", i+1)
		}
		w.ScrollAt(w.point(i, st), st.Scroll[0], st.Scroll[1])
	case "type":
		w.Type(st.Text)
	case "key":
		w.Press(st.Keys)
	case "wait":
		d, err := time.ParseDuration(st.Wait)
		if err != nil {
			w.t.Fatalf("fishtest: step %d: %v", i+1, err)
		}
		w.Advance(d)
	case "find":
		w.target(st)
	case "gone":
		m := Name(st.Target)
		if st.Desc != "" {
			m = descIs(st.Desc)
		}
		w.Wait(fmt.Sprintf("%s to go away", m), func() bool { _, ok := w.Query(m); return !ok })
	case "match":
		w.Match(st.Name)
	default:
		w.t.Fatalf("fishtest: step %d: unknown action %q", i+1, st.Do)
	}
}

// recorder turns the person's input in a live window into steps.
type recorder struct {
	steps   []Step
	last    time.Time
	press   *pointer.Event
	pressAt time.Time
	moved   bool
	pending *Step // a click that may become a double click
	shots   int
}

// Record collects what a person does in a live window until they close
// it, and returns it as a Script. Their input reaches the widget as
// usual. It fails the test for a window without a display.
func (w *Window) Record() Script {
	w.t.Helper()
	if w.live == nil {
		w.t.Fatalf("fishtest: Record needs a live window")
	}
	r := &recorder{last: w.now}
	w.rec = r
	w.live.onInput = r.input
	w.t.Logf("fishtest: recording; close the window to finish, F12 adds a screenshot comparison")
	for !w.Closed() {
		w.live.win.Invalidate()
		select {
		case e := <-w.live.frames:
			w.now = e.Now
			w.live.size, w.live.metric = e.Size, e.Metric
			w.live.forward(w, e.Source)
			w.layout(w.live.size, w.live.metric)
			w.live.addCapture(&w.ops)
			e.Frame(&w.ops)
			w.live.done <- struct{}{}
		case <-w.live.closed:
		}
	}
	r.flush()
	w.live.onInput = nil
	w.rec = nil
	m := w.live.metric
	return Script{Version: 1, Size: [2]int{int(float32(w.live.size.X)/m.PxPerDp + .5), int(float32(w.live.size.Y)/m.PxPerDp + .5)}, Steps: r.steps}
}

func (r *recorder) flush() {
	if r.pending != nil {
		r.steps = append(r.steps, *r.pending)
		r.pending = nil
	}
}

func (r *recorder) add(w *Window, st Step) {
	if gap := w.now.Sub(r.last); gap > 2*time.Second && len(r.steps) > 0 {
		r.flush()
		r.steps = append(r.steps, Step{Do: "wait", Wait: gap.Round(100 * time.Millisecond).String()})
	}
	r.last = w.now
	if st.Do == "click" {
		if p := r.pending; p != nil && p.Target == st.Target && p.Nth == st.Nth && st.Target != "" {
			p.Do = "doubleclick"
			r.flush()
			return
		}
		r.flush()
		r.pending = &st
		return
	}
	r.flush()
	// Consecutive typing joins into one step.
	if n := len(r.steps); st.Do == "type" && n > 0 && r.steps[n-1].Do == "type" {
		r.steps[n-1].Text += st.Text
		return
	}
	r.steps = append(r.steps, st)
}

// input sees one event of the person's and reports whether it reaches the
// widget.
func (r *recorder) input(w *Window, ev event.Event) bool {
	switch e := ev.(type) {
	case key.Event:
		if e.State != key.Press {
			return true
		}
		if e.Name == key.NameF12 && e.Modifiers == 0 {
			r.shots++
			r.add(w, Step{Do: "match", Name: fmt.Sprintf("step-%d", r.shots)})
			return false
		}
		r.add(w, Step{Do: "key", Keys: keyString(e.Name, e.Modifiers)})
	case key.EditEvent:
		r.add(w, Step{Do: "type", Text: e.Text})
	case pointer.Event:
		switch e.Kind {
		case pointer.Press:
			c := e
			r.press, r.pressAt, r.moved = &c, w.now, false
		case pointer.Drag:
			if p := r.press; p != nil && dist(p.Position, e.Position) > 4*w.Metric().PxPerDp {
				r.moved = true
			}
		case pointer.Release:
			p := r.press
			if p == nil {
				break
			}
			r.press = nil
			st := r.locate(w, p.Position)
			if r.moved {
				st.Do = "drag"
				d := e.Position.Sub(p.Position)
				st.To = []float32{round1(d.X / w.Metric().PxPerDp), round1(d.Y / w.Metric().PxPerDp)}
			} else if p.Buttons == pointer.ButtonSecondary {
				st.Do = "rightclick"
			} else {
				st.Do = "click"
			}
			r.add(w, st)
		case pointer.Scroll:
			st := r.locate(w, e.Position)
			st.Do = "scroll"
			st.At = nil
			if n := len(r.steps); n > 0 && r.pending == nil && r.steps[n-1].Do == "scroll" && r.steps[n-1].Target == st.Target && r.steps[n-1].Desc == st.Desc && st.hasTarget() {
				r.steps[n-1].Scroll[0] += e.Scroll.X
				r.steps[n-1].Scroll[1] += e.Scroll.Y
				r.last = w.now
				return true
			}
			st.Scroll = []float32{e.Scroll.X, e.Scroll.Y}
			r.add(w, st)
		}
	}
	return true
}

// locate names the control under p: its name, which of the controls with
// that name it is, and where in it p is. Without a named control under p,
// the step keeps p in dp.
func (r *recorder) locate(w *Window, p f32.Point) Step {
	nodes := w.tree()
	byID := map[input.SemanticID]*input.SemanticNode{}
	// The smallest control under p, or failing that the smallest node
	// with a name.
	var hit, hitNamed *input.SemanticNode
	pi := pt(p)
	area := func(n *input.SemanticNode) int { return n.Desc.Bounds.Dx() * n.Desc.Bounds.Dy() }
	if len(nodes) > 0 {
		byID[nodes[0].ID] = &nodes[0]
		walk(nodes, &nodes[0], func(n *input.SemanticNode) bool {
			byID[n.ID] = n
			if !pi.In(n.Desc.Bounds) {
				return true
			}
			if n.Desc.Class != 0 && (hit == nil || area(n) <= area(hit)) {
				hit = n
			}
			if n.Desc.Label != "" && (hitNamed == nil || area(n) <= area(hitNamed)) {
				hitNamed = n
			}
			return true
		})
	}
	if hit == nil {
		hit = hitNamed
	}
	ok := hit != nil
	var id input.SemanticID
	if ok {
		id = hit.ID
	}
	// A control without a name of its own, such as a button holding a
	// label, goes by the first name inside it, as screen readers do;
	// failing that, by the nearest named control around it.
	var named *input.SemanticNode
	if n := byID[id]; ok && n != nil {
		if n.Desc.Label != "" {
			named = n
		} else {
			walk(nodes, n, func(c *input.SemanticNode) bool {
				if c.Desc.Label != "" {
					named = c
					return false
				}
				return true
			})
		}
		for p := n; named == nil && p != nil && p.ParentID != 0; {
			p = byID[p.ParentID]
			if p != nil && p.Desc.Label != "" {
				named = p
			}
		}
	}
	if named == nil && hit != nil && hit.Desc.Description != "" {
		// An icon button: no name, but a description.
		n := hit
		same := w.search(0, descIs(n.Desc.Description), true)
		nth := 0
		for i, s := range same {
			if s.ID == n.ID {
				nth = i
			}
		}
		return Step{Desc: n.Desc.Description, Nth: nth}
	}
	if n := named; n != nil {
		same := w.search(0, Name(n.Desc.Label), true)
		nth := 0
		for i, s := range same {
			if s.ID == n.ID {
				nth = i
			}
		}
		b := n.Desc.Bounds
		fx := (p.X - float32(b.Min.X)) / float32(max(1, b.Dx()-1))
		fy := (p.Y - float32(b.Min.Y)) / float32(max(1, b.Dy()-1))
		st := Step{Target: n.Desc.Label, Nth: nth}
		if !near(fx, .5) || !near(fy, .5) {
			st.At = []float32{round2(fx), round2(fy)}
		}
		return st
	}
	m := w.Metric()
	return Step{At: []float32{round1(p.X / m.PxPerDp), round1(p.Y / m.PxPerDp)}}
}

func near(a, b float32) bool { return a-b < .15 && b-a < .15 }

func dist(a, b f32.Point) float32 {
	d := a.Sub(b)
	return max(d.X, -d.X, d.Y, -d.Y)
}

func round1(v float32) float32 { return float32(int(v*10+sign(v)*.5)) / 10 }
func round2(v float32) float32 { return float32(int(v*100+sign(v)*.5)) / 100 }

func sign(v float32) float32 {
	if v < 0 {
		return -1
	}
	return 1
}

// String returns the script as JSON.
func (s Script) String() string {
	b, _ := json.MarshalIndent(s, "", "  ")
	return strings.TrimSpace(string(b))
}
