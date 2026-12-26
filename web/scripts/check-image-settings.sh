#!/bin/sh
# Runs in the production image before its nginx configuration is written. Stops
# the container when a setting would give a broken application or configuration.
set -eu

fail() {
    echo "$1" >&2
    exit 1
}

matches() {
    printf '%s' "$1" | grep -Eqx "$2"
}

matches "$API_UPSTREAM" '([A-Za-z0-9._-]+|\[[0-9A-Fa-f:]+\]):[0-9]+' ||
    fail "API_UPSTREAM must be host:port, such as api:8000. It is \"$API_UPSTREAM\"."

[ -z "$NUXT_PUBLIC_API_BASE_URL" ] ||
    matches "$NUXT_PUBLIC_API_BASE_URL" 'https?://[][A-Za-z0-9._:/-]*[^/]' ||
    fail "NUXT_PUBLIC_API_BASE_URL must be empty or an http(s) address without a trailing slash. It is \"$NUXT_PUBLIC_API_BASE_URL\"."
