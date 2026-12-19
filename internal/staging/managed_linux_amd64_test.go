package staging

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"
)

func TestManagedDestinationSafety(t *testing.T) {
	for _, mode := range []string{"symlink root", "public", "escape", "alias", "extra file", "replaced stage", "symlink target", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			base := t.TempDir()
			dir := filepath.Join(base, "library")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			switch mode {
			case "symlink root":
				link := filepath.Join(base, "link")
				must(os.Symlink(dir, link))
				dir = link
			case "public":
				must(os.Chmod(dir, 0755))
			}
			root, err := OpenManagedRoot(dir)
			if mode == "public" || mode == "symlink root" {
				if err == nil {
					root.Close()
					t.Fatal("opened unsafe root")
				}
				return
			}
			must(err)
			defer root.Close()
			name := "notes.md"
			pending := filepath.Join(dir, ".pending-id")
			target := filepath.Join(dir, "id")
			if mode == "escape" {
				name = "../outside"
			}
			if mode == "symlink target" {
				must(os.Symlink(base, target))
			}
			calls := 0
			err = PublishManaged(root, "id", name, []byte("body"), func() error {
				calls++
				if calls != 2 {
					return nil
				}
				switch mode {
				case "cancel":
					return os.ErrPermission
				case "alias":
					must(os.Link(filepath.Join(pending, name), filepath.Join(base, "link")))
				case "extra file":
					must(os.WriteFile(filepath.Join(pending, "extra"), nil, 0600))
				case "replaced stage":
					must(os.Rename(pending, pending+"-old"))
					must(os.Mkdir(pending, 0700))
				}
				return nil
			})
			if err == nil {
				t.Fatal("published unsafe stage")
			}
			if mode == "symlink target" {
				if dest, e := os.Readlink(target); e != nil || dest != base {
					t.Fatal("changed symlink")
				}
			} else if _, e := os.Lstat(target); !os.IsNotExist(e) {
				t.Fatal("unexpected destination", e)
			}
			if _, e := os.Lstat(filepath.Join(dir, "outside")); !os.IsNotExist(e) {
				t.Fatal("escaped staging")
			}
		})
	}
}

// Constrain only the child, so the kernel produces a real short write
// without consuming the host's disk or changing the parent test process.
func TestManagedShortWrite(t *testing.T) {
	if os.Getenv("SB_TEST_SHORT_WRITE") == "1" {
		dir := t.TempDir()
		if err := os.Chmod(dir, 0700); err != nil {
			t.Fatal(err)
		}
		root, err := OpenManagedRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		signal.Ignore(syscall.SIGXFSZ)
		var limit syscall.Rlimit
		if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Fatal(err)
		}
		limit.Cur = 3
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Fatal(err)
		}
		err = PublishManaged(root, "asset", "notes.md", []byte("sixsix"), func() error { return nil })
		if !errors.Is(err, syscall.EFBIG) {
			t.Fatal("expected file limit failure", err)
		}
		if _, err = os.Lstat(filepath.Join(dir, "asset")); !os.IsNotExist(err) {
			t.Fatal("partial file was published", err)
		}
		data, err := os.ReadFile(filepath.Join(dir, ".pending-asset", "notes.md"))
		if err != nil || string(data) != "six" {
			t.Fatal("missing short write evidence", err)
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestManagedShortWrite$")
	cmd.Env = append(os.Environ(), "SB_TEST_SHORT_WRITE=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}
