# Adding a module to the catalog

The [component catalog](catalog.md) lists modules that work with Fish,
from Fish's maintainers and from anyone else. [中文版](catalog-submit.zh-TW.md)

## What a module needs

- A Go module with a public repository and an open source licence the
  catalog takes: Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC, MIT,
  MPL-2.0, Unlicense or Zlib.
- Tests that pass with the newest Fish release, run by the module's own
  CI.
- A short English summary (under 160 characters) and, if you can, a
  Chinese one (under 80).
- Honest platforms: list a platform only if the module builds for it and
  someone has run it there.

What the table shows besides, so readers can compare: whether the tests
drive the module with `fishtest`, check screen reader names, and check
that a steady frame allocates nothing. These are the checks Fish's own
components pass ([docs/rfc/widgets.md](rfc/widgets.md)); they are not
required to be listed, but they are shown.

## How to add it

1. Add an entry to `catalog/components.json`, in alphabetical order by
   name.
2. Run `go run ./site catalog` to write docs/catalog.md and
   docs/catalog.zh-TW.md, and `go run ./site check`, which checks every
   entry.
3. Open a pull request. A maintainer checks that the repository, licence
   and tests are as described.

Entries whose repository disappears, or whose tests stop passing with
two Fish minor releases in a row, are removed; the maintainer listed is
told first.
