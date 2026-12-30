// SPDX-License-Identifier: Apache-2.0

package dash

import (
	"bytes"
	"encoding/csv"
	"errors"
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Poseidoncode/loaves/gpu/headless"
	"github.com/Poseidoncode/loaves/io/input"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/unit"

	"github.com/Poseidoncode/fish/fish"
	"github.com/Poseidoncode/fish/fish/files"
)

var update = flag.Bool("update", false, "rewrite the golden screenshots")

// frames drives the dashboard the way a window does.
type frames struct {
	r    input.Router
	ops  op.Ops
	now  time.Time
	size image.Point
	px   float32
}

func newFrames(w, h int, px float32) *frames {
	return &frames{now: time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC), size: image.Pt(w, h), px: px}
}

func (f *frames) frame(a *App) {
	f.ops.Reset()
	f.now = f.now.Add(16 * time.Millisecond)
	gtx := layout.Context{
		Ops:         &f.ops,
		Now:         f.now,
		Metric:      unit.Metric{PxPerDp: f.px, PxPerSp: f.px},
		Constraints: layout.Exact(f.size),
		Source:      f.r.Source(),
	}
	a.Layout(gtx)
	f.r.Frame(&f.ops)
}

// settle runs frames long enough for every animation to finish.
func (f *frames) settle(a *App) {
	for i := 0; i < 40; i++ {
		f.frame(a)
	}
}

func TestSearchFiltersAndCounts(t *testing.T) {
	a := newApp(fish.NewTheme(), 5000, false)
	f := newFrames(1280, 800, 1)
	a.SetPage(PageCustomers)
	f.frame(a)
	if len(a.filtered) != 5000 {
		t.Fatalf("%d rows before searching, want 5000", len(a.filtered))
	}
	a.Search("taipei")
	f.frame(a)
	if len(a.filtered) == 0 || len(a.filtered) == 5000 {
		t.Fatalf("%d rows match taipei", len(a.filtered))
	}
	for _, i := range a.filtered {
		if a.customers[i].City != "Taipei" {
			t.Fatalf("row %d (%s) does not match", i, a.customers[i].City)
		}
	}
	if !strings.Contains(a.countText, "5,000") {
		t.Errorf("count %q does not name the total", a.countText)
	}
	a.Search("")
	f.frame(a)
	if len(a.filtered) != 5000 {
		t.Errorf("%d rows after clearing the search", len(a.filtered))
	}
}

func TestDeleteCustomer(t *testing.T) {
	a := newApp(fish.NewTheme(), 100, false)
	f := newFrames(1280, 800, 1)
	a.ShowCustomer(3)
	f.settle(a)
	name := a.customers[3].Name
	id := a.customers[3].ID
	a.modal.Show()
	f.settle(a)
	// Press the delete button of the dialog the way its click would.
	a.delete.Click()
	f.frame(a)
	if len(a.customers) != 99 {
		t.Fatalf("%d customers after deleting one", len(a.customers))
	}
	for _, c := range a.customers {
		if c.ID == id {
			t.Fatalf("%s is still there", name)
		}
	}
	if a.nav.CanPop() {
		t.Error("the detail page is still open")
	}
	if a.toaster.Len() != 1 {
		t.Error("no notification after deleting")
	}
}

func TestFormValidation(t *testing.T) {
	a := newApp(fish.NewTheme(), 10, false)
	f := newFrames(1280, 800, 1)
	a.SetPage(PageNewCustomer)
	f.frame(a)
	if a.form.Validate(layout.Context{}) {
		t.Fatal("an empty form is valid")
	}
	a.name.Editor.SetText("Ada Lovelace")
	a.email.Editor.SetText("not an email")
	if a.form.Validate(layout.Context{}) {
		t.Fatal("a bad email address is valid")
	}
	a.email.Editor.SetText("ada@example.com")
	if !a.form.Validate(layout.Context{}) {
		t.Fatalf("a good form is invalid: %q %q", a.name.Error(), a.email.Error())
	}
	a.addCustomer()
	if got := a.customers[len(a.customers)-1].Name; got != "Ada Lovelace" {
		t.Errorf("added %q", got)
	}
	if len(a.filtered) != 11 {
		t.Errorf("the table shows %d rows, want 11", len(a.filtered))
	}
}

// TestLanguageSwitch checks that switching language changes Fish's own
// messages too, including those of validation rules made before the
// switch.
func TestLanguageSwitch(t *testing.T) {
	a := newApp(fish.NewTheme(), 10, false)
	f := newFrames(1280, 800, 1)
	f.frame(a)
	a.form.Validate(layout.Context{})
	en := a.name.Error()
	a.SetLanguage(Chinese)
	f.frame(a)
	if a.Theme.Strings.Required != fish.ChineseStrings.Required {
		t.Error("Theme.Strings did not change")
	}
	if zh := a.name.Error(); zh == en || zh != fish.ChineseStrings.Required {
		t.Errorf("rule message after switching: %q, want %q", zh, fish.ChineseStrings.Required)
	}
	if a.dests[PageCustomers].Label != chinese.Customers {
		t.Error("navigation labels did not change")
	}
}

type fakeFiles struct {
	buf    bytes.Buffer
	asked  string
	result *files.Result
}

type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

func (f *fakeFiles) Save(name string) bool {
	f.asked = name
	f.result = &files.Result{Kind: files.SaveFile, Writer: nopCloser{&f.buf}, Name: name}
	return true
}

func (f *fakeFiles) Result() (files.Result, bool) {
	if f.result == nil {
		return files.Result{}, false
	}
	r := *f.result
	f.result = nil
	return r, true
}

func TestExport(t *testing.T) {
	a := newApp(fish.NewTheme(), 1000, false)
	ff := new(fakeFiles)
	a.Files = ff
	f := newFrames(1280, 800, 1)
	a.SetPage(PageCustomers)
	a.Search("osaka")
	f.frame(a)
	want := len(a.filtered)
	a.export.Click()
	f.frame(a)
	f.frame(a)
	if ff.asked != "customers.csv" {
		t.Fatalf("asked to save %q", ff.asked)
	}
	recs, err := csv.NewReader(&ff.buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != want+1 {
		t.Fatalf("%d records, want %d and a header", len(recs), want)
	}
	for _, r := range recs[1:] {
		if r[3] != "Osaka" {
			t.Fatalf("exported %v, which does not match the search", r)
		}
	}
}

func TestExportError(t *testing.T) {
	a := newApp(fish.NewTheme(), 10, false)
	a.finishExport(files.Result{Err: errors.New("disk full")})
	if a.toaster.Len() != 1 {
		t.Error("no notification for a failed export")
	}
	a.finishExport(files.Result{Err: files.ErrCanceled})
	if a.toaster.Len() != 1 {
		t.Error("a canceled export shows a notification")
	}
}

// TestFrameAllocsBudget fails when a page starts allocating noticeably
// more in frames where nothing changes.
func TestFrameAllocsBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	if raceEnabled {
		t.Skip("the race detector adds allocations")
	}
	budget := [numPages]float64{
		PageOverview:    30,
		PageCustomers:   40,
		PageNewCustomer: 35,
		PageSettings:    35,
	}
	for p := 0; p < numPages; p++ {
		a := New(fish.NewTheme())
		a.SetPage(p)
		f := newFrames(1600, 1000, 1.25)
		f.settle(a)
		n := testing.AllocsPerRun(50, func() { f.frame(a) })
		t.Logf("%s: %.0f allocations per frame", english.pageName(p), n)
		if n > budget[p] {
			t.Errorf("%s: %.0f allocations per frame, budget %.0f", english.pageName(p), n, budget[p])
		}
	}
}

func (tx *texts) pageName(p int) string {
	return [numPages]string{tx.Overview, tx.Customers, tx.NewCustomer, tx.Settings}[p]
}

// TestGolden renders pages with the GPU and compares them with the
// screenshots in testdata/golden. It is skipped where no headless GPU is
// available; on Linux without a display run it with
// EGL_PLATFORM=surfaceless. Refresh the screenshots after an intended
// change with
//
//	go test ./examples/dashboard/dash -run Golden -update
func TestGolden(t *testing.T) {
	size := image.Pt(1200, 780)
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()
	shots := []struct {
		name  string
		dark  bool
		setup func(*App)
	}{
		{"overview-light", false, func(a *App) { a.SetPage(PageOverview) }},
		{"customers-dark", true, func(a *App) { a.SetPage(PageCustomers) }},
		{"search-light", false, func(a *App) { a.SetPage(PageCustomers); a.Search("tokyo") }},
		{"detail-light", false, func(a *App) { a.ShowCustomer(42) }},
		{"form-errors-light", false, func(a *App) {
			a.SetPage(PageNewCustomer)
			a.email.Editor.SetText("ada@")
			a.form.Validate(layout.Context{})
		}},
		{"settings-dark", true, func(a *App) { a.SetPage(PageSettings) }},
	}
	for _, s := range shots {
		t.Run(s.name, func(t *testing.T) {
			a := newApp(fish.NewTheme(fish.WithDark(s.dark), fish.WithSystemFonts(false)), NumCustomers, true)
			s.setup(a)
			f := newFrames(size.X, size.Y, 1)
			f.settle(a)
			if err := win.Frame(&f.ops); err != nil {
				t.Fatal(err)
			}
			got := image.NewRGBA(image.Rectangle{Max: size})
			if err := win.Screenshot(got); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("testdata", "golden", s.name+".png")
			if *update {
				if err := writePNG(path, got); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := readPNG(path)
			if err != nil {
				t.Skipf("no golden screenshot (%v); run with -update to create it", err)
			}
			if diff := compare(got, want); diff > 0.004 {
				dir := filepath.Join(os.TempDir(), "fish-dashboard-golden")
				out := filepath.Join(dir, s.name+".png")
				if err := os.MkdirAll(dir, 0o755); err == nil {
					writePNG(out, got)
				}
				t.Errorf("%.2f%% of pixels differ from %s; new rendering saved to %s", diff*100, path, out)
			}
		})
	}
}

func compare(a *image.RGBA, b image.Image) float64 {
	if a.Bounds() != b.Bounds() {
		return 1
	}
	diff := 0
	r := a.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			if absDiff(r1, r2) > 24<<8 || absDiff(g1, g2) > 24<<8 || absDiff(b1, b2) > 24<<8 {
				diff++
			}
		}
	}
	return float64(diff) / float64(r.Dx()*r.Dy())
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func readPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}
