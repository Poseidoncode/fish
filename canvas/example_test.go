// SPDX-License-Identifier: Apache-2.0

package canvas_test

import (
	"fmt"
	"image"
	"image/color"

	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/layout"

	"github.com/Poseidoncode/fish/canvas"
	"github.com/Poseidoncode/fish/fish"
)

// A view that paints a square dab wherever the pointer draws. The Image
// and the View live outside the frame loop.
func ExampleViewOf() {
	th := fish.NewTheme()
	img := canvas.NewImage(2048, 2048)
	img.Fill(img.Bounds(), color.White)
	var view canvas.View
	_ = func(gtx layout.Context) layout.Dimensions {
		for {
			e, ok := view.Update(gtx)
			if !ok {
				break
			}
			if e.Kind == pointer.Press || e.Kind == pointer.Drag {
				r := 2 + int(6*e.Pressure)
				at := image.Pt(int(e.Pos.X), int(e.Pos.Y))
				img.Fill(image.Rectangle{Min: at.Sub(image.Pt(r, r)), Max: at.Add(image.Pt(r, r))}, color.Black)
			}
		}
		return canvas.ViewOf(th, &view, img).Layout(gtx)
	}
}

// Tiles that were never painted take no memory; a snapshot keeps the
// tiles of a region for undo.
func ExampleImage_Snapshot() {
	img := canvas.NewImage(1024, 1024)
	r := image.Rect(10, 10, 40, 40)
	before := img.Snapshot(r)
	img.Fill(r, color.RGBA{R: 255, A: 255})
	used, total := img.Tiles()
	fmt.Println(used, total)
	img.Restore(before)
	fmt.Println(img.RGBAAt(20, 20).A)
	// Output:
	// 1 16
	// 0
}
