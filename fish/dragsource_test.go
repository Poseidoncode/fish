// SPDX-License-Identifier: Apache-2.0

package fish_test

import (
	"image"
	"testing"

	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

func TestDragSourceStartsAfterThreshold(t *testing.T) {
	src := &fish.DragSource{Paths: []string{"/tmp/a.txt"}}
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		return src.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(200, 100)}
		})
	}, fishtest.Size(300, 200))
	w.Frame()

	w.ClickAt(image.Pt(50, 50))
	w.Frame()
	if src.Started() {
		t.Fatal("a click started a drag")
	}

	w.DragFrom(image.Pt(50, 50), image.Pt(54, 50)) // less than 6 dp
	w.Frame()
	if src.Started() {
		t.Fatal("a 4 px move started a drag")
	}

	w.DragFrom(image.Pt(50, 50), image.Pt(120, 80))
	w.Frame()
	if !src.Started() {
		t.Fatal("a long pull did not start a drag")
	}
	if src.Started() {
		t.Fatal("Started stays true: it must report once per pull")
	}
}

func TestDragSourceWithoutPathsNeverStarts(t *testing.T) {
	src := &fish.DragSource{}
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		return src.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(200, 100)}
		})
	}, fishtest.Size(300, 200))
	w.Frame()
	w.DragFrom(image.Pt(50, 50), image.Pt(150, 80))
	w.Frame()
	if src.Started() {
		t.Fatal("started with nothing to carry")
	}
}
