//go:build linux && amd64

package core

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// approvalLifetime is how long the approval Core records for `sb apply`
// stays valid. It is used at once, inside the same request.
const approvalLifetime = time.Minute

// Reviews lets the owner review a run's kept changes and apply them to a
// plain-file target (owner decisions 2026-12-16).
//
// A run's changes are sealed into a submission whose actor is the run
// ("run:<run-id>") and whose reviewer is the owner, so the rule that an
// actor cannot approve its own work still holds. `sb review` prints a short
// digest of that submission; typing it with `sb apply` over the owner-only
// socket is the owner's approval of exactly that content. Core seals the
// changes again at apply time and refuses if the digest differs: the
// changes or the originals moved on, and the owner must review again.
//
// Git targets are refused; their results will go through the Repository
// Manager. Each run is one submission revision, applied at most once: the
// staging journal records the outcome, and a later review or apply reports
// it.
type Reviews struct {
	shared      *sharedReview
	manifests   *manifestRouting
	work        string
	owner       string
	targets     *Targets
	store       RunStore
	journal     *journal.Journal
	lockDir     string
	evidenceDir string
	limits      staging.Limits
	now         func() time.Time

	mu sync.Mutex
}

// NewReviews wires review and apply. work is the checked work folder that
// holds session folders; applyDir is a Core-owned folder (created 0700 if
// missing) for the apply journal, locks and evidence.
func NewReviews(work, ownerID string, targets *Targets, store RunStore, applyDir string, limits staging.Limits) (*Reviews, error) {
	switch {
	case ownerID == "":
		return nil, ErrUnauthenticated
	case work == "" || targets == nil || store == nil:
		return nil, ErrReviewUnavailable
	case !filepath.IsAbs(applyDir) || filepath.Clean(applyDir) != applyDir:
		return nil, fmt.Errorf("apply folder must be an absolute clean path: %q", applyDir)
	}
	lockDir, evidenceDir := filepath.Join(applyDir, "locks"), filepath.Join(applyDir, "evidence")
	for _, d := range []string{applyDir, lockDir, evidenceDir} {
		if err := os.Mkdir(d, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("create apply folder: %w", err)
		}
		if err := checkPrivateDir(d); err != nil {
			return nil, fmt.Errorf("apply folder %s: %w", d, err)
		}
	}
	j, err := journal.Open(filepath.Join(applyDir, "journal.jsonl"))
	if err != nil {
		return nil, fmt.Errorf("apply journal: %w", err)
	}
	return &Reviews{work: work, owner: ownerID, targets: targets, store: store, journal: j,
		lockDir: lockDir, evidenceDir: evidenceDir, limits: limits, now: time.Now}, nil
}

// reviewed is one run's changes as Core sees them now. lock holds the
// session folder so nothing reuses or removes it meanwhile.
type reviewed struct {
	shared     *sharedReview
	sharedRoot string
	run        StoredRun
	target     Target
	folder     sandbox.SessionFolder
	lock       *sandbox.SessionLock
	result     ReviewResult
	sub        staging.Submission
	recorded   bool
	plan       *sharedPlan
}

func (v *reviewed) release() {
	if v != nil {
		v.lock.Release()
	}
}

// Review reports a run's kept changes, whether the originals moved on, and
// the short digest to apply them with. Nothing is written.
func (r *Reviews) Review(runID string) (ReviewResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, err := r.inspect(runID)
	if err != nil {
		return ReviewResult{}, err
	}
	v.release()
	return v.result, nil
}

// Apply writes a run's changes into its plain-file target if digest (at
// least ShortDigestLen lowercase hex characters) is the start of the
// digest of the changes as sealed now. A run already applied returns the
// recorded result with Replayed set.
func (r *Reviews) Apply(runID, digest string) (staging.ApplyResult, error) {
	if err := checkShortDigest(digest); err != nil {
		return staging.ApplyResult{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	v, err := r.inspect(runID)
	if err != nil {
		return staging.ApplyResult{}, err
	}
	defer v.release()
	if v.recorded {
		res := *v.result.Applied
		res.Replayed = true
		if res.Outcome != staging.OutcomeApplied {
			return res, fmt.Errorf("%w: an earlier apply of run %s ended %s", ErrNotApplicable, runID, res.Outcome)
		}
		return res, nil
	}
	switch {
	case v.result.Git:
		return staging.ApplyResult{}, fmt.Errorf("%w: %v", ErrNotApplicable, staging.ErrGitProject)
	case v.result.StaleReason != "":
		return staging.ApplyResult{}, fmt.Errorf("%w: %s", ErrNotApplicable, v.result.StaleReason)
	case len(v.result.Stale) > 0:
		return staging.ApplyResult{}, fmt.Errorf("%w: originals changed since the run started: %s",
			ErrNotApplicable, strings.Join(v.result.Stale, ", "))
	}
	full, err := v.sub.Digest()
	if err != nil {
		return staging.ApplyResult{}, err
	}
	if v.shared != nil {
		if v.plan == nil || digest != v.result.Digest {
			return staging.ApplyResult{}, ErrDigestMismatch
		}
	} else if !strings.HasPrefix(full, digest) {
		return staging.ApplyResult{}, ErrDigestMismatch
	}
	now := r.now()
	approval, err := staging.Approve(v.sub, r.owner, staging.ApplyOperation, v.run.TargetID, now, approvalLifetime)
	if err != nil {
		return staging.ApplyResult{}, err
	}
	res, err := staging.Apply(r.journal, staging.ApplyRequest{Shared: r.sharedWrite(v), Submission: v.sub, Approval: approval,
		Target: v.run.TargetID, Launch: *v.run.LaunchBase, Upper: v.folder.Changes(), Originals: v.target.Path,
		LockDir: r.lockDir, EvidenceDir: r.evidenceDir, Limits: r.limits, Now: now})
	if res.Evidence != "" {
		res.Evidence = filepath.Join(r.evidenceDir, res.Evidence)
	}
	return res, err
}

// inspect finds the run, locks its session folder and seals its changes.
// The caller holds r.mu and must release the result.
func (r *Reviews) inspect(runID string) (*reviewed, error) {
	run, err := r.find(runID)
	if err != nil {
		return nil, err
	}
	switch {
	case run.State != RunEnded && run.State != RunAbandoned:
		return nil, fmt.Errorf("%w: run %s is %s", ErrNotReviewable, runID, run.State)
	case run.FolderID == "" || run.LaunchBase == nil:
		return nil, fmt.Errorf("%w: run %s kept no changes on disk", ErrNotReviewable, runID)
	case run.Work != r.work:
		return nil, fmt.Errorf("%w: run %s kept its changes in another work folder (%s)", ErrNotReviewable, runID, run.Work)
	}
	target, err := r.targets.Resolve(run.ProjectID, run.TargetID)
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", runID, err)
	}
	folder := sandbox.SessionFolder{Work: r.work, ID: run.FolderID}
	lock, err := folder.Lock()
	switch {
	case errors.Is(err, sandbox.ErrSessionInUse):
		return nil, fmt.Errorf("%w: run %s's session folder is in use", ErrNotReviewable, runID)
	case errors.Is(err, syscall.ENOENT):
		return nil, fmt.Errorf("%w: run %s's session folder is gone", ErrNotReviewable, runID)
	case err != nil:
		return nil, fmt.Errorf("run %s: session folder: %w", runID, err)
	}
	v := &reviewed{run: run, target: target, folder: folder, lock: lock, result: ReviewResult{
		RunID: run.RunID, Project: run.ProjectID, Target: run.TargetID, Path: target.Path}}
	if err := r.seal(v); err != nil {
		v.release()
		return nil, err
	}
	return v, nil
}

func (r *Reviews) seal(v *reviewed) error {
	meta := runMeta(v.run)
	rec, ok, err := staging.RecordedApply(r.journal, meta.ID, meta.Revision)
	if errors.Is(err, staging.ErrIncomplete) {
		return fmt.Errorf("run %s: %w", v.run.RunID, err)
	}
	if err != nil {
		return fmt.Errorf("apply journal: %w", err)
	}
	if ok {
		v.recorded, v.result.Applied = true, &rec
		if rec.Evidence != "" {
			v.result.Applied.Evidence = filepath.Join(r.evidenceDir, rec.Evidence)
		}
		return nil
	}
	if err := r.routeReview(v); err != nil {
		return err
	}
	if v.shared != nil {
		v.sharedRoot, err = v.shared.policy.AuthorizeInspection(r.owner, v.target)
		if err != nil || v.sharedRoot == "" {
			return ErrNotAuthorized
		}
	}
	var sub staging.Submission
	var stale []string
	if r.manifests != nil && v.shared != nil {
		sub, stale, err = staging.InspectShared(v.folder.Changes(), v.target.Path, meta, *v.run.LaunchBase, r.limits, func(path string) error {
			return r.checkAssetInspection(v, path)
		})
	} else {
		sub, stale, err = staging.Inspect(v.folder.Changes(), v.target.Path, meta, *v.run.LaunchBase, r.limits)
	}
	if errors.Is(err, staging.ErrStale) {
		v.result.StaleReason = err.Error()
		return nil
	}
	if err != nil {
		return fmt.Errorf("run %s: %w", v.run.RunID, err)
	}
	v.sub = sub
	for _, c := range sub.Changes {
		v.result.Changes = append(v.result.Changes, ReviewChange{Path: c.Path, Kind: string(c.Kind), Type: string(c.Type), Size: c.Size})
		if touchesGit(c.Path) {
			v.result.Git = true
		}
	}
	v.result.TotalBytes = sub.TotalBytes
	v.result.Stale = stale
	if _, err := os.Lstat(filepath.Join(v.target.Path, ".git")); err == nil {
		v.result.Git = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("run %s: target: %w", v.run.RunID, err)
	}
	if !v.result.Git && len(stale) == 0 {
		full, err := sub.Digest()
		if err != nil {
			return err
		}
		if v.shared != nil {
			return r.planShared(v, full)
		}
		v.result.Digest = full[:ShortDigestLen]
	}
	return nil
}

func (r *Reviews) find(runID string) (StoredRun, error) {
	if !runIDPattern.MatchString(runID) {
		return StoredRun{}, fmt.Errorf("%w %q", ErrUnknownRun, runID)
	}
	runs, err := r.store.List()
	if err != nil {
		return StoredRun{}, fmt.Errorf("run records: %w", err)
	}
	for _, run := range runs {
		if run.RunID == runID {
			return run, nil
		}
	}
	return StoredRun{}, fmt.Errorf("%w %q", ErrUnknownRun, runID)
}

// runMeta is the submission identity for a run's changes. Every field
// comes from the run record, so sealing the same changes again gives the
// same digest: CreatedAt is when the run ended (or was found abandoned).
func runMeta(run StoredRun) staging.Meta {
	created := run.StartedAt
	switch {
	case run.EndedAt != nil:
		created = *run.EndedAt
	case run.RecoveredAt != nil:
		created = *run.RecoveredAt
	}
	return staging.Meta{ID: "run-" + run.RunID, Revision: 1, Project: run.ProjectID, Task: run.TaskID,
		Session: run.SessionID, Actor: "run:" + run.RunID, Created: created.UTC()}
}

func checkShortDigest(d string) error {
	if len(d) < ShortDigestLen || len(d) > 64 || strings.ToLower(d) != d {
		return fmt.Errorf("digest must be %d to 64 lowercase hex characters, as `sb review` prints it", ShortDigestLen)
	}
	if _, err := hex.DecodeString(d + d[:len(d)%2]); err != nil {
		return fmt.Errorf("digest must be %d to 64 lowercase hex characters, as `sb review` prints it", ShortDigestLen)
	}
	return nil
}

// touchesGit reports whether any component of p is .git, ignoring case.
func touchesGit(p string) bool {
	for _, part := range strings.Split(p, "/") {
		if strings.EqualFold(part, ".git") {
			return true
		}
	}
	return false
}
