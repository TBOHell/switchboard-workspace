//go:build linux && amd64

package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
)

type fakeSessions struct {
	work       string
	workErr    error
	ensureErr  error
	launchErr  error
	startErr   error
	ensured    []string
	started    *sandbox.Launcher
	startCalls int
}

func (f *fakeSessions) deps() sessionDeps {
	return sessionDeps{
		resolveWork: func() (string, error) { return f.work, f.workErr },
		ensureWork: func(work, h string, originals []string) error {
			f.ensured = append([]string{work, h}, originals...)
			return f.ensureErr
		},
		newLauncher: func() (*sandbox.Launcher, error) {
			if f.launchErr != nil {
				return nil, f.launchErr
			}
			return &sandbox.Launcher{}, nil
		},
		startup: func(_ context.Context, l *sandbox.Launcher, _ func(sandbox.Recovered)) (*sandbox.Readiness, error) {
			f.startCalls++
			f.started = l
			if f.startErr != nil {
				return nil, f.startErr
			}
			return &sandbox.Readiness{}, nil
		},
	}
}

func TestStartSessionsReady(t *testing.T) {
	f := &fakeSessions{work: "/w/work"}
	s := startSessions(context.Background(), f.deps(), "/state/switchboard", []string{"/p/one"}, func(sandbox.Recovered) {})
	if s.Blocked() || s.Err != nil {
		t.Fatalf("blocked: %v", s.Err)
	}
	if !slices.Equal(f.ensured, []string{"/w/work", "/state/switchboard", "/p/one"}) {
		t.Fatalf("EnsureWork called with %q", f.ensured)
	}
	if f.started.WorkFolder != "/w/work" || !slices.Equal(f.started.WritableRoots, []string{"/w/work"}) {
		t.Fatalf("launcher work=%q roots=%q", f.started.WorkFolder, f.started.WritableRoots)
	}
	if s.Work != "/w/work" || s.Launcher != f.started {
		t.Fatalf("sessions = %+v", s)
	}
	// Registration after startup runs the same check with the new folder
	// added to the startup originals.
	if err := s.AdmitOriginal("/p/two"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.ensured, []string{"/w/work", "/state/switchboard", "/p/one", "/p/two"}) {
		t.Fatalf("admission checked %q", f.ensured)
	}
	f.ensureErr = errors.New("work folder overlaps registered original 2")
	if err := s.AdmitOriginal("/w"); err == nil {
		t.Fatal("overlapping registration accepted")
	}
	if err := s.AdmitOriginal("/state/switchboard/x"); err == nil {
		t.Fatal("registration inside the Switchboard home accepted")
	}
}

func TestStartSessionsBlocked(t *testing.T) {
	cases := []struct {
		name      string
		f         fakeSessions
		want      []string
		recovered bool // Startup (and so recovery) still ran
	}{
		{"work folder refused", fakeSessions{work: "/w", ensureErr: errors.New("work folder overlaps the Switchboard home")},
			[]string{"work folder overlaps the Switchboard home"}, true},
		{"work folder unresolved", fakeSessions{workErr: errors.New("no home")},
			[]string{"work folder: no home"}, true},
		{"startup fails", fakeSessions{work: "/w", startErr: errors.New("canary")},
			[]string{"sandbox startup: canary"}, true},
		{"both fail", fakeSessions{work: "/w", ensureErr: errors.New("existing work folder is not private"), startErr: errors.New("canary")},
			[]string{"existing work folder is not private", "sandbox startup: canary"}, true},
		{"no launcher", fakeSessions{work: "/w", launchErr: errors.New("filter")},
			[]string{"sandbox: filter"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.f
			s := startSessions(context.Background(), f.deps(), "/state/switchboard", nil, func(sandbox.Recovered) {})
			if !s.Blocked() || s.Err == nil {
				t.Fatalf("not blocked: %+v", s)
			}
			for _, w := range tc.want {
				if !strings.Contains(s.Err.Error(), w) {
					t.Fatalf("err = %v, want %q", s.Err, w)
				}
			}
			if got := f.startCalls == 1; got != tc.recovered {
				t.Fatalf("startup calls = %d", f.startCalls)
			}
			if f.ensureErr != nil || f.workErr != nil {
				if f.started.WorkFolder != "" || len(f.started.WritableRoots) != 0 || s.Work != "" {
					t.Fatalf("refused work folder was set: %+v", f.started)
				}
				if err := s.AdmitOriginal("/p/new"); !errors.Is(err, ErrWorkNotVerified) {
					t.Fatalf("registration with an unverified work folder: %v", err)
				}
			}
		})
	}
}

// TestHostStartSessions runs the real chain: EnsureWork, NewLauncher and
// Startup (recovery and the canary sandbox).
func TestHostStartSessions(t *testing.T) {
	if os.Getenv("SWITCHBOARD_HOST_TESTS") != "1" {
		t.Skip("host test: set SWITCHBOARD_HOST_TESTS=1 on a host with user systemd, prlimit and bwrap")
	}
	root := t.TempDir()
	sbHome := filepath.Join(root, "state")
	if err := os.Mkdir(sbHome, 0o700); err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(root, "original")
	if err := os.Mkdir(original, 0o700); err != nil {
		t.Fatal(err)
	}
	audit := func(r Recovered) { t.Logf("recovered %s: %s", r.Unit, r.Action) }

	t.Run("ready", func(t *testing.T) {
		work := filepath.Join(root, "work")
		t.Setenv("SWITCHBOARD_WORK", work)
		s := StartSessions(context.Background(), sbHome, []string{original}, audit)
		if s.Blocked() {
			t.Fatalf("blocked: %v", s.Err)
		}
		info, err := os.Stat(work)
		if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
			t.Fatalf("work folder: %v %v", info, err)
		}
		if s.Launcher.WorkFolder != work {
			t.Fatalf("launcher work folder = %q", s.Launcher.WorkFolder)
		}
	})
	t.Run("work inside home blocked", func(t *testing.T) {
		work := filepath.Join(sbHome, "work")
		t.Setenv("SWITCHBOARD_WORK", work)
		s := StartSessions(context.Background(), sbHome, nil, audit)
		if !s.Blocked() || s.Err == nil || !strings.Contains(s.Err.Error(), "overlaps the Switchboard home") {
			t.Fatalf("sessions = %+v", s)
		}
		if _, err := os.Lstat(work); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("refused work folder was created: %v", err)
		}
	})
	t.Run("work inside original blocked", func(t *testing.T) {
		work := filepath.Join(original, "work")
		t.Setenv("SWITCHBOARD_WORK", work)
		s := StartSessions(context.Background(), sbHome, []string{original}, audit)
		if !s.Blocked() || s.Err == nil || !strings.Contains(s.Err.Error(), "overlaps registered original 0") {
			t.Fatalf("sessions = %+v", s)
		}
		if _, err := os.Lstat(work); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("refused work folder was created: %v", err)
		}
	})
}
