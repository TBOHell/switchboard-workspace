package core

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectcontext"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

// OwnerRead is a process-local consent for one registered text source.
// Only trusted Core may prepare or approve it. No grant is serialized.
// Revoke terminates even a pending request. A new consent needs a new session.
type OwnerRead struct {
	managed                              *intake
	mu                                   sync.Mutex
	owner, dir, project, asset, resource string
	registry                             *library.Registry
	session                              agentops.SessionLifecycle
	grants                               *agentops.InMemoryPermissionGrantStore
}

type ReadPrompt struct {
	Owner, Session, Project, Asset, Root, RelativePath, Resource string
}

// PrepareOwnerRead takes the authenticated local principal from Core, never IPC
// request fields. Asset uses the manifest's external 32-hex representation.
func PrepareOwnerRead(owner, dir, project, asset string, reg *library.Registry) (*OwnerRead, ReadPrompt, error) {
	return prepareRead(owner, dir, project, asset, reg, nil)
}

func prepareRead(owner, dir, project, asset string, reg *library.Registry, managed *intake) (*OwnerRead, ReadPrompt, error) {
	o := &OwnerRead{managed: managed, owner: owner, dir: dir, project: project, asset: asset, registry: reg}
	r, err := o.reference()
	if err != nil {
		return nil, ReadPrompt{}, err
	}
	o.resource, err = r.ResourceID()
	if err != nil {
		return nil, ReadPrompt{}, ErrNotAuthorized
	}
	id, err := identity.New()
	if err != nil {
		return nil, ReadPrompt{}, err
	}
	// Owner reads are not agent tasks. Don't fabricate an Entry Pack or task.
	o.session = agentops.SessionLifecycle{SessionID: identity.Text(id), ProjectID: project, State: agentops.SessionRequested, UpdatedAt: time.Now().UTC()}
	return o, o.prompt(r), nil
}

func (o *OwnerRead) prompt(r TextReference) ReadPrompt {
	return ReadPrompt{o.owner, o.session.SessionID, o.project, o.asset, r.Root.Path, r.Source.Declaration.RelativePath, o.resource}
}

func (o *OwnerRead) reference() (TextReference, error) {
	var zero TextReference
	if o.registry == nil {
		return zero, ErrNotAuthorized
	}
	m, err := readManifest(o.dir, o.project)
	if err != nil {
		return zero, ErrNotAuthorized
	}
	assets := m.Permissions.Assets
	if o.managed != nil {
		var version string
		assets, version, err = o.managed.managedChoices(o.owner, o.dir, o.project)
		if err != nil || version != m.version {
			return zero, ErrNotAuthorized
		}
	}
	for _, a := range assets {
		if a.ID != o.asset || o.managed == nil && !slices.Contains(a.Operations, "inspect") {
			continue
		}
		for _, root := range m.Roots {
			if root.ID != a.Root {
				continue
			}
			mode := "referenced"
			if o.managed != nil {
				mode = "managed"
				if o.managed.registry != o.registry || o.managed.target.ID != root.ID || o.managed.target.Path != root.Locator {
					return zero, ErrNotAuthorized
				}
			}
			current, id, err := (manifestPolicy{dir: o.dir}).authorizedRootMode(o.owner, o.project, root.Locator, mode)
			if err != nil || id != root.ID || current.version != m.version {
				return zero, ErrNotAuthorized
			}
			rev, ok := o.registry.Current(o.project, library.Location{RootID: id, RelativePath: a.Path})
			if !ok || fmt.Sprintf("%x", rev.Asset) != o.asset {
				return zero, ErrNotAuthorized
			}
			r := TextReference{ProjectID: o.project, Root: projectrecords.Root{ID: id, Path: root.Locator}, Source: projectcontext.SourceMetadata{AuthorityVersion: m.version, Declaration: projectrecords.SourceDeclaration{ID: a.ID, Kind: "referenced-text", RootID: id, RelativePath: a.Path}}}
			if o.managed != nil {
				r.Source.AuthorityVersion += fmt.Sprintf("/revision/%d", rev.Sequence)
			}
			key, err := r.ResourceID()
			if err != nil || o.resource != "" && key != o.resource {
				return zero, ErrNotAuthorized
			}
			return r, nil
		}
	}
	return zero, ErrNotAuthorized
}

// Approve must follow explicit owner confirmation of the unchanged prompt.
// Assemble the entire bundle privately before making any grant visible.
func (o *OwnerRead) Approve(ctx context.Context, p ReadPrompt) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.session.State != agentops.SessionRequested {
		return ErrNotAuthorized
	}
	r, err := o.reference()
	if err != nil || p != o.prompt(r) {
		o.stop()
		return ErrNotAuthorized
	}
	now := time.Now().UTC()
	needs, err := r.ReferenceConsent(o.session.SessionID, now)
	if err != nil {
		return err
	}
	store := agentops.NewInMemoryPermissionGrantStore()
	for _, n := range needs {
		if err := store.Add(ctx, agentops.PermissionGrant{GrantID: n.SessionID + "-" + n.Resource.Kind, SessionID: n.SessionID, ProjectID: n.ProjectID, Resource: n.Resource, Operation: n.Operation, ApprovedAt: now}); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, state := range []agentops.SessionState{agentops.SessionResolved, agentops.SessionPrepared, agentops.SessionRunning} {
		if err := o.session.Transition(state, now, "confirmed reference read"); err != nil {
			o.stop()
			return err
		}
	}
	o.grants = store
	return nil
}

func (o *OwnerRead) stop() {
	o.grants = nil
	if o.session.State != agentops.SessionCancelled {
		at := time.Now().UTC()
		if at.Before(o.session.UpdatedAt) {
			at = o.session.UpdatedAt
		}
		_ = o.session.Transition(agentops.SessionCancelled, at, "reference consent ended")
	}
}

func (o *OwnerRead) Revoke() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.stop()
}

// Resolve implements OwnerReference. A detected loss of authority ends the
// session even if the former manifest is later restored.
func (o *OwnerRead) Resolve(ctx context.Context, project, asset string) (TextReference, agentops.SessionLifecycle, []agentops.PermissionGrant, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var empty agentops.SessionLifecycle
	if o.grants == nil || o.project != project || o.asset != asset || ctx.Err() != nil {
		return TextReference{}, empty, nil, ErrNotAuthorized
	}
	r, err := o.reference()
	if err != nil {
		o.stop()
		return TextReference{}, empty, nil, ErrNotAuthorized
	}
	grants, err := o.grants.List(ctx, o.session.SessionID, project)
	if err != nil {
		return TextReference{}, empty, nil, err
	}
	session := o.session
	session.History = slices.Clone(session.History)
	return r, session, grants, nil
}
