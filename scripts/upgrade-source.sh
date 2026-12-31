#!/bin/sh
# The schema 64 checkout predates scripts/candidate.sh and the image labels.
set -eu
if [ "$#" -ne 1 ] || [ -e "$1" ]; then
    echo "usage: sh scripts/upgrade-source.sh NEW_MANIFEST" >&2
    exit 1
fi
revision=d4fce630a06100757fac5fe4662caa1207a01ecb
version=1.0.0-rc.1
. ./scripts/prepare-images.sh
build() {
    docker build --load --label "org.opencontainers.image.revision=$revision" \
        --label "org.opencontainers.image.version=$version" "$@"
}
build --build-arg APPLICATION_VERSION="$version" -t "$backend" "$tmp/source"
build -t "$web" "$tmp/source/web"
python3 scripts/inspect-candidate.py "$version" "$revision" "$backend" "$web" "$1"
