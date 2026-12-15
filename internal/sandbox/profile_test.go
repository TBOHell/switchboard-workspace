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
	"testing"
	"time"
)

func TestProfileTableMatchesApprovedValues(t *testing.T) {
	want := map[Profile]ProfileSettings{
		ProfileReadOnly: {Changes: ChangesInMemory, Limits: Limits{1 << 30, 64, 100, 15 * time.Minute}},
		ProfileStandard: {Changes: ChangesOnDisk, Limits: Limits{2 << 30, 256, 200, 60 * time.Minute}},
		ProfileResearch: {Changes: ChangesInMemory, Network: true, Limits: Limits{2 << 30, 256, 200, 60 * time.Minute}},
		ProfileHighRisk: {Changes: ChangesInMemory, Limits: Limits{1 << 30, 128, 100, 30 * time.Minute}},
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
	disk := ProfileSettings{Changes: ChangesOnDisk}
	paused := Result{DiskBreach: &Breach{Paused: true}}
	notPaused := Result{DiskBreach: &Breach{}}
	scopeErr := errors.New("systemctl failed")
	cases := []struct {
		name    string
		ready   *Readiness
		s       ProfileSettings
		started bool
		res     Result
		err     error
		want    Label
	}{
		{"enforced", ready, closed, true, Result{}, nil, Label{Level: Enforced}},
		{"not_started", ready, closed, false, Result{}, nil, Label{NotEnforced, []string{ReasonNotStarted}}},
		{"not_started_wins", nil, netOn, false, Result{}, scopeErr, Label{NotEnforced, []string{ReasonNotStarted}}},
		{"no_readiness", nil, closed, true, Result{}, nil, Label{PartlyEnforced, []string{ReasonNotReady}}},
		{"zero_readiness", &Readiness{}, closed, true, Result{}, nil, Label{PartlyEnforced, []string{ReasonNotReady}}},
		{"network", ready, netOn, true, Result{}, nil, Label{PartlyEnforced, []string{ReasonNetwork}}},
		{"scope_unreadable", ready, closed, true, Result{}, scopeErr, Label{PartlyEnforced, []string{ReasonScopeUnreadable}}},
		{"disk_polling", ready, disk, true, Result{}, nil, Label{PartlyEnforced, []string{ReasonDiskPolling}}},
		{"disk_breach_paused", ready, disk, true, paused, nil, Label{PartlyEnforced, []string{ReasonDiskPolling}}},
		{"disk_breach_not_paused", ready, disk, true, notPaused, nil, Label{PartlyEnforced, []string{ReasonDiskPolling, ReasonDiskNotPaused}}},
		{"disk_not_started", ready, disk, false, Result{}, nil, Label{NotEnforced, []string{ReasonNotStarted}}},
		{"all_missing", nil, netOn, true, Result{}, scopeErr, Label{PartlyEnforced, []string{ReasonNotReady, ReasonScopeUnreadable, ReasonNetwork}}},
	}
	for _, c := range cases {
		if got := label(c.ready, c.s, c.started, c.res, c.err); !reflect.DeepEqual(got, c.want) {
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
	workChanged := *l
	workChanged.WorkFolder = filepath.Join(root, "sw")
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
		{"work_in_system_folder", l, ready, func(p *ProfileLaunch) {
			p.Work = "/var/lib/flatpak/app/org.example.App/current/active/files"
		}, "inside /var"},
		{"work_folder_changed", &workChanged, &Readiness{ok: true, launcher: &workChanged, filter: l.Filter, tools: l.Tools, host: l.host, roots: ready.roots}, nil, "different launcher"},
		// Standard sessions keep changes on disk under the Switchboard
		// work folder; without one they are refused.
		{"standard_needs_work_folder", l, ready, func(p *ProfileLaunch) { p.Profile = ProfileStandard }, "WorkFolder"},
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
