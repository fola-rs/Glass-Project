// Package conns lists the network connections open on this computer and
// which program owns each one.
//
// It reads the same table you see when you type `netstat -ano` in a
// terminal. Each line of netstat matches one Conn here:
//
//	netstat -ano:   Proto  Local Address     Foreign Address    State        PID
//	                TCP    192.168.1.5:52114 142.250.1.1:443    ESTABLISHED  8840
//
//	Conn:                  LocalAddr:LocalPort RemoteAddr:RemotePort State  PID
//
// netstat only shows the PID. Glass goes one step further and turns that
// PID into a program name (App), like `tasklist` would.
//
// This is feature 2 on the journey.
package conns

import (
	"fmt"

	// gopsutil is a library that reads system information (connections,
	// processes, CPU...) on Windows, Mac and Linux. We alias its net
	// package so it isn't confused with Go's own standard "net" package.
	psnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// Conn is one open connection: one line of `netstat -ano`, plus the
// program's name.
type Conn struct {
	App        string `json:"app"`        // program name, e.g. "Spotify.exe", or "unknown"
	PID        int32  `json:"pid"`        // process ID of that program (netstat's last column)
	LocalAddr  string `json:"localAddr"`  // this laptop's end (netstat's "Local Address", before the colon)
	LocalPort  uint32 `json:"localPort"`  // ... and after the colon
	RemoteAddr string `json:"remoteAddr"` // the other end ("Foreign Address"); "0.0.0.0" or "::" for a socket that is only listening
	RemotePort uint32 `json:"remotePort"` // 0 for a socket that is only listening (no one on the other end yet)
	State      string `json:"state"`      // e.g. "ESTABLISHED" or "LISTEN"
}

// List returns every TCP connection on this computer right now.
//
// It's a snapshot: call it again to see what changed.
func List() ([]Conn, error) {
	// Ask Windows (through gopsutil) for its table of TCP connections.
	// "tcp" means both TCP over IPv4 and TCP over IPv6, like netstat's
	// "TCP" lines. Each entry has both ends' addresses, the state and the
	// owning process ID.
	stats, err := psnet.Connections("tcp")
	if err != nil {
		// %w wraps the original error, so the caller can still see it.
		return nil, fmt.Errorf("reading the connection table: %w", err)
	}

	// Many connections belong to the same program (a browser can have
	// dozens), so remember each PID's name instead of asking Windows again
	// every time. This map is a small cache: PID -> program name.
	names := map[int32]string{}

	// Length 0, but room reserved for every entry, so append doesn't have
	// to keep growing the slice.
	list := make([]Conn, 0, len(stats))
	for _, s := range stats {
		// Copy gopsutil's entry into our own Conn. The rest of Glass only
		// knows about Conn, so swapping gopsutil for something else later
		// would only change this file.
		list = append(list, Conn{
			App:        appName(s.Pid, names),
			PID:        s.Pid,
			LocalAddr:  s.Laddr.IP,   // Laddr = local address (our end)
			LocalPort:  s.Laddr.Port, //
			RemoteAddr: s.Raddr.IP,   // Raddr = remote address (the server's end)
			RemotePort: s.Raddr.Port, //
			State:      s.Status,
		})
	}
	return list, nil
}

// appName turns a process ID into a program name such as "Spotify.exe".
//
// It never fails: if Windows won't say (PID 0 is the "System Idle Process"
// and some system processes are protected unless you're an administrator),
// the answer is "unknown" and the list carries on.
func appName(pid int32, cache map[int32]string) string {
	// Already looked this PID up? Reuse the answer.
	// `ok` is true only if pid was in the map.
	if name, ok := cache[pid]; ok {
		return name
	}

	// Assume the worst, then replace it only if both steps work:
	// 1. open the process, 2. read its name.
	name := "unknown"
	if p, err := process.NewProcess(pid); err == nil {
		if n, err := p.Name(); err == nil && n != "" {
			name = n
		}
	}

	cache[pid] = name // remember it for the next connection with this PID
	return name
}
