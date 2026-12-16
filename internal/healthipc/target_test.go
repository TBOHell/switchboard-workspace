package healthipc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func startServer(t *testing.T) (*Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "core.sock")
	server, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx) }()
	t.Cleanup(func() { cancel(); <-done; server.Close() })
	return server, path
}

func rawExchange(t *testing.T, path, line string) Response {
	t.Helper()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := fmt.Fprintln(conn, line); err != nil {
		t.Fatal(err)
	}
	var resp Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestAddTargetRoundTrip(t *testing.T) {
	server, path := startServer(t)
	var mu sync.Mutex
	var got [3]string
	server.SetAddTarget(func(p, tg, folder string) (TargetState, error) {
		mu.Lock()
		defer mu.Unlock()
		got = [3]string{p, tg, folder}
		return TargetState{Project: p, Target: tg, Path: folder, State: "ready"}, nil
	})
	st, err := AddTarget(path, "proj", "site", "/srv/site")
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if got != [3]string{"proj", "site", "/srv/site"} {
		t.Fatalf("handler got %v", got)
	}
	if st != (TargetState{Project: "proj", Target: "site", Path: "/srv/site", State: "ready"}) {
		t.Fatalf("AddTarget = %+v", st)
	}
}

func TestAddTargetReportsHandlerError(t *testing.T) {
	server, path := startServer(t)
	server.SetAddTarget(func(string, string, string) (TargetState, error) {
		return TargetState{}, errors.New("folder is a Git project")
	})
	if _, err := AddTarget(path, "p", "t", "/x"); err == nil || !strings.Contains(err.Error(), "folder is a Git project") {
		t.Fatalf("err = %v", err)
	}
}

func TestAddTargetRefusedWithoutHandler(t *testing.T) {
	server, path := startServer(t)
	if _, err := AddTarget(path, "p", "t", "/x"); err == nil || !strings.Contains(err.Error(), "not available") {
		t.Fatalf("err = %v", err)
	}
	server.SetAddTarget(func(string, string, string) (TargetState, error) { return TargetState{}, nil })
	server.SetAddTarget(nil)
	if _, err := AddTarget(path, "p", "t", "/x"); err == nil || !strings.Contains(err.Error(), "not available") {
		t.Fatalf("err after clearing = %v", err)
	}
}

func TestTargetAddRequestValidation(t *testing.T) {
	server, path := startServer(t)
	var calls atomic.Int32
	server.SetAddTarget(func(p, tg, folder string) (TargetState, error) {
		calls.Add(1)
		return TargetState{Project: p, Target: tg, Path: folder, State: "ready"}, nil
	})
	cases := map[string]string{
		"no request id":      `{"version":1,"action":"target.add","idempotency_key":"k","project":"p","target":"t","path":"/x"}`,
		"no idempotency key": `{"version":1,"action":"target.add","request_id":"r","project":"p","target":"t","path":"/x"}`,
		"no project":         `{"version":1,"action":"target.add","request_id":"r","idempotency_key":"k","target":"t","path":"/x"}`,
		"no target":          `{"version":1,"action":"target.add","request_id":"r","idempotency_key":"k","project":"p","path":"/x"}`,
		"no path":            `{"version":1,"action":"target.add","request_id":"r","idempotency_key":"k","project":"p","target":"t"}`,
		"unknown field":      `{"version":1,"action":"target.add","request_id":"r","idempotency_key":"k","project":"p","target":"t","path":"/x","grant":"all"}`,
		"long request id":    `{"version":1,"action":"target.add","request_id":"` + strings.Repeat("r", maxIDBytes+1) + `","idempotency_key":"k","project":"p","target":"t","path":"/x"}`,
		"long key":           `{"version":1,"action":"target.add","request_id":"r","idempotency_key":"` + strings.Repeat("k", maxIDBytes+1) + `","project":"p","target":"t","path":"/x"}`,
	}
	for name, line := range cases {
		if resp := rawExchange(t, path, line); resp.OK || resp.Error == "" || resp.Added != nil {
			t.Errorf("%s: response = %+v", name, resp)
		}
	}
	if n := calls.Load(); n != 0 {
		t.Fatalf("handler ran %d times for invalid requests", n)
	}
	resp := rawExchange(t, path, `{"version":1,"action":"target.add","request_id":"r1","idempotency_key":"k","project":"p","target":"t","path":"/x"}`)
	if !resp.OK || resp.RequestID != "r1" || resp.Added == nil || resp.Added.Path != "/x" || calls.Load() != 1 {
		t.Fatalf("valid request: %+v calls=%d", resp, calls.Load())
	}
}

func TestUnknownActionEchoesRequestID(t *testing.T) {
	_, path := startServer(t)
	resp := rawExchange(t, path, `{"version":1,"action":"target.remove","request_id":"abc"}`)
	if resp.OK || resp.Error != "unsupported action" || resp.RequestID != "abc" {
		t.Fatalf("response = %+v", resp)
	}
}

func TestHealthEchoesRequestID(t *testing.T) {
	_, path := startServer(t)
	resp := rawExchange(t, path, `{"version":1,"action":"health","request_id":"h1"}`)
	if !resp.OK || resp.RequestID != "h1" {
		t.Fatalf("response = %+v", resp)
	}
}

// An older Core answers target.add with "unsupported action"; the client
// turns that into advice to restart Core.
func TestAddTargetAgainstOldCore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		var req Request
		_ = json.NewDecoder(conn).Decode(&req)
		_ = json.NewEncoder(conn).Encode(Response{Version: protocolVersion, Error: "unsupported action"})
	}()
	if _, err := AddTarget(path, "p", "t", "/x"); err == nil || !strings.Contains(err.Error(), "restart it") {
		t.Fatalf("err = %v", err)
	}
}
