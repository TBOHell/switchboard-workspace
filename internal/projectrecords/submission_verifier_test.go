package projectrecords

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSubmissionVerifierChecksProjectTaskActorAndDigest(t *testing.T) {
	projectRoot := privateDir(t, filepath.Join(t.TempDir(), "project"))
	sourcePath := filepath.Join(projectRoot, "record.md")
	if err := os.WriteFile(sourcePath, []byte("base"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := NewLoader([]Root{{ID: "project", Path: projectRoot}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	source, err := loader.Load(context.Background(), SourceDeclaration{
		ID: "source-1", Kind: "decision", RootID: "project", RelativePath: "record.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	staging := privateDir(t, filepath.Join(t.TempDir(), "staging"))
	submission, err := StageUpdate(context.Background(), loader, staging, StageRequest{
		ProjectID: "project-1", TaskID: "task-1", ActorID: "agent-1",
		Source: SourceDeclaration{ID: source.ID, Kind: source.Kind, RootID: source.RootID,
			RelativePath: source.RelativePath, ExpectedVersion: source.Version, ExpectedDigest: source.Digest},
		Candidate: []byte("candidate"), CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := NewSubmissionVerifier(staging)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifier.VerifyStagedSubmission(context.Background(), "project-1", "task-1", "agent-1",
		submission.Manifest.SubmissionID, submission.Manifest.CandidateDigest); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, project, task, actor, digest string
	}{
		{"wrong project", "project-2", "task-1", "agent-1", submission.Manifest.CandidateDigest},
		{"wrong task", "project-1", "task-2", "agent-1", submission.Manifest.CandidateDigest},
		{"wrong actor", "project-1", "task-1", "agent-2", submission.Manifest.CandidateDigest},
		{"wrong digest", "project-1", "task-1", "agent-1", "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := verifier.VerifyStagedSubmission(context.Background(), test.project, test.task, test.actor,
				submission.Manifest.SubmissionID, test.digest); err == nil {
				t.Fatal("mismatched staged submission identity must be rejected")
			}
		})
	}
	if err := verifier.VerifyStagedSubmission(nil, "project-1", "task-1", "agent-1",
		submission.Manifest.SubmissionID, submission.Manifest.CandidateDigest); err == nil {
		t.Fatal("nil context must be rejected")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := verifier.VerifyStagedSubmission(ctx, "project-1", "task-1", "agent-1",
		submission.Manifest.SubmissionID, submission.Manifest.CandidateDigest); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context error = %v", err)
	}
}
