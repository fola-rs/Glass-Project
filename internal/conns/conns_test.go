package conns

// Run with:  go test ./internal/conns
// It fails until you write List. When it passes, feature 2's Go side is done.

import (
	"net"
	"os"
	"testing"
)

// The test opens its own listening socket first, so there is always one
// connection whose port and owner it knows for certain.
func TestListFindsOurOwnSocket(t *testing.T) {
	// Port 0 means "pick any free port"; the line after reads which one it chose.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := uint32(ln.Addr().(*net.TCPAddr).Port)

	list, err := List()
	if err != nil {
		t.Fatalf("List returned an error: %v", err)
	}

	// Look for our socket in the list, and check its details are right.
	for _, c := range list {
		if c.LocalPort != port {
			continue
		}
		if c.PID != int32(os.Getpid()) {
			t.Errorf("port %d: PID = %d, want this test's own PID %d", port, c.PID, os.Getpid())
		}
		if c.App == "" {
			t.Errorf("port %d: App is empty; use \"unknown\" when the name can't be found", port)
		}
		if c.State != "LISTEN" {
			t.Errorf("port %d: State = %q, want \"LISTEN\"", port, c.State)
		}
		return // found it: the test passes
	}
	// The loop ended without finding our port.
	t.Fatalf("List returned %d connections, but none on port %d, where this test is listening", len(list), port)
}
