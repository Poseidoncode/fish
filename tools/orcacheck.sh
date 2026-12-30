#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
#
# Runs a program with Orca on an X display, sends it keys and prints what
# Orca would have said, to check a Fish program with a screen reader
# without speakers (docs/support.md). Linux only; needs at-spi2-core,
# orca and xdotool, and the program built against the Gio fork's
# a11y-desktop branch.
#
#   tools/orcacheck.sh ./gallery "Tab Tab Tab space Tab Tab" "Fish UI for Gio"
#
# Keys are xdotool key names; the third argument is the window's title.
# ORCA runs another Orca, such as "python3.12 /usr/bin/orca" where the
# default python3 lacks Orca's modules.
set -eu
prog=$1 keys=$2 title=${3:-.}
export DISPLAY=${DISPLAY:-:0}
if [ -z "${DBUS_SESSION_BUS_ADDRESS:-}" ]; then
	DBUS_SESSION_BUS_ADDRESS=$(dbus-daemon --session --fork --print-address=1 | head -1)
	export DBUS_SESSION_BUS_ADDRESS
fi
export XDG_RUNTIME_DIR=${XDG_RUNTIME_DIR:-$(mktemp -d)}
# Accessibility on, as a desktop does when a screen reader starts.
dbus-send --session --dest=org.a11y.Bus --print-reply /org/a11y/bus \
	org.freedesktop.DBus.Properties.Set string:org.a11y.Status string:IsEnabled variant:boolean:true >/dev/null
log=$(mktemp)
"$prog" >/dev/null 2>&1 &
pid=$!
sleep 5
win=$(xdotool search --onlyvisible --name "$title" | head -1)
[ -n "$win" ] && xdotool windowfocus --sync "$win" || true
${ORCA:-orca} --replace --debug-file="$log" >/dev/null 2>&1 &
orca=$!
sleep 10
for k in $keys; do
	xdotool key --clearmodifiers "$k"
	sleep 1.2
done
sleep 2
kill "$orca" "$pid" 2>/dev/null || true
grep "SPEECH OUTPUT" "$log" | sed "s/^.*SPEECH OUTPUT: //; s/ {'established.*//"
rm -f "$log"
