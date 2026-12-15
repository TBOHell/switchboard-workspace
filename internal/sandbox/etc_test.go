//go:build linux && amd64

package sandbox

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// fakeEtc builds a fake host tree the way a distribution lays it out:
// resolv.conf is a relative link into /run/systemd/resolve and the CA
// bundle is a relative link into /etc/ca-certificates.
func fakeEtc(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"run/systemd/resolve/stub-resolv.conf":              "nameserver 127.0.0.53\n",
		"etc/hosts":                                         "127.0.0.1 localhost\n",
		"etc/ca-certificates/extracted/tls-ca-bundle.pem":   "-----BEGIN CERTIFICATE-----\n",
		"etc/nsswitch.conf":                                 "hosts: mymachines resolve files myhostname dns\n",
		"etc/shadow":                                        "secret\n",
		"home/user/.ssh/id_ed25519":                         "key\n",
		"usr/share/ca-certificates/trust-source/unused.crt": "x\n",
	}
	for p, data := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	links := map[string]string{
		"etc/resolv.conf":                   "../run/systemd/resolve/stub-resolv.conf",
		"etc/ssl/certs/ca-certificates.crt": "../../ca-certificates/extracted/tls-ca-bundle.pem",
	}
	for p, target := range links {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, full); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func replaceWithLink(t *testing.T, root, p, target string) {
	t.Helper()
	full := filepath.Join(root, p)
	if err := os.Remove(full); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, full); err != nil {
		t.Fatal(err)
	}
}

func snapshotMap(t *testing.T, root string) map[string]string {
	t.Helper()
	copies, err := snapshotEtc(root)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, c := range copies {
		if _, dup := out[c.dest]; dup {
			t.Fatalf("dest %s twice", c.dest)
		}
		if !etcDests[c.dest] {
			t.Fatalf("dest %s not on the fixed list", c.dest)
		}
		out[c.dest] = string(c.data)
	}
	return out
}

func TestSnapshotEtcFixedList(t *testing.T) {
	got := snapshotMap(t, fakeEtc(t))
	want := map[string]string{
		"/etc/resolv.conf":                   "nameserver 127.0.0.53\n",
		"/etc/hosts":                         "127.0.0.1 localhost\n",
		"/etc/ssl/certs/ca-certificates.crt": "-----BEGIN CERTIFICATE-----\n",
		"/etc/ssl/cert.pem":                  "-----BEGIN CERTIFICATE-----\n",
		"/etc/nsswitch.conf":                 fixedNsswitch,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d files, want %d: %v", len(got), len(want), got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestSnapshotEtcSkipsMissingHosts(t *testing.T) {
	root := fakeEtc(t)
	if err := os.Remove(filepath.Join(root, "etc/hosts")); err != nil {
		t.Fatal(err)
	}
	got := snapshotMap(t, root)
	if _, ok := got["/etc/hosts"]; ok || len(got) != 4 {
		t.Fatalf("missing hosts should be skipped: %v", got)
	}
}

func TestSnapshotEtcFallsBackToOtherCABundles(t *testing.T) {
	root := fakeEtc(t)
	if err := os.Remove(filepath.Join(root, "etc/ssl/certs/ca-certificates.crt")); err != nil {
		t.Fatal(err)
	}
	full := filepath.Join(root, "etc/pki/tls/certs/ca-bundle.crt")
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("pki bundle\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := snapshotMap(t, root)
	if got["/etc/ssl/certs/ca-certificates.crt"] != "pki bundle\n" || got["/etc/ssl/cert.pem"] != "pki bundle\n" {
		t.Fatalf("fallback bundle not used: %v", got)
	}
}

func TestSnapshotEtcRefusals(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, root string)
	}{
		{"resolv.conf missing", func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, "etc/resolv.conf")); err != nil {
				t.Fatal(err)
			}
		}},
		{"resolv.conf dangling", func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, "run/systemd/resolve/stub-resolv.conf")); err != nil {
				t.Fatal(err)
			}
		}},
		{"CA bundle missing", func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, "etc/ssl/certs/ca-certificates.crt")); err != nil {
				t.Fatal(err)
			}
		}},
		{"resolv.conf links into home", func(t *testing.T, root string) {
			replaceWithLink(t, root, "etc/resolv.conf", "../home/user/.ssh/id_ed25519")
		}},
		{"resolv.conf links elsewhere in run", func(t *testing.T, root string) {
			full := filepath.Join(root, "run/user/1000/bus")
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			replaceWithLink(t, root, "etc/resolv.conf", "../run/user/1000/bus")
		}},
		{"hosts links out of etc", func(t *testing.T, root string) {
			replaceWithLink(t, root, "etc/hosts", "../run/systemd/resolve/stub-resolv.conf")
		}},
		{"CA bundle links into home", func(t *testing.T, root string) {
			replaceWithLink(t, root, "etc/ssl/certs/ca-certificates.crt", "../../../home/user/.ssh/id_ed25519")
		}},
		{"link leaves the host tree", func(t *testing.T, root string) {
			replaceWithLink(t, root, "etc/hosts", "/proc/self/status")
		}},
		{"hosts is a directory", func(t *testing.T, root string) {
			p := filepath.Join(root, "etc/hosts")
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(p, 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"resolv.conf is a fifo", func(t *testing.T, root string) {
			p := filepath.Join(root, "run/systemd/resolve/stub-resolv.conf")
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mkfifo(p, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"CA bundle oversize", func(t *testing.T, root string) {
			p := filepath.Join(root, "etc/ca-certificates/extracted/tls-ca-bundle.pem")
			if err := os.WriteFile(p, bytes.Repeat([]byte("a"), etcFileMax+1), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := fakeEtc(t)
			c.mutate(t, root)
			if copies, err := snapshotEtc(root); err == nil {
				t.Fatalf("accepted: %d copies", len(copies))
			}
		})
	}
}

func TestSnapshotEtcAcceptsBundleAtTheCap(t *testing.T) {
	root := fakeEtc(t)
	p := filepath.Join(root, "etc/ca-certificates/extracted/tls-ca-bundle.pem")
	if err := os.WriteFile(p, bytes.Repeat([]byte("a"), etcFileMax), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := snapshotEtc(root); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotEtcNeverCopiesHostNsswitch(t *testing.T) {
	got := snapshotMap(t, fakeEtc(t))
	if strings.Contains(got["/etc/nsswitch.conf"], "resolve") || strings.Contains(got["/etc/nsswitch.conf"], "mymachines") {
		t.Fatalf("host nsswitch leaked: %q", got["/etc/nsswitch.conf"])
	}
}

func TestEtcFilesAreSealedAndNumbered(t *testing.T) {
	copies := []etcCopy{{dest: "/etc/hosts", data: []byte("a")}, {dest: "/etc/nsswitch.conf", data: []byte(fixedNsswitch)}}
	meta, files, err := etcFiles(copies, 9)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll(files)
	if len(meta) != 2 || meta[0] != (dataFile{fd: 9, dest: "/etc/hosts"}) || meta[1] != (dataFile{fd: 10, dest: "/etc/nsswitch.conf"}) {
		t.Fatalf("meta %+v", meta)
	}
	if _, err := files[1].Write([]byte("x")); err == nil {
		t.Fatal("sealed copy accepted a write")
	}
	if _, err := files[1].Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(files[1])
	if err != nil || string(data) != fixedNsswitch {
		t.Fatalf("copy holds %q, %v", data, err)
	}
}
