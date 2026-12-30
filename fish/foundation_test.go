// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"testing"

	"image"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/unit"
)

func TestBinding(t *testing.T) {
	v := NewValue[float32](0.4)
	var a, b Binding[float32]
	a.Value, b.Value = v, v
	var fa, fb float32
	a.Sync(&fa)
	b.Sync(&fb)
	if fa != 0.4 || fb != 0.4 {
		t.Fatalf("initial sync: %v %v", fa, fb)
	}
	fa = 0.9 // the user moves widget A
	a.Sync(&fa)
	b.Sync(&fb)
	if v.Get() != 0.9 || fb != 0.9 {
		t.Fatalf("A→B: value %v, b %v", v.Get(), fb)
	}
	notified := 0
	v.Watch(func(float32) { notified++ })
	v.Set(0.1) // from code
	a.Sync(&fa)
	b.Sync(&fb)
	if fa != 0.1 || fb != 0.1 || notified != 1 {
		t.Fatalf("code→widgets: %v %v notified %d", fa, fb, notified)
	}
}

func TestBreakpoint(t *testing.T) {
	for _, c := range []struct {
		w    int
		want WindowClass
	}{{400, CompactWindow}, {700, MediumWindow}, {1200, ExpandedWindow}} {
		gtx := layout.Context{Metric: unit.Metric{PxPerDp: 2}, Constraints: layout.Exact(image.Pt(c.w*2, 100))}
		if got := Breakpoint(gtx); got != c.want {
			t.Errorf("width %d: got %v want %v", c.w, got, c.want)
		}
	}
}

func TestMoveItem(t *testing.T) {
	s := []int{0, 1, 2, 3, 4}
	MoveItem(s, 0, 3)
	if s[0] != 1 || s[3] != 0 || s[4] != 4 {
		t.Fatal(s)
	}
	MoveItem(s, 3, 0)
	for i, v := range s {
		if v != i {
			t.Fatal(s)
		}
	}
}

func TestHex(t *testing.T) {
	c, ok := ParseHex("#4f46e5")
	if !ok || Hex(c) != "#4f46e5" {
		t.Fatal(c, ok)
	}
	c, ok = ParseHex("abc")
	if !ok || Hex(c) != "#aabbcc" {
		t.Fatal(c)
	}
	h, s, v := toHSV(c)
	if back := hsv(h, s, v); Hex(back) != "#aabbcc" {
		t.Fatalf("round trip %s", Hex(back))
	}
}

func TestRules(t *testing.T) {
	th := NewTheme()
	f := Field{Rules: []Rule{th.Required(), th.EmailRule()}}
	if f.Validate() {
		t.Fatal("empty should fail")
	}
	f.Editor.SetText("ada@example.com")
	if !f.Validate() {
		t.Fatal(f.Error())
	}
	th.Strings = ChineseStrings
	if got := th.MinLength(8)("abc"); got != "請至少輸入 8 個字元。" {
		t.Fatal(got)
	}
}
