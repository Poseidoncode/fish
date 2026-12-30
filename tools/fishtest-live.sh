#!/bin/sh
# SPDX-License-Identifier: Apache-2.0
#
# Runs fishtest's live-window tests on a virtual X display, as CI does.
# Needs xvfb-run (package xvfb) and, for the recording test, xdotool.
#
#   tools/fishtest-live.sh            # fishtest's own live tests
#   tools/fishtest-live.sh ./gallery -fishtest.live   # any tests, in live windows
set -eu
if [ $# -eq 0 ]; then
	set -- ./fishtest -run 'Live|Record'
fi
exec xvfb-run -a -s '-screen 0 1600x1000x24' go test -count=1 "$@"
