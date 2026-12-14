package healthipc

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHealthRoundTripLocalSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime", "core.sock")
	server, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("socket permissions = %o", info.Mode().Perm())
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx) }()
	deadline := time.Now().Add(2 * time.Second)
	var response Response
	for {
		response, err = Check(path)
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	if !response.OK || response.State != "ready" || response.NetworkUsed {
		t.Fatalf("unexpected response: %#v", response)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not stop")
	}
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("socket path should be removed, stat error = %v", err)
	}
}

func TestListenRefusesExistingRegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "core.sock")
	if err := os.WriteFile(path, []byte("preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Listen(path); err == nil {
		t.Fatal("expected existing regular file to be rejected")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "preserve" {
		t.Fatalf("existing file changed: %q, %v", data, err)
	}
}
