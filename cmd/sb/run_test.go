package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/core"
	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
)

func TestParseRunArgs(t *testing.T) {
	req, err := parseRunArgs([]string{"p", "t", "--profile", "standard", "--", "sh", "-c", "echo --profile"})
	if err != nil {
		t.Fatal(err)
	}
	want := healthipc.RunRequest{Project: "p", Target: "t", Profile: "standard", Command: []string{"sh", "-c", "echo --profile"}}
	if !reflect.DeepEqual(req, want) {
		t.Fatalf("parsed %+v, want %+v", req, want)
	}
	for _, args := range [][]string{
		nil,
		{"p", "t"},
		{"p", "t", "--profile", "s", "--"},
		{"p", "t", "--profile", "s", "sh"},
		{"p", "t", "-p", "s", "--", "sh"},
		{"p", "--profile", "s", "--", "sh"},
		{"", "t", "--profile", "s", "--", "sh"},
		{"p", "", "--profile", "s", "--", "sh"},
		{"p", "t", "--profile", "", "--", "sh"},
		{"p", "t", "--profile", "s", "--", ""},
	} {
		if _, err := parseRunArgs(args); err == nil {
			t.Errorf("parseRunArgs(%q) accepted", args)
		}
	}
}

func TestRunUsageDoesNotCreateHome(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")
	t.Setenv("SWITCHBOARD_HOME", root)
	for _, args := range [][]string{{"run"}, {"run", "p", "t", "--", "sh"}, {"run", "p", "t", "--profile", "s", "--"}} {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != 2 || !strings.Contains(errb.String(), "sb run <project> <target> --profile <name>") {
			t.Errorf("run(%q) = %d, stderr %q", args, code, errb.String())
		}
	}
	var out, errb bytes.Buffer
	if code := run([]string{"run", "p", "t", "--profile", "s", "--", "true"}, &out, &errb); code == 0 {
		t.Fatalf("sb run without a home succeeded: %q", out.String())
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("sb run created the home: %v", err)
	}
}

// startRunServer starts a health server with run.start answered by f.
func startRunServer(t *testing.T, setup func(*healthipc.Server)) string {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "core.sock")
	server, err := healthipc.Listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	setup(server)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx) }()
	t.Cleanup(func() { cancel(); <-done; server.Close() })
	return sock
}

func TestRunCommandThroughCore(t *testing.T) {
	var got healthipc.RunRequest
	result := healthipc.RunResult{RunID: "run-1", SessionID: "s", GrantID: "g", Started: true, Enforcement: "enforced", Changes: "/home/x/staging/runs/run-1"}
	runErr := error(nil)
	sock := startRunServer(t, func(s *healthipc.Server) {
		s.SetRun(func(_ context.Context, req healthipc.RunRequest, stdout, stderr io.Writer) (healthipc.RunResult, error) {
			got = req
			io.WriteString(stdout, "hi\n")
			io.WriteString(stderr, "warn\n")
			return result, runErr
		})
	})
	req := healthipc.RunRequest{Project: "p", Target: "t", Profile: "standard", Command: []string{"sh", "-c", "exit 3"}}

	result.ExitCode = 3
	var out, errb bytes.Buffer
	if code := runCommand(context.Background(), sock, req, &out, &errb); code != 3 {
		t.Fatalf("exit = %d, want 3; stderr %q", code, errb.String())
	}
	if got.Project != "p" || got.Target != "t" || got.Profile != "standard" || !reflect.DeepEqual(got.Command, req.Command) || got.Key == "" {
		t.Fatalf("Core got %+v", got)
	}
	if out.String() != "hi\n" {
		t.Fatalf("stdout %q", out.String())
	}
	for _, want := range []string{"warn\n", "switchboard: run run-1: exit code 3", "switchboard: sandbox: enforced",
		"changes kept for review in /home/x/staging/runs/run-1 (not applied)"} {
		if !strings.Contains(errb.String(), want) {
			t.Errorf("stderr %q lacks %q", errb.String(), want)
		}
	}

	result.ExitCode, result.Signal = -1, 9
	errb.Reset()
	if code := runCommand(context.Background(), sock, req, io.Discard, &errb); code != 137 || !strings.Contains(errb.String(), "ended by signal 9") {
		t.Fatalf("signal: exit = %d, stderr %q", code, errb.String())
	}

	result.Signal, result.ExitCode = 0, 0
	result.Enforcement, result.Reasons, result.DiskBreach = "degraded", []string{"no egress filter"}, "work folder over 1 GiB"
	runErr = errors.New("disk watcher ended the session")
	errb.Reset()
	if code := runCommand(context.Background(), sock, req, io.Discard, &errb); code != 1 {
		t.Fatalf("failed run: exit = %d, stderr %q", code, errb.String())
	}
	for _, want := range []string{"switchboard: run run-1:", "sandbox: degraded (no egress filter)",
		"disk limit reached: work folder over 1 GiB", "disk watcher ended the session", "changes kept for review"} {
		if !strings.Contains(errb.String(), want) {
			t.Errorf("stderr %q lacks %q", errb.String(), want)
		}
	}

	// A recorded run whose sandbox never started does not report an exit code.
	result = healthipc.RunResult{RunID: "run-2", Enforcement: "not-enforced", Reasons: []string{"sandbox did not start"}}
	runErr = errors.New("bwrap failed")
	errb.Reset()
	if code := runCommand(context.Background(), sock, req, io.Discard, &errb); code != 1 ||
		!strings.Contains(errb.String(), "run run-2: the command did not start") || strings.Contains(errb.String(), "exit code") {
		t.Fatalf("not started: exit = %d, stderr %q", code, errb.String())
	}

	// A run refused before it started has no run ID and no summary.
	result = healthipc.RunResult{}
	runErr = errors.New("unknown target p/t")
	errb.Reset()
	if code := runCommand(context.Background(), sock, req, io.Discard, &errb); code != 1 ||
		strings.Contains(errb.String(), "switchboard: sandbox") || !strings.Contains(errb.String(), "unknown target p/t") {
		t.Fatalf("refused run: exit = %d, stderr %q", code, errb.String())
	}
}

func TestRunCommandInterrupted(t *testing.T) {
	started := make(chan struct{})
	sock := startRunServer(t, func(s *healthipc.Server) {
		s.SetRun(func(ctx context.Context, _ healthipc.RunRequest, _, _ io.Writer) (healthipc.RunResult, error) {
			close(started)
			<-ctx.Done()
			return healthipc.RunResult{RunID: "run-1"}, ctx.Err()
		})
	})
	ctx, cancel := context.WithCancel(context.Background())
	go func() { <-started; cancel() }()
	var errb bytes.Buffer
	req := healthipc.RunRequest{Project: "p", Target: "t", Profile: "s", Command: []string{"sleep", "60"}}
	if code := runCommand(ctx, sock, req, io.Discard, &errb); code != 130 || !strings.Contains(errb.String(), "interrupted") {
		t.Fatalf("exit = %d, stderr %q", code, errb.String())
	}
}

func TestSetOwnerRunsRefusesWhenBlocked(t *testing.T) {
	targets, err := core.NewTargets(func(...string) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	blocked := core.Sessions{Err: errors.New("canary failed")}
	for name, tc := range map[string]struct {
		targets *core.Targets
		runs    core.RunStore
	}{
		"blocked sessions": {targets, nil},
		"no registry":      {nil, nil},
	} {
		sock := startRunServer(t, func(s *healthipc.Server) { setOwnerRuns(s, blocked, tc.targets, tc.runs, "canary failed") })
		var errb bytes.Buffer
		req := healthipc.RunRequest{Project: "p", Target: "t", Profile: "s", Command: []string{"true"}}
		if code := runCommand(context.Background(), sock, req, io.Discard, &errb); code != 1 ||
			!strings.Contains(errb.String(), "agent sessions are blocked: canary failed") {
			t.Errorf("%s: exit = %d, stderr %q", name, code, errb.String())
		}
	}
}
