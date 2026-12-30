// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"image"
	"image/color"
	"image/draw"
)

// TrayOptions describe an icon in the system tray (Windows), the status
// area (Linux) or the menu bar extras (macOS).
type TrayOptions struct {
	// ID identifies the program, as in fish.json.
	ID string
	// Title names the program where the system lists tray icons.
	Title string
	// Tooltip shows when the pointer rests on the icon.
	Tooltip string
	// Icon is drawn at the tray's size, usually 16 to 32 pixels; give a
	// square image of 64 pixels or more. On macOS, Template draws it in
	// the menu bar's color, so use a black shape on transparency.
	Icon     image.Image
	Template bool
	// Menu shows on a right click, and on macOS on any click.
	Menu []MenuItem
	// OnActivate runs on a left click (Windows, Linux), for example to
	// show the window.
	OnActivate func()
}

// Tray is a tray icon. Its methods are safe to call from any goroutine.
type Tray struct {
	impl trayImpl
}

type trayImpl interface {
	setMenu(items []MenuItem) error
	setIcon(img image.Image) error
	setTooltip(s string) error
	notify(title, body string) error
	close() error
}

// NewTray shows an icon in the tray. On Linux it uses the
// StatusNotifierItem protocol, which KDE Plasma, XFCE, Cinnamon and
// others show, and GNOME with the AppIndicator extension (installed by
// default on Ubuntu); without a host it returns an error.
func NewTray(o TrayOptions) (*Tray, error) {
	impl, err := newTray(o)
	if err != nil {
		return nil, err
	}
	return &Tray{impl: impl}, nil
}

// SetMenu replaces the menu.
func (t *Tray) SetMenu(items []MenuItem) error { return t.impl.setMenu(items) }

// SetIcon replaces the icon, for example to show a state.
func (t *Tray) SetIcon(img image.Image) error { return t.impl.setIcon(img) }

// SetTooltip replaces the tooltip.
func (t *Tray) SetTooltip(s string) error { return t.impl.setTooltip(s) }

// Notify shows a notification from the tray icon. On Windows this is
// the way to notify; elsewhere it is the same as the Notify function.
func (t *Tray) Notify(title, body string) error { return t.impl.notify(title, body) }

// Close removes the icon.
func (t *Tray) Close() error { return t.impl.close() }

// scaled returns img at size × size pixels, in straight (not
// premultiplied) alpha, averaging the pixels each output pixel covers.
func scaled(img image.Image, size int) *image.NRGBA {
	b := img.Bounds()
	src := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(src, src.Bounds(), img, b.Min, draw.Src)
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	sw, sh := b.Dx(), b.Dy()
	for y := 0; y < size; y++ {
		y0, y1 := y*sh/size, max((y+1)*sh/size, y*sh/size+1)
		for x := 0; x < size; x++ {
			x0, x1 := x*sw/size, max((x+1)*sw/size, x*sw/size+1)
			var r, g, bl, a, n uint32
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					c := src.RGBAAt(sx, sy)
					r, g, bl, a, n = r+uint32(c.R), g+uint32(c.G), bl+uint32(c.B), a+uint32(c.A), n+1
				}
			}
			if a == 0 {
				continue
			}
			out.SetNRGBA(x, y, color.NRGBA{uint8(r * 255 / a), uint8(g * 255 / a), uint8(bl * 255 / a), uint8(a / n)})
		}
	}
	return out
}
