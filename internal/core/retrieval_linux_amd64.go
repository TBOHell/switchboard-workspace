package core

import (
	"context"
	"encoding/hex"
	"errors"
	"os"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

// ReferenceConsent describes one decision. It never issues or stores grants.
func (r TextReference) ReferenceConsent(session string, at time.Time) ([3]agentops.AuthorizationRequest, error) {
	id, err := r.ResourceID()
	if err != nil || session == "" || at.IsZero() {
		return [3]agentops.AuthorizationRequest{}, ErrNotAuthorized
	}
	return referenceReads(session, r.ProjectID, id, at), nil
}

func referenceReads(session, project, id string, at time.Time) [3]agentops.AuthorizationRequest {
	request := func(kind string, op agentops.PermissionOperation) agentops.AuthorizationRequest {
		return agentops.AuthorizationRequest{SessionID: session, ProjectID: project, Resource: agentops.PermissionResource{Kind: kind, ID: id}, Operation: op, At: at}
	}
	return [3]agentops.AuthorizationRequest{request("file", agentops.PermissionFileRead), request("asset", agentops.PermissionAssetRead), request("knowledge_record", agentops.PermissionKnowledgeRead)}
}

// OwnerReference resolves a logical source in current trusted Core state.
// Implementations must supply only the authenticated owner's active session.
type OwnerReference func(context.Context, string, string) (TextReference, agentops.SessionLifecycle, []agentops.PermissionGrant, error)

type boundRead struct {
	resolve                            OwnerReference
	project, source, resource, session string
}

func (b boundRead) ReferenceSession(ctx context.Context) (agentops.SessionLifecycle, []agentops.PermissionGrant, error) {
	r, s, g, err := b.resolve(ctx, b.project, b.source)
	id, e := r.ResourceID()
	if err != nil || e != nil || id != b.resource || s.SessionID != b.session {
		return agentops.SessionLifecycle{}, nil, ErrNotAuthorized
	}
	return s, g, nil
}

// OwnerRetrieval is opt-in. Source and session identity are pinned across
// search and inspection and checked again before publishing any content.
func (s Sessions) OwnerRetrieval(reg *library.Registry, resolve OwnerReference, excerptBytes int) healthipc.RetrievalFunc {
	return func(ctx context.Context, q healthipc.ReferenceQuery) (healthipc.ReferenceResult, error) {
		var zero healthipc.ReferenceResult
		if resolve == nil || reg == nil || excerptBytes <= 0 {
			return zero, ErrNotAuthorized
		}
		r, session, _, err := resolve(ctx, q.Project, q.Source)
		id, e := r.ResourceID()
		if err != nil || e != nil || session.SessionID == "" || r.ProjectID != q.Project || r.Source.Declaration.ID != q.Source {
			return zero, ErrNotAuthorized
		}
		access := boundRead{resolve, q.Project, q.Source, id, session.SessionID}
		hit, found, err := s.findReference(ctx, reg, r, access, q.Literal, nil)
		if err != nil {
			return zero, ErrNotAuthorized
		}
		if !found {
			if q.Inspect != nil {
				return zero, ErrNotAuthorized
			}
			return zero, nil
		}
		rev := hit.Revision
		citation := healthipc.Citation{Resource: id, Asset: identity.Text(rev.Asset), Sequence: rev.Sequence, SHA256: hex.EncodeToString(rev.Observation.SHA256[:]), Line: hit.Line, Start: hit.Start, End: hit.End}
		result := healthipc.ReferenceResult{Match: &citation}
		if q.Inspect != nil {
			if *q.Inspect != citation {
				return zero, ErrNotAuthorized
			}
			result.Excerpt, err = s.inspectReference(ctx, reg, r, access, hit, excerptBytes)
			if err != nil {
				return zero, ErrNotAuthorized
			}
		}
		return result, nil
	}
}

// checkOwnerDocument reports only the last verified state of a consented
// source. A denied read must not reveal whether the source exists.
func (s Sessions) checkOwnerDocument(ctx context.Context, o *OwnerRead) string {
	if o == nil || ctx.Err() != nil {
		return "unavailable"
	}
	r, session, _, err := o.Resolve(ctx, o.project, o.asset)
	if err != nil {
		return "unavailable"
	}
	access := boundRead{o.Resolve, o.project, o.asset, o.resource, session.SessionID}
	_, _, err = s.currentText(ctx, o.registry, r, access, nil)
	switch {
	case ctx.Err() != nil:
		return "unavailable"
	case err == nil:
		return "current"
	case errors.Is(err, projectrecords.ErrStaleSource):
		return "changed"
	case errors.Is(err, os.ErrNotExist):
		return "missing"
	default:
		return "unavailable"
	}
}
