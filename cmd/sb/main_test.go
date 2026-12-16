package main

import (
	"bytes"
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
