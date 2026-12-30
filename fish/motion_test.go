// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
)

func TestAnimate(t *testing.T) {
	th := NewTheme()
	var ops op.Ops
	start := time.Unix(1000, 0)
	gtx := layout.Context{Ops: &ops, Now: start}
	id := new(int)
	if v := th.Animate(gtx, id, slotValue, 1, time.Second); v != 1 {
		t.Fatalf("first value = %v, want the target 1", v)
	}
	// Retarget to 0 and sample the transition.
	if v := th.Animate(gtx, id, slotValue, 0, time.Second); v != 1 {
		t.Fatalf("value at retarget = %v, want 1", v)
	}
	gtx.Now = start.Add(500 * time.Millisecond)
	mid := th.Animate(gtx, id, slotValue, 0, time.Second)
	if mid <= 0 || mid >= 1 {
		t.Fatalf("midway value = %v, want inside (0, 1)", mid)
	}
	if mid > 0.5 {
		t.Errorf("ease-out should be past halfway at t=0.5, got %v", mid)
	}
	gtx.Now = start.Add(2 * time.Second)
	if v := th.Animate(gtx, id, slotValue, 0, time.Second); v != 0 {
		t.Fatalf("final value = %v, want 0", v)
	}
	// Slots are independent.
	if v := th.Animate(gtx, id, slotHover, 0.25, time.Second); v != 0.25 {
		t.Fatalf("other slot = %v, want 0.25", v)
	}
}

func TestEasing(t *testing.T) {
	for _, f := range []func(float32) float32{EaseOutCubic, EaseInOutCubic} {
		if f(0) != 0 || f(1) != 1 {
			t.Errorf("easing endpoints: f(0)=%v f(1)=%v", f(0), f(1))
		}
	}
}
