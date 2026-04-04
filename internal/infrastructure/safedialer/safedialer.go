package safedialer

import (
	"context"
	"fmt"
	"net"
)

// SafeDialer wraps net.Dialer and blocks connections to private/reserved IPs,
// preventing SSRF attacks through the application's server-side fetch.
type SafeDialer struct {
	dialer net.Dialer
}

// New creates a SafeDialer with default settings.
func New() *SafeDialer {
	return &SafeDialer{}
}

// DialContext resolves the target hostname, checks all resulting IPs against
// a blocklist, and only proceeds if all IPs are public.
func (d *SafeDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}

	for _, ipAddr := range ips {
		if IsBlockedIP(ipAddr.IP) {
			return nil, fmt.Errorf("connection to private/reserved IP %s is not allowed", ipAddr.IP)
		}
	}

	return d.dialer.DialContext(ctx, network, net.JoinHostPort(host, port))
}

// IsBlockedIP returns true if the IP is in a private, loopback, link-local,
// or otherwise reserved range that should not be reachable via user-supplied URLs.
func IsBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified()
}
