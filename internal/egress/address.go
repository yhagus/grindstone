// Package egress checks resolved destinations of user-selected endpoints.
package egress

import (
	"net/netip"
	"slices"
)

// reserved are addresses that are neither public nor known as private to net/netip.
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // this network
	netip.MustParsePrefix("100.64.0.0/10"),   // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),    // protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // documentation
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarks
	netip.MustParsePrefix("198.51.100.0/24"), // documentation
	netip.MustParsePrefix("203.0.113.0/24"),  // documentation
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved and broadcast
	netip.MustParsePrefix("64:ff9b::/96"),    // NAT64, which leads to any IPv4 address
	netip.MustParsePrefix("64:ff9b:1::/48"),  // NAT64 of a site
	netip.MustParsePrefix("2001::/32"),       // Teredo
	netip.MustParsePrefix("2001:db8::/32"),   // documentation
	netip.MustParsePrefix("2002::/16"),       // 6to4, which leads to any IPv4 address
	netip.MustParsePrefix("fec0::/10"),       // former site-local
}

// Allowed checks whether the resolved address is public or in an explicitly allowed
// network. It runs right before each connection, so a name that resolves differently
// later gains nothing.
func Allowed(address string, allowed []netip.Prefix) bool {
	to, err := netip.ParseAddrPort(address)
	if err != nil {
		return false
	}
	ip := to.Addr().Unmap().WithZone("")
	contains := func(network netip.Prefix) bool { return network.Contains(ip) }
	if slices.ContainsFunc(allowed, contains) {
		return true
	}
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !slices.ContainsFunc(reserved, contains)
}
