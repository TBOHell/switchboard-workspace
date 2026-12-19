package backup

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestCreateAndRestoreIntoNewRecoveryDirectory(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "project.json")
	if err := os.WriteFile(source, []byte(`{"project":"fixture"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(root, "snapshot.tar.gz")
	if err := Create(bundle, []Input{{SourcePath: source, ArchivePath: "records/project.json"}}); err != nil {
		t.Fatal(err)
	}
	recovery := filepath.Join(root, "recovery-001")
	manifest, err := Restore(bundle, recovery)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Version != formatVersion || len(manifest.Files) != 1 {
		t.Fatalf("unexpected manifest: %#v", manifest)
	}
	got, err := os.ReadFile(filepath.Join(recovery, "records", "project.json"))
	if err != nil || string(got) != `{"project":"fixture"}` {
		t.Fatalf("restored content = %q, %v", got, err)
	}
	if _, err := Restore(bundle, recovery); err == nil {
		t.Fatal("expected existing recovery target to be rejected")
	}
}

func TestRestoreRejectsTraversalAndChecksumTampering(t *testing.T) {
	if _, err := cleanArchivePath("../../outside"); err == nil {
		t.Fatal("expected traversal path rejection")
	}
	if _, err := cleanArchivePath("/absolute"); err == nil {
		t.Fatal("expected absolute path rejection")
	}
	if _, err := cleanArchivePath(`dir\file`); err == nil {
		t.Fatal("expected backslash path rejection")
	}
	root := t.TempDir()
	bundle := filepath.Join(root, "tampered.tar.gz")
	good := []byte("expected payload")
	sum := sha256.Sum256(good)
	manifest := Manifest{Version: formatVersion, CreatedAt: time.Now().UTC(), Files: []Entry{{Path: "data/item.txt", Size: int64(len(good)), SHA256: hex.EncodeToString(sum[:])}}}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(bundle)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tarw := tar.NewWriter(gz)
	writeEntry := func(name string, data []byte) {
		t.Helper()
		if err := tarw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(data)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tarw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	writeEntry(manifestName, manifestBytes)
	writeEntry("data/item.txt", []byte("tampered payload"))
	if err := tarw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(root, "recovery")
	if _, err := Restore(bundle, destination); err == nil {
		t.Fatal("expected checksum mismatch")
	}
	if _, err := os.Lstat(destination); !os.IsNotExist(err) {
		t.Fatalf("failed restore left destination behind: %v", err)
	}
}

func TestCreateRejectsSymlinkSource(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	link := filepath.Join(root, "link")
	if err := os.WriteFile(target, []byte("safe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if err := Create(filepath.Join(root, "backup.tar.gz"), []Input{{SourcePath: link, ArchivePath: "target"}}); err == nil {
		t.Fatal("expected symlink source to be rejected")
	}
}

func TestEnsureSafeParentRejectsSymlinkAndWritableParent(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "parent-link")
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if _, err := ensureSafeParent(filepath.Join(link, "backup.tar.gz")); err == nil {
		t.Fatal("expected symlink parent to be rejected")
	}
	writable := filepath.Join(root, "writable")
	if err := os.Mkdir(writable, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(writable, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureSafeParent(filepath.Join(writable, "backup.tar.gz")); err == nil {
		t.Fatal("expected group/world-writable parent to be rejected")
	}
}

func TestRestoreRejectsSymlinkAndSpecialBundlePaths(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.WriteFile(source, []byte("record"), 0o600); err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(root, "bundle.tar.gz")
	if err := Create(bundle, []Input{{SourcePath: source, ArchivePath: "record"}}); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "bundle-link")
	if err := os.Symlink(bundle, link); err != nil {
		t.Skip(err)
	}
	if _, err := Restore(link, filepath.Join(root, "recovery-link")); err == nil {
		t.Fatal("expected symlink bundle to be rejected")
	}
	fifo := filepath.Join(root, "bundle-fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skip(err)
	}
	if _, err := Restore(fifo, filepath.Join(root, "recovery-fifo")); err == nil {
		t.Fatal("expected special bundle path to be rejected")
	}
}

func TestCreateRestoreMultipleNestedRecords(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, "config.json")
	decision := filepath.Join(root, "decision.md")
	project := filepath.Join(root, "project.json")
	for path, data := range map[string]string{config: "config", decision: "decision", project: "project"} {
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bundle := filepath.Join(root, "multi.tar.gz")
	inputs := []Input{
		{SourcePath: config, ArchivePath: "records/config/config.json"},
		{SourcePath: decision, ArchivePath: "records/decisions/accepted.md"},
		{SourcePath: project, ArchivePath: "projects/project.json"},
	}
	if err := Create(bundle, inputs); err != nil {
		t.Fatal(err)
	}
	recovery := filepath.Join(root, "recovery")
	manifest, err := Restore(bundle, recovery)
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Files) != len(inputs) {
		t.Fatalf("restored manifest files = %d, want %d", len(manifest.Files), len(inputs))
	}
	for path, want := range map[string]string{
		"records/config/config.json":    "config",
		"records/decisions/accepted.md": "decision",
		"projects/project.json":         "project",
	} {
		got, err := os.ReadFile(filepath.Join(recovery, filepath.FromSlash(path)))
		if err != nil || string(got) != want {
			t.Fatalf("restored %s = %q, %v; want %q", path, got, err, want)
		}
	}
}

// writeBundleWithTrailer writes a valid one-file bundle, then appends trailer
// to the compressed stream after the tar end-of-archive marker.
func writeBundleWithTrailer(t *testing.T, bundle string, trailer []byte) {
	t.Helper()
	payload := []byte("expected payload")
	sum := sha256.Sum256(payload)
	manifest := Manifest{Version: formatVersion, CreatedAt: time.Now().UTC(), Files: []Entry{{Path: "data/item.txt", Size: int64(len(payload)), SHA256: hex.EncodeToString(sum[:])}}}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(bundle)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tarw := tar.NewWriter(gz)
	for _, e := range []struct {
		name string
		data []byte
	}{{manifestName, manifestBytes}, {"data/item.txt", payload}} {
		if err := tarw.WriteHeader(&tar.Header{Name: e.name, Mode: 0o600, Size: int64(len(e.data)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tarw.Write(e.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarw.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := gz.Write(trailer); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRestoreBoundsDataAfterArchive(t *testing.T) {
	cases := []struct {
		name    string
		trailer []byte
		wantErr bool
	}{
		{"no trailer", nil, false},
		{"record padding", make([]byte, 10240-1024), false},
		{"padding at limit", make([]byte, maxTrailingBytes), false},
		{"oversized zero payload", make([]byte, 64<<20), true},
		{"one byte over limit", make([]byte, maxTrailingBytes+1), true},
		{"non-zero trailer", []byte("hidden"), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bundle := filepath.Join(root, "bundle.tar.gz")
			writeBundleWithTrailer(t, bundle, tc.trailer)
			parent := filepath.Join(root, "restore")
			if err := os.Mkdir(parent, 0o700); err != nil {
				t.Fatal(err)
			}
			destination := filepath.Join(parent, "recovery")
			_, err := Restore(bundle, destination)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected restore to reject data after the archive")
				}
				left, readErr := os.ReadDir(parent)
				if readErr != nil {
					t.Fatal(readErr)
				}
				if len(left) != 0 {
					t.Fatalf("failed restore left %d entries behind, first %q", len(left), left[0].Name())
				}
				return
			}
			if err != nil {
				t.Fatalf("restore: %v", err)
			}
			if _, err := os.Stat(filepath.Join(destination, "data", "item.txt")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestIndependentInventory(t *testing.T) {
	base := t.TempDir()
	if err := os.Chmod(base, 0700); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(base, "source")
	if err := os.WriteFile(src, []byte("A"), 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("A"))
	a := Entry{"Library/a", 1, hex.EncodeToString(digest[:])}
	b := a
	b.Path = "knowledge/decision"
	inputs := []Input{{src, a.Path}, {src, b.Path}}
	expected := []Entry{b, a}
	archive := filepath.Join(base, "snapshot")
	if err := CreateChecked(archive, inputs, expected); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreChecked(archive, filepath.Join(base, "verified"), expected); err != nil {
		t.Fatal(err)
	}
	partial := filepath.Join(base, "partial")
	if err := Create(partial, inputs[:1]); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreChecked(partial, filepath.Join(base, "partial-out"), expected); err == nil {
		t.Fatal("accepted incomplete archive")
	}
	changed := b
	changed.SHA256 = a.SHA256[:63] + "Z"
	for _, bad := range [][]Entry{nil, {a}, {a, a}, {a, changed}} {
		out := filepath.Join(base, "refused")
		if err := CreateChecked(out, inputs, bad); err == nil {
			t.Fatal("created unexpected snapshot")
		}
		if _, err := RestoreChecked(archive, out, bad); err == nil {
			t.Fatal("accepted wrong coverage")
		}
		if _, err := os.Lstat(out); !os.IsNotExist(err) {
			t.Fatal("published invalid result")
		}
	}
	if err := os.WriteFile(src, []byte("B"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := CreateChecked(filepath.Join(base, "drift"), inputs, expected); err == nil {
		t.Fatal("accepted drift")
	}
}

type failedFinalization struct{ io.Writer }

func (failedFinalization) Close() error { return io.ErrUnexpectedEOF }

func TestSealFailureLeavesNoArchive(t *testing.T) {
	base := t.TempDir()
	if err := os.Chmod(base, 0700); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(base, "record")
	if err := os.WriteFile(src, []byte("A"), 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("A"))
	expected := []Entry{{"record", 1, hex.EncodeToString(digest[:])}}
	inputs := []Input{{src, "record"}}
	path := filepath.Join(base, "sealed")
	if err := SealChecked(path, inputs, expected, nil); err == nil {
		t.Fatal("missing encryption accepted")
	}
	err := SealChecked(path, inputs, expected, func(w io.Writer) (io.WriteCloser, error) {
		return failedFinalization{w}, nil
	})
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal("lost finalization failure", err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("published incomplete ciphertext")
	}
	if err := CreateChecked(path, inputs, expected); err != nil {
		t.Fatal(err)
	}
	if _, err := UnsealChecked(path, filepath.Join(base, "out"), expected, nil); err == nil {
		t.Fatal("plaintext fallback")
	}
}
