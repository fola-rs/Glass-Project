package apps

import (
	"cmp"
	"slices"
	"strings"

	"glass/internal/conns"
)

// Row is one connection plus the bucket it was sorted into, so the page
// doesn't have to work the bucket out again.
type Row struct {
	Conn   conns.Conn `json:"conn"`
	Bucket Bucket     `json:"bucket"`
}

// App is everything one program is doing: what one card on the page shows.
type App struct {
	Name string  `json:"name"` // e.g. "chrome.exe", or "unknown"
	PIDs []int32 `json:"pids"` // every process using this name, smallest first

	// One count per bucket. Added together they equal len(Rows).
	Internet int `json:"internet"`
	Laptop   int `json:"laptop"`
	Network  int `json:"network"`
	Waiting  int `json:"waiting"`

	// Closing is not a fifth bucket. It says how many of the connections
	// counted above are on their way out.
	Closing int `json:"closing"`

	Rows []Row `json:"rows"` // the connections behind the counts
}

// Group turns the flat connection list into one App per program name,
// in alphabetical order.
//
// It groups by name, not PID, because one program can run several processes.
func Group(list []conns.Conn) []App {
	// name -> the App being built. The values are pointers, so changing one
	// changes what's in the map rather than a copy.
	byName := map[string]*App{}

	for _, c := range list {
		a, ok := byName[c.App]
		if !ok { // first connection seen for this program
			a = &App{Name: c.App}
			byName[c.App] = a
		}

		// Remember each PID once.
		if !slices.Contains(a.PIDs, c.PID) {
			a.PIDs = append(a.PIDs, c.PID)
		}

		bucket := BucketFor(c)
		switch bucket {
		case Internet:
			a.Internet++
		case Laptop:
			a.Laptop++
		case Network:
			a.Network++
		case Waiting:
			a.Waiting++
		}
		if isClosing(c.State) {
			a.Closing++
		}

		a.Rows = append(a.Rows, Row{Conn: c, Bucket: bucket})
	}

	// Go deliberately visits a map in a random order, so sort the result.
	// Without this, the cards would jump around on every Refresh.
	// Starting with an empty slice (not nil) means the page gets [] rather
	// than null when there are no connections.
	result := make([]App, 0, len(byName))
	for _, a := range byName {
		slices.Sort(a.PIDs)
		slices.SortFunc(a.Rows, compareRows)
		result = append(result, *a)
	}
	slices.SortFunc(result, func(x, y App) int {
		return cmp.Or(
			// Ignore capitals, so "chrome" doesn't sort after "Spotify".
			cmp.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name)),
			cmp.Compare(x.Name, y.Name),
		)
	})
	return result
}

// compareRows orders the rows inside one app: by PID, then by the two ends.
// cmp.Or returns the first comparison that isn't a tie.
func compareRows(x, y Row) int {
	return cmp.Or(
		cmp.Compare(x.Conn.PID, y.Conn.PID),
		cmp.Compare(x.Conn.RemoteAddr, y.Conn.RemoteAddr),
		cmp.Compare(x.Conn.RemotePort, y.Conn.RemotePort),
		cmp.Compare(x.Conn.LocalAddr, y.Conn.LocalAddr),
		cmp.Compare(x.Conn.LocalPort, y.Conn.LocalPort),
	)
}

// isClosing reports whether a TCP state is one of the stages of hanging up.
func isClosing(state string) bool {
	switch state {
	case "FIN_WAIT_1", "FIN_WAIT_2", "CLOSE_WAIT", "CLOSING", "LAST_ACK", "TIME_WAIT":
		return true
	}
	return false
}
