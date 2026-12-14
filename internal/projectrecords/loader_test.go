package projectrecords

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestLoadReadsOnlyDeclaredNestedRecord(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	recordPath := filepath.Join(root, "records", "instructions", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(recordPath), 0o700); err != nil {
		t.Fatal(err)
	}
	want := []byte("# Project instructions\nUse the local repository.\n")
	if err := os.WriteFile(recordPath, want, 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project-records", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	loaded, err := loader.Load(context.Background(), SourceDeclaration{
		ID: "instructions-main", Kind: "instruction", RootID: "project-records", RelativePath: "records/instructions/AGENTS.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(loaded.Content) != string(want) || loaded.Size != int64(len(want)) || loaded.Digest == "" || loaded.Version != "sha256:"+loaded.Digest {
		t.Fatalf("unexpected loaded record: %#v", loaded)
	}
	if loaded.Locator != "project-records/records/instructions/AGENTS.md" {
		t.Fatalf("unexpected locator: %q", loaded.Locator)
	}
}

func TestLoadRejectsTraversalAndNonCanonicalPaths(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	for _, path := range []string{"../outside.md", "records/../../outside.md", "/etc/passwd", "./records/card.md", "records//card.md", "records\\card.md"} {
		if _, err := loader.Load(context.Background(), SourceDeclaration{ID: "source", Kind: "start_card", RootID: "project", RelativePath: path}); !errors.Is(err, ErrUnsafePath) {
			t.Errorf("path %q error = %v, want ErrUnsafePath", path, err)
		}
	}
}

func TestLoadRejectsSymlinksAndSpecialFiles(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "linked-dir")); err != nil {
		t.Skip(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "record.fifo"), 0o600); err != nil {
		t.Skip(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	if _, err := loader.Load(context.Background(), SourceDeclaration{ID: "symlink", Kind: "instruction", RootID: "project", RelativePath: "linked-dir/secret.md"}); err == nil {
		t.Fatal("expected symlink path rejection")
	}
	if _, err := loader.Load(context.Background(), SourceDeclaration{ID: "fifo", Kind: "instruction", RootID: "project", RelativePath: "record.fifo"}); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("FIFO error = %v, want ErrUnsafePath", err)
	}
}

func TestLoadRejectsStaleExpectedVersionAndOversizedRecord(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	path := filepath.Join(root, "card.md")
	if err := os.WriteFile(path, []byte("current"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	if _, err := loader.Load(context.Background(), SourceDeclaration{ID: "card", Kind: "start_card", RootID: "project", RelativePath: "card.md"}); err == nil {
		t.Fatal("expected record over configured size limit to be rejected")
	}
	loader.Close()
	loader, err = NewLoader([]Root{{ID: "project", Path: root}}, 16)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	if _, err := loader.Load(context.Background(), SourceDeclaration{
		ID: "card", Kind: "start_card", RootID: "project", RelativePath: "card.md",
		ExpectedVersion: "sha256:" + strings.Repeat("0", 64),
	}); !errors.Is(err, ErrStaleSource) {
		t.Fatalf("stale version error = %v, want ErrStaleSource", err)
	}
}

func TestNewLoaderRejectsSymlinkOrWritableRoot(t *testing.T) {
	parent := t.TempDir()
	realRoot := privateDir(t, filepath.Join(parent, "real"))
	link := filepath.Join(parent, "link")
	if err := os.Symlink(realRoot, link); err != nil {
		t.Skip(err)
	}
	if _, err := NewLoader([]Root{{ID: "link", Path: link}}, 0); err == nil {
		t.Fatal("expected symlink root rejection")
	}
	writable := filepath.Join(parent, "writable")
	if err := os.Mkdir(writable, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(writable, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := NewLoader([]Root{{ID: "writable", Path: writable}}, 0); err == nil {
		t.Fatal("expected group/world-writable root rejection")
	}
}

func privateDir(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoaderCloseAndCancellationAreHonored(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	recordPath := filepath.Join(root, "record.md")
	if err := os.WriteFile(recordPath, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := loader.Load(ctx, SourceDeclaration{ID: "source", Kind: "instruction", RootID: "project", RelativePath: "record.md"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled load error = %v, want context.Canceled", err)
	}
	if err := loader.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := loader.Load(context.Background(), SourceDeclaration{ID: "source", Kind: "instruction", RootID: "project", RelativePath: "record.md"}); err == nil {
		t.Fatal("expected load from closed loader to fail")
	}
}

func TestLoadDeclaredPreservesOrderAndFailsClosed(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	for path, body := range map[string]string{"records/a.md": "alpha", "records/b.md": "bravo"} {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	declarations := []SourceDeclaration{
		{ID: "source-b", Kind: "decision", RootID: "project", RelativePath: "records/b.md"},
		{ID: "source-a", Kind: "instruction", RootID: "project", RelativePath: "records/a.md"},
	}
	records, err := loader.LoadDeclared(context.Background(), declarations)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].ID != "source-b" || records[1].ID != "source-a" {
		t.Fatalf("declared order was not preserved: %#v", records)
	}
	duplicate := []SourceDeclaration{declarations[0], declarations[0]}
	if loaded, err := loader.LoadDeclared(context.Background(), duplicate); err == nil || loaded != nil {
		t.Fatalf("duplicate declarations must fail without partial results: %#v %v", loaded, err)
	}
	stale := []SourceDeclaration{
		declarations[0],
		{ID: "source-a", Kind: "instruction", RootID: "project", RelativePath: "records/a.md", ExpectedVersion: "sha256:" + strings.Repeat("0", 64)},
	}
	if loaded, err := loader.LoadDeclared(context.Background(), stale); !errors.Is(err, ErrStaleSource) || loaded != nil {
		t.Fatalf("stale batch must fail closed without partial results: %#v %v", loaded, err)
	}
}
