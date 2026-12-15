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
	f := &profileFixture{hostFixture: h, root: root, work: filepath.Join(root, "work")}
	if err := os.Mkdir(f.work, 0o700); err != nil {
		t.Fatal(err)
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

// scratch returns a new empty directory inside the writable root.
func (f *profileFixture) scratch(t *testing.T) string {
	t.Helper()
	d, err := os.MkdirTemp(f.root, "scratch-")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func (f *profileFixture) run(t *testing.T, p Profile, mode string, scratch string) (ProfileResult, string) {
	t.Helper()
	var out, errb bytes.Buffer
	pr, err := f.l.RunProfile(context.Background(), f.ready, ProfileLaunch{
		Profile:     p,
		Work:        f.work,
		Command:     []string{WorkDest + "/probe"},
		Env:         map[string]string{"PATH": "/usr/bin", probeEnv: mode},
		ScratchRoot: scratch,
		Stdout:      &out,
		Stderr:      &errb,
	})
	t.Cleanup(func() { pr.Cleanup() })
	if err != nil || pr.Result.ExitCode != 0 || pr.Result.UnitResult != "success" {
		t.Fatalf("%s/%s: err=%v exit=%d unit_result=%s stderr=%q", p, mode, err, pr.Result.ExitCode, pr.Result.UnitResult, firstLine(errb.String()))
	}
	return pr, strings.TrimSpace(out.String())
}

func (f *profileFixture) interfaces(t *testing.T, p Profile) ([]string, Label) {
	t.Helper()
	pr, out := f.run(t, p, "report", "")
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
	_, out := f.run(t, ProfileReadOnly, "noop", "")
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

func TestHostProfileWorkFolderAccess(t *testing.T) {
	f := newProfileFixture(t)
	marker := filepath.Join(f.work, "sb-probe-wrote")

	_, ro := f.run(t, ProfileReadOnly, "write", "")
	_, statErr := os.Lstat(marker)
	t.Logf("read_only_%s original_written=%v", ro, statErr == nil)
	if ro != "write=EROFS" || statErr == nil {
		t.Errorf("read-only profile wrote to the project: %s", ro)
	}
	_, rs := f.run(t, ProfileResearch, "write", "")
	_, statErr = os.Lstat(marker)
	t.Logf("research_%s original_written=%v", rs, statErr == nil)
	if rs != "write=EROFS" || statErr == nil {
		t.Errorf("research profile wrote to the project: %s", rs)
	}

	// Control: the standard profile mounts the task folder read-write, so
	// the same probe does write, and the check above can fail.
	_, std := f.run(t, ProfileStandard, "write", "")
	_, statErr = os.Lstat(marker)
	t.Logf("control_standard_%s original_written=%v", std, statErr == nil)
	if std != "write=ok" || statErr != nil {
		t.Fatalf("standard profile could not write its task folder: %s", std)
	}
}

func TestHostHighRiskWritesOnlyTheCopy(t *testing.T) {
	f := newProfileFixture(t)
	scratch := f.scratch(t)
	marker := "sb-probe-wrote"

	pr, out := f.run(t, ProfileHighRisk, "write", scratch)
	_, origErr := os.Lstat(filepath.Join(f.work, marker))
	_, copyErr := os.Lstat(filepath.Join(pr.Copy, marker))
	t.Logf("high_risk_%s original_written=%v copy_written=%v label=%s", out, origErr == nil, copyErr == nil, pr.Label.Level)
	if out != "write=ok" || origErr == nil || copyErr != nil {
		t.Fatalf("high-risk write did not land only in the copy: %s", out)
	}
	if pr.Label.Level != Enforced {
		t.Errorf("high-risk label %+v", pr.Label)
	}
	if err := pr.Cleanup(); err != nil {
		t.Fatal(err)
	}
	_, err := os.Lstat(pr.Copy)
	left, _ := os.ReadDir(scratch)
	t.Logf("cleanup_copy_removed=%v scratch_entries=%d", os.IsNotExist(err), len(left))
	if !os.IsNotExist(err) || len(left) != 0 {
		t.Errorf("cleanup left the copy behind")
	}

	// Control: the same write under the standard profile reaches the
	// original, so the original check above can see a write.
	_, std := f.run(t, ProfileStandard, "write", "")
	_, origErr = os.Lstat(filepath.Join(f.work, marker))
	t.Logf("control_standard_%s original_written=%v", std, origErr == nil)
	if std != "write=ok" || origErr != nil {
		t.Fatalf("control did not write the original: %s", std)
	}
}

func TestHostResearchNetwork(t *testing.T) {
	f := newProfileFixture(t)
	research, rl := f.interfaces(t, ProfileResearch)
	standard, sl := f.interfaces(t, ProfileStandard)
	readonly, _ := f.interfaces(t, ProfileReadOnly)
	hrRun, hrOut := f.run(t, ProfileHighRisk, "report", f.scratch(t))
	var hr probeReport
	if err := json.Unmarshal([]byte(hrOut), &hr); err != nil {
		t.Fatal(err)
	}
	t.Logf("research_interfaces=%d research_only_lo=%v research_label=%s", len(research), onlyLoopback(research), rl.Level)
	t.Logf("standard_only_lo=%v read_only_only_lo=%v high_risk_only_lo=%v standard_label=%s high_risk_label=%s",
		onlyLoopback(standard), onlyLoopback(readonly), onlyLoopback(hr.Interfaces), sl.Level, hrRun.Label.Level)
	if !onlyLoopback(standard) || !onlyLoopback(readonly) || !onlyLoopback(hr.Interfaces) {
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
	if sl.Level != Enforced {
		t.Errorf("standard label %+v", sl)
	}
}

// TestHostResearchEtcList checks the fixed /etc list from inside real
// sandboxes. The research profile must see exactly the list, read-only,
// and must resolve names and verify TLS with it; the standard profile is
// the control and must see no /etc at all.
func TestHostResearchEtcList(t *testing.T) {
	f := newProfileFixture(t)
	read := func(p Profile) (etcReport, Label) {
		pr, out := f.run(t, p, "etc", "")
		var r etcReport
		if err := json.Unmarshal([]byte(out), &r); err != nil {
			t.Fatalf("%s probe output: %v", p, err)
		}
		return r, pr.Label
	}
	research, rl := read(ProfileResearch)
	standard, _ := read(ProfileStandard)
	t.Logf("research: entries=%q nsswitch_fixed=%v ca_certs>0=%v cert_pem_same=%v write_resolv=%s replace_resolv=%s dns=%s tls=%s fds=%q label=%s",
		research.Entries, research.Nsswitch, research.Certs > 0, research.CertPemSame, research.WriteResolv, research.ReplaceEtc, research.DNS, research.TLS, research.FDs, rl.Level)
	t.Logf("standard: entries=%q dns=%s tls=%s fds=%q", standard.Entries, standard.DNS, standard.TLS, standard.FDs)

	if len(standard.Entries) != 0 || standard.DNS != "fail" || standard.TLS == "ok" {
		t.Errorf("standard profile sees /etc or resolves names: %+v", standard)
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
