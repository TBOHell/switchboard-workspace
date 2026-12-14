package projectrecords

import (
	"context"
	"errors"
	"strings"
)

// SubmissionVerifier adapts the private staging store to Agent Operations'
// staged-submission verification contract. It never changes submission state.
type SubmissionVerifier struct {
	StagingRoot string
}

func NewSubmissionVerifier(stagingRoot string) (*SubmissionVerifier, error) {
	if strings.TrimSpace(stagingRoot) == "" || strings.TrimSpace(stagingRoot) != stagingRoot {
		return nil, errors.New("canonical staging root is required")
	}
	return &SubmissionVerifier{StagingRoot: stagingRoot}, nil
}

// VerifyStagedSubmission checks the immutable manifest and candidate bytes before
// the Agent Operations review layer can record a review disposition.
func (verifier *SubmissionVerifier) VerifyStagedSubmission(ctx context.Context, projectID, taskID, actorID, submissionID, candidateDigest string) error {
	if verifier == nil || verifier.StagingRoot == "" {
		return errors.New("submission verifier is unavailable")
	}
	if ctx == nil {
		return errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if projectID == "" || taskID == "" || actorID == "" || candidateDigest == "" {
		return errors.New("project, task, actor and candidate digest are required")
	}
	submission, _, err := ReadSubmission(verifier.StagingRoot, submissionID)
	if err != nil {
		return err
	}
	manifest := submission.Manifest
	if manifest.ProjectID != projectID || manifest.TaskID != taskID ||
		manifest.ActorID != actorID || manifest.CandidateDigest != candidateDigest {
		return errors.New("staged submission identity or digest does not match the handoff artifact")
	}
	return nil
}
