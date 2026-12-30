// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"image"
	"log"
	"os"

	"github.com/Poseidoncode/loaves/app"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// Demo is the window's content: the shader's picture and its settings.
type Demo struct {
	th         *fish.Theme
	zoom, hue  fish.NumberField
	params     *params
	img        paint.CustomImage
	size       image.Point
	drawnWith  string
	lastParams params
}

// NewDemo returns the demo with its starting settings.
func NewDemo(th *fish.Theme) *Demo {
	d := &Demo{th: th, params: &params{zoom: 1, hue: 0.6}}
	d.zoom.Value, d.hue.Value = 100, 216
	return d
}

// picture returns the custom image for size, made again when the size
// changes.
func (d *Demo) picture(size image.Point) paint.CustomImage {
	if size != d.size {
		d.size = size
		p := d.params
		d.img = paint.NewCustomImage(size, func(t paint.CustomTarget) {
			d.drawnWith = t.API
			drawShader(t, *p)
		})
	}
	return d.img
}

// Layout lays out the demo.
func (d *Demo) Layout(gtx C) D {
	th := d.th
	d.params.zoom = float32(d.zoom.Value / 100)
	d.params.hue = float32(d.hue.Value / 360)
	if *d.params != d.lastParams {
		d.lastParams = *d.params
		if d.img.Size() != (image.Point{}) {
			d.img.Invalidate()
		}
	}
	return th.Root(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(d.controls),
			layout.Rigid(layout.Spacer{Height: 12}.Layout),
			layout.Flexed(1, d.pictureView),
		)
	})
}

// controls lays out the shader's settings.
func (d *Demo) controls(gtx C) D {
	th := d.th
	zoom := fish.NumberInput(th, &d.zoom, "Zoom")
	zoom.Min, zoom.Max, zoom.Step, zoom.Unit = 10, 100000, 5, "%"
	hue := fish.NumberInput(th, &d.hue, "Hue")
	hue.Min, hue.Max, hue.Unit = 0, 360, "°"
	return layout.Flex{Spacing: layout.SpaceBetween}.Layout(gtx,
		layout.Flexed(1, zoom.Layout),
		layout.Rigid(layout.Spacer{Width: 16}.Layout),
		layout.Flexed(1, hue.Layout),
	)
}

// pictureView draws the shader's picture over all the space it is given.
func (d *Demo) pictureView(gtx C) D {
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return D{}
	}
	img := d.picture(size)
	st := clip.Rect{Max: size}.Push(gtx.Ops)
	img.Op().Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	st.Pop()
	if d.drawnWith != "" && d.drawnWith != "opengl" {
		fish.Text(d.th, fish.Caption, fmt.Sprintf("The shader is written for OpenGL; this window uses %s.", d.drawnWith)).Layout(gtx)
	}
	return D{Size: size}
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Fish GPU shader"), app.Size(unit.Dp(900), unit.Dp(700)))
		th := fish.NewTheme()
		d := NewDemo(th)
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				if e.Err != nil {
					log.Fatal(e.Err)
				}
				os.Exit(0)
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				layout.UniformInset(16).Layout(gtx, d.Layout)
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}
