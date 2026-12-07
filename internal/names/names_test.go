package names

// Run with:  go test ./internal/names
// These tests use fake lookups, so they work offline.

import (
	"errors"
	"sync"
	"testing"
)

// Looks up the same address three times and counts how often the (fake)
// reverse lookup really ran. A working cache means once.
func TestFindRemembersAnswers(t *testing.T) {
	calls := 0 // the fake lookup below adds 1 each time it's used
	f := NewWith(
		func(string) ([]string, error) { calls++; return []string{"server.example.com."}, nil },
		func(string) (string, error) { return "DE", nil },
	)
	want := Place{Name: "server.example.com", Country: "DE"}
	for i := 0; i < 3; i++ {
		if got := f.Find("8.8.8.8"); got != want {
			t.Fatalf("Find(\"8.8.8.8\") = %+v, want %+v", got, want)
		}
	}
	if calls != 1 {
		t.Errorf("the reverse lookup ran %d times for the same address, want 1", calls)
	}
}

// The fake lookups fail the test if they're ever called, because a local
// address should be answered without looking anything up.
func TestFindSkipsLocalAddresses(t *testing.T) {
	f := NewWith(
		func(string) ([]string, error) {
			t.Error("the reverse lookup should not run for a local address")
			return nil, nil
		},
		func(string) (string, error) {
			t.Error("the country lookup should not run for a local address")
			return "", nil
		},
	)
	for _, ip := range []string{"192.168.0.1", "10.1.2.3", "127.0.0.1", "::1"} {
		if got := f.Find(ip); got != (Place{Name: "local network"}) {
			t.Errorf("Find(%q) = %+v, want Name \"local network\" and no country", ip, got)
		}
	}
}

// When the reverse lookup errors, Find should still return the address itself
// as the name, and still use the country it found.
func TestFindFallsBackToTheAddress(t *testing.T) {
	f := NewWith(
		func(string) ([]string, error) { return nil, errors.New("no name for this address") },
		func(string) (string, error) { return "US", nil },
	)
	want := Place{Name: "1.2.3.4", Country: "US"}
	if got := f.Find("1.2.3.4"); got != want {
		t.Errorf("Find(\"1.2.3.4\") = %+v, want %+v", got, want)
	}
}

// Calls Find from 100 goroutines at once. Run with `go test -race` to have
// Go report two goroutines touching the cache at the same time.
func TestFindIsSafeFromManyGoroutines(t *testing.T) {
	f := NewWith(
		func(string) ([]string, error) { return []string{"a.example."}, nil },
		func(string) (string, error) { return "GB", nil },
	)
	// A WaitGroup counts running goroutines, so the test can wait for all of them.
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f.Find("8.8.4.4")
			f.Find("1.1.1.1")
		}()
	}
	wg.Wait()
}
