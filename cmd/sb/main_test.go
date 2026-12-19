package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/core"
	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
)

func TestStatusDoesNotCreateHome(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"status"}, &stdout, &stderr); code == 0 {
		t.Fatalf("status succeeded without a home: %q", stdout.String())
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatalf("status created the home (err=%v)", err)
	}
}

func TestStatusDoesNotChangeExistingHome(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"status"}, &stdout, &stderr); code == 0 {
		t.Fatal("status succeeded with no Core running")
	}
	if !strings.Contains(stderr.String(), "Core unavailable") {
		t.Fatalf("unexpected error: %q", stderr.String())
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("status created %d entries, first %q", len(entries), entries[0].Name())
	}
}

func TestStatusDoesNotChangePermissions(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	if err := os.Mkdir(root, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"status"}, &stdout, &stderr); code == 0 {
		t.Fatal("status accepted a home that is not private")
	}
	info, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o750 {
		t.Fatalf("status changed permissions to %o", info.Mode().Perm())
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("status created %d entries", len(entries))
	}
}

func TestCheckInitialisesHome(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check"}, &stdout, &stderr); code != 0 {
		t.Fatalf("check failed: %q", stderr.String())
	}
	if info, err := os.Stat(filepath.Join(root, "runtime")); err != nil || !info.IsDir() {
		t.Fatalf("check did not create runtime directory (err=%v)", err)
	}
}

func TestUnknownCommandDoesNotCreateHome(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"bogus"}, &stdout, &stderr); code != 2 {
		t.Fatalf("unknown command exit code %d", code)
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatalf("unknown command created the home (err=%v)", err)
	}
}

func TestPrintStatus(t *testing.T) {
	cases := []struct {
		name string
		resp healthipc.Response
		want []string
	}{
		{"older Core", healthipc.Response{State: "ready"},
			[]string{"Core: ready\n", "Network used: false\n", "Agent sessions: unknown (Core did not report them)\n"}},
		{"ready", healthipc.Response{State: "ready", Sessions: "ready", Targets: []healthipc.TargetState{
			{Project: "p", Target: "a", Path: "/srv/a", State: "ready"},
			{Project: "p", Target: "b", Path: "/srv/b", State: "unavailable", Reason: "folder is a Git project"},
		}}, []string{"Agent sessions: ready\n", "Targets: 1 ready, 1 unavailable\n",
			"  p/a: ready (/srv/a)\n", "  p/b: unavailable: folder is a Git project (/srv/b)\n"}},
		{"blocked", healthipc.Response{State: "ready", Sessions: "blocked", SessionsReason: "target registry: unreadable"},
			[]string{"Agent sessions: blocked: target registry: unreadable\n", "Targets: 0 ready, 0 unavailable\n"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			printStatus(&out, tc.resp)
			for _, w := range tc.want {
				if !strings.Contains(out.String(), w) {
					t.Fatalf("output %q lacks %q", out.String(), w)
				}
			}
			if tc.resp.Sessions == "" && strings.Contains(out.String(), "Targets:") {
				t.Fatalf("an older Core's targets are unknown, not zero: %q", out.String())
			}
		})
	}
}

func TestCoreStatusReportsTargets(t *testing.T) {
	if st := coreStatus("blocked", "why", nil); st.Sessions != "blocked" || st.SessionsReason != "why" || st.Targets != nil {
		t.Fatalf("coreStatus without a registry = %+v", st)
	}
	targets, err := core.NewTargets(func(...string) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err := targets.Register("p", "t", dir); err != nil {
		t.Fatal(err)
	}
	st := coreStatus("ready", "", targets)
	if len(st.Targets) != 1 || st.Targets[0] != (healthipc.TargetState{Project: "p", Target: "t", Path: dir, State: "ready"}) {
		t.Fatalf("coreStatus = %+v", st)
	}
}

func TestTargetUsage(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")
	t.Setenv("SWITCHBOARD_HOME", root)
	for _, args := range [][]string{{"target"}, {"target", "add", "p", "t"}, {"target", "list", "x"}, {"target", "remove", "p", "t"}, {"status", "x"}} {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != 2 || !strings.Contains(errb.String(), "target add <project> <target> <folder>") {
			t.Errorf("run(%q) = %d, stderr %q", args, code, errb.String())
		}
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("usage errors created the home: %v", err)
	}
}

func TestTargetCommandWithoutHomeDoesNotCreateIt(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")
	t.Setenv("SWITCHBOARD_HOME", root)
	var out, errb bytes.Buffer
	if code := run([]string{"target", "list"}, &out, &errb); code == 0 {
		t.Fatalf("target list without a home succeeded: %q", out.String())
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("target list created the home: %v", err)
	}
}

func TestAddTargetFunc(t *testing.T) {
	if _, err := addTargetFunc(nil, "store unreadable")("p", "t", "/x"); err == nil || !strings.Contains(err.Error(), "store unreadable") {
		t.Fatalf("no registry: err = %v", err)
	}
	targets, err := core.NewTargets(func(...string) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	add := addTargetFunc(targets, "")
	st, err := add("p", "t", dir)
	if err != nil {
		t.Fatal(err)
	}
	if st != (healthipc.TargetState{Project: "p", Target: "t", Path: dir, State: "ready"}) {
		t.Fatalf("added = %+v", st)
	}
	if _, err := add("p", "t", t.TempDir()); err == nil {
		t.Fatal("a second folder under the same target name was accepted")
	}
}

// TestTargetCommandsThroughCore runs `sb target add` and `sb target list`
// against a real health server wired the way serve wires it.
func TestTargetCommandsThroughCore(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "core.sock")
	server, err := healthipc.Listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	targets, err := core.NewTargets(func(...string) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	server.SetStatus(func() healthipc.Status { return coreStatus("ready", "", targets) })
	server.SetAddTarget(addTargetFunc(targets, ""))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx) }()
	defer func() { cancel(); <-done; server.Close() }()

	dir := t.TempDir()
	var out, errb bytes.Buffer
	if code := targetCommand(sock, []string{"add", "p", "site", dir}, &out, &errb); code != 0 {
		t.Fatalf("add = %d, stderr %q", code, errb.String())
	}
	if want := "Target p/site registered: ready (" + dir + ")\n"; out.String() != want {
		t.Fatalf("add output %q, want %q", out.String(), want)
	}
	out.Reset()
	if code := targetCommand(sock, []string{"list"}, &out, &errb); code != 0 {
		t.Fatalf("list = %d, stderr %q", code, errb.String())
	}
	if !strings.Contains(out.String(), "1 ready, 0 unavailable") || !strings.Contains(out.String(), dir) {
		t.Fatalf("list output %q", out.String())
	}
	errb.Reset()
	if code := targetCommand(sock, []string{"add", "p", "site", t.TempDir()}, &out, &errb); code != 1 ||
		!strings.Contains(errb.String(), "target p/site not registered") {
		t.Fatalf("conflicting add = %d, stderr %q", code, errb.String())
	}
}

func TestCheckProjectManifest(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")
	t.Setenv("SWITCHBOARD_HOME", root)
	dir := filepath.Join(root, "projects", "fixture-project")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../tests/fixtures/schemas/valid/project-manifest-assets.json")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "project.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	var out, errout bytes.Buffer
	if run([]string{"check"}, &out, &errout) != 0 || !strings.Contains(out.String(), "Project manifests validated: 1") {
		t.Fatal(out.String(), errout.String())
	}
	bad := bytes.Replace(raw, []byte("deny"), []byte("private-invalid-value"), 1)
	if err := os.WriteFile(path, bad, 0600); err != nil {
		t.Fatal(err)
	}
	if run([]string{"check"}, &out, &errout) == 0 || strings.Contains(errout.String(), "private-invalid-value") {
		t.Fatal(errout.String())
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, bad) {
		t.Fatal("invalid declaration modified")
	}
}
