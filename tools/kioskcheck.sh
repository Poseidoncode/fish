#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
#
# Runs the kiosk recipe (examples/cookbook/kiosk) the way an embedded
# Linux device does, under the cage kiosk Wayland compositor, on a
# headless output with software rendering, takes a screenshot with grim
# and checks that the app fills the whole screen with no title bar.
# Linux only.
#
# Needs: cage, grim and Mesa. On Debian or Ubuntu:
#
#   sudo apt-get install cage grim libegl1 libgl1-mesa-dri
#
# Run from the repository root:
#
#   tools/kioskcheck.sh [screenshot.png]
#
# KIOSK_FLAGS passes flags to the app; KIOSK_FLAGS=-window shows a title
# bar, which the check reports.
#
# Results go in docs/support.md.
set -u
tmp=$(mktemp -d)
cage_pid=
cleanup() {
	if [ -n "$cage_pid" ]; then
		# End the app; cage then ends by itself. Asking cage first doesn't
		# work everywhere: 0.1.5 aborts on SIGTERM, and 0.2.1 waits for
		# the app, which nobody tells to quit, for ever.
		[ -s "$tmp/app.pid" ] && kill "$(cat "$tmp/app.pid")" 2>/dev/null
		for _ in $(seq 50); do
			kill -0 "$cage_pid" 2>/dev/null || break
			sleep 0.1
		done
		kill -9 "$cage_pid" 2>/dev/null
		wait "$cage_pid" 2>/dev/null
	fi
	rm -rf "$tmp"
}
trap cleanup EXIT
go build -o "$tmp/kiosk" ./examples/cookbook/kiosk || exit 1
mkdir -m 700 "$tmp/run"
export XDG_RUNTIME_DIR="$tmp/run"
WLR_BACKENDS=headless WLR_LIBINPUT_NO_DEVICES=1 WLR_RENDERER=pixman \
	LIBGL_ALWAYS_SOFTWARE=1 cage -- sh -c 'echo $$ >"$0"; exec "$@"' "$tmp/app.pid" \
	env -u DISPLAY "$tmp/kiosk" ${KIOSK_FLAGS:-} >"$tmp/cage.log" 2>&1 &
cage_pid=$!
shot=
for _ in $(seq 40); do
	sleep 0.5
	sock=$(cd "$XDG_RUNTIME_DIR" && ls wayland-* 2>/dev/null | grep -v lock | head -1)
	[ -n "$sock" ] || continue
	# Give the app a moment to draw its first frame.
	sleep 2
	if WAYLAND_DISPLAY=$sock grim -t ppm "$tmp/shot.ppm" 2>/dev/null; then
		shot=$tmp/shot.ppm
		[ $# -gt 0 ] && WAYLAND_DISPLAY=$sock grim "$1"
	fi
	break
done
if [ -z "$shot" ]; then
	echo "kioskcheck: no screenshot; cage said:" >&2
	grep -v keysym "$tmp/cage.log" >&2
	exit 1
fi
if ! kill -0 "$cage_pid" 2>/dev/null; then
	echo "kioskcheck: the app quit; cage said:" >&2
	grep -v keysym "$tmp/cage.log" >&2
	exit 1
fi
# A binary PPM: "P6", width and height, 255, then RGB bytes.
read -r w h < <(head -c 32 "$shot" | sed -n 2p)
hdr=$(head -c 32 "$shot" | head -n 3 | wc -c)
pixel() { # x y -> "r g b"
	od -An -tu1 -j $((hdr + ($2 * w + $1) * 3)) -N3 "$shot" | xargs
}
fail=0
# The theme is dark: the corners and the top edge, where a title bar
# would be, must show the app's dark background.
for xy in "4 4" "$((w / 2)) 4" "$((w - 5)) 4" "4 $((h - 5))" "$((w - 5)) $((h - 5))"; do
	read -r r g b < <(pixel $xy)
	if [ "$r" -gt 48 ] || [ "$g" -gt 48 ] || [ "$b" -gt 48 ]; then
		echo "kioskcheck: pixel ($xy) is $r $g $b, not the app's background" >&2
		fail=1
	fi
done
echo "kioskcheck: ${w}x${h} screen, app full screen: $([ $fail = 0 ] && echo yes || echo no)"
exit $fail
