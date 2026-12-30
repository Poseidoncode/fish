// SPDX-License-Identifier: Apache-2.0

// Command site builds Fish's documentation site from the Markdown in
// the repository, and checks it. Run it from the repository root:
//
//	go run ./site build -out _site            # the pages, the API reference and the performance page
//	go run ./site build -out _site -gallery   # also the gallery, built for the browser (WebAssembly)
//	go run ./site check                       # every Go sample compiles, every link resolves
//	go run ./site catalog                     # write the component catalog's pages from catalog/components.json
//
// The site has an English and a Traditional Chinese side; a page with
// no Chinese text yet shows the English one with a note. The pages are
// plain HTML with one style sheet, and need no server code.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd, args := os.Args[1], os.Args[2:]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	root := fs.String("root", ".", "the repository's root folder")
	var err error
	switch cmd {
	case "build":
		out := fs.String("out", "_site", "the folder to write the site to; it is emptied first")
		gallery := fs.Bool("gallery", false, "build the gallery for the browser too (takes a minute)")
		var bench multiFlag
		fs.Var(&bench, "bench", "a file or folder of benchmark results to add to the performance page, such as a release's CI run (repeatable)")
		fs.Parse(args)
		err = buildSite(*root, *out, *gallery, bench)
	case "check":
		keep := fs.Bool("keep", false, "keep the generated sample programs, for debugging")
		fs.Parse(args)
		err = check(*root, *keep)
	case "catalog":
		fs.Parse(args)
		err = writeCatalog(*root)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "site:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: go run ./site build [-out _site] [-gallery] [-bench file]  |  go run ./site check  |  go run ./site catalog")
	os.Exit(2)
}

type multiFlag []string

func (m *multiFlag) String() string     { return fmt.Sprint(*m) }
func (m *multiFlag) Set(s string) error { *m = append(*m, s); return nil }
