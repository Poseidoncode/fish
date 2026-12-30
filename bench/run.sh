#!/bin/sh
# SPDX-License-Identifier: Apache-2.0
#
# Runs Fish's benchmarks and writes the results to
# bench/results/<version>-loaves.txt. Earlier releases measured Gio and
# Fish's Gio fork, as <version>-stock.txt and <version>-fish.txt.
#
#   bench/run.sh v0.4
#
# Run it from the repository root on an idle machine. Compare two releases
# with benchstat (golang.org/x/perf/cmd/benchstat):
#
#   benchstat bench/results/v1.16-loaves.txt bench/results/v1.17-loaves.txt
set -eu
version=${1:?usage: bench/run.sh <version>}
count=${COUNT:-5}
out=bench/results
mkdir -p "$out"
export EGL_PLATFORM=${EGL_PLATFORM:-surfaceless}

header() {
	echo "# Fish $version, $1"
	echo "# $(go version)"
	echo "# $(uname -srm)"
	echo "# commit $(git rev-parse --short HEAD)"
	# Name a real GPU, such as FISH_GPU="NVIDIA GeForce RTX 3060", so the
	# site's performance page counts the numbers as a real GPU's.
	if [ -n "${FISH_GPU:-}" ]; then echo "# gpu: $FISH_GPU"; fi
}

{ header "Loaves (go.mod)"; go test -run '^$' -bench . -benchmem -count "$count" -timeout 2h ./bench ./data; go run ./bench/datagrid -gpu -budget 1h; } >"$out/$version-loaves.txt"
