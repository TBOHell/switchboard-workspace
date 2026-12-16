//go:build !(linux && amd64)

package core

import (
	"context"
	"errors"

	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// OwnerRuns starts runs the owner typed. On this platform there is no
// sandbox, so it is never available.
type OwnerRuns struct{}

// NewOwnerRuns refuses: the ADR-0028 sandbox exists only for linux/amd64.
func NewOwnerRuns(s Sessions, ownerID string, targets *Targets, limits staging.SnapshotLimits, store RunStore) (*OwnerRuns, error) {
	return nil, errors.Join(ErrSessionsBlocked, s.Err)
}

// Run refuses.
func (o *OwnerRuns) Run(context.Context, OwnerRunRequest) (OwnerRunResult, error) {
	return OwnerRunResult{}, ErrSessionsBlocked
}
