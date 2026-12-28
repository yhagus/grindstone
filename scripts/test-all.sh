#!/bin/sh
# Runs every Go test of the project with the given flags of go test. With
# COVERAGE=<file>, all but the browser tests also write their coverage there.
#
# The browser tests run last and alone: Chromium drops its requests whenever a
# container of another suite starts or stops, because that changes the network.
# Both parts run even if the first one fails, so that one run reports everything.
set -u
browser=$(go list ./tests/browser) || exit 1
others=$(go list ./...) || exit 1
others=$(printf '%s\n' "$others" | grep -Fvx "$browser")

status=0
# Go stops a package after ten minutes by default, which the longest suites need more than.
# shellcheck disable=SC2086 # One argument for each package.
go test -count=1 -timeout 60m "$@" ${COVERAGE:+-covermode=atomic -coverpkg=./... "-coverprofile=$COVERAGE"} $others || status=1
go test -count=1 -timeout 60m "$@" "$browser" || status=1
exit $status
