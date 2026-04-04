package safedialer_test

import (
	"net"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/safedialer"
)

func TestIsBlockedIP(t *testing.T) {
	tests := []struct {
		name    string
		ipStr   string
		blocked bool
	}{
		// Loopback
		{"IPv4 loopback", "127.0.0.1", true},
		{"IPv4 loopback alt", "127.0.0.2", true},
		{"IPv6 loopback", "::1", true},

		// RFC-1918 private ranges
		{"10.0.0.0/8", "10.0.0.1", true},
		{"10.255.255.255", "10.255.255.255", true},
		{"172.16.0.0/12", "172.16.0.1", true},
		{"172.31.255.255", "172.31.255.255", true},
		{"192.168.0.0/16", "192.168.1.1", true},
		{"192.168.255.255", "192.168.255.255", true},

		// Link-local
		{"IPv4 link-local", "169.254.1.1", true},
		{"cloud metadata", "169.254.169.254", true},

		// IPv6 private
		{"IPv6 ULA", "fd00::1", true},
		{"IPv6 link-local", "fe80::1", true},

		// Public IPs — must be allowed
		{"public IPv4", "8.8.8.8", false},
		{"public IPv4 alt", "1.1.1.1", false},
		{"public IPv6", "2001:4860:4860::8888", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := net.ParseIP(tt.ipStr)
			if ip == nil {
				t.Fatalf("invalid test IP: %s", tt.ipStr)
			}
			got := safedialer.IsBlockedIP(ip)
			if got != tt.blocked {
				t.Errorf("IsBlockedIP(%s) = %v, want %v", tt.ipStr, got, tt.blocked)
			}
		})
	}
}
