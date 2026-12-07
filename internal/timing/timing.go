// Package timing measures one HTTPS request phase by phase.
//
// This is feature 6 on the journey.
package timing

import (
	"context"
	"crypto/tls"
	"errors" // only for the "not written yet" placeholder below
	"time"
)

// Breakdown is how long each phase of one request took.
// (A time.Duration reaches the Svelte page as a number of nanoseconds.)
type Breakdown struct {
	DNS      time.Duration `json:"dns"`      // name -> address
	Connect  time.Duration `json:"connect"`  // TCP connection opened
	TLS      time.Duration `json:"tls"`      // security handshake
	Wait     time.Duration `json:"wait"`     // request sent -> first byte of the reply
	Download time.Duration `json:"download"` // first byte -> last byte
}

// Total adds the phases together.
func (b Breakdown) Total() time.Duration {
	return b.DNS + b.Connect + b.TLS + b.Wait + b.Download
}

// Target says what to measure.
type Target struct {
	Host string      // a name, e.g. "open.spotify.com" (or an address in tests)
	Port string      // usually "443"
	Path string      // usually "/"
	TLS  *tls.Config // nil means "a normal config for Host"; the tests pass their own
}

// Measure does one request by hand and times each phase.
//
// Feature 6 · Build: do every phase yourself instead of calling http.Get.
//  1. Turn Host into an address.            (net.DefaultResolver)
//  2. Open a TCP connection to it.           (net.Dialer, using DialContext)
//  3. Do the TLS handshake.                  (tls.Client, then HandshakeContext)
//  4. Write a GET request by hand and read the first byte of the reply.
//  5. Read the rest until the server closes the connection.
//
// Respect ctx, so a server that never answers can't freeze Glass.
// Look at conn.SetDeadline for the reading part.
//
// Check yourself:
//   - Why does this fail for most servers if Host is a bare address instead of a name?
//   - What does Connect measure that a ping doesn't?
func Measure(ctx context.Context, t Target) (Breakdown, error) {
	// Placeholder until feature 6: no timings, and an error saying why.
	return Breakdown{}, errors.New("timing.Measure is not written yet (feature 6)")
}
