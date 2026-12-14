package projectrecords

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStageUpdateCreatesSeparateVerifiedSubmission(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	sourcePath := filepath.Join(root, "records", "route.md")
	if err := os.MkdirAll(filepath.Dir(sourcePath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sourcePath, []byte("original route\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	source, err := loader.Load(context.Background(), SourceDeclaration{ID: "route-1", Kind: "route", RootID: "project", RelativePath: "records/route.md"})
	if err != nil {
		t.Fatal(err)
	}
	staging := privateDir(t, filepath.Join(t.TempDir(), "switchboard", "staging"))
	request := StageRequest{
		ProjectID: "project-1", TaskID: "task-1", ActorID: "human-1", AuthorityVersion: "git:commit-123",
		Source:    SourceDeclaration{ID: source.ID, Kind: source.Kind, RootID: source.RootID, RelativePath: source.RelativePath, ExpectedVersion: source.Version, ExpectedDigest: source.Digest},
		Candidate: []byte("proposed route\n"),
		CreatedAt: time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
	}
	submission, err := StageUpdate(context.Background(), loader, staging, request)
	if err != nil {
		t.Fatal(err)
	}
	if submission.Manifest.State != "staged" || submission.Manifest.BaseDigest != source.Digest ||
		submission.Manifest.BaseVersion != source.Version || submission.Manifest.BaseAuthorityVersion != "git:commit-123" ||
		submission.Manifest.CandidateDigest == source.Digest {
		t.Fatalf("unexpected staged manifest: %#v", submission.Manifest)
	}
	loaded, candidate, err := ReadSubmission(staging, submission.Manifest.SubmissionID)
	if err != nil {
		t.Fatal(err)
	}
	if string(candidate) != "proposed route\n" || loaded.Manifest.CandidateDigest != submission.Manifest.CandidateDigest {
		t.Fatalf("staged candidate verification mismatch: %#v %q", loaded.Manifest, candidate)
	}
	original, err := os.ReadFile(sourcePath)
	if err != nil || string(original) != "original route\n" {
		t.Fatalf("authoritative source was modified: %q %v", original, err)
	}
}

func TestStageUpdateRefusesStaleBaseAndNoOp(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	sourcePath := filepath.Join(root, "record.md")
	if err := os.WriteFile(sourcePath, []byte("base"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	source, err := loader.Load(context.Background(), SourceDeclaration{ID: "source-1", Kind: "decision", RootID: "project", RelativePath: "record.md"})
	if err != nil {
		t.Fatal(err)
	}
	staging := privateDir(t, filepath.Join(t.TempDir(), "staging"))
	request := StageRequest{
		ProjectID: "project-1", TaskID: "task-1", ActorID: "human-1",
		Source:    SourceDeclaration{ID: source.ID, Kind: source.Kind, RootID: source.RootID, RelativePath: source.RelativePath, ExpectedVersion: source.Version, ExpectedDigest: source.Digest},
		Candidate: []byte("base"), CreatedAt: time.Now().UTC(),
	}
	if _, err := StageUpdate(context.Background(), loader, staging, request); !errors.Is(err, ErrNoChange) {
		t.Fatalf("no-op stage error = %v, want ErrNoChange", err)
	}
	if err := os.WriteFile(sourcePath, []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	request.Candidate = []byte("proposed")
	if _, err := StageUpdate(context.Background(), loader, staging, request); !errors.Is(err, ErrStaleSource) {
		t.Fatalf("stale base error = %v, want ErrStaleSource", err)
	}
}

func TestReadSubmissionRejectsInvalidIDAndStagingRoot(t *testing.T) {
	staging := privateDir(t, filepath.Join(t.TempDir(), "staging"))
	if _, _, err := ReadSubmission(staging, "../escape"); err == nil {
		t.Fatal("expected invalid submission ID rejection")
	}
	link := filepath.Join(t.TempDir(), "stage-link")
	if err := os.Symlink(staging, link); err != nil {
		t.Skip(err)
	}
	if _, _, err := openPrivateStageRoot(link); err == nil {
		t.Fatal("expected symlink staging root rejection")
	}
}

func TestReadSubmissionDetectsCandidateTampering(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	sourcePath := filepath.Join(root, "record.md")
	if err := os.WriteFile(sourcePath, []byte("base"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	base, err := loader.Load(context.Background(), SourceDeclaration{ID: "source", Kind: "decision", RootID: "project", RelativePath: "record.md"})
	if err != nil {
		t.Fatal(err)
	}
	staging := privateDir(t, filepath.Join(t.TempDir(), "staging"))
	submission, err := StageUpdate(context.Background(), loader, staging, StageRequest{
		ProjectID: "project-1", TaskID: "task-1", ActorID: "human-1",
		Source:    SourceDeclaration{ID: base.ID, Kind: base.Kind, RootID: base.RootID, RelativePath: base.RelativePath, ExpectedVersion: base.Version, ExpectedDigest: base.Digest},
		Candidate: []byte("candidate"), CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(submission.CandidatePath, []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadSubmission(staging, submission.Manifest.SubmissionID); err == nil {
		t.Fatal("expected candidate tampering to be detected")
	}
}

func TestStageUpdateRequiresExplicitBaseVersion(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	sourcePath := filepath.Join(root, "record.md")
	if err := os.WriteFile(sourcePath, []byte("base"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	staging := privateDir(t, filepath.Join(t.TempDir(), "staging"))
	_, err = StageUpdate(context.Background(), loader, staging, StageRequest{
		ProjectID: "project-1", TaskID: "task-1", ActorID: "human-1",
		Source:    SourceDeclaration{ID: "source", Kind: "decision", RootID: "project", RelativePath: "record.md"},
		Candidate: []byte("candidate"), CreatedAt: time.Now().UTC(),
	})
	if err == nil {
		t.Fatal("expected stage update without a base version/digest to be rejected")
	}
}

func TestReadSubmissionRequiresPrivateSubmissionFiles(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	sourcePath := filepath.Join(root, "record.md")
	if err := os.WriteFile(sourcePath, []byte("base"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	base, err := loader.Load(context.Background(), SourceDeclaration{ID: "source", Kind: "decision", RootID: "project", RelativePath: "record.md"})
	if err != nil {
		t.Fatal(err)
	}
	staging := privateDir(t, filepath.Join(t.TempDir(), "staging"))
	submission, err := StageUpdate(context.Background(), loader, staging, StageRequest{
		ProjectID: "project-1", TaskID: "task-1", ActorID: "human-1",
		Source:    SourceDeclaration{ID: base.ID, Kind: base.Kind, RootID: base.RootID, RelativePath: base.RelativePath, ExpectedVersion: base.Version, ExpectedDigest: base.Digest},
		Candidate: []byte("candidate"), CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(submission.CandidatePath, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadSubmission(staging, submission.Manifest.SubmissionID); err == nil {
		t.Fatal("expected non-private candidate file to be rejected")
	}
}

func TestStageManifestKeepsAuthorityRevisionSeparateFromContentVersion(t *testing.T) {
	root := privateDir(t, filepath.Join(t.TempDir(), "project"))
	sourcePath := filepath.Join(root, "record.md")
	if err := os.WriteFile(sourcePath, []byte("base content"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	base, err := loader.Load(context.Background(), SourceDeclaration{ID: "decision-1", Kind: "decision", RootID: "project", RelativePath: "record.md"})
	if err != nil {
		t.Fatal(err)
	}
	staging := privateDir(t, filepath.Join(t.TempDir(), "staging"))
	submission, err := StageUpdate(context.Background(), loader, staging, StageRequest{
		ProjectID:        "project-1",
		TaskID:           "task-1",
		ActorID:          "human-1",
		AuthorityVersion: "git:abc123",
		Source: SourceDeclaration{
			ID: base.ID, Kind: base.Kind, RootID: base.RootID, RelativePath: base.RelativePath,
			ExpectedVersion: base.Version, ExpectedDigest: base.Digest,
		},
		Candidate: []byte("proposed content"),
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if submission.Manifest.BaseVersion != base.Version || submission.Manifest.BaseDigest != base.Digest ||
		submission.Manifest.BaseAuthorityVersion != "git:abc123" {
		t.Fatalf("base content and authority revisions were conflated: %#v", submission.Manifest)
	}
}
