#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
#
# Moves charts into its own module, as ADR-003 decides. Run it from the
# repository root after the fish version that charts will require has
# been tagged and pushed, because charts/go.mod names that version:
#
#   tools/split-charts.sh v0.8.0
#
# It creates charts/go.mod and a go.work that joins the two modules, and
# prints the remaining steps. It changes no tags and pushes nothing.
set -eu
fishver=${1:?usage: tools/split-charts.sh <tagged fish version, such as v0.8.0>}
if [ -f charts/go.mod ]; then
	echo "charts/go.mod already exists" >&2
	exit 1
fi
gover=$(awk '/^go /{print $2; exit}' go.mod)
(
	cd charts
	go mod init github.com/Poseidoncode/fish/charts
	go mod edit -go="$gover" -require="github.com/Poseidoncode/fish@$fishver"
	# Resolve charts' own requirements outside the workspace, from the
	# tagged fish version.
	GOWORK=off go mod tidy
)
# Since v1.14 a go.work may already join raster; add charts to it.
if [ -f go.work ]; then
	go work use ./charts
else
	go work init . ./charts
fi
# go work init writes the local Go version; keep the root module's, so CI
# still tests the oldest Go that go.mod allows.
go work edit -go="$gover"
# The workspace must use the same Gio as the root module.
go work sync
go vet $(go list -m -f '{{.Dir}}/...')
cat <<END

charts is now its own module, joined to the root module by go.work.
Every go command in this repository builds both from the working tree.

Next steps, yours to do:
  1. Commit charts/go.mod, charts/go.sum and go.work.
  2. Tag and push the charts module:  git tag charts/v0.1.0 && git push origin charts/v0.1.0
  3. Make the root module require it, for programs that build
     examples/dashboard from the module cache:
       GOWORK=off go get github.com/Poseidoncode/fish/charts@v0.1.0
       GOWORK=off go mod tidy
     and commit go.mod and go.sum.
  4. Then tag fish v1.0.0-rc.1 (RELEASING.zh-TW.md).
END
