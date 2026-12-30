#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# dco.sh checks that every commit in a range has a Signed-off-by line
# with its author's name and email, as CONTRIBUTING.md asks (Developer
# Certificate of Origin).
#
#   tools/dco.sh origin/main..HEAD
set -euo pipefail
range=${1:?usage: $0 <base>..<head>}
bad=0
for c in $(git rev-list --no-merges "$range"); do
	author="$(git log -1 --format='%an <%ae>' "$c")"
	if ! git log -1 --format=%B "$c" | grep -Fqi "Signed-off-by: $author"; then
		echo "$(git log -1 --format='%h %s' "$c"): no \"Signed-off-by: $author\""
		bad=1
	fi
done
if [ $bad = 1 ]; then
	echo
	echo "Sign off each commit (git rebase --signoff <base>) and push again; see CONTRIBUTING.md."
	exit 1
fi
echo "Every commit in $range is signed off."
