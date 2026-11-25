package routes

import (
	"net"
	"testing"
)

func TestClientIPFromRequest(t *testing.T) {
	trusted := parseTrustedProxyNets("10.0.0.0/8")
	cases := []struct {
		name    string
		remote  string
		header  string
		trusted []*net.IPNet
		want    string
	}{
		{
			name:    "untrusted peer ignores forwarded header",
			remote:  "203.0.113.9",
			header:  "198.51.100.1",
			trusted: trusted,
			want:    "203.0.113.9",
		},
		{
			name:    "trusted proxy uses rightmost untrusted address",
			remote:  "10.0.0.2",
			header:  "198.51.100.7, 10.0.0.3",
			trusted: trusted,
			want:    "198.51.100.7",
		},
		{
			name:    "leftmost spoofed value is ignored",
			remote:  "10.0.0.2",
			header:  "1.2.3.4, 198.51.100.7",
			trusted: trusted,
			want:    "198.51.100.7",
		},
		{
			name:    "malformed chain falls back to peer",
			remote:  "10.0.0.2",
			header:  "not-an-ip",
			trusted: trusted,
			want:    "10.0.0.2",
		},
		{
			name:    "empty trust ignores forwarded header",
			remote:  "10.0.0.2",
			header:  "198.51.100.7",
			trusted: nil,
			want:    "10.0.0.2",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := clientIPFromRequest(net.ParseIP(tc.remote), tc.header, tc.trusted)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
