package apps

// Run with:  go test -v ./internal/apps

import (
	"testing"

	"glass/internal/conns"
)

// A "table test": a list of cases, and one loop that checks them all.
// To try another address, add a line.
//
// The connections are made up, so the answers are the same on every
// computer and no network is needed.
func TestBucketFor(t *testing.T) {
	cases := []struct {
		name          string
		local, remote string
		state         string
		want          Bucket
	}{
		{"listening", "0.0.0.0", "0.0.0.0", "LISTEN", Waiting},
		{"listening on loopback", "127.0.0.1", "0.0.0.0", "LISTEN", Waiting},
		{"no other end", "0.0.0.0", "0.0.0.0", "CLOSE", Waiting},
		{"empty address", "", "", "", Waiting},

		{"IPv4 loopback", "127.0.0.1", "127.0.0.1", "ESTABLISHED", Laptop},
		{"another 127 address", "127.0.0.1", "127.5.5.5", "ESTABLISHED", Laptop},
		{"IPv6 loopback", "::1", "::1", "ESTABLISHED", Laptop},
		{"IPv4 loopback written as IPv6", "::ffff:127.0.0.1", "::ffff:127.0.0.1", "ESTABLISHED", Laptop},
		{"own network address", "192.168.1.5", "192.168.1.5", "ESTABLISHED", Laptop},

		{"home router", "192.168.1.5", "192.168.1.1", "ESTABLISHED", Network},
		{"10.x", "10.0.0.2", "10.20.30.40", "ESTABLISHED", Network},
		{"bottom of 172 private range", "172.16.0.2", "172.16.0.1", "ESTABLISHED", Network},
		{"link-local IPv4", "169.254.1.2", "169.254.9.9", "ESTABLISHED", Network},
		{"link-local IPv6 with zone", "fe80::1%12", "fe80::2%12", "ESTABLISHED", Network},
		{"private IPv6", "fd00::1", "fd00::2", "ESTABLISHED", Network},

		{"public IPv4", "192.168.1.5", "142.250.1.1", "ESTABLISHED", Internet},
		{"just past 172 private range", "192.168.1.5", "172.32.0.1", "ESTABLISHED", Internet},
		{"public IPv6", "2001:db8::5", "2606:4700::1111", "ESTABLISHED", Internet},
		{"closing internet connection", "192.168.1.5", "142.250.1.1", "TIME_WAIT", Internet},
	}

	for _, tc := range cases {
		// t.Run gives each case its own name in the test output.
		t.Run(tc.name, func(t *testing.T) {
			c := conns.Conn{LocalAddr: tc.local, RemoteAddr: tc.remote, State: tc.state}
			if got := BucketFor(c); got != tc.want {
				t.Errorf("BucketFor(%s -> %s, %q) = %q, want %q",
					tc.local, tc.remote, tc.state, got, tc.want)
			}
		})
	}
}
