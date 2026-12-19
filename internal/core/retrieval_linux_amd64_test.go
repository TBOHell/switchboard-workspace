package core

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/library"
)

func TestOwnerRetrievalSocket(t *testing.T) {
	s, r, a, _ := referenceFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var reg library.Registry
	rev, err := s.RegisterText(ctx, &reg, r, a, library.AssetID{}, 0)
	requireReferenceOK(t, err)
	sock := filepath.Join(t.TempDir(), "runtime", "core.sock")
	server, err := healthipc.Listen(sock)
	requireReferenceOK(t, err)
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx) }()
	defer func() { cancel(); requireReferenceOK(t, <-done); requireReferenceOK(t, server.Close()) }()
	q := healthipc.ReferenceQuery{Project: r.ProjectID, Source: r.Source.Declaration.ID, Literal: "ph"}
	deny := func(query healthipc.ReferenceQuery) {
		t.Helper()
		got, err := healthipc.Retrieve(sock, query)
		if err == nil || err.Error() != "reference unavailable" || got != (healthipc.ReferenceResult{}) {
			t.Fatal(got, err)
		}
	}
	deny(q)
	bind := func(grants []agentops.PermissionGrant) {
		server.SetRetrieval(s.OwnerRetrieval(&reg, func(context.Context, string, string) (TextReference, agentops.SessionLifecycle, []agentops.PermissionGrant, error) {
			return r, a.session, grants, nil
		}, 5))
	}
	bind(a.grants)
	deny(q)
	needs, err := r.ReferenceConsent(a.session.SessionID, time.Now().Add(-time.Minute))
	requireReferenceOK(t, err)
	var grants []agentops.PermissionGrant
	for _, n := range needs {
		grants = append(grants, agentops.PermissionGrant{GrantID: n.Resource.Kind, SessionID: n.SessionID, ProjectID: n.ProjectID, ApprovedAt: n.At, Operation: n.Operation, Resource: n.Resource})
	}
	bind(grants)
	res, err := healthipc.Retrieve(sock, q)
	requireReferenceOK(t, err)
	if res.Match == nil || res.Match.Sequence != rev.Sequence || res.Match.Start != 2 || res.Excerpt != "" {
		t.Fatal(res)
	}
	q.Inspect = res.Match
	read, err := healthipc.Retrieve(sock, q)
	requireReferenceOK(t, err)
	if read.Excerpt != "alpha" {
		t.Fatal(read)
	}
	bad := q
	bad.Project = "other"
	deny(bad)
	bad = q
	bad.Source = "other"
	deny(bad)
	forged := *res.Match
	forged.End++
	bad = q
	bad.Inspect = &forged
	deny(bad)
	for i := range grants {
		revoked := append([]agentops.PermissionGrant(nil), grants...)
		revoked[i].RevokedAt = time.Now()
		bind(revoked)
		deny(q)
	}
	server.SetRetrieval(s.OwnerRetrieval(&reg, func(context.Context, string, string) (TextReference, agentops.SessionLifecycle, []agentops.PermissionGrant, error) {
		changed := r
		changed.Source.AuthorityVersion = "v2"
		return changed, a.session, grants, nil
	}, 5))
	deny(q)
}
