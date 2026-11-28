// Package conns lists the network connections open on this computer and
// which program owns each one.
//
// This is feature 2 on the journey.
package conns

import "errors"

// Conn is one open connection.
type Conn struct {
	App        string `json:"app"` // program name, e.g. "Spotify.exe", or "unknown"
	PID        int32  `json:"pid"` // process ID of that program
	LocalAddr  string `json:"localAddr"`
	LocalPort  uint32 `json:"localPort"`
	RemoteAddr string `json:"remoteAddr"` // empty for a socket that is only listening
	RemotePort uint32 `json:"remotePort"`
	State      string `json:"state"` // e.g. "ESTABLISHED" or "LISTEN"
}

// List returns every TCP connection on this computer right now.
//
// Feature 2 · Build
//   - Install the library once, in the terminal:
//     go get github.com/shirou/gopsutil/v4
//   - Fill in every field of Conn for each connection.
//   - If a connection's program can't be found, set App to "unknown".
//     That should not make the whole List fail.
//
// Check yourself:
//   - Why do some connections have PID 0?
//   - What's the difference between a LISTEN socket and an ESTABLISHED one?
func List() ([]Conn, error) {
	return nil, errors.New("conns.List is not written yet (feature 2)")
}
