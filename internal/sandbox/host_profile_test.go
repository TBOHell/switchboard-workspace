//go:build linux && amd64

package sandbox

// Host tests for the session wiring: Startup (recovery, then the canary)
// and the four profiles. Like host_test.go they run only with
// SWITCHBOARD_HOST_TESTS=1, and each profile property is paired with a
// control run where the property is absent, so a check that cannot fail
// is not counted as evidence.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// profileFixture is a host fixture with a Readiness from Startup and a
// work folder holding a copy of the probe at /work/probe.
type profileFixture struct {
	hostFixture
	ready   *Readiness
	root    string // the launcher's only writable root
	work    string
	audited []Recovered
}

func newProfileFixture(t *testing.T) *profileFixture {
	t.Helper()
	h := newHostFixture(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h.l.WritableRoots = []string{root}
	h.l.WorkFolder = filepath.Join(root, "switchboard")
	f := &profileFixture{hostFixture: h, root: root, work: filepath.Join(root, "work")}
	for _, d := range []string{f.work, h.l.WorkFolder} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(h.probe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.work, "probe"), b, 0o755); err != nil {
		t.Fatal(err)
	}
	f.ready, err = h.l.Startup(context.Background(), func(r Recovered) { f.audited = append(f.audited, r) })
	if err != nil {
		t.Fatalf("startup: %v", err)
	}
	return f
}

// launch runs the probe under profile p and returns the result, the
// probe's output and the launch error, without judging them.
func (f *profileFixture) launch(t *testing.T, p Profile, mode string, env map[string]string) (ProfileResult, string, error) {
	t.Helper()
	var out, errb bytes.Buffer
	e := map[string]string{"PATH": "/usr/bin", probeEnv: mode}
	for k, v := range env {
		e[k] = v
	}
	pr, err := f.l.RunProfile(context.Background(), f.ready, ProfileLaunch{
		Profile: p,
		Work:    f.work,
		Command: []string{WorkDest + "/probe"},
		Env:     e,
		Stdout:  &out,
		Stderr:  &errb,
	})
	t.Cleanup(func() { pr.Cleanup() })
	return pr, strings.TrimSpace(out.String()), err
}

func (f *profileFixture) run(t *testing.T, p Profile, mode string) (ProfileResult, string) {
	t.Helper()
	pr, out, err := f.launch(t, p, mode, nil)
	if err != nil || pr.Result.ExitCode != 0 || pr.Result.UnitResult != "success" {
		t.Fatalf("%s/%s: err=%v exit=%d unit_result=%s", p, mode, err, pr.Result.ExitCode, pr.Result.UnitResult)
	}
	return pr, out
}

// writeOriginal is the control for the "original unwritten" checks: the
// same probe, launched with the work folder mounted read-write and no
// profile, does write the original, so those checks can fail.
func (f *profileFixture) writeOriginal(t *testing.T) string {
	t.Helper()
	spec := f.spec("write")
	spec.Mounts = append(spec.Mounts, Mount{Source: f.work, Dest: WorkDest, Access: ReadWrite})
	spec.WorkDir = WorkDest
	var out strings.Builder
	res, err := f.l.Run(context.Background(), Launch{Spec: spec, Limits: hostLimits(), Stdout: &out, Stderr: &out})
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("control run: err=%v exit=%d", err, res.ExitCode)
	}
	return strings.TrimSpace(out.String())
}

func (f *profileFixture) interfaces(t *testing.T, p Profile) ([]string, Label) {
	t.Helper()
	pr, out := f.run(t, p, "report")
	var r probeReport
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("probe output: %v", err)
	}
	return r.Interfaces, pr.Label
}

func onlyLoopback(ifs []string) bool {
	return len(ifs) == 1 && ifs[0] == "lo"
}

func TestHostStartupCanaryAndLabels(t *testing.T) {
	f := newProfileFixture(t)
	t.Logf("startup_ok=%v audited=%d", f.ready.ok, len(f.audited))
	_, out := f.run(t, ProfileReadOnly, "noop")
	if out != "" {
		t.Fatalf("noop printed %q", out)
	}
	// A label is only as good as the run behind it: a sandbox that never
	// started is not enforced, whatever the profile says.
	pr, err := f.l.RunProfile(context.Background(), f.ready, ProfileLaunch{
		Profile: ProfileReadOnly, Work: f.work, Command: []string{WorkDest + "/probe"},
		Env: map[string]string{probeEnv: "noop"},
	})
	pr.Cleanup()
	t.Logf("valid_run_label=%s err=%v", pr.Label.Level, err)
	if err != nil || pr.Label.Level != Enforced {
		t.Fatalf("read-only run label %+v err=%v", pr.Label, err)
	}
	broken := *f.l
	broken.Tools.SystemdRun = "/nonexistent/systemd-run"
	pr, err = broken.RunProfile(context.Background(), f.ready, ProfileLaunch{
		Profile: ProfileReadOnly, Work: f.work, Command: []string{WorkDest + "/probe"},
	})
	pr.Cleanup()
	t.Logf("other_launcher_label=%s refused=%v", pr.Label.Level, err != nil)
	if err == nil || pr.Label.Level != NotEnforced {
		t.Fatalf("readiness reused on another launcher: label %+v err=%v", pr.Label, err)
	}
}

// TestHostProfileWorkFolderAccess checks that every profile sees the
// work folder through an overlay: writes succeed inside the sandbox and
// never reach the original. The standard profile keeps its changes in a
// session folder under the Switchboard work folder, where the write must
// land, and is labelled partly enforced because the disk watcher polls.
func TestHostProfileWorkFolderAccess(t *testing.T) {
	f := newProfileFixture(t)
	marker := filepath.Join(f.work, "sb-probe-wrote")

	for _, p := range []Profile{ProfileReadOnly, ProfileResearch, ProfileHighRisk} {
		pr, out := f.run(t, p, "write")
		_, statErr := os.Lstat(marker)
		t.Logf("%s_%s original_written=%v label=%s", p, out, statErr == nil, pr.Label.Level)
		if out != "write=ok" || statErr == nil {
			t.Errorf("%s: write inside the sandbox %s, original written=%v", p, out, statErr == nil)
		}
	}

	// Test temp folders are on tmpfs here, below the default 50 GiB free
	// floor, so this run keeps the default cap and interval with no floor.
	// TestHostStandardSessionDiskLimit covers the floor refusal.
	f.l.diskLimits = &DiskLimits{SessionCap: DefaultDiskLimits.SessionCap, Interval: DefaultDiskLimits.Interval}
	pr, out := f.run(t, ProfileStandard, "write")
	_, statErr := os.Lstat(marker)
	if pr.Changes == nil {
		t.Fatal("standard session kept no changes folder")
	}
	sf := *pr.Changes
	t.Cleanup(func() {
		if err := RemoveSessionFolder(sf); err != nil {
			t.Errorf("remove session folder: %v", err)
		}
	})
	_, inChanges := os.Lstat(filepath.Join(sf.Changes(), "sb-probe-wrote"))
	polling := slices.Contains(pr.Label.Reasons, ReasonDiskPolling)
	t.Logf("standard_%s original_written=%v in_changes_folder=%v under_work_folder=%v label=%s polling_reason=%v",
		out, statErr == nil, inChanges == nil, within(sf.Dir(), f.l.WorkFolder), pr.Label.Level, polling)
	if out != "write=ok" || statErr == nil || inChanges != nil || !within(sf.Dir(), f.l.WorkFolder) ||
		pr.Label.Level != PartlyEnforced || !polling {
		t.Errorf("standard: out=%q original written=%v changes=%v label=%+v", out, statErr == nil, inChanges, pr.Label)
	}

	// Control: the same probe with the work folder mounted read-write
	// does write the original, so the checks above can fail.
	ctl := f.writeOriginal(t)
	_, statErr = os.Lstat(marker)
	t.Logf("control_read_write_mount_%s original_written=%v", ctl, statErr == nil)
	if ctl != "write=ok" || statErr != nil {
		t.Fatalf("control did not write the original: %s", ctl)
	}
}

// TestHostStandardSessionDiskLimit runs a standard session with a 32 MiB
// test cap that tries to write 512 MiB. The watcher must pause and end
// it, RunProfile must report ErrDiskLimit, and the changes written so far
// must be kept for review while the original stays untouched. The
// control writes 16 MiB under the same cap and finishes.
func TestHostStandardSessionDiskLimit(t *testing.T) {
	f := newProfileFixture(t)
	f.l.diskLimits = &DiskLimits{SessionCap: 32 << 20, FreeFloor: 0, Interval: 50 * time.Millisecond}
	keep := func(pr ProfileResult) SessionFolder {
		t.Helper()
		if pr.Changes == nil {
			t.Fatal("no changes folder kept")
		}
		sf := *pr.Changes
		t.Cleanup(func() {
			if err := RemoveSessionFolder(sf); err != nil {
				t.Errorf("remove session folder: %v", err)
			}
		})
		return sf
	}

	small, smallOut, err := f.launch(t, ProfileStandard, "fill", map[string]string{"SB_PROBE_FILL_MIB": "16"})
	keep(small)
	t.Logf("control_16MiB_%s breach=%v err=%v", smallOut, small.Result.DiskBreach != nil, err)
	if err != nil || smallOut != "fill=done mib=16" || small.Result.DiskBreach != nil {
		t.Fatalf("control fill did not finish: %q err=%v", smallOut, err)
	}

	big, bigOut, err := f.launch(t, ProfileStandard, "fill", map[string]string{"SB_PROBE_FILL_MIB": "512"})
	sf := keep(big)
	b := big.Result.DiskBreach
	used, uerr := sessionUsage(sf)
	t.Logf("disk_limit_err=%v breach=%v probe=%q kept_mib=%d label=%s units_left=%d",
		errors.Is(err, ErrDiskLimit), b, bigOut, used>>20, big.Label.Level, sbUnits(f.hostFixture))
	if !errors.Is(err, ErrDiskLimit) || b == nil || !b.Paused || strings.Contains(bigOut, "fill=done") {
		t.Fatalf("session not ended by the watcher: err=%v breach=%v probe=%q", err, b, bigOut)
	}
	if uerr != nil || used < 32<<20 || used >= 512<<20 {
		t.Fatalf("kept changes: %d bytes, %v", used, uerr)
	}
	if big.Label.Level != PartlyEnforced || slices.Contains(big.Label.Reasons, ReasonDiskNotPaused) {
		t.Fatalf("label %+v", big.Label)
	}
	if n := sbUnits(f.hostFixture); n != 0 {
		t.Fatalf("%d sandbox units left", n)
	}
	if _, err := os.Lstat(filepath.Join(f.work, "sb-fill-0")); err == nil {
		t.Fatal("fill reached the original")
	}

	// A session refused before it starts leaves no session folder.
	f.l.diskLimits = &DiskLimits{SessionCap: 1 << 30, FreeFloor: 1 << 62, Interval: time.Second}
	refused, out, err := f.launch(t, ProfileStandard, "noop", nil)
	ents, _ := os.ReadDir(filepath.Join(f.l.WorkFolder, "sessions"))
	t.Logf("below_floor_refused=%v changes_kept=%v session_folders=%d", err != nil, refused.Changes != nil, len(ents))
	if err == nil || out != "" || refused.Changes != nil || len(ents) != 2 {
		t.Fatalf("below floor: err=%v out=%q changes=%v folders=%d", err, out, refused.Changes, len(ents))
	}
}

// TestHostRAMChangesCountAgainstMemory checks that what a session writes
// to its RAM overlay is held in memory charged to the session: a
// high-risk session (1 GiB limit) cannot write 4 GiB, and nothing it
// writes reaches the disk. The control writes 256 MiB under the same
// profile and finishes, so the cap, not the probe, stops the large write.
func TestHostRAMChangesCountAgainstMemory(t *testing.T) {
	f := newProfileFixture(t)
	small, smallOut, err := f.launch(t, ProfileHighRisk, "fill", map[string]string{"SB_PROBE_FILL_MIB": "256"})
	t.Logf("control_256MiB_%s unit_result=%s err=%v", smallOut, small.Result.UnitResult, err)
	if err != nil || smallOut != "fill=done mib=256" {
		t.Fatalf("control fill did not finish: %q err=%v", smallOut, err)
	}

	big, bigOut, err := f.launch(t, ProfileHighRisk, "fill", map[string]string{"SB_PROBE_FILL_MIB": "4096"})
	left, _ := filepath.Glob(filepath.Join(f.work, "sb-fill-*"))
	t.Logf("fill_4GiB output=%q unit_result=%s exit=%d signal=%d err=%v files_on_disk=%d",
		bigOut, big.Result.UnitResult, big.Result.ExitCode, big.Result.Signal, err, len(left))
	if strings.HasPrefix(bigOut, "fill=done") {
		t.Errorf("4 GiB of changes fit in a 1 GiB session: %s", bigOut)
	}
	if len(left) != 0 {
		t.Errorf("RAM overlay writes reached the work folder: %d files", len(left))
	}
}

func TestHostResearchNetwork(t *testing.T) {
	f := newProfileFixture(t)
	research, rl := f.interfaces(t, ProfileResearch)
	readonly, rol := f.interfaces(t, ProfileReadOnly)
	highrisk, hrl := f.interfaces(t, ProfileHighRisk)
	t.Logf("research_interfaces=%d research_only_lo=%v research_label=%s", len(research), onlyLoopback(research), rl.Level)
	t.Logf("read_only_only_lo=%v high_risk_only_lo=%v read_only_label=%s high_risk_label=%s",
		onlyLoopback(readonly), onlyLoopback(highrisk), rol.Level, hrl.Level)
	if !onlyLoopback(readonly) || !onlyLoopback(highrisk) {
		t.Errorf("closed profile sees host interfaces")
	}
	// The research profile must see more than loopback, which is what
	// shows the closed check above can fail. A host with no network
	// cannot show it.
	if onlyLoopback(research) {
		t.Skip("host has no interface besides lo; research network not shown")
	}
	if rl.Level != PartlyEnforced || !slices.Contains(rl.Reasons, ReasonNetwork) {
		t.Errorf("research label %+v, want partly enforced for the network", rl)
	}
	if rol.Level != Enforced || hrl.Level != Enforced {
		t.Errorf("closed labels read-only %+v high-risk %+v", rol, hrl)
	}
}

// TestHostResearchEtcList checks the fixed /etc list from inside real
// sandboxes. The research profile must see exactly the list, read-only,
// and must resolve names and verify TLS with it; the high-risk profile is
// the control and must see no /etc at all.
func TestHostResearchEtcList(t *testing.T) {
	f := newProfileFixture(t)
	read := func(p Profile) (etcReport, Label) {
		pr, out := f.run(t, p, "etc")
		var r etcReport
		if err := json.Unmarshal([]byte(out), &r); err != nil {
			t.Fatalf("%s probe output: %v", p, err)
		}
		return r, pr.Label
	}
	research, rl := read(ProfileResearch)
	closed, _ := read(ProfileHighRisk)
	t.Logf("research: entries=%q nsswitch_fixed=%v ca_certs>0=%v cert_pem_same=%v write_resolv=%s replace_resolv=%s dns=%s tls=%s fds=%q label=%s",
		research.Entries, research.Nsswitch, research.Certs > 0, research.CertPemSame, research.WriteResolv, research.ReplaceEtc, research.DNS, research.TLS, research.FDs, rl.Level)
	t.Logf("high_risk: entries=%q dns=%s tls=%s fds=%q", closed.Entries, closed.DNS, closed.TLS, closed.FDs)

	if len(closed.Entries) != 0 || closed.DNS != "fail" || closed.TLS == "ok" {
		t.Errorf("high-risk profile sees /etc or resolves names: %+v", closed)
	}
	wantFiles := map[string]bool{"/etc/nsswitch.conf": true, "/etc/resolv.conf": true, "/etc/ssl/cert.pem": true, "/etc/ssl/certs/ca-certificates.crt": true}
	wantDirs := map[string]bool{"/etc/ssl": true, "/etc/ssl/certs": true}
	for _, e := range research.Entries {
		if e == "/etc/hosts" {
			continue // optional on the host
		}
		if !wantFiles[e] && !wantDirs[e] {
			t.Errorf("research sees %s, which is not on the fixed list", e)
		}
	}
	for e := range wantFiles {
		if !slices.Contains(research.Entries, e) {
			t.Errorf("research is missing %s", e)
		}
	}
	if !research.Nsswitch || research.Certs == 0 || !research.CertPemSame {
		t.Errorf("research copies wrong: nsswitch_fixed=%v certs=%d cert_pem_same=%v", research.Nsswitch, research.Certs, research.CertPemSame)
	}
	if research.WriteResolv != "EROFS" || research.ReplaceEtc == "ok" {
		t.Errorf("research /etc copies are writable: write=%s replace=%s", research.WriteResolv, research.ReplaceEtc)
	}
	if len(research.FDs) != 3 || !strings.HasPrefix(research.FDs[0], "0=") || !strings.HasPrefix(research.FDs[2], "2=") {
		t.Errorf("research probe holds extra descriptors: %q", research.FDs)
	}
	if rl.Level != PartlyEnforced || !slices.Contains(rl.Reasons, ReasonNetwork) {
		t.Errorf("research label %+v, want partly enforced for the network", rl)
	}
	// Name lookup and TLS need a working host network; without one the
	// positive half cannot be shown, so it is skipped, not passed.
	if research.DNS != "ok" {
		t.Skip("research could not resolve names; host may be offline")
	}
	if research.TLS != "ok" {
		t.Errorf("research TLS with the copied CA bundle: %s", research.TLS)
	}
}

func TestHostStartupRecoversBeforeSessions(t *testing.T) {
	h := newHostFixture(t)

	// Control: a scope whose owner is alive is left running and not audited.
	launcher, tag, unit := h.startOrphanable(t)
	var audited []Recovered
	if _, err := h.l.Startup(context.Background(), func(r Recovered) { audited = append(audited, r) }); err != nil {
		t.Fatalf("startup with a live owner: %v", err)
	}
	t.Logf("control_live_owner_audited=%v survivors=%d", actionFor(audited, unit) != "absent", len(tagged(tag)))
	if actionFor(audited, unit) != "absent" || len(tagged(tag)) == 0 {
		t.Fatal("startup touched a scope whose owner is alive")
	}

	launcher.Process.Kill()
	launcher.Wait()
	time.Sleep(300 * time.Millisecond)
	if len(tagged(tag)) == 0 {
		t.Fatal("precondition: sandbox did not outlive its launcher")
	}
	audited = nil
	ready, err := h.l.Startup(context.Background(), func(r Recovered) { audited = append(audited, r) })
	left := waitGone(tag, 3*time.Second)
	t.Logf("dead_owner_audit_action=%s survivors=%d ready=%v", actionFor(audited, unit), len(left), ready != nil)
	if err != nil || ready == nil || actionFor(audited, unit) != RecoverKilled || len(left) != 0 {
		t.Fatalf("startup did not recover and audit the orphan: err=%v", err)
	}
	for _, r := range audited {
		if r.Action == RecoverLeftRunning {
			t.Errorf("audited a scope that was left running: %s", r.Unit)
		}
	}
	for _, p := range left {
		syscall.Kill(p, syscall.SIGKILL)
	}
}
