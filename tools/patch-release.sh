#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# patch-release.sh makes a patch release locally: it branches from the
# release being fixed, cherry-picks the fixes, adds a CHANGELOG entry,
# runs the tests and govulncheck, and tags. It pushes nothing; it prints
# the commands to push. See docs/security-release.md.
#
#   tools/patch-release.sh v1.1.0 v1.1.1 <commit>...
#   tools/patch-release.sh charts/v0.2.0 charts/v0.2.1 <commit>...
#
# Set SKIP_VULNCHECK=1 to skip govulncheck (it needs the network).
set -euo pipefail

if [ $# -lt 3 ]; then
	echo "usage: $0 <released tag> <new tag> <commit>..." >&2
	exit 2
fi
base=$1 new=$2
shift 2
commits=("$@")

prefix=""
dir="."
case "$base" in
*/*) prefix="${base%/*}"; dir="$prefix" ;;
esac
if [ "${new%/*}" != "${base%/*}" ] && [ -n "$prefix" ]; then
	echo "patch-release: $base and $new are not tags of the same module" >&2
	exit 2
fi
basever="${base##*/}"
newver="${new##*/}"
# v1.1.0 -> 1.1; v1.1.0 -> v1.1.1 must keep major and minor.
majmin="$(echo "$basever" | sed -E 's/^v([0-9]+)\.([0-9]+)\.[0-9]+.*/\1.\2/')"
newmajmin="$(echo "$newver" | sed -E 's/^v([0-9]+)\.([0-9]+)\.[0-9]+.*/\1.\2/')"
if [ "$majmin" != "$newmajmin" ]; then
	echo "patch-release: $newver is not a patch release of $basever" >&2
	exit 2
fi
if ! git rev-parse -q --verify "refs/tags/$base" >/dev/null; then
	echo "patch-release: no tag $base" >&2
	exit 1
fi
if git rev-parse -q --verify "refs/tags/$new" >/dev/null; then
	echo "patch-release: $new exists already" >&2
	exit 1
fi
if [ -n "$(git status --porcelain)" ]; then
	echo "patch-release: the working tree has changes; commit or stash them first" >&2
	exit 1
fi

branch="release-$majmin"
[ -n "$prefix" ] && branch="$prefix-release-$majmin"
if git rev-parse -q --verify "refs/heads/$branch" >/dev/null; then
	git switch -q "$branch"
else
	git switch -q -c "$branch" "$base"
fi
echo "== on $branch"

subjects=()
for c in "${commits[@]}"; do
	git cherry-pick -x "$c" >/dev/null
	subjects+=("$(git log -1 --format=%s "$c")")
done
echo "== cherry-picked ${#commits[@]} commit(s)"

today="$(date -u +%Y-%m-%d)"
entry="## $new ($today)

Fixes for supported releases (docs/support-policy.md):
"
for s in "${subjects[@]}"; do
	entry+="
- $s"
done
entry+="
"
awk -v entry="$entry" 'NR==1 && /^# / { print; print ""; printf "%s", entry; next } { print }' CHANGELOG.md >CHANGELOG.md.new
mv CHANGELOG.md.new CHANGELOG.md
git add CHANGELOG.md
git commit -q -m "$new: patch release

$(printf -- '- %s\n' "${subjects[@]}")"

echo "== tests in $dir"
(cd "$dir" && go vet ./... && EGL_PLATFORM=surfaceless go test ./...)
if [ "${SKIP_VULNCHECK:-}" != 1 ]; then
	echo "== govulncheck"
	(cd "$dir" && go run golang.org/x/vuln/cmd/govulncheck@latest ./...)
fi

git tag -a "$new" -m "$new"
echo
echo "Tagged $new on $branch. Nothing was pushed. When the advisory is ready:"
echo "  git push origin $branch $new"
