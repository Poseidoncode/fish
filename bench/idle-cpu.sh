#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
#
# Measures the CPU time of the monitoring example in a real X11 window
# under Xvfb: idle (-paused, no data) and live (one reading a second).
#
#   bench/idle-cpu.sh [seconds]
#
# Needs Xvfb and Mesa. Under Xvfb, Gio draws with Mesa's software renderer,
# so the live number includes rendering on the CPU and is an upper bound
# for a machine with a GPU.
set -eu
secs=${1:-60}
bin=$(mktemp -d)/fish-monitoring
go build -o "$bin" ./examples/monitoring
display=:$((RANDOM % 100 + 100))
Xvfb "$display" -screen 0 1600x1000x24 >/dev/null 2>&1 &
xvfb=$!
trap 'kill $xvfb 2>/dev/null || true' EXIT
sleep 1
hz=$(getconf CLK_TCK)

measure() {
	local label=$1
	shift
	DISPLAY=$display "$bin" "$@" &
	local pid=$!
	sleep 5 # start-up and the first frames
	local t0 t1
	t0=$(awk '{print $14+$15}' /proc/$pid/stat)
	sleep "$secs"
	t1=$(awk '{print $14+$15}' /proc/$pid/stat)
	kill $pid
	wait $pid 2>/dev/null || true
	awk -v l="$label" -v d=$((t1 - t0)) -v hz="$hz" -v s="$secs" \
		'BEGIN { printf "%-28s %6.2f s CPU in %d s = %5.2f%% of one core\n", l, d/hz, s, d/hz/s*100 }'
}

echo "# $(date -u +%F), $(uname -srm), $(nproc) CPUs, Xvfb, $secs s each"
measure "idle (-paused)" -paused
measure "live, 1 reading/s" -rate 1s
