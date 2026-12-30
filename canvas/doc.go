// SPDX-License-Identifier: Apache-2.0

/*
Package canvas shows a large image that the user zooms, pans and turns,
for drawing and photo programs.

An Image keeps its pixels in tiles of 256 by 256, so that a brush
stroke sends only the tiles it touched to the GPU, and keeps smaller
copies for drawing it zoomed out. A View holds the zoom, position and
rotation, and turns pointer input into image pixels:

	img := canvas.NewImage(4096, 4096)
	var view canvas.View
	...
	for {
		e, ok := view.Update(gtx)
		if !ok {
			break
		}
		// e.Pos is in image pixels; paint with img.Paint.
	}
	canvas.ViewOf(th, &view, img).Layout(gtx)

The view zooms about the pointer, with the wheel while Ctrl or Cmd is
held (or always, with View.WheelZoom), and pans with the middle button,
the wheel, or the primary button when View.Navigate is Pan. Two fingers
pan, pinch and twist. A checkerboard shows under transparent pixels and
a line around every pixel from 8x zoom.

Painting, layers, blending and undo of strokes are the program's;
Image.Snapshot and Image.Restore help with undo.

# Stability

Experimental: this package may change in any v1.x release; Fish's v1
compatibility promise does not cover it. See
docs/rfc/creative-tools.md.
*/
package canvas
