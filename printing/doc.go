// SPDX-License-Identifier: Apache-2.0

// Package printing prints what a Fish program draws. A Document is a
// page setup and a function that draws one page with ordinary Fish
// widgets; Paginate splits a list of widgets into pages. A Document is
// shown in a window by PreviewOf, written as a PDF by WritePDF, and sent
// to one of the system's printers by Print.
//
//	doc := printing.Document{
//		Page:  printing.Page{Paper: printing.A4, Margins: printing.UniformMargins(48)},
//		Pages: printing.Paginate(th, blocks...),
//	}
//	err := printing.Print(ctx, doc, printing.Job{Printer: name, Title: "Report"})
//
// Pages are drawn by Gio's GPU without a window and stored as pictures,
// at 200 dots per inch unless Document.DPI says otherwise, so text in a
// PDF isn't searchable. Print uses CUPS (the lp command) on Linux, macOS
// and the BSDs, and PowerShell with .NET's printing on Windows.
//
// Experimental: the package may change or be removed in any minor
// release of Fish v1; the v1 compatibility promise does not cover it.
// See docs/rfc/widgets.md.
package printing
