//go:build linux && amd64

package sandbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestProfileTableMatchesApprovedValues(t *testing.T) {
	want := map[Profile]ProfileSettings{
		ProfileReadOnly: {Limits: Limits{1 << 30, 64, 100, 15 * time.Minute}},
		ProfileStandard: {WorkWritable: true, Limits: Limits{2 << 30, 256, 200, 60 * time.Minute}},
		ProfileResearch: {Network: true, Limits: Limits{2 << 30, 256, 200, 60 * time.Minute}},
		ProfileHighRisk: {WorkWritable: true, Throwaway: true, Limits: Limits{1 << 30, 128, 100, 30 * time.Minute}},
	}
	if len(profileTable) != len(want) {
		t.Fatalf("profile table has %d entries, want %d", len(profileTable), len(want))
	}
	for p, w := range want {
		got, err := Settings(p)
		if err != nil {
			t.Fatal(err)
		}
		if got != w {
			t.Errorf("%s = %+v, want %+v", p, got, w)
		}
		if err := got.Limits.validate(); err != nil {
			t.Errorf("%s limits: %v", p, err)
		}
	}
	if _, err := Settings("workshop"); err == nil {
		t.Error("unknown profile accepted")
	}
}

func TestArgsNetworkFlagFollowsUnshareAll(t *testing.T) {
	if fixedArgs[0] != "--unshare-all" {
		t.Fatalf("fixedArgs[0] = %s; --share-net must follow --unshare-all", fixedArgs[0])
	}
	s := baseSpec()
	off, err := Args(s)
	if err != nil {
		t.Fatal(err)
	}
	s.Network = true
	on, err := Args(s)
	if err != nil {
		t.Fatal(err)
	}
	want := append([]string{"--unshare-all", "--share-net"}, off[1:]...)
	if !reflect.DeepEqual(on, want) {
		t.Fatalf("network args\n got: %q\nwant: %q", on, want)
	}
	if slices.Contains(off, "--share-net") {
		t.Error("--share-net without Network")
	}
}

func TestLabelRules(t *testing.T) {
	ready := &Readiness{ok: true}
	closed := ProfileSettings{}
	netOn := ProfileSettings{Network: true}
	scopeErr := errors.New("systemctl failed")
	cases := []struct {
		name    string
		ready   *Readiness
		s       ProfileSettings
		started bool
		err     error
		want    Label
	}{
		{"enforced", ready, closed, true, nil, Label{Level: Enforced}},
		{"not_started", ready, closed, false, nil, Label{NotEnforced, []string{ReasonNotStarted}}},
		{"not_started_wins", nil, netOn, false, scopeErr, Label{NotEnforced, []string{ReasonNotStarted}}},
		{"no_readiness", nil, closed, true, nil, Label{PartlyEnforced, []string{ReasonNotReady}}},
		{"zero_readiness", &Readiness{}, closed, true, nil, Label{PartlyEnforced, []string{ReasonNotReady}}},
		{"network", ready, netOn, true, nil, Label{PartlyEnforced, []string{ReasonNetwork}}},
		{"scope_unreadable", ready, closed, true, scopeErr, Label{PartlyEnforced, []string{ReasonScopeUnreadable}}},
		{"all_missing", nil, netOn, true, scopeErr, Label{PartlyEnforced, []string{ReasonNotReady, ReasonScopeUnreadable, ReasonNetwork}}},
	}
	for _, c := range cases {
		if got := label(c.ready, c.s, c.started, c.err); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
	if f := FlatpakLabel(); f.Level != PartlyEnforced {
		t.Errorf("Flatpak label %+v", f)
	}
}

func TestRunProfileRefusesBeforeStarting(t *testing.T) {
	root := t.TempDir()
	work := filepath.Join(root, "work")
	outside := t.TempDir()
	for _, d := range []string{work, filepath.Join(root, "scratch")} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	host := Host{Home: "/home/user", RuntimeDir: "/run/user/1000"}
	l := &Launcher{Tools: DefaultTools, Filter: &Filter{}, WritableRoots: []string{root}, host: host}
	ready := &Readiness{ok: true, launcher: l, filter: l.Filter, tools: l.Tools, host: l.host, roots: slices.Clone(l.WritableRoots)}
	good := ProfileLaunch{
		Profile: ProfileReadOnly,
		Work:    work,
		Command: []string{"/usr/bin/true"},
	}
	other := &Launcher{Tools: DefaultTools, Filter: l.Filter, WritableRoots: l.WritableRoots, host: host}
	changed := *l
	homeIsWork := *l
	homeIsWork.host.Home = work
	rootsChanged := *l
	rootsChanged.WritableRoots = []string{outside}
	hostChanged := *l
	hostChanged.host.RuntimeDir = "/run/user/1001"
	cases := []struct {
		name  string
		l     *Launcher
		ready *Readiness
		edit  func(*ProfileLaunch)
		want  string
	}{
		{"nil_readiness", l, nil, nil, "startup checks"},
		{"forged_readiness", l, &Readiness{}, nil, "startup checks"},
		{"other_launcher", other, ready, nil, "different launcher"},
		{"filter_swapped", &changed, &Readiness{ok: true, launcher: &changed, filter: &Filter{}, tools: l.Tools}, nil, "different launcher"},
		{"unknown_profile", l, ready, func(p *ProfileLaunch) { p.Profile = "workshop" }, "unknown sandbox profile"},
		{"roots_changed", &rootsChanged, &Readiness{ok: true, launcher: &rootsChanged, filter: l.Filter, tools: l.Tools, host: l.host, roots: ready.roots}, nil, "different launcher"},
		{"host_changed", &hostChanged, &Readiness{ok: true, launcher: &hostChanged, filter: l.Filter, tools: l.Tools, host: l.host, roots: ready.roots}, nil, "different launcher"},
		{"work_is_home", &homeIsWork, &Readiness{ok: true, launcher: &homeIsWork, filter: l.Filter, tools: l.Tools, host: homeIsWork.host, roots: ready.roots}, nil, "home directory"},
		{"work_relative", l, ready, func(p *ProfileLaunch) { p.Work = "proj" }, "clean absolute"},
		{"work_missing", l, ready, func(p *ProfileLaunch) { p.Work = filepath.Join(work, "gone") }, "no such file"},
		{"highrisk_no_scratch", l, ready, func(p *ProfileLaunch) { p.Profile = ProfileHighRisk }, "scratch root"},
		{"highrisk_scratch_inside_work", l, ready, func(p *ProfileLaunch) {
			p.Profile, p.ScratchRoot = ProfileHighRisk, work
		}, "overlap"},
		{"highrisk_scratch_outside_roots", l, ready, func(p *ProfileLaunch) {
			p.Profile, p.ScratchRoot = ProfileHighRisk, outside
		}, "not inside a writable root"},
		{"standard_work_outside_roots", l, ready, func(p *ProfileLaunch) {
			p.Profile, p.Work = ProfileStandard, outside
		}, "not inside a writable root"},
	}
	for _, c := range cases {
		pl := good
		if c.edit != nil {
			c.edit(&pl)
		}
		pr, err := c.l.RunProfile(context.Background(), c.ready, pl)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
		if pr.Copy != "" {
			t.Errorf("%s: a refused launch made a copy at %s", c.name, pr.Copy)
		}
		if pr.Label.Level != NotEnforced || pr.Cleanup == nil {
			t.Errorf("%s: label %+v cleanup set %v", c.name, pr.Label, pr.Cleanup != nil)
		}
	}
}

func TestStartupNeedsAudit(t *testing.T) {
	l := &Launcher{Tools: DefaultTools, Filter: &Filter{}}
	if _, err := l.Startup(context.Background(), nil); err == nil {
		t.Fatal("Startup ran without an audit callback")
	}
}

func TestStartupStopsWhenRecoveryFails(t *testing.T) {
	l := &Launcher{Tools: Tools{SystemdRun: "/bin/false", Systemctl: "/bin/false", Prlimit: "/bin/false", Env: "/bin/false", Bwrap: "/bin/false"}, Filter: &Filter{}}
	r, err := l.Startup(context.Background(), func(Recovered) {})
	if err == nil || r != nil || !strings.Contains(err.Error(), "restart recovery") {
		t.Fatalf("Startup = %v, %v; want recovery error and no readiness", r, err)
	}
}

func writeFile(t *testing.T, p string, data string, perm os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, perm); err != nil {
		t.Fatal(err)
	}
}

func TestThrowawayCopyCopiesTreeWithPermissionBitsOnly(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(src, "a.txt"), "alpha", 0o644)
	writeFile(t, filepath.Join(src, "bin", "run"), "#!/bin/sh\n", 0o4755) // setuid must be dropped
	writeFile(t, filepath.Join(src, "deep", "er", "c"), "c", 0o600)
	if err := os.Chmod(filepath.Join(src, "deep"), 0o1755); err != nil { // sticky must be dropped
		t.Fatal(err)
	}
	dst, cleanup, err := throwawayCopy(src, root, 1<<20, 10)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(dst) != root || !strings.HasPrefix(filepath.Base(dst), "sb-highrisk-") {
		t.Errorf("copy at %s, want a new folder in the scratch root", dst)
	}
	for rel, want := range map[string]os.FileMode{"a.txt": 0o644, "bin/run": 0o755, "deep/er/c": 0o600, "deep": os.ModeDir | 0o755} {
		info, err := os.Lstat(filepath.Join(dst, rel))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode() != want {
			t.Errorf("%s mode %v, want %v", rel, info.Mode(), want)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a.txt")); string(b) != "alpha" {
		t.Errorf("content %q", b)
	}
	// The original is untouched by writes to the copy.
	writeFile(t, filepath.Join(dst, "a.txt"), "changed", 0o644)
	if b, _ := os.ReadFile(filepath.Join(src, "a.txt")); string(b) != "alpha" {
		t.Errorf("original changed to %q", b)
	}
	// Cleanup works even after the copy lost owner permissions.
	os.Chmod(filepath.Join(dst, "deep", "er"), 0)
	os.Chmod(filepath.Join(dst, "deep"), 0)
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		t.Errorf("copy still present: %v", err)
	}
}

func TestThrowawayCopyRefusesAndLeavesNothing(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, src string)
		bytes int64
		files int
		want  string
	}{
		{"symlink", func(t *testing.T, src string) {
			writeFile(t, filepath.Join(src, "ok"), "x", 0o644)
			if err := os.MkdirAll(filepath.Join(src, "sub"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("/etc/passwd", filepath.Join(src, "sub", "link")); err != nil {
				t.Fatal(err)
			}
		}, 1 << 20, 10, "not a regular file"},
		{"fifo", func(t *testing.T, src string) {
			if err := syscall.Mkfifo(filepath.Join(src, "pipe"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, 1 << 20, 10, "not a regular file"},
		{"too_many_files", func(t *testing.T, src string) {
			for _, n := range []string{"a", "b", "c"} {
				writeFile(t, filepath.Join(src, n), "x", 0o644)
			}
		}, 1 << 20, 2, "more than 2 files"},
		{"too_many_bytes", func(t *testing.T, src string) {
			writeFile(t, filepath.Join(src, "a"), "12345", 0o644)
			writeFile(t, filepath.Join(src, "b"), "12345", 0o644)
		}, 8, 10, "more than 8 bytes"},
		{"unreadable", func(t *testing.T, src string) {
			writeFile(t, filepath.Join(src, "secret"), "x", 0)
		}, 1 << 20, 10, "permission denied"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src, root := t.TempDir(), t.TempDir()
			c.setup(t, src)
			_, _, err := throwawayCopy(src, root, c.bytes, c.files)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
			if left, _ := os.ReadDir(root); len(left) != 0 {
				t.Errorf("refused copy left %d entries in the scratch root", len(left))
			}
		})
	}
}

func TestThrowawayCopyRefusesBadScratchRoot(t *testing.T) {
	src := t.TempDir()
	for name, root := range map[string]string{
		"relative":    "scratch",
		"missing":     filepath.Join(src, "..", "no-such-dir-sb"),
		"inside_work": filepath.Join(src, "sub"),
		"is_work":     src,
		"holds_work":  filepath.Dir(src),
	} {
		os.MkdirAll(filepath.Join(src, "sub"), 0o755)
		if _, _, err := throwawayCopy(src, root, 1<<20, 10); err == nil {
			t.Errorf("%s: scratch root %s accepted", name, root)
		}
	}
}
