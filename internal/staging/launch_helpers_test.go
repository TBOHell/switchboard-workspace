package staging

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

var testSnapshotLimits = SnapshotLimits{MaxEntries: 1000, MaxBytes: 1 << 20}

// launchBase records the launch base of lower for the test identity
// (testMeta's session, project and task; applyTarget).
func launchBase(t *testing.T, lower string) LaunchBase {
	t.Helper()
	m := testMeta()
	lb, err := RecordLaunchBase(lower, LaunchIdentity{Session: m.Session, Project: m.Project, Task: m.Task, Target: applyTarget}, testSnapshotLimits, testCreated)
	if err != nil {
		t.Fatal(err)
	}
	return lb
}

// staleSince compares the originals with base entries taken from lb.
func staleSince(t *testing.T, lb LaunchBase, lower string, base []BaseEntry) []string {
	t.Helper()
	root, err := lb.openLaunchRoot(lower)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(root)
	stale, err := checkBaseAt(root, base, lb.checkBudget())
	if err != nil {
		t.Fatal(err)
	}
	return stale
}

// privateDir is a fresh folder with the 0700 mode Core-owned folders need.
func privateDir(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	if err := os.Chmod(d, 0o700); err != nil {
		t.Fatal(err)
	}
	// Evidence copies keep read-only folder modes; restore owner access so
	// TempDir's removal (registered earlier, so run later) succeeds.
	t.Cleanup(func() {
		_ = filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err == nil && e.IsDir() {
				_ = os.Chmod(p, 0o700)
			}
			return nil
		})
	})
	return d
}
