package core

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/library"
)

type editReview struct {
	Previous                                library.Revision
	Project, Session, Resource, FileVersion string
	SHA256                                  [32]byte
	Size                                    int64
}

type editReceipt struct {
	Review     editReview
	Registered library.Revision
}

func (e editReview) digest() string {
	b, _ := json.Marshal(e)
	return journal.Digest(b)
}

func editKey(old library.Revision) string {
	return fmt.Sprintf("revision/%s/%d", identity.Text(old.Asset), old.Sequence+1)
}

func verifiedHistory(records map[string]journal.Record, project string, original library.Revision, history []library.Revision) bool {
	if len(history) == 0 || history[0] != original {
		return false
	}
	for idx, next := range history[1:] {
		old := history[idx]
		rec := records[editKey(old)]
		var receipt editReceipt
		if rec.State != "completed" || json.Unmarshal(rec.Result, &receipt) != nil {
			return false
		}
		e := receipt.Review
		if e.digest() != rec.RequestDigest || e.Project != project || e.Previous != old || receipt.Registered != next || e.Size != next.Observation.Size || e.SHA256 != next.Observation.SHA256 {
			return false
		}
	}
	return true
}

// Caller holds the owner lock through validation and registration.
func (s Sessions) observeEdit(ctx context.Context, o *OwnerRead) (editReview, error) {
	var zero editReview
	if o.managed == nil || o.grants == nil || ctx.Err() != nil {
		return zero, ErrNotAuthorized
	}
	r, err := o.reference()
	if err != nil {
		o.stop()
		return zero, ErrNotAuthorized
	}
	grants, err := o.grants.List(ctx, o.session.SessionID, o.project)
	if err != nil {
		return zero, err
	}
	for _, need := range referenceReads(o.session.SessionID, o.project, o.resource, time.Now()) {
		d, err := agentops.ResolvePermission(o.session, grants, need)
		if err != nil || !d.Allowed {
			return zero, ErrNotAuthorized
		}
	}
	m, err := readManifest(o.dir, o.project)
	if err != nil {
		return zero, ErrNotAuthorized
	}
	for _, a := range m.Permissions.Assets {
		if a.ID == o.asset && !slices.Contains(a.Operations, "register_revision") {
			return zero, ErrNotAuthorized
		}
	}
	loc := library.Location{RootID: r.Root.ID, RelativePath: r.Source.Declaration.RelativePath}
	old, ok := o.registry.Current(o.project, loc)
	path := filepath.Join(r.Root.Path, loc.RelativePath)
	if !ok || s.AdmitOriginal(r.Root.Path) != nil || checkImportFolder(filepath.Dir(path)) != nil {
		return zero, ErrNotAuthorized
	}
	pass, err := captureText(path, r)
	if err != nil {
		return zero, err
	}
	member := pass.Members[0]
	if member.SHA256 == old.Observation.SHA256 {
		return zero, ErrNotAuthorized
	}
	if _, err = o.reference(); err != nil {
		o.stop()
		return zero, ErrNotAuthorized
	}
	return editReview{old, o.project, o.session.SessionID, o.resource, member.FileVersion, member.SHA256, member.Size}, nil
}

func (s Sessions) reviewEdit(ctx context.Context, o *OwnerRead) (editReview, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return s.observeEdit(ctx, o)
}

func (s Sessions) confirmEdit(ctx context.Context, o *OwnerRead, shown editReview) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	e, err := s.observeEdit(ctx, o)
	if err != nil || shown != e {
		return ErrNotAuthorized
	}
	old := e.Previous
	key := editKey(old)
	log := o.managed.log
	if _, fresh, err := log.Begin(key, e.digest()); err != nil || !fresh {
		return errImportReview
	}
	defer o.stop()
	loc := old.Observation.Location
	path := filepath.Join(o.managed.target.Path, loc.RelativePath)
	if _, err = o.reference(); err != nil || checkImportFolder(filepath.Dir(path)) != nil || verifyTextPath(path, e.FileVersion) != nil || ctx.Err() != nil {
		return errImportReview
	}
	rev, err := o.registry.RegisterForProject(o.project, library.Observation{Location: loc, SHA256: e.SHA256, Size: e.Size, ObservedAt: time.Now().UTC()}, old.Asset, old.Sequence)
	if err != nil {
		return errImportReview
	}
	raw, err := json.Marshal(editReceipt{e, rev})
	if err != nil {
		return errImportReview
	}
	_, err = log.Complete(key, raw)
	return err
}
