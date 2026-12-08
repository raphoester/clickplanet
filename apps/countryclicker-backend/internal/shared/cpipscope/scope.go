// Package cpipscope is ClickPlanet's, copied: the scope a caller is charged to, its address over IPv4, its /64 over
// IPv6.
package cpipscope

import "net/netip"

const PrefixBits = 64

func Of(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}

	// Unmap first, or every v4-mapped address would share one /64 budget.
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}

	prefix, err := addr.Prefix(PrefixBits)
	if err != nil {
		return ip
	}

	return prefix.String()
}
