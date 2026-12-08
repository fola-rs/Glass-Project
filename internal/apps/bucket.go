// Package apps turns the flat connection list from internal/conns into
// something readable: what each program is doing, instead of a wall of rows.
package apps

import (
	"net/netip" // Go's standard library for reading IP addresses

	"glass/internal/conns"
)

// Bucket says where the other end of a connection is.
// It's a string underneath, so it reaches the page as readable text.
type Bucket string

// The four buckets. Every connection goes in exactly one.
const (
	Internet Bucket = "internet" // the other end is somewhere out on the internet
	Laptop   Bucket = "laptop"   // both ends are on this laptop
	Network  Bucket = "network"  // the other end is on your home or uni network
	Waiting  Bucket = "waiting"  // there is no other end yet (LISTEN)
)

// BucketFor picks the bucket for one connection.
//
// The order of the checks matters: each one can assume the ones above it
// didn't match.
func BucketFor(c conns.Conn) Bucket {
	// A listening socket is waiting for someone to connect, so its remote
	// address (0.0.0.0 or ::) doesn't describe a real place.
	if c.State == "LISTEN" {
		return Waiting
	}

	// Turn the text "192.168.1.5" into an address we can ask questions about.
	remote, err := netip.ParseAddr(c.RemoteAddr)
	if err != nil {
		return Waiting // no readable address, so no known other end
	}
	// IPv6 sockets can write an IPv4 address as "::ffff:127.0.0.1".
	// Unmap turns that back into plain 127.0.0.1 so the checks below work.
	remote = remote.Unmap()

	// 0.0.0.0 and :: mean "no address": nobody is on the other end.
	if remote.IsUnspecified() {
		return Waiting
	}

	// Loopback (127.x.x.x or ::1) never leaves the laptop. Neither does a
	// connection where both ends have the same address, which happens when a
	// program connects to the laptop's own 192.168 address.
	if remote.IsLoopback() || c.RemoteAddr == c.LocalAddr {
		return Laptop
	}

	// IsPrivate covers 10.x, 172.16-31.x, 192.168.x and IPv6's fc00::/7.
	// IsLinkLocalUnicast covers 169.254.x and fe80::, which routers never
	// pass on, so they are local too.
	if remote.IsPrivate() || remote.IsLinkLocalUnicast() {
		return Network
	}

	// Everything else.
	return Internet
}
