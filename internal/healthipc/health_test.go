package healthipc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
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
	if response.Sessions != "" || response.Targets != nil {
		t.Fatalf("no status function set, yet status sent: %#v", response)
	}
	// Status set while serving reaches the next reply.
	server.SetStatus(func() Status {
		return Status{Sessions: "blocked", SessionsReason: "sandbox: canary failed",
			Targets: []TargetState{{Project: "p", Target: "t", Path: "/srv/t", State: "unavailable", Reason: "gone"}}}
	})
	response, err = Check(path)
	if err != nil {
		t.Fatal(err)
	}
	if response.Sessions != "blocked" || response.SessionsReason != "sandbox: canary failed" ||
		len(response.Targets) != 1 || response.Targets[0] != (TargetState{Project: "p", Target: "t", Path: "/srv/t", State: "unavailable", Reason: "gone"}) {
		t.Fatalf("status not carried: %#v", response)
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

func TestRemoveStaleSocketOnlyWhenNoListenerExists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "core.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	listener.SetUnlinkOnClose(false)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if err := RemoveStaleSocket(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("stale socket remains: %v", err)
	}

	activePath := filepath.Join(t.TempDir(), "active.sock")
	active, err := net.ListenUnix("unix", &net.UnixAddr{Name: activePath, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer active.Close()
	active.SetUnlinkOnClose(false)
	if err := RemoveStaleSocket(activePath); err == nil {
		t.Fatal("expected active socket refusal")
	}
	if _, err := os.Lstat(activePath); err != nil {
		t.Fatalf("active socket was removed: %v", err)
	}
}

func TestHealthIPCRejectsUnsupportedAndOversizedRequests(t *testing.T) {
	path := filepath.Join(t.TempDir(), "core.sock")
	server, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx) }()
	defer func() { cancel(); <-done }()

	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintln(conn, `{"version":99,"action":"health"}`); err != nil {
		t.Fatal(err)
	}
	var response Response
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if response.OK || response.Error != "unsupported protocol version" {
		t.Fatalf("unsupported protocol response = %#v", response)
	}

	conn, err = net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := conn.Write(bytes.Repeat([]byte("x"), maxRequestBytes+32)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Read(make([]byte, 1)); err == nil {
		t.Fatal("oversized request connection was not closed")
	}
	conn.Close()

	if _, err := Check(path); err != nil {
		t.Fatalf("valid health request failed after rejected input: %v", err)
	}
}
