//go:build linux && amd64

package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

type runPrincipal struct{ id string }

func (p runPrincipal) CurrentPrincipal(context.Context) (Principal, error) {
	if p.id == "" {
		return Principal{}, ErrUnauthenticated
	}
	return Principal{ID: p.id}, nil
}

// runSessions is safe for concurrent use: a running sandbox's permission
// watcher reads it while a test changes it.
type runSessions struct {
	mu sync.Mutex
	m  map[string]ManagedSession
}

func (s *runSessions) GetManagedSession(_ context.Context, id string) (ManagedSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ms, ok := s.m[id]
	if !ok {
		return ManagedSession{}, ErrSessionMissing
	}
	return ms, nil
}

// update changes a session under the lock; returning false removes it.
func (s *runSessions) update(id string, change func(*ManagedSession) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ms := s.m[id]
	if change(&ms) {
		s.m[id] = ms
	} else {
		delete(s.m, id)
	}
}

// memRunStore records every Put in order, for checking what was written
// and when.
type memRunStore struct {
	puts  []StoredRun
	fail  func(StoredRun) error
	order *[]string
}

func (m *memRunStore) Put(s StoredRun) error {
	if m.order != nil {
		*m.order = append(*m.order, "put:"+s.State)
	}
	if m.fail != nil {
		if err := m.fail(s); err != nil {
			return err
		}
	}
	m.puts = append(m.puts, s)
	return nil
}

func (m *memRunStore) List() ([]StoredRun, error) {
	latest := map[string]StoredRun{}
	var ids []string
	for _, s := range m.puts {
		if _, ok := latest[s.RunID]; !ok {
			ids = append(ids, s.RunID)
		}
		latest[s.RunID] = s
	}
	out := make([]StoredRun, 0, len(ids))
	for _, id := range ids {
		out = append(out, latest[id])
	}
	return out, nil
}

func (m *memRunStore) states() []string {
	var out []string
	for _, s := range m.puts {
		out = append(out, s.State)
	}
	return out
}

// grantStore can be made to fail List, to check that a failed recheck
// stops a run.
type grantStore struct {
	*agentops.InMemoryPermissionGrantStore
	mu  sync.Mutex
	err error
}

func (g *grantStore) fail(err error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.err = err
}

func (g *grantStore) List(ctx context.Context, sessionID, projectID string) ([]agentops.PermissionGrant, error) {
	g.mu.Lock()
	err := g.err
	g.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return g.InMemoryPermissionGrantStore.List(ctx, sessionID, projectID)
}

type runFixture struct {
	runner  *Runner
	runs    *memRunStore
	store   *grantStore
	ticks   chan time.Time
	target  Target
	calls   []sandbox.ProfileLaunch
	order   []string
	session *runSessions
}

func newRunFixture(t *testing.T) *runFixture {
	t.Helper()
	f := &runFixture{}
	targets, err := NewTargets(func(...string) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.target, err = targets.Register("project-1", "target-1", dir)
	if err != nil {
		t.Fatal(err)
	}
	f.session = &runSessions{m: map[string]ManagedSession{"session-1": {OwnerID: "owner-1", Lifecycle: agentops.SessionLifecycle{
		SessionID: "session-1", ProjectID: "project-1", TaskID: "task-1", EntryPackID: "pack-1",
		State: agentops.SessionRunning,
	}}}}
	f.store = &grantStore{InMemoryPermissionGrantStore: agentops.NewInMemoryPermissionGrantStore()}
	authorizer, err := agentops.NewPermissionAuthorizer(f.store)
	if err != nil {
		t.Fatal(err)
	}
	s := Sessions{Ready: &sandbox.Readiness{}}
	f.runs = &memRunStore{order: &f.order}
	f.runner, err = NewRunner(s, runPrincipal{"owner-1"}, f.session, targets, authorizer,
		staging.SnapshotLimits{MaxEntries: 1000, MaxBytes: 1 << 20}, f.runs)
	if err != nil {
		t.Fatal(err)
	}
	// Rechecks happen only when a test sends a tick.
	f.ticks = make(chan time.Time)
	f.runner.recheck = func() (<-chan time.Time, func()) { return f.ticks, func() {} }
	base := f.runner.recordBase
	f.runner.recordBase = func(o string, id staging.LaunchIdentity, l staging.SnapshotLimits, now time.Time) (staging.LaunchBase, error) {
		f.order = append(f.order, "base")
		return base(o, id, l, now)
	}
	f.runner.runProfile = func(_ context.Context, ready *sandbox.Readiness, pl sandbox.ProfileLaunch) (sandbox.ProfileResult, error) {
		if ready != s.Ready {
			t.Error("runner must pass Core's readiness")
		}
		var changes *sandbox.SessionFolder
		if pl.OnSessionFolder != nil {
			sf := sandbox.SessionFolder{Work: "/work", ID: "00112233445566ff"}
			if err := pl.OnSessionFolder(sf); err != nil {
				return sandbox.ProfileResult{Label: sandbox.Label{Level: sandbox.NotEnforced,
					Reasons: []string{sandbox.ReasonNotStarted}}}, err
			}
			changes = &sf
		}
		f.order = append(f.order, "run")
		f.calls = append(f.calls, pl)
		return sandbox.ProfileResult{
			Result:  sandbox.Result{Unit: "switchboard-test.scope", UnitResult: "success"},
			Label:   sandbox.Label{Level: sandbox.PartlyEnforced, Reasons: []string{"test"}},
			Changes: changes,
		}, nil
	}
	return f
}

func (f *runFixture) grant(t *testing.T, id string, profile sandbox.Profile) {
	t.Helper()
	err := f.store.Add(context.Background(), agentops.PermissionGrant{
		GrantID: id, SessionID: "session-1", ProjectID: "project-1",
		Resource:            agentops.PermissionResource{Kind: "project_target", ID: "target-1"},
		Operation:           agentops.PermissionSandboxRun,
		ConfigurationDigest: RunConfigurationDigest(f.target.Path, string(profile)),
		ApprovedAt:          time.Now().Add(-time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func runReq(p sandbox.Profile) RunRequest {
	return RunRequest{SessionID: "session-1", TargetID: "target-1", Profile: p, Command: []string{"/bin/true"}}
}

// The request type carries no host path or project; the folder and project
// always come from Core's records.
func TestRunRequestHasNoHostPathOrProject(t *testing.T) {
	typ := reflect.TypeOf(RunRequest{})
	for i := 0; i < typ.NumField(); i++ {
		switch typ.Field(i).Name {
		case "SessionID", "TargetID", "Profile", "Command", "Env", "Stdin", "Stdout", "Stderr":
		default:
			t.Fatalf("RunRequest gained field %q; agents must not supply paths or scope", typ.Field(i).Name)
		}
	}
}

func TestRunExactGrantRunsWithCoreIdentity(t *testing.T) {
	f := newRunFixture(t)
	f.grant(t, "grant-std", sandbox.ProfileStandard)
	rec, err := f.runner.Run(context.Background(), runReq(sandbox.ProfileStandard))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 1 || f.calls[0].Work != f.target.Path || f.calls[0].Profile != sandbox.ProfileStandard {
		t.Fatalf("sandbox must run once on the registered folder: %#v", f.calls)
	}
	want := []string{"put:preparing", "base", "put:running", "run", "put:ended"}
	if !reflect.DeepEqual(f.order, want) {
		t.Fatalf("the run must be recorded, with its launch base, before the sandbox starts:\n got %v\nwant %v", f.order, want)
	}
	running := f.runs.puts[1]
	if running.FolderID != "00112233445566ff" || running.Work != "/work" || running.LaunchBase == nil ||
		running.LaunchBase.Session != "session-1" || running.TargetID != "target-1" || running.RunID != rec.RunID {
		t.Fatalf("running record must name the session folder and launch base: %#v", running)
	}
	end := f.runs.puts[2]
	if end.GrantID != "grant-std" || end.EndedAt == nil || end.Unit != "switchboard-test.scope" ||
		end.Enforcement != string(sandbox.PartlyEnforced) || end.FolderID != running.FolderID {
		t.Fatalf("end record: %#v", end)
	}
	lb := rec.LaunchBase
	if lb == nil || lb.Session != "session-1" || lb.Project != "project-1" || lb.Task != "task-1" || lb.Target != "target-1" {
		t.Fatalf("launch base identity: %#v", lb)
	}
	if rec.PrincipalID != "owner-1" || rec.ProjectID != "project-1" || rec.TaskID != "task-1" ||
		rec.GrantID != "grant-std" || rec.Result.Unit != "switchboard-test.scope" ||
		rec.Label.Level != sandbox.PartlyEnforced || rec.StartedAt.IsZero() || rec.EndedAt.IsZero() {
		t.Fatalf("record: %#v", rec)
	}
}

func TestRunMemoryProfileTakesNoLaunchBase(t *testing.T) {
	f := newRunFixture(t)
	f.grant(t, "grant-ro", sandbox.ProfileReadOnly)
	rec, err := f.runner.Run(context.Background(), runReq(sandbox.ProfileReadOnly))
	if err != nil {
		t.Fatal(err)
	}
	if rec.LaunchBase != nil || !reflect.DeepEqual(f.order, []string{"put:preparing", "put:running", "run", "put:ended"}) {
		t.Fatalf("a memory profile keeps no changes and needs no base: %v %#v", f.order, rec.LaunchBase)
	}
}

func TestRunRefusesWithoutExactGrant(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, f *runFixture)
		req   func() RunRequest
		want  error
	}{
		{"no grant", func(*testing.T, *runFixture) {}, func() RunRequest { return runReq(sandbox.ProfileStandard) }, agentops.ErrPermissionDenied},
		{"grant for another profile", func(t *testing.T, f *runFixture) { f.grant(t, "g", sandbox.ProfileReadOnly) },
			func() RunRequest { return runReq(sandbox.ProfileResearch) }, agentops.ErrPermissionDenied},
		{"revoked grant", func(t *testing.T, f *runFixture) {
			f.grant(t, "g", sandbox.ProfileStandard)
			if err := f.store.Revoke(context.Background(), "session-1", "project-1", "g"); err != nil {
				t.Fatal(err)
			}
		}, func() RunRequest { return runReq(sandbox.ProfileStandard) }, agentops.ErrPermissionDenied},
		{"unknown target", func(t *testing.T, f *runFixture) { f.grant(t, "g", sandbox.ProfileStandard) },
			func() RunRequest { r := runReq(sandbox.ProfileStandard); r.TargetID = "target-2"; return r }, ErrUnknownTarget},
		{"unknown session", func(t *testing.T, f *runFixture) { f.grant(t, "g", sandbox.ProfileStandard) },
			func() RunRequest { r := runReq(sandbox.ProfileStandard); r.SessionID = "session-2"; return r }, ErrSessionMissing},
		{"unknown profile", func(t *testing.T, f *runFixture) { f.grant(t, "g", sandbox.ProfileStandard) },
			func() RunRequest { return runReq("unrestricted") }, nil},
		{"another principal's session", func(t *testing.T, f *runFixture) {
			f.grant(t, "g", sandbox.ProfileStandard)
			f.runner.principals = runPrincipal{"someone-else"}
		}, func() RunRequest { return runReq(sandbox.ProfileStandard) }, ErrNotAuthorized},
		{"ended session", func(t *testing.T, f *runFixture) {
			f.grant(t, "g", sandbox.ProfileStandard)
			f.session.update("session-1", func(ms *ManagedSession) bool {
				ms.Lifecycle.State = agentops.SessionCompleted
				return true
			})
		}, func() RunRequest { return runReq(sandbox.ProfileStandard) }, agentops.ErrPermissionDenied},
		{"sessions blocked", func(t *testing.T, f *runFixture) {
			f.grant(t, "g", sandbox.ProfileStandard)
			f.runner.sessions = Sessions{}
		}, func() RunRequest { return runReq(sandbox.ProfileStandard) }, ErrSessionsBlocked},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newRunFixture(t)
			c.setup(t, f)
			rec, err := f.runner.Run(context.Background(), c.req())
			if err == nil || (c.want != nil && !errors.Is(err, c.want)) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if len(f.calls) != 0 || len(f.order) != 0 || len(f.runs.puts) != 0 {
				t.Fatalf("a refused run must not reach the store, sandbox or snapshot: %v", f.order)
			}
			if rec.Err == "" {
				t.Fatal("the record must carry the refusal")
			}
		})
	}
}

func TestRunRefusesWhenLaunchBaseFails(t *testing.T) {
	f := newRunFixture(t)
	f.grant(t, "g", sandbox.ProfileStandard)
	f.runner.limits = staging.SnapshotLimits{MaxEntries: 1, MaxBytes: 1}
	_, err := f.runner.Run(context.Background(), runReq(sandbox.ProfileStandard))
	if !errors.Is(err, staging.ErrSnapshotTooLarge) || len(f.calls) != 0 {
		t.Fatalf("no launch base, no run: %v %d", err, len(f.calls))
	}
	if !reflect.DeepEqual(f.runs.states(), []string{RunPreparing, RunNotStarted}) || f.runs.puts[1].Err == "" {
		t.Fatalf("a run refused at the launch base is recorded as not started: %#v", f.runs.puts)
	}
}

// A run that cannot be recorded does not start: neither before the launch
// base nor once the session folder exists.
func TestRunRefusesWhenRecordFails(t *testing.T) {
	boom := errors.New("disk full")
	for _, state := range []string{RunPreparing, RunRunning} {
		for _, p := range []sandbox.Profile{sandbox.ProfileStandard, sandbox.ProfileReadOnly} {
			t.Run(state+"/"+string(p), func(t *testing.T) {
				f := newRunFixture(t)
				f.grant(t, "g", p)
				f.runs.fail = func(s StoredRun) error {
					if s.State == state {
						return boom
					}
					return nil
				}
				_, err := f.runner.Run(context.Background(), runReq(p))
				if !errors.Is(err, boom) || len(f.calls) != 0 {
					t.Fatalf("unrecorded run must not start: %v, %d calls", err, len(f.calls))
				}
			})
		}
	}
}

func TestRunRefusesSwappedTargetFolder(t *testing.T) {
	f := newRunFixture(t)
	f.grant(t, "g", sandbox.ProfileStandard)
	moved := f.target.Path + "-moved"
	if err := os.Rename(f.target.Path, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(moved, f.target.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := f.runner.Run(context.Background(), runReq(sandbox.ProfileStandard)); err == nil || len(f.calls) != 0 {
		t.Fatalf("a target swapped for a symlink must be refused: %v", err)
	}
}

func TestTargetsRegister(t *testing.T) {
	var admitted []string
	targets, _ := NewTargets(func(p ...string) error { admitted = append(admitted, p...); return nil })
	dir := t.TempDir()
	if _, err := targets.Register("p", "t", dir); err != nil {
		t.Fatal(err)
	}
	if _, err := targets.Register("p", "t", dir); err != nil || len(admitted) != 1 {
		t.Fatalf("re-registering the same folder is a no-op: %v %v", err, admitted)
	}
	if _, err := targets.Register("p", "t", t.TempDir()); err == nil {
		t.Fatal("a target ID must not move to another folder")
	}
	gitDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(gitDir, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := targets.Register("p", "g", gitDir); err == nil {
		t.Fatal("a Git project must go through the Repository Manager")
	}
	if _, err := targets.Register("p", "r", "relative/dir"); err == nil {
		t.Fatal("a relative path must be refused")
	}
	refusing, _ := NewTargets(func(...string) error { return errors.New("overlaps the work folder") })
	if _, err := refusing.Register("p", "t", dir); err == nil {
		t.Fatal("the admission check must be able to refuse")
	}
	if _, err := refusing.Resolve("p", "t"); !errors.Is(err, ErrUnknownTarget) {
		t.Fatalf("a refused folder must not be stored: %v", err)
	}
}

// Regression test 8: a run whose permission stops holding is stopped, and
// a standard session's changes are kept for review. The first case is the
// negative control: ticks with the grant intact leave the run alone.
func TestRunStopsWhenPermissionRevoked(t *testing.T) {
	cases := []struct {
		name   string
		change func(*testing.T, *runFixture)
		stops  bool
	}{
		{"still granted", func(*testing.T, *runFixture) {}, false},
		{"grant revoked", func(t *testing.T, f *runFixture) {
			if err := f.store.Revoke(context.Background(), "session-1", "project-1", "grant-1"); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"session gone", func(t *testing.T, f *runFixture) {
			f.session.update("session-1", func(*ManagedSession) bool { return false })
		}, true},
		{"owner changed", func(t *testing.T, f *runFixture) {
			f.session.update("session-1", func(ms *ManagedSession) bool {
				ms.OwnerID = "someone-else"
				return true
			})
		}, true},
		{"session ended", func(t *testing.T, f *runFixture) {
			f.session.update("session-1", func(ms *ManagedSession) bool {
				ms.Lifecycle.State = agentops.SessionCancelled
				return true
			})
		}, true},
		{"recheck fails", func(t *testing.T, f *runFixture) { f.store.fail(errors.New("store unavailable")) }, true},
	}
	for _, profile := range []sandbox.Profile{sandbox.ProfileStandard, sandbox.ProfileReadOnly} {
		for _, tc := range cases {
			t.Run(string(profile)+"/"+tc.name, func(t *testing.T) {
				f := newRunFixture(t)
				f.grant(t, "grant-1", profile)
				inner := f.runner.runProfile
				f.runner.runProfile = func(ctx context.Context, ready *sandbox.Readiness, pl sandbox.ProfileLaunch) (sandbox.ProfileResult, error) {
					pr, _ := inner(ctx, ready, pl)
					// A tick send returns only once the watcher is back
					// waiting, so the second send proves the first recheck,
					// with nothing changed, finished and passed.
					f.ticks <- time.Now()
					select {
					case f.ticks <- time.Now():
					case <-ctx.Done():
						t.Error("an unchanged grant stopped the run")
						return pr, ctx.Err()
					}
					tc.change(t, f)
					// The recheck already under way may see the change and
					// stop the watcher, so this send gives up once stopped.
					select {
					case f.ticks <- time.Now():
					case <-ctx.Done():
					}
					if !tc.stops {
						// This send returns only after the previous
						// recheck has finished and passed.
						f.ticks <- time.Now()
						if ctx.Err() != nil {
							t.Error("an intact grant must not stop the run")
						}
						return pr, nil
					}
					select {
					case <-ctx.Done():
					case <-time.After(10 * time.Second):
						t.Fatal("run was not stopped")
					}
					pr.Result.UnitResult = "killed"
					return pr, ctx.Err()
				}
				rec, err := f.runner.Run(context.Background(), runReq(profile))
				last := f.runs.puts[len(f.runs.puts)-1]
				if !tc.stops {
					if err != nil || last.State != RunEnded || last.Err != "" {
						t.Fatalf("run must end normally: err=%v record=%+v", err, last)
					}
					return
				}
				if !errors.Is(err, ErrRunRevoked) {
					t.Fatalf("want ErrRunRevoked, got %v", err)
				}
				if last.State != RunEnded || !strings.Contains(last.Err, ErrRunRevoked.Error()) {
					t.Fatalf("the stop must be recorded: %+v", last)
				}
				if profile == sandbox.ProfileStandard && (rec.Changes == nil || last.FolderID == "") {
					t.Fatalf("a stopped standard session's changes must be kept: %+v", last)
				}
			})
		}
	}
}
