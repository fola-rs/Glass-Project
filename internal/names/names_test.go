package names

// Run with:  go test ./internal/names
// These tests use fake lookups, so they work offline.

import (
	"errors"
	"sync"
	"testing"
)

func TestFindRemembersAnswers(t *testing.T) {
	calls := 0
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

func TestFindIsSafeFromManyGoroutines(t *testing.T) {
	f := NewWith(
		func(string) ([]string, error) { return []string{"a.example."}, nil },
		func(string) (string, error) { return "GB", nil },
	)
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
