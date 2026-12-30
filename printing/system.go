// SPDX-License-Identifier: Apache-2.0

package printing

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Printer is one of the system's printers.
type Printer struct {
	Name string
	// Default marks the printer the system prints to unless told
	// otherwise.
	Default bool
}

// Job says how to print a document.
type Job struct {
	// Printer names the printer; empty means the system's default.
	Printer string
	// Copies is the number of copies; zero means one.
	Copies int
	// Title names the job in the printer's queue.
	Title string
}

// ErrUnsupported is returned where Fish can't reach a print system: on
// Android, iOS and in browsers, and on Linux, macOS and the BSDs without
// CUPS's lp and lpstat commands.
var ErrUnsupported = errors.New("printing: no print system here")

// command runs a program; tests replace it.
var command = exec.CommandContext

// goos is runtime.GOOS; tests replace it.
var goos = runtime.GOOS

func unixLike() bool {
	switch goos {
	case "linux", "darwin", "freebsd", "openbsd", "netbsd", "dragonfly", "illumos", "solaris":
		return true
	}
	return false
}

func run(ctx context.Context, name string, args []string, env []string) ([]byte, error) {
	cmd := command(ctx, name, args...)
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, ErrUnsupported
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(out.String())
		}
		if msg != "" {
			return nil, fmt.Errorf("printing: %s: %v: %s", name, err, msg)
		}
		return nil, fmt.Errorf("printing: %s: %v", name, err)
	}
	return out.Bytes(), nil
}

// Printers lists the system's printers.
func Printers(ctx context.Context) ([]Printer, error) {
	switch {
	case goos == "windows":
		out, err := powershell(ctx, listScript, nil)
		if err != nil {
			return nil, err
		}
		return parseWindowsPrinters(string(out)), nil
	case unixLike():
		out, err := run(ctx, "lpstat", []string{"-e"}, []string{"LC_ALL=C"})
		if err != nil {
			return nil, err
		}
		def, _ := run(ctx, "lpstat", []string{"-d"}, []string{"LC_ALL=C"})
		return parseLpstat(string(out), string(def)), nil
	}
	return nil, ErrUnsupported
}

// parseLpstat reads the names of lpstat -e and the default of lpstat -d.
func parseLpstat(names, def string) []Printer {
	d := ""
	if _, after, ok := strings.Cut(def, "destination:"); ok {
		d = strings.TrimSpace(after)
	}
	var ps []Printer
	for _, l := range strings.Split(names, "\n") {
		if n := strings.TrimSpace(l); n != "" {
			ps = append(ps, Printer{Name: n, Default: n == d})
		}
	}
	return ps
}

// parseWindowsPrinters reads lines of a name, a tab and True or False.
func parseWindowsPrinters(out string) []Printer {
	var ps []Printer
	for _, l := range strings.Split(out, "\n") {
		name, def, ok := strings.Cut(strings.TrimRight(l, "\r"), "\t")
		if !ok || name == "" {
			continue
		}
		ps = append(ps, Printer{Name: name, Default: strings.EqualFold(strings.TrimSpace(def), "true")})
	}
	return ps
}

// Print draws the document's pages and sends them to a printer. It
// returns once the system has the job, not when it is printed.
func Print(ctx context.Context, d Document, job Job) error {
	if goos != "windows" && !unixLike() {
		return ErrUnsupported
	}
	pages, err := d.Render()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "fish-print-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	copies := max(1, job.Copies)
	if goos == "windows" {
		// .NET prints the pictures; no PDF reader is needed.
		for i, p := range pages {
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("page-%04d.png", i)))
			if err != nil {
				return err
			}
			err = png.Encode(f, p)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
			if err != nil {
				return err
			}
		}
		w, h := d.Page.Size()
		_, err := powershell(ctx, printScript, []string{
			"FISH_PRINT_DIR=" + dir,
			"FISH_PRINTER=" + job.Printer,
			"FISH_COPIES=" + strconv.Itoa(copies),
			"FISH_TITLE=" + job.Title,
			// Paper in hundredths of an inch, unturned, and the turn.
			"FISH_PAPER=" + strconv.Itoa(int(min(w, h)/72*100+0.5)) + "x" + strconv.Itoa(int(max(w, h)/72*100+0.5)),
			"FISH_LANDSCAPE=" + strconv.FormatBool(w > h),
		})
		return err
	}
	path := filepath.Join(dir, "document.pdf")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = d.writePDF(f, pages, job.Title)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	_, err = run(ctx, "lp", lpArgs(job, copies, path), []string{"LC_ALL=C"})
	return err
}

func lpArgs(job Job, copies int, path string) []string {
	var args []string
	if job.Printer != "" {
		args = append(args, "-d", job.Printer)
	}
	args = append(args, "-n", strconv.Itoa(copies))
	if job.Title != "" {
		args = append(args, "-t", job.Title)
	}
	return append(args, "--", path)
}

// powershell runs a script with Windows PowerShell, passed encoded so
// that no quoting can break it; values go in environment variables.
func powershell(ctx context.Context, script string, env []string) ([]byte, error) {
	return run(ctx, "powershell", []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", encodeScript(script)}, env)
}

// encodeScript encodes a script for -EncodedCommand: UTF-16LE, base64.
func encodeScript(s string) string {
	u := utf16.Encode([]rune(s))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		b[2*i], b[2*i+1] = byte(c), byte(c>>8)
	}
	return base64.StdEncoding.EncodeToString(b)
}

const listScript = `$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
Get-CimInstance -ClassName Win32_Printer | ForEach-Object { $_.Name + "` + "`t" + `" + $_.Default }
`

const printScript = `$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
$files = @(Get-ChildItem -Path $env:FISH_PRINT_DIR -Filter 'page-*.png' | Sort-Object Name)
if ($files.Count -eq 0) { throw 'no pages' }
$doc = New-Object System.Drawing.Printing.PrintDocument
if ($env:FISH_PRINTER) { $doc.PrinterSettings.PrinterName = $env:FISH_PRINTER }
if (-not $doc.PrinterSettings.IsValid) { throw ('no printer named ' + $doc.PrinterSettings.PrinterName) }
$doc.PrinterSettings.Copies = [int]$env:FISH_COPIES
$doc.DocumentName = $env:FISH_TITLE
$size = $env:FISH_PAPER.Split('x')
$doc.DefaultPageSettings.PaperSize = New-Object System.Drawing.Printing.PaperSize('Fish', [int]$size[0], [int]$size[1])
$doc.DefaultPageSettings.Landscape = ($env:FISH_LANDSCAPE -eq 'true')
$doc.DefaultPageSettings.Margins = New-Object System.Drawing.Printing.Margins(0, 0, 0, 0)
$doc.OriginAtMargins = $false
$script:i = 0
$doc.add_PrintPage({
	param($sender, $e)
	$img = [System.Drawing.Image]::FromFile($files[$script:i].FullName)
	try { $e.Graphics.DrawImage($img, $e.PageBounds) } finally { $img.Dispose() }
	$script:i++
	$e.HasMorePages = $script:i -lt $files.Count
})
$doc.Print()
`
