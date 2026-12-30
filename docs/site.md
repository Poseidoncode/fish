# The documentation site

Fish's site is made from the Markdown in this repository by
[`site`](../site), a small Go program, and published with GitHub Pages
by `.github/workflows/pages.yml`. [中文版](site.zh-TW.md)

```sh
go run ./site build -out _site            # pages, API reference, performance page
go run ./site build -out _site -gallery   # also the gallery, for the browser
go run ./site check                       # samples compile, links resolve
```

Open `_site/index.html` in a browser; the gallery needs a web server,
such as `python3 -m http.server -d _site`.

## What is on it

- **Pages:** the README, the quick start, the tutorial, the guides, the
  cookbook, the migration guide, the support policy, governance. The
  list and the side bar are in [`site/pages.go`](../site/pages.go). A page
  has an English file and, if it has one, a Chinese file named
  `*.zh-TW.md`; a page without Chinese text shows the English one with a
  note on the Chinese side.
- **API reference:** every exported name of every library package, with
  its doc comment and examples, made from the source with `go/doc`.
- **Performance:** every file in `bench/results`, newest release first,
  and on release tags a fresh run from CI ([bench/README.md](../bench/README.md)).
- **Gallery:** `cmd/gallery` built for WebAssembly. It needs a browser
  with WebGL; `?lang=de` and `?dark=1` pick the language and the theme.

## The rules the check enforces

`go run ./site check` runs in CI and fails when:

- a ` ```go ` block of a page is neither a whole program that builds nor
  a part of a compiled file. "Part" means that its lines, without
  comments and indentation, appear in that order in one `.go` file of
  the repository (`.go.tmpl` templates count: their test builds them).
  The usual place for the code is a program in
  [`examples/docs`](../examples/docs); a page may leave lines out, and
  may show `w.Layout(gtx)` where the program returns it;
- a link of a page goes to a file or image that doesn't exist.

`internal/doccheck` adds two rules to `go test`: every exported name of
the library packages has a doc comment, and the names in its `examples`
list, the ones people use most, have an `Example` function.

## Publishing

The workflow runs on every push to `main` and on tags. Publishing needs
GitHub Pages turned on in the repository's settings, with "GitHub
Actions" as the source.
