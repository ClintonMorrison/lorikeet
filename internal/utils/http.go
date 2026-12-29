package utils

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// GetIpFromRequest returns the IP address of the client that made the request.
//
// Each proxy appends the address it received the request from to X-Forwarded-For, so only
// the end of the list can be trusted. Anything before that may be made up by the client.
// This reads the list from the end, skips our own proxies (which have private addresses),
// and returns the first public address.
//
// If a proxy with a public address (such as a CDN) is ever added, it must be skipped here too.
// Otherwise all of its visitors would share one address, and be locked out together.
func GetIpFromRequest(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	client, ok := parseIp(host)
	if !ok {
		return ""
	}

	forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")

	for i := len(forwarded) - 1; i >= 0 && isPrivateIp(client); i-- {
		ip, ok := parseIp(forwarded[i])
		if !ok {
			break
		}
		client = ip
	}

	return client.String()
}

func parseIp(value string) (netip.Addr, bool) {
	ip, err := netip.ParseAddr(strings.TrimSpace(value))
	if err != nil {
		return netip.Addr{}, false
	}

	return ip.Unmap().WithZone(""), true
}

func isPrivateIp(ip netip.Addr) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
}
