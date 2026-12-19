package core

import (
	"errors"

	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// ShortDigestLen is how many hex characters of a submission digest `sb
// review` prints and `sb apply` needs. Twelve characters (48 bits) are
// enough to tell revisions apart; they are not a secret.
const ShortDigestLen = 12

var (
	// ErrUnknownRun means no run record has that ID.
	ErrUnknownRun = errors.New("unknown run")
	// ErrNotReviewable means the run has nothing Core can review: it is
	// still running, never started, or kept no changes on disk.
	ErrNotReviewable = errors.New("run has no changes to review")
	// ErrDigestMismatch means the digest typed with `sb apply` is not the
	// digest of the run's changes now. The changes or the originals moved
	// on after review; the owner must review again.
	ErrDigestMismatch = errors.New("digest does not match the run's changes now; review again")
	// ErrNotApplicable means the review found something that stops an
	// apply: an original changed since launch, or the originals folder was
	// replaced.
	ErrNotApplicable = errors.New("changes cannot be applied")
	// ErrReviewUnavailable means review and apply are not wired: the work
	// folder, target registry or run records are not open.
	ErrReviewUnavailable = errors.New("review and apply are unavailable")
)

// ReviewChange is one entry of a run's changes, as `sb review` lists it.
type ReviewChange struct {
	Asset    string   `json:"asset,omitempty"`
	Revision uint64   `json:"revision,omitempty"`
	Projects []string `json:"projects,omitempty"`
	Before   string   `json:"before,omitempty"`
	After    string   `json:"after,omitempty"`
	Path     string   `json:"path"`
	Kind     string   `json:"kind"`
	Type     string   `json:"type"`
	Size     int64    `json:"size,omitempty"`
}

// ReviewResult is what Core found for a run's kept changes.
//
// Digest is the short digest the owner types to apply exactly these
// changes. It is empty when nothing can be applied: an original moved on
// (Stale lists them, or StaleReason says the folder was replaced), the
// target is a Git project (Git), or an apply was already recorded
// (Applied).
type ReviewResult struct {
	RunID       string               `json:"run_id"`
	Project     string               `json:"project"`
	Target      string               `json:"target"`
	Path        string               `json:"path"`
	Changes     []ReviewChange       `json:"changes,omitempty"`
	TotalBytes  int64                `json:"total_bytes,omitempty"`
	Digest      string               `json:"digest,omitempty"`
	Stale       []string             `json:"stale,omitempty"`
	StaleReason string               `json:"stale_reason,omitempty"`
	Git         bool                 `json:"git,omitempty"`
	Applied     *staging.ApplyResult `json:"applied,omitempty"`
}
