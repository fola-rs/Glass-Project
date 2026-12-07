// Package names turns a server's address into something readable: a host
// name and a country.
//
// This is feature 4 on the journey.
package names

import "errors" // only for the "not written yet" placeholders below

// Place is what Glass shows next to a server on the map.
type Place struct {
	Name    string `json:"name"`    // e.g. "fra16s56-in-f14.1e100.net", or the address itself if no name is found
	Country string `json:"country"` // two-letter code such as "DE", or "" if unknown
}

// Finder looks up places and remembers the answers.
//
// The two lookup functions are fields so the tests can swap in fake ones.
// That way the tests run without internet and can count how often you look
// something up.
type Finder struct {
	reverse func(ip string) ([]string, error) // address -> host names
	country func(ip string) (string, error)   // address -> country code

	// TODO(feature 4): add what you need to remember past answers.
	// Several goroutines will call Find at the same time, so think about
	// what stops two of them changing it at once.
}

// New makes a Finder that uses the real lookups.
//
// Feature 4 · Build
//   - reverse: net.LookupAddr from the standard library.
//   - country: the free GeoLite2-Country.mmdb file from MaxMind, read with
//     the library github.com/oschwald/geoip2-golang. Open the file once,
//     here, rather than on every lookup.
func New(geoDBPath string) (*Finder, error) {
	return nil, errors.New("names.New is not written yet (feature 4)")
}

// NewWith makes a Finder with the lookup functions you pass in.
// The tests use it, and New can use it too once it has built the real ones.
// Functions are values in Go, so they can be passed in like any other argument.
func NewWith(reverse func(string) ([]string, error), country func(string) (string, error)) *Finder {
	return &Finder{reverse: reverse, country: country}
}

// Find returns the Place for one address.
//
// Rules the tests check:
//   - Each address is looked up at most once. Later calls reuse the answer.
//   - Private and loopback addresses (192.168.x.x, 10.x.x.x, 127.0.0.1, ::1)
//     are never looked up. They get Name "local network" and Country "".
//   - If the reverse lookup fails or finds nothing, Name is the address itself.
//   - A trailing dot on a host name is removed ("example.com." -> "example.com").
//   - Calling Find from many goroutines at once must not crash.
//
// Check yourself: why do so many reverse lookups end in amazonaws.com or
// 1e100.net instead of the app's own name?
func (f *Finder) Find(ip string) Place {
	// Placeholder: an empty Place, so the project builds before feature 4.
	return Place{}
}
