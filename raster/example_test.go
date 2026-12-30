// SPDX-License-Identifier: Apache-2.0

package raster_test

import (
	"fmt"
	"image"

	"github.com/Poseidoncode/fish/raster"
)

// A painting program keeps its pixels in a layer, commits each stroke to
// the history, and copies what changed to the screen; with Fish, inside
// canvas.Image.Paint:
//
//	if r := layer.Changed(); !r.Empty() {
//		img.Paint(r, func(dst *image.RGBA) { layer.CopyTo(dst, r) })
//	}
func Example() {
	store, err := raster.NewScratchStore("", 0) // pixels outside the Go heap
	if err != nil {
		panic(err)
	}
	defer store.Close()
	layer := raster.NewLayer(8000, 6000, store)
	history := raster.NewHistory(layer)

	dab := image.NewRGBA(image.Rect(0, 0, 24, 24))
	for i := range dab.Pix {
		dab.Pix[i] = 0xff // opaque white
	}
	for x := 0; x < 2000; x += 8 { // a stroke across eight tiles
		layer.BlendOver(image.Rect(x, 100, x+24, 124), dab, image.Point{})
	}
	history.Commit("stroke")
	fmt.Println("after the stroke:", layer.At(500, 110))
	history.Undo()
	fmt.Println("after undo:", layer.At(500, 110))
	fmt.Println("undo keeps", history.Bytes()/raster.TileBytes, "tiles")
	// Output:
	// after the stroke: [255 255 255 255]
	// after undo: [0 0 0 0]
	// undo keeps 8 tiles
}
