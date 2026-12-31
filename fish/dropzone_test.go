// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"image"
	"reflect"
	"strings"
	"testing"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"
)

func layoutZone(th *Theme, z *DropZone) {
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(200, 100)),
	}
	DropArea(th, z, "Drop images here").Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
}

func TestDropZoneDropInside(t *testing.T) {
	th := NewTheme()
	z := &DropZone{Origin: image.Pt(50, 40)} // the zone covers (50,40)-(250,140)
	layoutZone(th, z)
	files := []string{"/a.png", "/b.txt"}

	z.Enter(image.Pt(10, 10), files) // outside
	if z.Active() {
		t.Error("a drag outside the zone must not activate it")
	}
	z.Move(image.Pt(100, 80))
	if !z.Active() || z.Refusing() {
		t.Errorf("over the zone: active=%v refusing=%v, want true false", z.Active(), z.Refusing())
	}
	z.Drop(image.Pt(100, 80), files)
	if z.Active() {
		t.Error("the zone stays active after the drop")
	}
	if got := z.Files(); !reflect.DeepEqual(got, files) {
		t.Errorf("Files = %q, want %q", got, files)
	}
	if got := z.Files(); got != nil {
		t.Errorf("Files again = %q, want nothing (it forgets)", got)
	}
}

func TestDropZoneDropOutsideTakesNothing(t *testing.T) {
	th := NewTheme()
	z := &DropZone{}
	layoutZone(th, z)
	z.Drop(image.Pt(500, 500), []string{"/a.png"})
	if got := z.Files(); got != nil {
		t.Errorf("a drop outside the zone gave %q", got)
	}
}

func TestDropZoneAccept(t *testing.T) {
	th := NewTheme()
	z := &DropZone{Accept: func(p string) bool { return strings.HasSuffix(p, ".png") }}
	layoutZone(th, z)

	z.Enter(image.Pt(10, 10), []string{"/notes.txt"})
	if !z.Active() || !z.Refusing() {
		t.Errorf("only a .txt: active=%v refusing=%v, want true true", z.Active(), z.Refusing())
	}
	z.Leave()
	if z.Active() || z.Refusing() {
		t.Error("Leave must clear the state")
	}

	z.Enter(image.Pt(10, 10), []string{"/notes.txt", "/photo.png"})
	if z.Refusing() {
		t.Error("a drag with one accepted file must not be refused")
	}
	z.Drop(image.Pt(10, 10), []string{"/notes.txt", "/photo.png"})
	if got, want := z.Files(), []string{"/photo.png"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %q, want only %q", got, want)
	}
}
