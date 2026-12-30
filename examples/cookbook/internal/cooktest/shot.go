// SPDX-License-Identifier: Apache-2.0

package cooktest

import (
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/Poseidoncode/loaves/gpu/headless"
)

var shots = flag.String("shots", "", "write a PNG of each recipe's window to this directory (needs a headless GPU; on Linux set EGL_PLATFORM=surfaceless)")

// Save writes the last frame as name.png to the directory given by the
// -shots flag, to look at a recipe without opening its window. Without
// the flag it does nothing.
//
//	EGL_PLATFORM=surfaceless go test ./examples/cookbook/... -args -shots=/tmp/cookbook
func (win *Window) Save(t testing.TB, name string) {
	t.Helper()
	if *shots == "" {
		return
	}
	hw, err := headless.NewWindow(win.Size.X, win.Size.Y)
	if err != nil {
		t.Logf("no screenshot: %v", err)
		return
	}
	defer hw.Release()
	if err := hw.Frame(&win.Ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rectangle{Max: win.Size})
	if err := hw.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(*shots, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(*shots, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
