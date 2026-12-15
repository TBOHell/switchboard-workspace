//go:build linux && (amd64 || arm64)

package sandbox

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newWork(t *testing.T) string {
	t.Helper()
	work := filepath.Join(t.TempDir(), "work")
	if err := os.Mkdir(work, 0o700); err != nil {
		t.Fatal(err)
	}
	return work
}

func modeOf(t *testing.T, p string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode()
}

func TestNewSessionFolderLayout(t *testing.T) {
	work := newWork(t)
	s, err := NewSessionFolder(work)
	if err != nil {
		t.Fatal(err)
	}
	if !sessionIDPattern.MatchString(s.ID) {
		t.Fatalf("id %q", s.ID)
	}
	for _, p := range []string{filepath.Join(work, "sessions"), s.Dir(), s.Changes(), s.OverlayWork()} {
		if m := modeOf(t, p); !m.IsDir() || m.Perm() != 0o700 {
			t.Errorf("%s: mode %v, want private folder", strings.TrimPrefix(p, work), m)
		}
	}
	if s.Changes() != filepath.Join(work, "sessions", s.ID, "changes") || s.OverlayWork() != filepath.Join(work, "sessions", s.ID, "overlay") {
		t.Fatalf("paths %s %s", s.Changes(), s.OverlayWork())
	}
	o := s.Overlay("/orig", "/work")
	if o.Lower != "/orig" || o.Upper != s.Changes() || o.Work != s.OverlayWork() || o.Dest != "/work" {
		t.Fatalf("overlay %+v", o)
	}
	s2, err := NewSessionFolder(work)
	if err != nil {
		t.Fatal(err)
	}
	if s2.ID == s.ID {
		t.Fatal("two sessions got the same id")
	}
}

func TestNewSessionFolderRefusals(t *testing.T) {
	cases := map[string]struct {
		setup func(t *testing.T) string
		want  string
	}{
		"relative_work": {func(t *testing.T) string { return "work" }, "absolute clean"},
		"unclean_work":  {func(t *testing.T) string { return newWork(t) + "/." }, "absolute clean"},
		"missing_work":  {func(t *testing.T) string { return filepath.Join(t.TempDir(), "none") }, "open work folder"},
		"work_symlink": {func(t *testing.T) string {
			w := newWork(t)
			link := filepath.Join(t.TempDir(), "link")
			if err := os.Symlink(w, link); err != nil {
				t.Fatal(err)
			}
			return link
		}, "open work folder"},
		"work_not_private": {func(t *testing.T) string {
			w := newWork(t)
			if err := os.Chmod(w, 0o755); err != nil {
				t.Fatal(err)
			}
			return w
		}, "not private"},
		"sessions_symlink": {func(t *testing.T) string {
			w := newWork(t)
			if err := os.Symlink(t.TempDir(), filepath.Join(w, "sessions")); err != nil {
				t.Fatal(err)
			}
			return w
		}, "sessions folder"},
		"sessions_not_private": {func(t *testing.T) string {
			w := newWork(t)
			if err := os.Mkdir(filepath.Join(w, "sessions"), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(filepath.Join(w, "sessions"), 0o750); err != nil {
				t.Fatal(err)
			}
			return w
		}, "not private"},
		"sessions_file": {func(t *testing.T) string {
			w := newWork(t)
			if err := os.WriteFile(filepath.Join(w, "sessions"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			return w
		}, "sessions folder"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := NewSessionFolder(c.setup(t))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
		})
	}
}

// fillSession leaves the kinds of things a session and the kernel leave
// behind: nested files, a folder the owner cannot write, a mode-000
// folder, and symlinks pointing outside the session.
func fillSession(t *testing.T, s SessionFolder, outside string) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	c := s.Changes()
	must(os.MkdirAll(filepath.Join(c, "a", "b", "c"), 0o755))
	must(os.WriteFile(filepath.Join(c, "a", "b", "c", "f"), []byte("x"), 0o644))
	must(os.Mkdir(filepath.Join(c, "readonly"), 0o755))
	must(os.WriteFile(filepath.Join(c, "readonly", "g"), []byte("y"), 0o400))
	must(os.Chmod(filepath.Join(c, "readonly"), 0o500))
	must(os.Symlink(outside, filepath.Join(c, "link-dir")))
	must(os.Symlink(filepath.Join(outside, "keep"), filepath.Join(c, "link-file")))
	w := filepath.Join(s.OverlayWork(), "work")
	must(os.Mkdir(w, 0o700))
	must(os.WriteFile(filepath.Join(w, "h"), nil, 0o600))
	must(os.Chmod(w, 0))
}

func TestRemoveSessionFolder(t *testing.T) {
	work := newWork(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "keep"), []byte("k"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := NewSessionFolder(work)
	if err != nil {
		t.Fatal(err)
	}
	other, err := NewSessionFolder(work)
	if err != nil {
		t.Fatal(err)
	}
	fillSession(t, s, outside)
	if err := RemoveSessionFolder(s); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(s.Dir()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("session folder still there: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(outside, "keep")); err != nil || string(b) != "k" {
		t.Fatalf("file outside the session changed: %q %v", b, err)
	}
	if _, err := os.Stat(other.Changes()); err != nil {
		t.Fatalf("other session touched: %v", err)
	}
	if err := RemoveSessionFolder(s); err != nil {
		t.Fatalf("second remove: %v", err)
	}
}

func TestRemoveSessionFolderRefusals(t *testing.T) {
	t.Run("bad_id", func(t *testing.T) {
		work := newWork(t)
		for _, id := range []string{"", "..", "../x", "ABCDEF0123456789", "0123456789abcde", "0123456789abcdef/.."} {
			if err := RemoveSessionFolder(SessionFolder{Work: work, ID: id}); err == nil || !strings.Contains(err.Error(), "bad session id") {
				t.Errorf("id %q: err = %v", id, err)
			}
		}
	})
	t.Run("missing", func(t *testing.T) {
		work := newWork(t)
		if err := RemoveSessionFolder(SessionFolder{Work: work, ID: "0123456789abcdef"}); err != nil {
			t.Fatalf("no sessions folder: %v", err)
		}
		if _, err := NewSessionFolder(work); err != nil {
			t.Fatal(err)
		}
		if err := RemoveSessionFolder(SessionFolder{Work: work, ID: "0123456789abcdef"}); err != nil {
			t.Fatalf("no such session: %v", err)
		}
	})
	t.Run("session_symlink", func(t *testing.T) {
		work := newWork(t)
		if _, err := NewSessionFolder(work); err != nil {
			t.Fatal(err)
		}
		target := t.TempDir()
		if err := os.Chmod(target, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, "keep"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		id := "0123456789abcdef"
		if err := os.Symlink(target, filepath.Join(work, "sessions", id)); err != nil {
			t.Fatal(err)
		}
		if err := RemoveSessionFolder(SessionFolder{Work: work, ID: id}); err == nil {
			t.Fatal("removed through a symlinked session folder")
		}
		if _, err := os.Stat(filepath.Join(target, "keep")); err != nil {
			t.Fatalf("symlink target changed: %v", err)
		}
	})
	t.Run("in_use", func(t *testing.T) {
		work := newWork(t)
		s, err := NewSessionFolder(work)
		if err != nil {
			t.Fatal(err)
		}
		lock, err := s.Lock()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Lock(); !errors.Is(err, ErrSessionInUse) {
			t.Fatalf("second lock: %v", err)
		}
		if err := RemoveSessionFolder(s); !errors.Is(err, ErrSessionInUse) {
			t.Fatalf("remove while locked: %v", err)
		}
		if _, err := os.Stat(s.Changes()); err != nil {
			t.Fatalf("locked session changed: %v", err)
		}
		if err := lock.Release(); err != nil {
			t.Fatal(err)
		}
		if err := lock.Release(); err != nil {
			t.Fatalf("second release: %v", err)
		}
		if err := RemoveSessionFolder(s); err != nil {
			t.Fatalf("remove after release: %v", err)
		}
	})
}
