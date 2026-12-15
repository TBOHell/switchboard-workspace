package core

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/home"
)

// realGuard builds the guard Core keeps after a successful startup check,
// using the real home.EnsureWork.
func realGuard(t *testing.T) (*workGuard, string, string) {
	t.Helper()
	base := t.TempDir()
	sbHome := filepath.Join(base, "switchboard")
	work := filepath.Join(base, "work")
	if err := os.Mkdir(sbHome, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := home.EnsureWork(work, sbHome, nil); err != nil {
		t.Fatalf("startup check: %v", err)
	}
	return &workGuard{work: work, home: sbHome, ensure: home.EnsureWork, original: home.CheckOriginal}, work, base
}

func TestAdmitRefusesWithoutStartupCheck(t *testing.T) {
	var s Sessions // guard nil: startup check failed or not on linux/amd64
	if err := s.AdmitOriginal(t.TempDir()); !errors.Is(err, ErrWorkNotVerified) {
		t.Fatalf("err = %v, want ErrWorkNotVerified", err)
	}
	g, _, _ := realGuard(t)
	if err := g.admit(); err == nil {
		t.Fatal("empty admission accepted")
	}
}

// Regression test 9: a folder overlapping the work folder is refused at
// registration, in either direction and through a symlink, and nothing is
// recorded. The negative control is a separate folder, which is accepted.
func TestAdmitRefusesOverlapWithWorkFolder(t *testing.T) {
	g, work, base := realGuard(t)

	inside := filepath.Join(work, "project")
	if err := os.Mkdir(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	outer := base // the work folder is inside this "original"
	link := filepath.Join(base, "link-to-work")
	if err := os.Symlink(work, link); err != nil {
		t.Fatal(err)
	}
	linkedInside := filepath.Join(link, "project")

	cases := map[string]string{
		"original_inside_work":    inside,
		"work_inside_original":    outer,
		"work_itself":             work,
		"symlink_to_work":         link,
		"through_symlink_to_work": linkedInside,
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			if err := g.admit(p); err == nil {
				t.Fatalf("%s accepted", p)
			}
		})
	}
	if len(g.originals) != 0 {
		t.Fatalf("refused folders were recorded: %v", g.originals)
	}

	// Negative control: an unrelated folder passes the same check.
	separate := filepath.Join(base, "separate")
	if err := os.Mkdir(separate, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := g.admit(separate); err != nil {
		t.Fatalf("separate folder refused: %v", err)
	}
	if len(g.originals) != 1 {
		t.Fatalf("accepted folder not recorded: %v", g.originals)
	}
}

func TestAdmitRefusesSwitchboardStorage(t *testing.T) {
	g, _, base := realGuard(t)
	inHome := filepath.Join(g.home, "projects")
	if err := os.Mkdir(inHome, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link-to-home")
	if err := os.Symlink(g.home, link); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{inHome, g.home, link} {
		if err := g.admit(p); err == nil {
			t.Fatalf("%s accepted", p)
		}
	}
	if len(g.originals) != 0 {
		t.Fatalf("refused folders were recorded: %v", g.originals)
	}
}

// Every admission re-runs the check with all earlier folders, and a
// refused batch leaves the earlier record unchanged.
func TestAdmitChecksAgainstEarlierRegistrations(t *testing.T) {
	var seen [][]string
	g := &workGuard{work: "/w", home: "/h", original: func(string, string) error { return nil }, ensure: func(_, _ string, originals []string) error {
		seen = append(seen, append([]string(nil), originals...))
		for _, o := range originals {
			if o == "/bad" {
				return errors.New("overlap")
			}
		}
		return nil
	}}
	if err := g.admit("/a"); err != nil {
		t.Fatal(err)
	}
	if err := g.admit("/b", "/bad"); err == nil {
		t.Fatal("batch with an overlapping folder accepted")
	}
	if err := g.admit("/c"); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"/a"}, {"/a", "/b", "/bad"}, {"/a", "/c"}}
	if len(seen) != len(want) {
		t.Fatalf("calls = %v", seen)
	}
	for i := range want {
		if len(seen[i]) != len(want[i]) {
			t.Fatalf("call %d = %v, want %v", i, seen[i], want[i])
		}
		for j := range want[i] {
			if seen[i][j] != want[i][j] {
				t.Fatalf("call %d = %v, want %v", i, seen[i], want[i])
			}
		}
	}
}
