// SPDX-License-Identifier: Apache-2.0

package printing

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
)

// box is a block of a fixed height in dp.
func box(h int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, gtx.Dp(unit.Dp(h)))}
	}
}

func TestPaginate(t *testing.T) {
	// A4 with 36 pt margins leaves 770 pt, about 1027 dp, of height.
	var blocks []layout.Widget
	for range 10 {
		blocks = append(blocks, box(300))
	}
	d := Document{Pages: Paginate(10, blocks...)}
	gtx := layout.Context{Ops: new(op.Ops)}
	// Three blocks of 300 dp and two gaps fit in 1027 dp, a fourth doesn't.
	if n := d.PageCount(gtx); n != 4 {
		t.Errorf("%d pages, want 4", n)
	}
	// A block taller than a page gets a page of its own.
	d.Pages = Paginate(10, box(100), box(5000), box(100))
	if n := d.PageCount(gtx); n != 3 {
		t.Errorf("%d pages, want 3", n)
	}
	d.Page.Landscape = true
	d.Pages = Paginate(0, blocks...)
	// Landscape: 523 pt, about 697 dp, so two blocks a page.
	if n := d.PageCount(gtx); n != 5 {
		t.Errorf("%d landscape pages, want 5", n)
	}
}

func report(th *fish.Theme, n int) []layout.Widget {
	var blocks []layout.Widget
	blocks = append(blocks, fish.Text(th, fish.Title, "Monthly report").Layout)
	for i := range n {
		blocks = append(blocks, fish.Text(th, fish.Body, fmt.Sprintf("Line %d: the oven held 180 °C for the whole shift, within a degree.", i+1)).Layout)
	}
	return blocks
}

func TestRenderAndPDF(t *testing.T) {
	th := fish.NewTheme(fish.WithSystemFonts(false))
	d := Document{Page: Page{Paper: Letter}, Pages: Paginate(8, report(th, 80)...), DPI: 72}
	pages, err := d.Render()
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	if len(pages) < 2 {
		t.Fatalf("%d pages, want at least 2", len(pages))
	}
	if b := pages[0].Bounds(); b.Dx() != 612 || b.Dy() != 792 {
		t.Errorf("page is %v at 72 dpi, want Letter's 612x792", b)
	}
	// The page has ink inside the margins and paper outside them.
	img := pages[0].(*image.RGBA)
	if c := img.RGBAAt(10, 10); c.R != 255 || c.G != 255 || c.B != 255 {
		t.Errorf("margin is %v, want white paper", c)
	}
	ink := false
	for y := 36; y < 100 && !ink; y++ {
		for x := 36; x < 400; x++ {
			if c := img.RGBAAt(x, y); c.R < 128 {
				ink = true
				break
			}
		}
	}
	if !ink {
		t.Error("no text drawn on the first page")
	}
	var buf bytes.Buffer
	if err := d.writePDF(&buf, pages, "Report"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(buf.String(), "/Type /Page "); got != len(pages) {
		t.Errorf("PDF has %d pages, want %d", got, len(pages))
	}
	if !strings.Contains(buf.String(), "/MediaBox [0 0 612.00 792.00]") {
		t.Error("PDF pages aren't Letter sized")
	}
}

// fakeTools puts lp and lpstat scripts first in PATH; lp records its
// arguments and copies the file it gets.
func fakeTools(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows doesn't run shell scripts from PATH")
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh")
	}
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write("lpstat", `case "$1" in
-e) printf 'Office\nLabel_Printer\n' ;;
-d) echo 'system default destination: Office' ;;
esac
`)
	write("lp", `echo "$@" > "`+dir+`/args"
for last; do :; done
cp "$last" "`+dir+`/printed.pdf"
echo 'request id is Office-1 (1 file(s))'
`)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

func TestCUPS(t *testing.T) {
	old := goos
	goos = "linux"
	defer func() { goos = old }()
	dir := fakeTools(t)
	ps, err := Printers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 2 || ps[0] != (Printer{"Office", true}) || ps[1] != (Printer{"Label_Printer", false}) {
		t.Errorf("printers %+v", ps)
	}
	th := fish.NewTheme(fish.WithSystemFonts(false))
	d := Document{Pages: Paginate(8, report(th, 5)...), DPI: 50}
	err = Print(context.Background(), d, Job{Printer: "Office", Copies: 2, Title: "Report"})
	if err != nil && strings.Contains(err.Error(), "without a window") {
		t.Skipf("no headless GPU: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	if !strings.HasPrefix(string(args), "-d Office -n 2 -t Report -- ") {
		t.Errorf("lp got %q", args)
	}
	pdf, _ := os.ReadFile(filepath.Join(dir, "printed.pdf"))
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) {
		t.Errorf("lp didn't get a PDF")
	}
}

func TestNoPrintSystem(t *testing.T) {
	old := goos
	goos = "linux"
	defer func() { goos = old }()
	t.Setenv("PATH", t.TempDir())
	if _, err := Printers(context.Background()); err != ErrUnsupported {
		t.Errorf("err = %v, want ErrUnsupported", err)
	}
	goos = "android"
	if err := Print(context.Background(), Document{Pages: Paginate(0, box(10))}, Job{}); err != ErrUnsupported {
		t.Errorf("err = %v on Android", err)
	}
}

func TestWindowsParts(t *testing.T) {
	ps := parseWindowsPrinters("Microsoft Print to PDF\tFalse\r\nOffice laser\tTrue\r\n\r\n")
	if len(ps) != 2 || ps[1] != (Printer{"Office laser", true}) {
		t.Errorf("printers %+v", ps)
	}
	enc := encodeScript("Write-Output 'Grüße 你好'")
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		t.Fatal(err)
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		u[i] = uint16(raw[2*i]) | uint16(raw[2*i+1])<<8
	}
	if got := string(utf16.Decode(u)); got != "Write-Output 'Grüße 你好'" {
		t.Errorf("decoded %q", got)
	}
	// The script reads only environment variables, never values pasted
	// into it.
	for _, v := range []string{"FISH_PRINT_DIR", "FISH_PRINTER", "FISH_COPIES", "FISH_TITLE", "FISH_PAPER", "FISH_LANDSCAPE"} {
		if !strings.Contains(printScript, "$env:"+v) {
			t.Errorf("script doesn't read %s", v)
		}
	}
}
