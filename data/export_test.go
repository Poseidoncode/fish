// SPDX-License-Identifier: Apache-2.0

package data

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op/paint"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fishtest"
)

func TestWriteCSVView(t *testing.T) {
	f := testFrame(5000)
	v := NewView(f)
	v.SetFilter(Contains("garden", 2))
	v.SetSort(3, true)
	v.SetGroup(2) // one group, closed: export still has every row
	wait(t, v)
	var b bytes.Buffer
	if err := WriteCSV(context.Background(), &b, v); err != nil {
		t.Fatal(err)
	}
	recs, err := csv.NewReader(&b).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(recs[0], ",") != "ID,Name,Category,Value,At" {
		t.Errorf("header %v", recs[0])
	}
	if len(recs)-1 != v.Count() || v.Count() == 0 {
		t.Fatalf("%d records for %d rows", len(recs)-1, v.Count())
	}
	for _, r := range recs[1:] {
		if r[2] != "Garden" {
			t.Fatalf("record %v", r)
		}
	}
}

// slowSource is a Source of n rows that counts its loads.
type slowSource struct {
	n     int
	loads atomic.Int64
	delay time.Duration
}

func (s *slowSource) Columns() []Column {
	return []Column{Col("Row", Int), Col("Square", Int)}
}
func (s *slowSource) Len(ctx context.Context) (int, error) { return s.n, nil }
func (s *slowSource) Load(ctx context.Context, off, limit int) ([][]string, error) {
	return s.LoadSorted(ctx, off, limit, -1, false)
}
func (s *slowSource) LoadSorted(ctx context.Context, off, limit, col int, desc bool) ([][]string, error) {
	s.loads.Add(1)
	select {
	case <-time.After(s.delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	var rows [][]string
	for i := off; i < min(off+limit, s.n); i++ {
		r := i
		if desc {
			r = s.n - 1 - i
		}
		rows = append(rows, []string{fmt.Sprint(r), fmt.Sprint(r * r)})
	}
	return rows, nil
}

func TestPagedLoadsWhatIsInView(t *testing.T) {
	src := &slowSource{n: 1_000_000, delay: 5 * time.Millisecond}
	p := NewPaged(src)
	th := fish.NewTheme()
	var g Grid
	w := fishtest.New(t, func(gtx layout.Context) layout.Dimensions {
		paint.Fill(gtx.Ops, th.Scheme.Background)
		return GridView(th, &g, p).Layout(gtx)
	}, fishtest.Theme(th), fishtest.Size(600, 400))
	w.WaitFor("0")
	w.WaitFor("25") // the square of 5
	if n := src.loads.Load(); n > 4 {
		t.Errorf("%d pages loaded for the first screen", n)
	}
	// Jump to the end: only the pages there load.
	w.Press("Tab")
	g.List.ScrollTo(999_995)
	w.WaitFor("999999")
	if n := src.loads.Load(); n > 8 {
		t.Errorf("%d pages loaded after jumping to the end", n)
	}
	// Sorting happens at the source.
	w.Find("Row").Click()
	w.Find("Row ↑").Click()
	g.List.ScrollTo(0)
	w.WaitFor("999999")
	if c, d := p.Sort(); c != 0 || !d {
		t.Errorf("sort %d %v", c, d)
	}
	var b bytes.Buffer
	small := NewPaged(&slowSource{n: 450})
	if err := WriteCSV(context.Background(), &b, small); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(b.String(), "\n"); lines != 451 {
		t.Errorf("%d CSV lines for 450 rows", lines)
	}
}

func TestStream(t *testing.T) {
	s := NewStream(100)
	var calls atomic.Int64
	s.OnChange = func() { calls.Add(1) }
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 250 {
			s.PushAt(float64(i), float64(i%10))
		}
	}()
	<-done
	if !s.Sync() || s.Len() != 100 {
		t.Fatalf("after Sync: %d points", s.Len())
	}
	if x, _, ok := s.Latest(); !ok || x != 249 {
		t.Errorf("latest x = %v", x)
	}
	if calls.Load() != 1 {
		t.Errorf("OnChange called %d times before a Sync", calls.Load())
	}
	lo, hi, mean := s.Stats(240)
	if lo != 0 || hi != 9 || mean != 4.5 {
		t.Errorf("stats %v %v %v", lo, hi, mean)
	}
	if s.Sync() {
		t.Error("a second Sync found samples")
	}
}

func TestPDF(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 300, 200))
	b := image.NewRGBA(image.Rect(0, 0, 100, 300))
	for y := range 200 {
		for x := range 300 {
			a.Set(x, y, color.RGBA{uint8(x), uint8(y), 128, 255})
		}
	}
	path := filepath.Join(t.TempDir(), "out.pdf")
	var buf bytes.Buffer
	if err := WritePDF(&buf, []image.Image{a, b}, PDFOptions{Title: "Inventory 庫存"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte("%PDF-1.4")) || !bytes.HasSuffix(buf.Bytes(), []byte("%%EOF\n")) {
		t.Fatal("not a PDF")
	}
	if _, err := exec.LookPath("qpdf"); err == nil {
		if out, err := exec.Command("qpdf", "--check", path).CombinedOutput(); err != nil {
			t.Errorf("qpdf --check: %v\n%s", err, out)
		}
	}
	if _, err := exec.LookPath("pdfinfo"); err == nil {
		out, err := exec.Command("pdfinfo", path).CombinedOutput()
		if err != nil || !strings.Contains(strings.Join(strings.Fields(string(out)), " "), "Pages: 2") || !strings.Contains(string(out), "Inventory 庫存") {
			t.Errorf("pdfinfo: %v\n%s", err, out)
		}
	}
}

func TestGridPagesAndPicture(t *testing.T) {
	f := testFrame(120)
	v := NewView(f)
	th := fish.NewTheme()
	pages, err := GridPages(th, v, 600, 400, 1, 0)
	if err != nil {
		t.Skipf("no GPU without a display: %v", err)
	}
	// 120 rows of 40 dp under a 38 dp header, about 9 rows a page.
	if len(pages) < 12 || len(pages) > 16 {
		t.Errorf("%d pages", len(pages))
	}
	var buf bytes.Buffer
	if err := WritePDF(&buf, pages, PDFOptions{Title: "Rows"}); err != nil {
		t.Fatal(err)
	}
	img, err := Picture(image.Pt(200, 100), 2, func(gtx layout.Context) layout.Dimensions {
		paint.Fill(gtx.Ops, color.NRGBA{R: 255, A: 255})
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 400 || img.RGBAAt(10, 10).R != 255 {
		t.Errorf("picture %v, pixel %v", img.Bounds(), img.RGBAAt(10, 10))
	}
}
