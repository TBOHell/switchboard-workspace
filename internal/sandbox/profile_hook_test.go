//go:build linux && amd64

package sandbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The session-folder hook runs with the folder created and locked, before
// anything starts; a refusing hook leaves no folder and nothing runs.
func TestRunOnDiskSessionFolderHook(t *testing.T) {
	s, err := Settings(ProfileStandard)
	if err != nil {
		t.Fatal(err)
	}
	sessionsIn := func(work string) []SessionFolder {
		t.Helper()
		got, err := ListSessionFolders(work)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("refusal", func(t *testing.T) {
		work := newWork(t)
		l := &Launcher{WorkFolder: work, diskLimits: &DiskLimits{SessionCap: 1 << 20, Interval: DefaultDiskLimits.Interval}}
		var seen []SessionFolder
		refuse := errors.New("record store refused")
		_, err := l.runOnDisk(context.Background(), nil, ProfileLaunch{
			Profile: ProfileStandard, Work: t.TempDir(), Command: []string{"/bin/true"},
			OnSessionFolder: func(sf SessionFolder) error {
				seen = append(seen, sf)
				if _, err := os.Stat(sf.Changes()); err != nil {
					t.Errorf("changes folder missing in hook: %v", err)
				}
				if _, err := sf.Lock(); !errors.Is(err, ErrSessionInUse) {
					t.Errorf("lock not held in hook: %v", err)
				}
				return refuse
			},
		}, s)
		if !errors.Is(err, refuse) || len(seen) != 1 {
			t.Fatalf("err=%v hook calls=%d", err, len(seen))
		}
		if got := sessionsIn(work); len(got) != 0 {
			t.Fatalf("refused session left folders %v", got)
		}
	})

	// Negative control: an accepting hook gets the same folder the run
	// would use; the run then fails to start on this bare launcher, and
	// the folder is removed as before.
	t.Run("accept", func(t *testing.T) {
		work := newWork(t)
		l := &Launcher{WorkFolder: work, diskLimits: &DiskLimits{SessionCap: 1 << 20, Interval: DefaultDiskLimits.Interval}}
		var seen []SessionFolder
		_, err := l.runOnDisk(context.Background(), nil, ProfileLaunch{
			Profile: ProfileStandard, Work: t.TempDir(), Command: []string{"/bin/true"},
			OnSessionFolder: func(sf SessionFolder) error {
				if got := sessionsIn(work); len(got) != 1 || got[0] != sf {
					t.Errorf("listed %v, hook got %v", got, sf)
				}
				seen = append(seen, sf)
				return nil
			},
		}, s)
		if err == nil || len(seen) != 1 {
			t.Fatalf("err=%v hook calls=%d", err, len(seen))
		}
		if filepath.Dir(seen[0].Dir()) != filepath.Join(work, "sessions") {
			t.Fatalf("folder %s outside work", seen[0].Dir())
		}
		if got := sessionsIn(work); len(got) != 0 {
			t.Fatalf("unstarted session left folders %v", got)
		}
	})
}

func TestListSessionFolders(t *testing.T) {
	work := newWork(t)
	if got, err := ListSessionFolders(work); err != nil || len(got) != 0 {
		t.Fatalf("empty work: %v %v", got, err)
	}
	a, err := NewSessionFolder(work)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(work, "sessions", "not-a-session"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := ListSessionFolders(work)
	if err != nil || len(got) != 1 || got[0] != a {
		t.Fatalf("got %v %v, want [%v]", got, err, a)
	}
}
