package staging

// Host test: a real bwrap user-namespace overlay writes the changes folder,
// then ReadChanges reads it with the production whiteout and xattr probes,
// and Apply writes it into the originals.
// Runs only with SWITCHBOARD_HOST_TESTS=1 and bwrap on PATH.

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
)

func TestHostReadChangesFromRealOverlay(t *testing.T) {
	if os.Getenv("SWITCHBOARD_HOST_TESTS") != "1" {
		t.Skip("host test: set SWITCHBOARD_HOST_TESTS=1 on a host with bwrap")
	}
	bwrap, err := exec.LookPath("bwrap")
	if err != nil {
		t.Skip("host test: bwrap not found")
	}
	root := t.TempDir()
	lower, upper, work := filepath.Join(root, "lower"), filepath.Join(root, "upper"), filepath.Join(root, "work")
	for _, d := range []string{upper, work} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { makeRemovable(work) })
	write(t, lower, "keep/a", "a\n", 0o644)
	write(t, lower, "keep/same", "s\n", 0o644)
	write(t, lower, "redo/old", "r\n", 0o644)
	write(t, lower, "mvdir/m", "m\n", 0o644)
	write(t, lower, "file", "f\n", 0o644)
	symlink(t, lower, "link", "keep/a")
	id := LaunchIdentity{Session: "s", Project: "p", Task: "t", Target: "p/originals"}
	lb, err := RecordLaunchBase(lower, id, testSnapshotLimits, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	script := `set -e
rm -rf redo; mkdir redo; echo n > redo/new
mv mvdir moved; mv file file2
echo x >> keep/a; chmod 600 keep/a
touch -d 2001-01-01 keep/same
rm link; ln -s keep/a link2`
	args := []string{"--unshare-all", "--die-with-parent",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib",
		"--symlink", "usr/lib64", "/lib64", "--proc", "/proc", "--dev", "/dev",
		"--overlay-src", lower, "--overlay", upper, work, "/w", "--chdir", "/w",
		"/usr/bin/sh", "-c", script}
	if out, err := exec.Command(bwrap, args...).CombinedOutput(); err != nil {
		t.Fatalf("bwrap overlay session failed: %v\n%s", err, out)
	}

	m, err := ReadChanges(upper, lower, Limits{MaxEntries: 100, MaxFileBytes: 1 << 20, MaxTotalBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"deleted file file",
		"added file file2",
		"modified file keep/a",
		"deleted symlink link",
		"added symlink link2",
		"added dir moved",
		"added file moved/m",
		"deleted dir mvdir",
		"added file redo/new",
		"deleted file redo/old",
	}
	if got := summary(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("manifest from a real overlay:\n got %q\nwant %q", got, want)
	}
	if got := readFile(t, filepath.Join(lower, "keep/a")); got != "a\n" {
		t.Fatalf("original was written: %q", got)
	}
	// Seal the real changes folder against the launch base and re-verify it
	// with the production probes; real whiteouts and opaque markers must read
	// back identically.
	meta := Meta{ID: "host-1", Revision: 1, Project: "p", Task: "t", Session: "s", Actor: "agent", Created: time.Now()}
	limits := Limits{MaxEntries: 100, MaxFileBytes: 1 << 20, MaxTotalBytes: 1 << 20}
	sub, err := Seal(upper, lower, meta, lb, limits)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyContent(upper, lower, sub, limits); err != nil {
		t.Fatalf("untouched real changes folder: %v", err)
	}

	// Apply the sealed submission to the originals with the production
	// probes; afterwards the real changes folder must describe no change.
	jdir := filepath.Join(root, "journal")
	if err := os.Mkdir(jdir, 0o700); err != nil {
		t.Fatal(err)
	}
	j, err := journal.Open(filepath.Join(jdir, "journal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	approval, err := Approve(sub, "owner", ApplyOperation, "p/originals", now, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	locks, evid := filepath.Join(root, "locks"), filepath.Join(root, "evidence")
	for _, d := range []string{locks, evid} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	res, err := Apply(j, ApplyRequest{Submission: sub, Approval: approval, Target: "p/originals", Launch: lb,
		Upper: upper, Originals: lower, LockDir: locks, EvidenceDir: evid, Limits: limits, Now: now})
	if err != nil || res.Applied != len(sub.Changes) {
		t.Fatalf("apply from a real overlay: %+v %v", res, err)
	}
	after, err := ReadChanges(upper, lower, limits)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Changes) != 0 {
		t.Fatalf("originals still differ after apply: %q", summary(after))
	}
	if got := readFile(t, filepath.Join(lower, "keep/a")); got != "a\nx\n" {
		t.Fatalf("applied keep/a = %q", got)
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// makeRemovable undoes the mode-000 directory the overlay leaves in its work
// folder, so t.TempDir cleanup can remove it.
func makeRemovable(dir string) {
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if info != nil && info.IsDir() {
			_ = os.Chmod(p, 0o700)
		}
		return nil
	})
}
