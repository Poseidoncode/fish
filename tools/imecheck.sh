#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
#
# Types through real input methods into cmd/imecheck under Xvfb and prints
# what arrived. Linux only.
#
# Needs: Xvfb, xdotool, dbus-launch, ibus with ibus-chewing and
# ibus-hangul, and fcitx5 with fcitx5-chewing. On Debian or Ubuntu:
#
#   sudo apt-get install xvfb xdotool dbus-x11 ibus ibus-chewing ibus-hangul fcitx5 fcitx5-chewing
#
# Run from the repository root:
#
#   tools/imecheck.sh
#
# Results go in docs/support.md. The script exits non-zero when a check
# fails.
set -u
failed=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/imecheck" ./cmd/imecheck || exit 1

export DISPLAY=:97

# session im engine starts Xvfb, a D-Bus session and an input method
# (ibus or fcitx) with the given engine.
session() {
	Xvfb :97 -screen 0 1024x768x24 >/dev/null 2>&1 &
	xvfb=$!
	sleep 1
	eval "$(dbus-launch --sh-syntax)"
	# Programs find the input method through XMODIFIERS.
	export XMODIFIERS=@im=$1
	case $1 in
	ibus)
		ibus-daemon -drx >/dev/null 2>&1
		for _ in $(seq 1 30); do ibus engine >/dev/null 2>&1 && break; sleep 0.3; done
		ibus engine "$2"
		;;
	fcitx)
		# A profile of our own, with the US layout and the engine.
		export XDG_CONFIG_HOME=$tmp/config
		mkdir -p "$XDG_CONFIG_HOME/fcitx5"
		cat >"$XDG_CONFIG_HOME/fcitx5/profile" <<-END
			[Groups/0]
			Name=Default
			Default Layout=us
			DefaultIM=$2

			[Groups/0/Items/0]
			Name=keyboard-us
			Layout=

			[Groups/0/Items/1]
			Name=$2
			Layout=

			[GroupOrder]
			0=Default
		END
		fcitx5 -d --disable=wayland >/dev/null 2>&1
		for _ in $(seq 1 30); do fcitx5-remote >/dev/null 2>&1 && break; sleep 0.3; done
		;;
	esac
	sleep 1
}

end_session() {
	ibus exit >/dev/null 2>&1
	pkill -x fcitx5 2>/dev/null
	kill "$DBUS_SESSION_BUS_PID" "$xvfb" 2>/dev/null
	wait "$xvfb" 2>/dev/null
}

# check name want im engine binary field keys... types the keys into a
# fresh window and input method, and compares the text that arrived.
check() {
	local name=$1 want=$2 im=$3 engine=$4 bin=$5 field=$6
	shift 6
	session "$im" "$engine"
	rm -f "$tmp/out.txt"
	"$bin" -out "$tmp/out.txt" -field "$field" >/dev/null 2>&1 &
	local pid=$!
	local wid=
	for _ in $(seq 1 100); do
		wid=$(xdotool search --name imecheck | head -1)
		[ -n "$wid" ] && break
		sleep 0.2
	done
	sleep 2
	xdotool windowactivate --sync "$wid" >/dev/null 2>&1
	xdotool windowfocus --sync "$wid" >/dev/null 2>&1
	sleep 0.5
	if [ "$im" = fcitx ]; then
		# Fcitx5 keeps a state per window: turn the engine on in this one.
		# It does nothing while the window has not reached Fcitx5, which
		# takes longer on a busy machine, so ask until the engine is on.
		for _ in $(seq 1 50); do
			fcitx5-remote -o
			fcitx5-remote -s "$engine"
			[ "$(fcitx5-remote -n)" = "$engine" ] && break
			sleep 0.2
		done
		sleep 0.5
	fi
	for k in "$@"; do xdotool key --delay 80 "$k"; sleep 0.15; done
	sleep 1
	local got
	got=$(cat "$tmp/out.txt" 2>/dev/null)
	kill "$pid" 2>/dev/null
	wait "$pid" 2>/dev/null
	end_session
	local mark=FAIL
	if [ "$got" = "$want" ]; then
		mark=ok
	else
		failed=1
	fi
	printf '%-5s %-46s got [%s], want [%s]\n' "$mark" "$name" "$got" "$want"
}

for im in ibus fcitx; do
	name=IBus
	[ $im = fcitx ] && name=Fcitx5
	for f in text multi search autocomplete; do
		# 你好 in the standard Zhuyin layout, committed with Enter.
		check "$name Zhuyin, $f" 你好 $im chewing "$tmp/imecheck" $f s u 3 c l 3 Return
	done
	check "$name Zhuyin, Backspace in composition" 你 $im chewing "$tmp/imecheck" text s u 3 c l 3 BackSpace Return
done
# 한글, after Shift+Space turns on Hangul mode.
check "IBus Hangul" "한글 " ibus hangul "$tmp/imecheck" text shift+space g k s r m f space
exit $failed
