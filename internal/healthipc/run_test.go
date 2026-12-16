package healthipc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// lockedBuffer lets the client write while the test reads after Run returns.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestRunStreamsOutputAndResult(t *testing.T) {
	server, path := startServer(t)
	big := strings.Repeat("e", 3*maxFrameData+17)
	var got RunRequest
	server.SetRun(func(ctx context.Context, req RunRequest, stdout, stderr io.Writer) (RunResult, error) {
		got = req
		_, _ = io.WriteString(stdout, "hello\n")
		_, _ = io.WriteString(stderr, big)
		return RunResult{RunID: "run-1", SessionID: "s", GrantID: "g", ExitCode: 3, Enforcement: "enforced",
			Reasons: []string{"r"}, Changes: "/c"}, nil
	})
	var stdout, stderr lockedBuffer
	res, err := Run(context.Background(), path, RunRequest{Project: "p", Target: "t", Profile: "standard-scoped-task",
		Command: []string{"sh", "-c", "x"}}, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	want := RunResult{RunID: "run-1", SessionID: "s", GrantID: "g", ExitCode: 3, Enforcement: "enforced",
		Reasons: []string{"r"}, Changes: "/c"}
	if !reflect.DeepEqual(res, want) {
		t.Fatalf("result = %#v", res)
	}
	if stdout.String() != "hello\n" || stderr.String() != big {
		t.Fatalf("output not carried: stdout %q, stderr %d bytes", stdout.String(), len(stderr.String()))
	}
	if got.Key == "" || got.Project != "p" || got.Target != "t" || got.Profile != "standard-scoped-task" ||
		!reflect.DeepEqual(got.Command, []string{"sh", "-c", "x"}) {
		t.Fatalf("request = %#v", got)
	}
}

func TestRunNewKeyEveryCall(t *testing.T) {
	server, path := startServer(t)
	var mu sync.Mutex
	keys := map[string]bool{}
	server.SetRun(func(ctx context.Context, req RunRequest, stdout, stderr io.Writer) (RunResult, error) {
		mu.Lock()
		keys[req.Key] = true
		mu.Unlock()
		return RunResult{RunID: "r"}, nil
	})
	for i := 0; i < 2; i++ {
		if _, err := Run(context.Background(), path, RunRequest{Project: "p", Target: "t", Profile: "x", Command: []string{"true"}}, io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	if len(keys) != 2 {
		t.Fatalf("keys = %v", keys)
	}
}

func TestRunReportsErrorWithResult(t *testing.T) {
	server, path := startServer(t)
	server.SetRun(func(ctx context.Context, req RunRequest, stdout, stderr io.Writer) (RunResult, error) {
		return RunResult{RunID: "run-2", DiskBreach: "too many files"}, errors.New("disk limit reached")
	})
	res, err := Run(context.Background(), path, RunRequest{Project: "p", Target: "t", Profile: "x", Command: []string{"true"}}, io.Discard, io.Discard)
	if err == nil || err.Error() != "disk limit reached" {
		t.Fatalf("err = %v", err)
	}
	if res.RunID != "run-2" || res.DiskBreach != "too many files" {
		t.Fatalf("result = %#v", res)
	}
}

func TestRunRefusedWithoutHandler(t *testing.T) {
	server, path := startServer(t)
	server.SetRunUnavailable("agent sessions are blocked")
	_, err := Run(context.Background(), path, RunRequest{Project: "p", Target: "t", Profile: "x", Command: []string{"true"}}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "agent sessions are blocked") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunStartRequestValidation(t *testing.T) {
	server, path := startServer(t)
	var calls atomic.Int32
	server.SetRun(func(ctx context.Context, req RunRequest, stdout, stderr io.Writer) (RunResult, error) {
		calls.Add(1)
		return RunResult{}, nil
	})
	base := map[string]any{"version": 1, "action": "run.start", "request_id": "r1", "idempotency_key": "k1",
		"project": "p", "target": "t", "profile": "x", "command": []string{"true"}}
	cases := map[string]func(m map[string]any){
		"no request_id":   func(m map[string]any) { delete(m, "request_id") },
		"no key":          func(m map[string]any) { delete(m, "idempotency_key") },
		"long key":        func(m map[string]any) { m["idempotency_key"] = strings.Repeat("k", 129) },
		"path":            func(m map[string]any) { m["path"] = "/x" },
		"no profile":      func(m map[string]any) { delete(m, "profile") },
		"no target":       func(m map[string]any) { delete(m, "target") },
		"no command":      func(m map[string]any) { delete(m, "command") },
		"empty program":   func(m map[string]any) { m["command"] = []string{""} },
		"NUL in argument": func(m map[string]any) { m["command"] = []string{"echo", "a\x00b"} },
		"too many args": func(m map[string]any) {
			args := make([]string, maxCommandArgs+1)
			for i := range args {
				args[i] = "a"
			}
			m["command"] = args
		},
		"unknown field":    func(m map[string]any) { m["env"] = []string{"A=1"} },
		"unknown field 2":  func(m map[string]any) { m["grant_id"] = "g" },
		"wrong version":    func(m map[string]any) { m["version"] = 2 },
		"stdin requested":  func(m map[string]any) { m["stdin"] = true },
		"approval smuggle": func(m map[string]any) { m["approved"] = true },
	}
	for name, edit := range cases {
		m := map[string]any{}
		for k, v := range base {
			m[k] = v
		}
		edit(m)
		line, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		resp := rawExchange(t, path, string(line))
		if resp.OK || resp.Error == "" {
			t.Fatalf("%s: accepted: %#v", name, resp)
		}
	}
	// A second line after the request is refused too.
	line, _ := json.Marshal(base)
	resp := rawExchange(t, path, string(line)+"\n"+`{"version":1}`)
	if resp.OK || !strings.Contains(resp.Error, "one request per connection") {
		t.Fatalf("extra line: %#v", resp)
	}
	if calls.Load() != 0 {
		t.Fatalf("run called %d times for refused requests", calls.Load())
	}
}

func TestTargetAddRefusesRunFields(t *testing.T) {
	server, path := startServer(t)
	server.SetAddTarget(func(project, target, folder string) (TargetState, error) {
		t.Error("target.add with run fields reached the handler")
		return TargetState{}, nil
	})
	for _, extra := range []string{`"profile":"x"`, `"command":["true"]`} {
		resp := rawExchange(t, path, `{"version":1,"action":"target.add","request_id":"r","idempotency_key":"k","project":"p","target":"t","path":"/x",`+extra+`}`)
		if resp.OK || !strings.Contains(resp.Error, "does not take") {
			t.Fatalf("%s: %#v", extra, resp)
		}
	}
}

// Interrupting the client closes the connection; Core cancels the run.
func TestRunClientGoneCancelsRun(t *testing.T) {
	server, path := startServer(t)
	started := make(chan struct{})
	cancelled := make(chan struct{})
	server.SetRun(func(ctx context.Context, req RunRequest, stdout, stderr io.Writer) (RunResult, error) {
		close(started)
		select {
		case <-ctx.Done():
			close(cancelled)
			return RunResult{RunID: "r"}, ctx.Err()
		case <-time.After(10 * time.Second):
			return RunResult{}, errors.New("not cancelled")
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() {
		_, err := Run(ctx, path, RunRequest{Project: "p", Target: "t", Profile: "x", Command: []string{"sleep", "60"}}, io.Discard, io.Discard)
		errc <- err
	}()
	<-started
	cancel()
	if err := <-errc; !errors.Is(err, context.Canceled) {
		t.Fatalf("client err = %v", err)
	}
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("Core did not cancel the run after the client left")
	}
}

// Stopping Core cancels a run and Serve waits for it to finish.
func TestServeWaitsForRuns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "core.sock")
	server, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	started := make(chan struct{})
	var finished atomic.Bool
	server.SetRun(func(ctx context.Context, req RunRequest, stdout, stderr io.Writer) (RunResult, error) {
		close(started)
		<-ctx.Done()
		time.Sleep(50 * time.Millisecond) // recording the run's end
		finished.Store(true)
		return RunResult{RunID: "r"}, ctx.Err()
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx) }()
	clientErr := make(chan error, 1)
	go func() {
		var err error
		for i := 0; i < 100; i++ {
			_, err = Run(context.Background(), path, RunRequest{Project: "p", Target: "t", Profile: "x", Command: []string{"sleep", "60"}}, io.Discard, io.Discard)
			if err == nil || !strings.Contains(err.Error(), "connect") {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		clientErr <- err
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("run did not start")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return")
	}
	if !finished.Load() {
		t.Fatal("Serve returned before the run finished")
	}
	if err := <-clientErr; err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("client err = %v", err)
	}
}

// An older Core refuses the new request fields as an invalid request.
func TestRunAgainstOldCore(t *testing.T) {
	for _, reply := range []string{"invalid request", "unsupported action"} {
		path := filepath.Join(t.TempDir(), "old.sock")
		ln, err := net.Listen("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			defer conn.Close()
			var req map[string]any
			_ = json.NewDecoder(conn).Decode(&req)
			_ = json.NewEncoder(conn).Encode(Response{Version: protocolVersion, Error: reply})
		}()
		_, err = Run(context.Background(), path, RunRequest{Project: "p", Target: "t", Profile: "x", Command: []string{"true"}}, io.Discard, io.Discard)
		ln.Close()
		if !errors.Is(err, ErrOldCore) {
			t.Fatalf("%s: err = %v", reply, err)
		}
	}
}

// A Core that drops the connection mid-run is reported, not taken as success.
func TestRunConnectionEndedEarly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "drop.sock")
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
		var req Request
		_ = json.NewDecoder(conn).Decode(&req)
		_ = json.NewEncoder(conn).Encode(RunFrame{Version: protocolVersion, RequestID: req.RequestID, Stream: StreamStdout, Data: []byte("x")})
		conn.Close()
	}()
	_, err = Run(context.Background(), path, RunRequest{Project: "p", Target: "t", Profile: "x", Command: []string{"true"}}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "ended before") {
		t.Fatalf("err = %v", err)
	}
}
