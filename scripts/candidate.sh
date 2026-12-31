#!/bin/sh
# Build from a snapshot of one commit, including neither ignored files nor
# local settings. Keep candidate tags apart from normal development builds.
set -eu
fail() { echo "candidate: $*" >&2; exit 1; }
[ "$#" = 2 ] || fail "usage: sh scripts/candidate.sh VERSION MANIFEST"
version=$1
manifest=$2
number='(0|[1-9][0-9]*)'
case $version in *[!0-9.rc-]*) fail "expected a release version" ;; esac
printf '%s\n' "$version" | grep -Eq "^$number[.]$number[.]$number(-rc[.]$number)?$" ||
    fail "expected a release version such as 1.0.0-rc.1"
[ ! -e "$manifest" ] || fail "manifest already exists"
[ -z "$(git status --porcelain)" ] || fail "commit changes before building"
revision=$(git rev-parse HEAD)
backend=grindstone:$version-$revision
web=grindstone-web:$version-$revision
for image in "$backend" "$web"; do
    if docker image inspect "$image" >/dev/null 2>&1; then
        fail "tag already exists: $image"
    fi
done
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git archive "$revision" > "$tmp/source.tar"
mkdir "$tmp/source"
tar -xf "$tmp/source.tar" -C "$tmp/source"
make -C "$tmp/source" pins-check image web-image APPLICATION_VERSION="$version" \
    REVISION="$revision" IMAGE="$backend" WEB_IMAGE="$web"
python3 scripts/inspect-candidate.py "$version" "$revision" "$backend" "$web" "$manifest"
