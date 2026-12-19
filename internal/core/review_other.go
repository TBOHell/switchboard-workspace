//go:build !(linux && amd64)

package core

import (
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// Reviews is unavailable on this platform: run changes exist only where
// the ADR-0028 sandbox runs (linux/amd64).
type Reviews struct{}

// NewReviews refuses on this platform.
func NewReviews(work, ownerID string, targets *Targets, store RunStore, applyDir string, limits staging.Limits) (*Reviews, error) {
	return nil, ErrReviewUnavailable
}

// Review refuses.
func (r *Reviews) Review(string) (ReviewResult, error) { return ReviewResult{}, ErrReviewUnavailable }

// Apply refuses.
func (r *Reviews) Apply(string, string) (staging.ApplyResult, error) {
	return staging.ApplyResult{}, ErrReviewUnavailable
}

func (*Reviews) UseProjectManifests(string, *library.Registry) error { return ErrReviewUnavailable }
