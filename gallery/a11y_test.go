// SPDX-License-Identifier: Apache-2.0

package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/widget"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

// unnamed returns the controls in nodes that a screen reader could not
// name: buttons, check boxes, radio buttons, switches and editors with no
// label or description of their own or in their children. Gio's editor
// node takes no label, so an editor whose direct parent has one, as Fish's
// text fields give it, counts as named.
func unnamed(nodes []input.SemanticNode, out *[]string) { unnamedIn(nodes, "", out) }

func unnamedIn(nodes []input.SemanticNode, parent string, out *[]string) {
	var named func(n input.SemanticNode) bool
	named = func(n input.SemanticNode) bool {
		if n.Desc.Label != "" || n.Desc.Description != "" {
			return true
		}
		for _, c := range n.Children {
			if named(c) {
				return true
			}
		}
		return false
	}
	for _, n := range nodes {
		switch n.Desc.Class {
		case semantic.Button, semantic.CheckBox, semantic.RadioButton, semantic.Switch, semantic.Editor:
			if !named(n) && !(n.Desc.Class == semantic.Editor && parent != "") {
				*out = append(*out, fmt.Sprintf("%v at %v (in %q)", n.Desc.Class, n.Desc.Bounds, parent))
			}
		}
		unnamedIn(n.Children, n.Desc.Label, out)
	}
}

// TestEveryControlHasAName lays out every gallery page, scrolled through,
// and checks that screen readers can name every control on it.
func TestEveryControlHasAName(t *testing.T) {
	for p := Page(0); p < numPages; p++ {
		th := fish.NewTheme()
		a := New(th)
		a.Page = p
		w := fishtest.New(t, a.Layout, fishtest.Size(1360, 900), fishtest.FrameStep(time.Second))
		var missing []string
		for step := 0; step < 40; step++ {
			// AppendSemantics lists every node after the root; the root's
			// tree holds them all once.
			if nodes := w.Router().AppendSemantics(nil); len(nodes) > 0 {
				unnamed(nodes[:1], &missing)
			}
			a.scroll.Position.First++
			if a.scroll.Position.First >= len(a.pageItems[p])+1 {
				break
			}
			w.Frame()
		}
		if len(missing) > 0 {
			seen := map[string]bool{}
			var uniq []string
			for _, m := range missing {
				if !seen[m] {
					seen[m] = true
					uniq = append(uniq, m)
				}
			}
			t.Errorf("%s: %d controls without a name:\n  %s", pageInfo[p].title, len(uniq), strings.Join(uniq, "\n  "))
		}
	}
}

// TestFocusFollowsReadingOrder tabs through the text fields of the Forms
// page: focus visits them in reading order, row by row, and skips the
// disabled one.
func TestFocusFollowsReadingOrder(t *testing.T) {
	th := fish.NewTheme()
	a := New(th)
	a.Page = Forms
	w := fishtest.New(t, a.Layout, fishtest.Size(1360, 900))
	src := w.Router().Source()
	fields := []struct {
		name string
		e    *widget.Editor
	}{{"Full name", &a.name}, {"Email", &a.email}, {"Password", &a.password}, {"Search", &a.search}, {"About you", &a.bio}}
	var order []string
	for i := 0; i < 60 && len(order) < len(fields); i++ {
		w.MoveFocus(true)
		for _, f := range fields {
			if src.Focused(f.e) && (len(order) == 0 || order[len(order)-1] != f.name) {
				order = append(order, f.name)
			}
		}
		if src.Focused(&a.disabled) {
			t.Fatal("focus reached the disabled field")
		}
	}
	want := []string{"Full name", "Email", "Password", "Search", "About you"}
	if strings.Join(order, ", ") != strings.Join(want, ", ") {
		t.Errorf("focus order %q, want %q", order, want)
	}
}

// TestFormsByName fills the Forms page the way a person does, finding
// each control by the name a screen reader announces.
func TestFormsByName(t *testing.T) {
	th := fish.NewTheme()
	a := New(th)
	w := fishtest.New(t, a.Layout, fishtest.Size(1360, 900))
	w.Find("Forms").Click()
	w.Find("Full name").SetText("Grace Hopper")
	if got := a.name.Text(); got != "Grace Hopper" {
		t.Errorf("name = %q", got)
	}
	w.Find("Email").SetText("grace@example.com")
	if got := a.email.Text(); got != "grace@example.com" {
		t.Errorf("email = %q", got)
	}
	vol := w.ScrollToBy(fishtest.All(fishtest.Name("Volume"), fishtest.Description("%")))
	vol.ClickAt(1, .5)
	if got := vol.Description(); got != "100%" {
		t.Errorf("volume after a click at the right end = %s", got)
	}
	w.Find("Dark").Click()
	if !th.Dark() {
		t.Error("Dark didn't switch the theme")
	}
}

// TestReplayKeepsNames compares the screen reader tree of every page
// while its sections replay their drawing with the tree while they are
// laid out: no named control may go missing. The theme editor's preview
// is left out: its widgets use the theme being edited, which the page's
// Boundary doesn't follow, so on Gio they leave the tree while it
// replays (Loaves keeps them).
func TestReplayKeepsNames(t *testing.T) {
	for p := Page(0); p < numPages; p++ {
		if p == ThemeEditor {
			continue
		}
		var sets [2]map[string]int
		for k, cache := range []bool{false, true} {
			a := New(fish.NewTheme())
			a.Page = p
			w := fishtest.New(t, a.Layout, fishtest.Size(1360, 3000))
			if !cache {
				for _, b := range a.bounds[p] {
					b.PromoteAfter = 1 << 30
				}
			}
			w.Frames(8)
			sets[k] = map[string]int{}
			var walk func(ns []input.SemanticNode)
			walk = func(ns []input.SemanticNode) {
				for _, n := range ns {
					if n.Desc.Label != "" || n.Desc.Description != "" {
						sets[k][fmt.Sprintf("%v %q (%s)", n.Desc.Class, n.Desc.Label, n.Desc.Description)]++
					}
					walk(n.Children)
				}
			}
			walk(w.Router().AppendSemantics(nil)[:1])
		}
		for k, n := range sets[0] {
			if sets[1][k] < n {
				t.Errorf("%s: %s leaves the tree while the page replays", pageInfo[p].title, k)
			}
		}
	}
}
