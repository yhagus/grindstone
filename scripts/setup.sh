#!/bin/sh
# Runs cmd/setup with Go, or in the Go image that the Dockerfile builds on when
# the host has only Docker. The arguments of docker keep .env owned by the
# caller and leave nothing else behind in the project.
set -eu
if command -v go >/dev/null 2>&1; then
    exec go run ./cmd/setup
fi
if ! command -v docker >/dev/null 2>&1; then
    echo "make setup needs Docker or Go" >&2
    exit 1
fi
image=
while read -r instruction name _; do
    if [ "$instruction" = FROM ]; then
        image=$name
        break
    fi
done <Dockerfile
echo "Running setup in $image; downloads take a moment"
exec docker run --rm --user "$(id -u):$(id -g)" --volume "$PWD:/app" --workdir /app \
    --env APP_ENV --env HOME=/tmp --env GOCACHE=/tmp/go-build --env GOPATH=/tmp/go \
    "$image" go run ./cmd/setup
