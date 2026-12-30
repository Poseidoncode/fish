// SPDX-License-Identifier: Apache-2.0

//go:build linux && cgo

package main

import (
	"image"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// The demo's shader draws the picture inside the Fish window, and a new
// hue redraws it.
func TestShaderDraws(t *testing.T) {
	win, err := headless.NewWindow(400, 300)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	d := NewDemo(fish.NewTheme())
	var router input.Router
	frame := func() *image.RGBA {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Now: time.Now(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(400, 300)), Source: router.Source()}
		d.Layout(gtx)
		if err := win.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		router.Frame(&ops)
		img := image.NewRGBA(image.Rect(0, 0, 400, 300))
		if err := win.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		return img
	}
	shot := frame()
	if d.drawnWith != "opengl" {
		t.Skipf("the shader is for OpenGL; drawn with %q", d.drawnWith)
	}
	// Left of the set, outside it: a bright escape color.
	before := shot.RGBAAt(20, 250)
	if before.A != 255 || int(before.R)+int(before.G)+int(before.B) < 100 {
		t.Fatalf("picture pixel %v, want a bright color", before)
	}
	d.hue.Value = 40
	frame()
	after := frame().RGBAAt(20, 250)
	if after == before {
		t.Fatalf("a new hue left the pixel at %v", after)
	}
}
