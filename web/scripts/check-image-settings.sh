#!/bin/sh
# Runs in the production image before its nginx configuration is written. Stops
# the container when a setting would give a broken application or configuration.
set -eu

fail() {
    echo "$1" >&2
    exit 1
}

# grep compares line by line, so a value of several lines is refused first.
matches() {
    [ "$(printf '%s' "$1" | wc -l)" -eq 0 ] && printf '%s' "$1" | grep -Eqx "$2"
}

octet='(25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])'
ipv4_range="$octet(\.$octet){3}(/(3[0-2]|[12]?[0-9]))?"
group='[0-9A-Fa-f]{1,4}'
groups="$group(:$group)*"
ipv6_prefix='(/(12[0-8]|1[01][0-9]|[1-9]?[0-9]))?'
full_ipv6_range="$group(:$group){7}$ipv6_prefix"
short_ipv6_range="($groups)?::($groups)?$ipv6_prefix"

# Whether $1 is an IP address or a CIDR range.
is_ip_range() {
    matches "$1" "$ipv4_range" || matches "$1" "$full_ipv6_range" || {
        # "::" stands for at least one of the eight groups.
        matches "$1" "$short_ipv6_range" &&
            [ "$(printf '%s' "${1%/*}" | tr ':' ' ' | wc -w)" -le 7 ]
    }
}

# Whether $1 is a comma-separated list of them.
is_ip_range_list() {
    rest="$1,"
    while [ -n "$rest" ]; do
        is_ip_range "${rest%%,*}" || return 1
        rest="${rest#*,}"
    done
}

matches "$API_UPSTREAM" '([A-Za-z0-9._-]+|\[[0-9A-Fa-f:]+\]):[0-9]+' ||
    fail "API_UPSTREAM must be host:port, such as api:8000. It is \"$API_UPSTREAM\"."

[ -z "$NUXT_PUBLIC_API_BASE_URL" ] ||
    matches "$NUXT_PUBLIC_API_BASE_URL" 'https?://[][A-Za-z0-9._:/-]*[^/]' ||
    fail "NUXT_PUBLIC_API_BASE_URL must be empty or an http(s) address without a trailing slash. It is \"$NUXT_PUBLIC_API_BASE_URL\"."

[ -z "$TRUSTED_PROXIES" ] ||
    is_ip_range_list "$TRUSTED_PROXIES" ||
    fail "TRUSTED_PROXIES must be empty or a comma-separated list of IP addresses and CIDR ranges without spaces, such as 10.0.0.5,172.16.0.0/12. It is \"$TRUSTED_PROXIES\"."
