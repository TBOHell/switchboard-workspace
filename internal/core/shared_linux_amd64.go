package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"
	"unicode/utf8"

	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// SharedRequest names the exact owner operation. The completed run's grants
// are never reused. Policy must check the owner against each project.
type SharedRequest struct {
	Owner, Project, RootPath, Submission string
	Asset                                library.AssetID
	Revision                             uint64
	Location                             library.Location
	Before, After                        [32]byte
}

// SharedPolicy is trusted Core configuration, never client input. AuthorizeInspection
// verifies owner read access and returns a canonical admitted root ID. AuthorizeReplacement returns the
// current nonempty policy/grant version only when the owner may read and
// replace this file and register its revision for this exact project.
// It must not call back into the registry or Reviews.
type SharedPolicy interface {
	AuthorizeInspection(owner string, target Target) (string, error)
	AuthorizeReplacement(SharedRequest) (string, error)
}

type sharedReview struct {
	registry *library.Registry
	policy   SharedPolicy
}

// RequireSharedReview configures a dedicated review service. No run handled
// by it can fall back to ordinary file approval on lookup or policy failure.
func (r *Reviews) RequireSharedReview(registry *library.Registry, policy SharedPolicy) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if registry == nil || policy == nil || r.shared != nil || r.manifests != nil {
		return ErrReviewUnavailable
	}
	r.shared = &sharedReview{registry, policy}
	return nil
}

type sharedPlan struct {
	Scope                          library.SharedScope
	Request                        SharedRequest
	OriginalVersion, StagedVersion string
	Policies                       []string
	Size                           int64
}

func (p sharedPlan) digest() (string, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

func (s *sharedReview) authorize(p sharedPlan) ([]string, error) {
	if mp, ok := s.policy.(manifestPolicy); ok {
		if err := mp.checkMembership(p.Scope); err != nil {
			return nil, err
		}
	}
	var versions []string
	for _, project := range p.Scope.Projects {
		req := p.Request
		req.Project = project
		version, err := s.policy.AuthorizeReplacement(req)
		if err != nil || version == "" || !utf8.ValidString(version) {
			return nil, ErrNotAuthorized
		}
		versions = append(versions, version)
	}
	return versions, nil
}

func (r *Reviews) planShared(v *reviewed, submission string) error {
	if len(v.sub.Changes) != 1 {
		return ErrNotApplicable
	}
	c := v.sub.Changes[0]
	if c.Kind != staging.Modified || c.Type != staging.File || !v.sub.Base[0].Present || v.sub.Base[0].Type != staging.File || c.Mode != v.sub.Base[0].Mode {
		return ErrNotApplicable
	}
	root := v.sharedRoot
	loc := library.Location{RootID: root, RelativePath: c.Path}
	scope, err := v.shared.registry.SharedScope(v.run.ProjectID, loc)
	if err != nil {
		return err
	}
	rev := scope.Status.Revision
	p := sharedPlan{Scope: scope, Size: c.Size, Request: SharedRequest{
		Owner: r.owner, Project: v.run.ProjectID, RootPath: v.target.Path, Submission: submission,
		Asset: rev.Asset, Revision: rev.Sequence, Location: loc, Before: rev.Observation.SHA256,
	}}
	hash, err := hex.DecodeString(c.SHA256)
	if err != nil || len(hash) != 32 {
		return ErrNotApplicable
	}
	copy(p.Request.After[:], hash)
	if p.Request.Before == p.Request.After {
		return ErrNotApplicable
	}
	p.Policies, err = v.shared.authorize(p)
	if err != nil {
		return err
	}
	original, err := captureText(filepath.Join(v.target.Path, c.Path), TextReference{})
	if err != nil {
		return err
	}
	staged, err := captureText(filepath.Join(v.folder.Changes(), c.Path), TextReference{})
	if err != nil {
		return err
	}
	a, b := original.Members[0], staged.Members[0]
	if a.SHA256 != p.Request.Before || a.Size != rev.Observation.Size || b.SHA256 != p.Request.After || b.Size != c.Size {
		return staging.ErrStale
	}
	p.OriginalVersion, p.StagedVersion = a.FileVersion, b.FileVersion
	v.plan = &p
	v.result.Changes[0].Projects = append([]string(nil), scope.Projects...)
	v.result.Changes[0].Asset = fmt.Sprintf("%x", rev.Asset)
	v.result.Changes[0].Revision = rev.Sequence
	v.result.Changes[0].Before = fmt.Sprintf("%x", p.Request.Before)
	v.result.Changes[0].After = c.SHA256
	v.result.Digest, err = p.digest()
	return err
}

func (r *Reviews) sharedWrite(v *reviewed) *staging.SharedWrite {
	if v.plan == nil {
		return nil
	}
	p := *v.plan
	return &staging.SharedWrite{Digest: v.result.Digest, Commit: func(write func() error) error {
		loc := p.Request.Location
		next := library.Observation{Location: loc, Size: p.Size, SHA256: p.Request.After, ObservedAt: time.Now().UTC()}
		return v.shared.registry.ApplyShared(v.run.ProjectID, p.Scope, next, func() error {
			root, err := v.shared.policy.AuthorizeInspection(r.owner, v.target)
			if err != nil || root != loc.RootID {
				return ErrNotAuthorized
			}
			p.Policies, err = v.shared.authorize(p)
			if err != nil {
				return err
			}
			digest, err := p.digest()
			if err != nil || digest != v.result.Digest {
				return ErrDigestMismatch
			}
			if err := verifyTextPath(filepath.Join(v.target.Path, loc.RelativePath), p.OriginalVersion); err != nil {
				return err
			}
			if err := verifyTextPath(filepath.Join(v.folder.Changes(), loc.RelativePath), p.StagedVersion); err != nil {
				return err
			}
			return write()
		})
	}}
}
