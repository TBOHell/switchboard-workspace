package core

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var storeClock = func() time.Time { return time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC) }

func allowAll(...string) error { return nil }

func newTargetStore(t *testing.T) (*FileTargetStore, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "projects")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	s, err := OpenFileTargetStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func TestFileTargetStoreRoundTrip(t *testing.T) {
	s, dir := newTargetStore(t)
	a, b := t.TempDir(), t.TempDir()
	for _, st := range []StoredTarget{
		{ProjectID: "p2", TargetID: "docs", Path: a, RegisteredAt: storeClock()},
		{ProjectID: "p1", TargetID: "site", Path: b, RegisteredAt: storeClock()},
		{ProjectID: "p1", TargetID: "assets", Path: a, RegisteredAt: storeClock()},
		{ProjectID: "p1", TargetID: "site", Path: a, RegisteredAt: storeClock()}, // replaces
	} {
		if err := s.Put(st); err != nil {
			t.Fatal(err)
		}
	}
	reopened, err := OpenFileTargetStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.List()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"p1/assets=" + a, "p1/site=" + a, "p2/docs=" + a}
	if len(got) != len(want) {
		t.Fatalf("got %d records: %+v", len(got), got)
	}
	for i, st := range got {
		if s := st.ProjectID + "/" + st.TargetID + "=" + st.Path; s != want[i] || !st.RegisteredAt.Equal(storeClock()) {
			t.Fatalf("record %d = %+v, want %s", i, st, want[i])
		}
	}
	for _, p := range []string{filepath.Join(dir, "p1"), filepath.Join(dir, "p1", targetsFileName)} {
		info, err := os.Lstat(p)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			t.Fatalf("%s mode %v is not private", p, perm)
		}
	}
}

func TestFileTargetStoreSkipsNonRecords(t *testing.T) {
	s, dir := newTargetStore(t)
	for _, d := range []string{".hidden", "empty-project"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := s.List(); err != nil || len(got) != 0 {
		t.Fatalf("List = %v, %v", got, err)
	}
}

func TestFileTargetStoreRefusesBadRecords(t *testing.T) {
	good := func(dir string) string {
		return `{"schema":1,"project_id":"p","targets":[{"target_id":"t","path":"` + dir + `","registered_at":"2026-12-15T12:00:00Z"}]}`
	}
	cases := []struct {
		name  string
		setup func(t *testing.T, projects string)
	}{
		{"corrupt", func(t *testing.T, d string) { writeTargets(t, d, "p", "{not json") }},
		{"wrong project", func(t *testing.T, d string) { writeTargets(t, d, "q", good(t.TempDir())) }},
		{"wrong schema", func(t *testing.T, d string) {
			writeTargets(t, d, "p", strings.Replace(good(t.TempDir()), `"schema":1`, `"schema":2`, 1))
		}},
		{"unknown field", func(t *testing.T, d string) {
			writeTargets(t, d, "p", strings.Replace(good(t.TempDir()), `"schema":1`, `"schema":1,"extra":true`, 1))
		}},
		{"relative path", func(t *testing.T, d string) { writeTargets(t, d, "p", good("rel/dir")) }},
		{"bad target ID", func(t *testing.T, d string) {
			writeTargets(t, d, "p", strings.Replace(good(t.TempDir()), `"target_id":"t"`, `"target_id":"a/b"`, 1))
		}},
		{"duplicate", func(t *testing.T, d string) {
			dir := t.TempDir()
			entry := `{"target_id":"t","path":"` + dir + `","registered_at":"2026-12-15T12:00:00Z"}`
			writeTargets(t, d, "p", `{"schema":1,"project_id":"p","targets":[`+entry+`,`+entry+`]}`)
		}},
		{"symlinked file", func(t *testing.T, d string) {
			real := filepath.Join(t.TempDir(), "targets.json")
			if err := os.WriteFile(real, []byte(good(t.TempDir())), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(d, "p"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(real, filepath.Join(d, "p", targetsFileName)); err != nil {
				t.Fatal(err)
			}
		}},
		{"symlinked project folder", func(t *testing.T, d string) {
			other := t.TempDir()
			if err := os.WriteFile(filepath.Join(other, targetsFileName), []byte(good(t.TempDir())), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(other, filepath.Join(d, "p")); err != nil {
				t.Fatal(err)
			}
		}},
		{"shared project folder", func(t *testing.T, d string) {
			writeTargets(t, d, "p", good(t.TempDir()))
			if err := os.Chmod(filepath.Join(d, "p"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, dir := newTargetStore(t)
			tc.setup(t, dir)
			if got, err := s.List(); err == nil {
				t.Fatalf("List accepted a bad record: %+v", got)
			}
			if _, err := OpenTargets(allowAll, s, storeClock); err == nil {
				t.Fatal("a registry that cannot be read must not open")
			}
		})
	}
}

func writeTargets(t *testing.T, projects, project, body string) {
	t.Helper()
	d := filepath.Join(projects, project)
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, targetsFileName), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFileTargetStoreRefusesBadInput(t *testing.T) {
	if _, err := OpenFileTargetStore("relative"); err == nil {
		t.Fatal("relative store folder accepted")
	}
	shared := t.TempDir()
	if err := os.Chmod(shared, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenFileTargetStore(shared); err == nil {
		t.Fatal("a store folder others can read must be refused")
	}
	if _, err := OpenFileTargetStore(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("the store must not create its folder")
	}
	s, dir := newTargetStore(t)
	for _, st := range []StoredTarget{
		{ProjectID: "..", TargetID: "t", Path: "/x"},
		{ProjectID: ".p", TargetID: "t", Path: "/x"},
		{ProjectID: "a/b", TargetID: "t", Path: "/x"},
		{ProjectID: "p", TargetID: "", Path: "/x"},
		{ProjectID: "p", TargetID: "t", Path: "x"},
		{ProjectID: "p", TargetID: "t", Path: "/x/../y"},
	} {
		if err := s.Put(st); err == nil {
			t.Fatalf("Put accepted %+v", st)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("refused records left %d entries", len(entries))
	}
}

func TestTargetsSurviveRestart(t *testing.T) {
	s, dir := newTargetStore(t)
	targets, err := OpenTargets(allowAll, s, storeClock)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if _, err := targets.Register("p", "t", folder); err != nil {
		t.Fatal(err)
	}
	var admitted []string
	reopened, _ := OpenFileTargetStore(dir)
	restored, err := OpenTargets(func(p ...string) error { admitted = append(admitted, p...); return nil }, reopened, storeClock)
	if err != nil {
		t.Fatal(err)
	}
	if len(admitted) != 1 || admitted[0] != folder {
		t.Fatalf("restored folders must be admitted again: %v", admitted)
	}
	got, err := restored.Resolve("p", "t")
	if err != nil || got.Path != folder {
		t.Fatalf("Resolve = %+v, %v", got, err)
	}
	if st := restored.Status(); len(st) != 1 || st[0].State != TargetReady {
		t.Fatalf("Status = %+v", st)
	}
	if _, err := restored.Register("p", "t", t.TempDir()); err == nil {
		t.Fatal("a restored target must not move to another folder")
	}
}

func TestRestoredTargetUnavailable(t *testing.T) {
	cases := []struct {
		name   string
		change func(t *testing.T, folder string)
		admit  func(...string) error
		reason string
	}{
		{"folder removed", func(t *testing.T, f string) {
			if err := os.Remove(f); err != nil {
				t.Fatal(err)
			}
		}, allowAll, "no such file"},
		{"folder became Git", func(t *testing.T, f string) {
			if err := os.Mkdir(filepath.Join(f, ".git"), 0o700); err != nil {
				t.Fatal(err)
			}
		}, allowAll, "Git project"},
		{"folder swapped for symlink", func(t *testing.T, f string) {
			if err := os.Remove(f); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(t.TempDir(), f); err != nil {
				t.Fatal(err)
			}
		}, allowAll, ""},
		{"overlaps the work folder", func(*testing.T, string) {},
			func(...string) error { return errors.New("overlaps the work folder") }, "overlaps the work folder"},
		{"sessions blocked", func(*testing.T, string) {}, func(...string) error { return ErrWorkNotVerified }, ErrWorkNotVerified.Error()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, dir := newTargetStore(t)
			first, _ := OpenTargets(allowAll, s, storeClock)
			folder := filepath.Join(t.TempDir(), "target")
			if err := os.Mkdir(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			other := t.TempDir()
			if _, err := first.Register("p", "bad", folder); err != nil {
				t.Fatal(err)
			}
			if _, err := first.Register("p", "good", other); err != nil {
				t.Fatal(err)
			}
			tc.change(t, folder)
			admit := func(p ...string) error {
				if p[0] == other {
					return nil
				}
				return tc.admit(p...)
			}
			reopened, _ := OpenFileTargetStore(dir)
			restored, err := OpenTargets(admit, reopened, storeClock)
			if err != nil {
				t.Fatalf("one bad target must not stop the registry: %v", err)
			}
			if _, err := restored.Resolve("p", "bad"); !errors.Is(err, ErrTargetUnavailable) {
				t.Fatalf("Resolve of an unavailable target = %v", err)
			}
			if _, err := restored.Resolve("p", "good"); err != nil {
				t.Fatalf("the other target must stay usable: %v", err)
			}
			st := restored.Status()
			if len(st) != 2 || st[0].TargetID != "bad" || st[0].State != TargetUnavailable ||
				!strings.Contains(st[0].Reason, tc.reason) || st[1].State != TargetReady {
				t.Fatalf("Status = %+v", st)
			}
			if got, _ := reopened.List(); len(got) != 2 {
				t.Fatalf("an unavailable target must stay on record: %+v", got)
			}
		})
	}
}

func TestUnavailableTargetRecoversOnRegister(t *testing.T) {
	s, dir := newTargetStore(t)
	first, _ := OpenTargets(allowAll, s, storeClock)
	folder := t.TempDir()
	if _, err := first.Register("p", "t", folder); err != nil {
		t.Fatal(err)
	}
	refuse := true
	admit := func(...string) error {
		if refuse {
			return errors.New("overlaps the work folder")
		}
		return nil
	}
	reopened, _ := OpenFileTargetStore(dir)
	restored, _ := OpenTargets(admit, reopened, storeClock)
	if _, err := restored.Register("p", "t", folder); err == nil {
		t.Fatal("registering again must check the folder again")
	}
	if _, err := restored.Resolve("p", "t"); !errors.Is(err, ErrTargetUnavailable) {
		t.Fatalf("still unavailable: %v", err)
	}
	refuse = false
	if _, err := restored.Register("p", "t", folder); err != nil {
		t.Fatal(err)
	}
	if _, err := restored.Resolve("p", "t"); err != nil {
		t.Fatalf("a target that passes again must be usable: %v", err)
	}
}

type failingTargetStore struct{ putErr, listErr error }

func (f failingTargetStore) Put(StoredTarget) error        { return f.putErr }
func (f failingTargetStore) List() ([]StoredTarget, error) { return nil, f.listErr }

func TestTargetNotUsableWhenNotRecorded(t *testing.T) {
	targets, err := OpenTargets(allowAll, failingTargetStore{putErr: errors.New("disk full")}, storeClock)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := targets.Register("p", "t", t.TempDir()); err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("Register = %v", err)
	}
	if _, err := targets.Resolve("p", "t"); !errors.Is(err, ErrUnknownTarget) {
		t.Fatalf("a target that was not recorded must not be usable: %v", err)
	}
	if st := targets.Status(); len(st) != 0 {
		t.Fatalf("Status = %+v", st)
	}
	if _, err := OpenTargets(allowAll, failingTargetStore{listErr: errors.New("unreadable")}, storeClock); err == nil {
		t.Fatal("a registry that cannot be listed must not open")
	}
	if _, err := OpenTargets(allowAll, nil, storeClock); err == nil {
		t.Fatal("a durable registry needs a store")
	}
}

func TestRegisterRefusesUnstorableProjectID(t *testing.T) {
	s, _ := newTargetStore(t)
	targets, _ := OpenTargets(allowAll, s, storeClock)
	if _, err := targets.Register(".p", "t", t.TempDir()); err == nil {
		t.Fatal("a project ID that cannot name a folder must be refused")
	}
	if _, err := targets.Resolve(".p", "t"); !errors.Is(err, ErrUnknownTarget) {
		t.Fatalf("Resolve = %v", err)
	}
}
