#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
#
# Measures the CPU and memory of a Fish program in a real window on macOS,
# on the machine's own GPU: idle (-paused, no data) and live (one reading a
# second) for the monitoring example, or any program you name.
#
#   bench/macos-resources.sh [seconds [package]]
#
#   bench/macos-resources.sh                  # 60 s each, ./examples/monitoring
#   bench/macos-resources.sh 120              # 120 s each
#   bench/macos-resources.sh 60 ./examples/dashboard
#
# Run it from the repository root, with the display on and the window not
# covered or minimised: macOS throttles a window it cannot see, which would
# make the numbers look better than they are. Close other heavy programs.
#
# For each run it reports, after a 5 s warm-up:
#   CPU      CPU time used by the process while the window ran, as a
#            percentage of one core (100% = one core fully busy)
#   RSS      resident memory at the start and the end of the run, and the peak
#   Footprint  the process's physical footprint at the end, which also
#            counts compressed memory (what Activity Monitor calls "Memory")
#
# It also times the start-up: from launching the program to the first
# window on screen, LAUNCHES times (default 5, STARTUP=0 skips it). The
# first launch is reported apart from the rest, which find the program in
# the file cache. For a cold cache, PURGE=1 runs `sudo purge` before each
# launch (it asks for your password). A window on screen is slightly earlier
# than a finished first frame, so compare it only with the same measure
# taken on the other toolkit (the time until its window appears).
#
# The output follows the header style of bench/run.sh, so it can be saved as
# bench/results/<version>-macos-<machine>.txt. Name the GPU with FISH_GPU
# (the script suggests the value) so the performance page counts the
# numbers as a real GPU's.
set -eu

secs=${1:-60}
pkg=${2:-./examples/monitoring}
warmup=5
interval=2

if [ "$(uname -s)" != Darwin ]; then
	echo "macos-resources.sh runs on macOS only; use bench/idle-cpu.sh on Linux" >&2
	exit 1
fi

# Build first, so that `go run`'s own process is not what we measure.
bin=$(mktemp -d)/fish-prog
go build -o "$bin" "$pkg"

# The start-up timer is a small Swift program: it launches the program,
# prints its pid, then prints the milliseconds until a window of that
# process is on screen (or "timeout" / "exited"). It needs the Xcode
# command line tools; without them the start-up measurement is skipped.
launcher=
if [ "${STARTUP:-1}" != 0 ] && command -v swiftc >/dev/null 2>&1; then
	dir=$(mktemp -d)
	cat >"$dir/launch.swift" <<'SWIFT'
import Foundation
import CoreGraphics

let args = CommandLine.arguments
let p = Process()
p.executableURL = URL(fileURLWithPath: args[1])
p.arguments = Array(args.dropFirst(2))
p.standardOutput = FileHandle.nullDevice
p.standardError = FileHandle.nullDevice
let t0 = DispatchTime.now().uptimeNanoseconds
do { try p.run() } catch { print("exited"); exit(1) }
print(p.processIdentifier)
fflush(stdout)
while DispatchTime.now().uptimeNanoseconds - t0 < 30_000_000_000 {
	if !p.isRunning { print("exited"); exit(1) }
	let opts: CGWindowListOption = [.optionOnScreenOnly]
	if let list = CGWindowListCopyWindowInfo(opts, kCGNullWindowID) as? [[String: Any]] {
		for w in list {
			guard (w[kCGWindowOwnerPID as String] as? NSNumber)?.int32Value == p.processIdentifier,
				(w[kCGWindowLayer as String] as? NSNumber)?.intValue == 0,
				let b = w[kCGWindowBounds as String] as? [String: Any],
				(b["Width"] as? NSNumber)?.doubleValue ?? 0 >= 100,
				(b["Height"] as? NSNumber)?.doubleValue ?? 0 >= 100
			else { continue }
			let ms = Double(DispatchTime.now().uptimeNanoseconds - t0) / 1e6
			print(String(format: "%.1f", ms))
			exit(0)
		}
	}
	usleep(2000)
}
print("timeout")
exit(1)
SWIFT
	if swiftc -O -o "$dir/launch" "$dir/launch.swift" 2>/dev/null; then
		launcher=$dir/launch
	else
		echo "# start-up: the Swift timer did not compile, skipping" >&2
	fi
fi

pid=
trap '[ -z "$pid" ] || kill "$pid" 2>/dev/null || true' EXIT INT TERM

# cpu_seconds prints the CPU time (user + system) of a process in seconds.
# ps prints it as [[h:]m:]s.hh, whatever its width.
cpu_seconds() {
	ps -o time= -p "$1" | awk '{
		n = split($1, p, ":"); s = 0
		for (i = 1; i <= n; i++) s = s * 60 + p[i]
		printf "%.2f", s
	}'
}

rss_kb() { ps -o rss= -p "$1" | tr -d ' '; }

measure() {
	local label=$1
	shift
	"$bin" "$@" >/dev/null 2>&1 &
	pid=$!
	sleep "$warmup" # start-up and the first frames
	if ! kill -0 "$pid" 2>/dev/null; then
		echo "$label: the program exited during start-up" >&2
		pid=
		return 1
	fi

	local rss0 rss peak=0 t0 t1 elapsed=0 start end
	rss0=$(rss_kb "$pid")
	t0=$(cpu_seconds "$pid")
	start=$(date +%s)
	while [ $(($(date +%s) - start)) -lt "$secs" ]; do
		sleep "$interval"
		kill -0 "$pid" 2>/dev/null || { echo "$label: the program exited early" >&2; pid=; return 1; }
		rss=$(rss_kb "$pid")
		[ "$rss" -le "$peak" ] || peak=$rss
	done
	end=$(date +%s)
	elapsed=$((end - start))
	t1=$(cpu_seconds "$pid")
	rss=$(rss_kb "$pid")
	[ "$rss" -le "$peak" ] || peak=$rss

	# footprint is in every macOS since 10.13; ignore it if it refuses.
	local fp
	# Its header line reads "name [pid]: 64-bit    Footprint: 126 MB (...)".
	fp=$(footprint -p "$pid" 2>/dev/null | awk '{ for (i = 1; i < NF; i++) if ($i == "Footprint:") { print $(i + 1) " " $(i + 2); exit } }') || true

	kill "$pid" 2>/dev/null || true
	wait "$pid" 2>/dev/null || true
	pid=

	awk -v l="$label" -v a="$t0" -v b="$t1" -v s="$elapsed" \
		-v r0="$rss0" -v r1="$rss" -v rp="$peak" -v fp="${fp:-n/a}" 'BEGIN {
		d = b - a
		printf "%-24s CPU %6.2f s in %3d s = %6.2f%% of one core | RSS %6.1f MB at start, %6.1f MB at end, %6.1f MB peak | footprint %s\n",
			l, d, s, d / s * 100, r0 / 1024, r1 / 1024, rp / 1024, fp
	}'
}

# startup launches the program LAUNCHES times and prints the time to the
# first window: the first launch, then the median and best of the others.
startup() {
	local label=$1
	shift
	local n=${LAUNCHES:-5} i out ms times="" first=""
	for i in $(seq 1 "$n"); do
		[ "${PURGE:-0}" != 1 ] || sudo purge
		out=$(mktemp)
		"$launcher" "$bin" "$@" >"$out" &
		local helper=$!
		wait "$helper" 2>/dev/null || true
		pid=$(sed -n 1p "$out")
		ms=$(sed -n 2p "$out")
		rm -f "$out"
		if [ -n "$pid" ]; then
			kill "$pid" 2>/dev/null || true
			while kill -0 "$pid" 2>/dev/null; do sleep 0.1; done
		fi
		pid=
		case $ms in
		'' | *[!0-9.]*) echo "$label: launch $i: ${ms:-no answer}" >&2; continue ;;
		esac
		if [ -z "$first" ]; then first=$ms; else times="$times $ms"; fi
		sleep 1
	done
	if [ -z "$first" ]; then
		echo "$label: no launch reached a window" >&2
		return 1
	fi
	echo "$times" | tr ' ' '\n' | sed '/^$/d' | sort -n | awk -v l="$label" -v f="$first" -v n="$n" '
		{ v[NR] = $1 }
		END {
			if (NR == 0) { printf "%-24s first launch %7.1f ms (no later launches)\n", l, f; exit }
			m = (NR % 2) ? v[(NR + 1) / 2] : (v[NR / 2] + v[NR / 2 + 1]) / 2
			printf "%-24s first launch %7.1f ms | later launches: median %7.1f ms, best %7.1f ms (%d of %d)\n", l, f, m, v[1], NR, n - 1
		}'
}

gpu=$(system_profiler SPDisplaysDataType 2>/dev/null | awk -F': ' '/Chipset Model/ { print $2; exit }')
chip=$(sysctl -n machdep.cpu.brand_string 2>/dev/null || echo unknown)
echo "# Fish macOS resources, $(date -u +%F), $pkg, $secs s each after a ${warmup} s warm-up"
echo "# $(go version)"
echo "# $(sw_vers -productName) $(sw_vers -productVersion), $(uname -m), $chip, $(sysctl -n hw.ncpu) CPUs, $(($(sysctl -n hw.memsize) / 1073741824)) GB"
echo "# commit $(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
if [ -n "${FISH_GPU:-}" ]; then
	echo "# gpu: $FISH_GPU"
else
	echo "# gpu: not named; set FISH_GPU=\"${gpu:-your GPU}\" to count these as a real GPU's"
fi

if [ -n "$launcher" ]; then
	case $pkg in
	*monitoring*) startup "start-up to window" -paused ;;
	*) startup "start-up to window" ;;
	esac
fi

case $pkg in
*monitoring*)
	measure "idle (-paused)" -paused
	measure "live, 1 reading/s" -rate 1s
	measure "live, 10 readings/s" -rate 100ms
	;;
*)
	measure "$(basename "$pkg")"
	;;
esac
