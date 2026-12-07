# `internal/conns/conns.go` in plain English

Feature 2. This file asks Windows for its table of network connections and works out which program owns each one.

---

## What's a connection?

Every time an app talks to a server, Windows opens a **TCP connection**: a link between an address and port on your laptop and an address and port on the server. Windows keeps a table of all of them, and records which program (by **process ID**, a number) owns each one. You can see the raw version yourself by typing `netstat -ano` in a terminal. This file reads that same table.

Each connection has a **state**. The two you'll see most:

- **ESTABLISHED:** connected and talking to a server right now.
- **LISTEN:** a program waiting for others to connect to it. There's no server on the other end yet, so Windows reports the remote end as `0.0.0.0` (or `::` for IPv6) with port `0`.

Others, like `TIME_WAIT` and `CLOSE_WAIT`, are connections in the middle of closing.

### Reading it side by side with `netstat -ano`

Run `netstat -ano` in a terminal. Each `TCP` line is one `Conn`:

```
  Proto  Local Address        Foreign Address      State         PID
  TCP    192.168.1.5:52114    142.250.1.1:443      ESTABLISHED   8840
         └ LocalAddr:LocalPort └ RemoteAddr:RemotePort └ State    └ PID
```

The flags mean: `-a` all connections (including listening ones), `-n` numbers instead of names (faster), `-o` show the owning PID.

netstat stops at the PID. `List` goes one step further and asks Windows for the program behind each PID (the `App` field), which is what `tasklist` would tell you. When this was first built, both `netstat -ano` and `List()` found exactly 157 TCP connections on this laptop.

---

## The imports

```go
import (
	"fmt"

	psnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)
```

`psnet` in front of the first one is an **alias**: inside this file the package is called `psnet` instead of `net`. That avoids mixing it up with Go's own standard `net` package (which the test file uses).

`gopsutil` is a library (you call it; it doesn't call you) that reads system information on Windows, Mac and Linux. Two of its packages are used:

- `net`: reads the connection table.
- `process`: turns a process ID into a program name.

Because it's an outside library, it had to be downloaded first with `go get github.com/shirou/gopsutil/v4`, which also added it to `go.mod`.

---

## The `Conn` struct

```go
type Conn struct {
	App        string `json:"app"`
	PID        int32  `json:"pid"`
	LocalAddr  string `json:"localAddr"`
	LocalPort  uint32 `json:"localPort"`
	RemoteAddr string `json:"remoteAddr"`
	RemotePort uint32 `json:"remotePort"`
	State      string `json:"state"`
}
```

One row of the table: which program, both ends' addresses and ports, and the state. The `json` tags give each field its name on the page, so `RemoteAddr` becomes `remoteAddr` in Svelte.

`int32` and `uint32` are fixed-size whole numbers; `u` means unsigned, so no negatives. They match what gopsutil gives back. Ports go up to 65535, so they never need to be negative.

---

## `List`

```go
func List() ([]Conn, error) {
	stats, err := psnet.Connections("tcp")
	if err != nil {
		return nil, fmt.Errorf("reading the connection table: %w", err)
	}
```

Ask for every TCP connection. If that fails, return no list (`nil`) and an error explaining what went wrong. This is the usual Go "check and return early" shape.

```go
	names := map[int32]string{}
```

An empty map from process ID to program name. Chrome alone can have dozens of connections, all with the same process ID, so this remembers each name the first time it's looked up instead of asking Windows again. That's a simple **cache**.

```go
	list := make([]Conn, 0, len(stats))
```

An empty slice to fill. `make([]Conn, 0, len(stats))` means "length 0 for now, but reserve room for this many", so Go doesn't have to keep growing it as rows are added.

```go
	for _, s := range stats {
		list = append(list, Conn{
			App:        appName(s.Pid, names),
			PID:        s.Pid,
			LocalAddr:  s.Laddr.IP,
			LocalPort:  s.Laddr.Port,
			RemoteAddr: s.Raddr.IP,
			RemotePort: s.Raddr.Port,
			State:      s.Status,
		})
	}
	return list, nil
}
```

Go through every connection gopsutil found and turn it into one of our `Conn` values. `Laddr` is the local (your laptop's) end and `Raddr` is the remote (server's) end. The `_` throws away the position number `range` also gives, because it isn't needed. At the end, return the list and `nil` for "no error".

Why copy into our own struct rather than return gopsutil's? So the rest of Glass, and the page, only depend on `Conn`. If you swapped gopsutil for another library one day, only this file would change.

---

## `appName`

```go
func appName(pid int32, cache map[int32]string) string {
	if name, ok := cache[pid]; ok {
		return name
	}
```

First check the cache. `name, ok := cache[pid]` looks up the process ID; `ok` is `true` if it was already there. If so, return the saved name straight away.

```go
	name := "unknown"
	if p, err := process.NewProcess(pid); err == nil {
		if n, err := p.Name(); err == nil && n != "" {
			name = n
		}
	}
```

Start by assuming `"unknown"`. Then ask Windows about the process, and if that works, ask for its name. Only if both steps succeed, and the name isn't empty, use it.

Windows refuses to name some protected system processes unless the app runs as administrator. Those stay `"unknown"`, and the list carries on instead of failing. The feature 2 test checks exactly this: one unnamed process must not break the whole list.

```go
	cache[pid] = name
	return name
}
```

Save the answer for next time, then return it.

---

## The test

`conns_test.go` opens its own listening connection on a random port, calls `List`, and checks that it finds that connection with the right process ID, a name, and the state `LISTEN`. Run it from the `glass` folder:

```
go test ./internal/conns
```
