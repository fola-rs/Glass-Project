package apps

// Run with:  go test -v ./internal/apps

import (
	"slices"
	"testing"

	"glass/internal/conns"
)

// conn makes a made-up connection, to keep the tests below short.
func conn(app string, pid int32, remote, state string) conns.Conn {
	return conns.Conn{
		App: app, PID: pid,
		LocalAddr: "192.168.0.100", RemoteAddr: remote, State: state,
	}
}

func TestGroupCountsEachBucket(t *testing.T) {
	got := Group([]conns.Conn{
		conn("chrome.exe", 20, "142.250.1.1", "ESTABLISHED"),
		conn("chrome.exe", 10, "66.102.1.188", "TIME_WAIT"),
		conn("chrome.exe", 20, "127.0.0.1", "ESTABLISHED"),
		conn("chrome.exe", 20, "192.168.0.1", "CLOSE_WAIT"),
		conn("chrome.exe", 10, "0.0.0.0", "LISTEN"),
	})

	if len(got) != 1 {
		t.Fatalf("got %d apps, want 1", len(got))
	}
	a := got[0]
	if a.Internet != 2 || a.Laptop != 1 || a.Network != 1 || a.Waiting != 1 {
		t.Errorf("internet=%d laptop=%d network=%d waiting=%d, want 2 1 1 1",
			a.Internet, a.Laptop, a.Network, a.Waiting)
	}
	if a.Closing != 2 {
		t.Errorf("Closing = %d, want 2 (one TIME_WAIT, one CLOSE_WAIT)", a.Closing)
	}
	// Two processes, each listed once, smallest first.
	if want := []int32{10, 20}; !slices.Equal(a.PIDs, want) {
		t.Errorf("PIDs = %v, want %v", a.PIDs, want)
	}
	if len(a.Rows) != 5 {
		t.Errorf("got %d rows, want all 5 connections", len(a.Rows))
	}
	// Each row's label must agree with BucketFor.
	for _, r := range a.Rows {
		if r.Bucket != BucketFor(r.Conn) {
			t.Errorf("row to %s has bucket %q, want %q", r.Conn.RemoteAddr, r.Bucket, BucketFor(r.Conn))
		}
	}
}

func TestGroupMakesOneSortedEntryPerApp(t *testing.T) {
	list := []conns.Conn{
		conn("Spotify.exe", 3, "142.250.1.1", "ESTABLISHED"),
		conn("unknown", 0, "192.168.0.1", "TIME_WAIT"),
		conn("chrome.exe", 1, "142.250.1.1", "ESTABLISHED"),
		conn("Spotify.exe", 3, "127.0.0.1", "ESTABLISHED"),
	}
	want := []string{"chrome.exe", "Spotify.exe", "unknown"}

	// Run it several times: map order is random, the answer mustn't be.
	for range 20 {
		var names []string
		for _, a := range Group(list) {
			names = append(names, a.Name)
		}
		if !slices.Equal(names, want) {
			t.Fatalf("apps = %v, want %v", names, want)
		}
	}
}

func TestGroupWithNothing(t *testing.T) {
	got := Group(nil)
	if got == nil || len(got) != 0 {
		t.Errorf("Group(nil) = %#v, want an empty slice that isn't nil", got)
	}
}
