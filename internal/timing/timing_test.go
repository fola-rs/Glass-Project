package timing

// Run with:  go test ./internal/timing
// These tests start a tiny HTTPS server on your own laptop, so they work offline.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// startServer runs a local HTTPS server that waits `delay` before replying,
// and returns a Target pointing at it.
func startServer(t *testing.T, delay time.Duration) Target {
	t.Helper() // failures are reported at the caller's line, not in here
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		w.Write([]byte(strings.Repeat("glass ", 5000)))
	}))
	t.Cleanup(srv.Close)

	u, _ := url.Parse(srv.URL)
	cfg := srv.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	cfg.ServerName = "example.com" // the test server's certificate is made out to example.com
	return Target{Host: u.Hostname(), Port: u.Port(), Path: "/", TLS: cfg}
}

// A server that waits 80ms before replying: that delay should show up in
// Wait, and every phase should have a sensible value.
func TestMeasureSeesASlowServer(t *testing.T) {
	target := startServer(t, 80*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	b, err := Measure(ctx, target)
	if err != nil {
		t.Fatalf("Measure returned an error: %v", err)
	}

	if b.Connect <= 0 {
		t.Errorf("Connect = %v, want more than zero", b.Connect)
	}
	if b.TLS <= 0 {
		t.Errorf("TLS = %v, want more than zero", b.TLS)
	}
	if b.Wait < 80*time.Millisecond {
		t.Errorf("Wait = %v, but the server sleeps 80ms before it replies", b.Wait)
	}
	if b.Wait > 2*time.Second {
		t.Errorf("Wait = %v, which is far longer than the server's 80ms", b.Wait)
	}
	if b.Download < 0 {
		t.Errorf("Download = %v, want zero or more", b.Download)
	}
}

// A server that takes 3s, but only 200ms allowed: Measure must return an
// error quickly instead of waiting the whole 3s.
func TestMeasureGivesUpWhenTimeRunsOut(t *testing.T) {
	target := startServer(t, 3*time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := Measure(ctx, target)
	if err == nil {
		t.Fatal("Measure succeeded, but the server takes 3s and the time limit was 200ms")
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("Measure took %v to give up; it should stop soon after the 200ms limit", took)
	}
}
