package core

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectcontext"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

type referenceAccess struct {
	session agentops.SessionLifecycle
	grants  []agentops.PermissionGrant
	calls   int
	recheck func()
	final   func()
}

func (a *referenceAccess) ReferenceSession(context.Context) (agentops.SessionLifecycle, []agentops.PermissionGrant, error) {
	a.calls++
	if a.calls == 2 && a.recheck != nil {
		a.recheck()
	}
	if a.calls == 3 && a.final != nil {
		a.final()
	}
	return a.session, a.grants, nil
}
func requireReferenceOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func referenceFixture(t *testing.T) (Sessions, TextReference, *referenceAccess, string) {
	t.Helper()
	g, work, base := realGuard(t)
	root := filepath.Join(base, "original")
	requireReferenceOK(t, os.Mkdir(root, 0700))
	path := filepath.Join(root, "notes")
	requireReferenceOK(t, os.WriteFile(path, []byte("alpha"), 0600))
	r := TextReference{ProjectID: "p", Root: projectrecords.Root{ID: "root", Path: root}, Source: projectcontext.SourceMetadata{AuthorityVersion: "v1", Declaration: projectrecords.SourceDeclaration{ID: "n", Kind: "referenced-text", RootID: "root", RelativePath: "notes"}}}
	a := &referenceAccess{session: agentops.SessionLifecycle{SessionID: "s", ProjectID: "p", State: agentops.SessionRunning}}
	grantReference(t, r, a)
	return Sessions{guard: g, Work: work}, r, a, path
}
func grantReference(t *testing.T, r TextReference, a *referenceAccess) {
	id, err := r.ResourceID()
	requireReferenceOK(t, err)
	a.grants = nil
	for _, kind := range []string{"file", "asset"} {
		op := agentops.PermissionFileRead
		if kind == "asset" {
			op = agentops.PermissionAssetWrite
		}
		a.grants = append(a.grants, agentops.PermissionGrant{GrantID: kind, ProjectID: r.ProjectID, SessionID: "s", Operation: op, Resource: agentops.PermissionResource{Kind: kind, ID: id}, ApprovedAt: time.Now().Add(-time.Minute)})
	}
}
func TestRegisterText(t *testing.T) {
	s, r, a, path := referenceFixture(t)
	var reg library.Registry
	var rev library.Revision
	for i, body := range []string{"alpha", "alpha", "bravo", "alpha"} {
		requireReferenceOK(t, os.WriteFile(path, []byte(body), 0600))
		got, err := s.RegisterText(context.Background(), &reg, r, a, rev.Asset, rev.Sequence)
		requireReferenceOK(t, err)
		if got.Sequence != []uint64{1, 1, 2, 3}[i] || got.Observation.SHA256 != sha256.Sum256([]byte(body)) || i > 0 && got.Asset != rev.Asset {
			t.Fatal(got)
		}
		data, err := os.ReadFile(path)
		requireReferenceOK(t, err)
		if string(data) != body {
			t.Fatal("original modified")
		}
		rev = got
	}
	if len(s.guard.originals) != 1 {
		t.Fatal(s.guard.originals)
	}
}
func TestRegisterTextRefused(t *testing.T) {
	for _, tc := range []string{"file", "asset", "project", "authority", "path", "terminal", "revoked", "session", "work", "home", "link", "parent", "alias", "fifo", "large", "binary", "utf8", "digest", "rewrite", "replace", "delete", "escape", "final-change", "final-revoke", "cancel"} {
		t.Run(tc, func(t *testing.T) {
			s, r, a, path := referenceFixture(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			early := false
			switch tc {
			case "file":
				a.grants = a.grants[1:]
				early = true
			case "asset":
				a.grants = a.grants[:1]
				early = true
			case "project":
				r.ProjectID = "other"
				early = true
			case "authority":
				r.Source.AuthorityVersion = "v2"
				early = true
			case "path":
				r.Source.Declaration.RelativePath = "other"
				early = true
			case "terminal":
				a.session.State = "finished"
				early = true
			case "revoked":
				a.recheck = func() { a.grants[0].RevokedAt = time.Now() }
			case "session":
				a.recheck = func() { a.session.SessionID = "other" }
			case "work", "home":
				r.Root.Path = s.Work
				if tc == "home" {
					r.Root.Path = s.guard.home
				}
				requireReferenceOK(t, os.WriteFile(filepath.Join(r.Root.Path, "notes"), []byte("private"), 0600))
				grantReference(t, r, a)
			case "link", "fifo":
				requireReferenceOK(t, os.Remove(path))
				if tc == "link" {
					requireReferenceOK(t, os.Symlink("/etc/hosts", path))
				} else {
					requireReferenceOK(t, syscall.Mkfifo(path, 0600))
				}
			case "parent":
				requireReferenceOK(t, os.Symlink(r.Root.Path, r.Root.Path+"link"))
				r.Root.Path += "link"
				grantReference(t, r, a)
			case "alias":
				requireReferenceOK(t, os.Link(path, path+"alias"))
			case "large":
				requireReferenceOK(t, os.Truncate(path, projectrecords.MaxRecordBytes+1))
			case "binary":
				requireReferenceOK(t, os.WriteFile(path, []byte{0}, 0600))
			case "utf8":
				requireReferenceOK(t, os.WriteFile(path, []byte{255}, 0600))
			case "digest":
				r.Source.Declaration.ExpectedDigest = "stale"
			case "rewrite":
				a.recheck = func() { requireReferenceOK(t, os.WriteFile(path, []byte("delta"), 0600)) }
			case "replace":
				a.recheck = func() {
					requireReferenceOK(t, os.Rename(path, path+"old"))
					requireReferenceOK(t, os.WriteFile(path, []byte("alpha"), 0600))
				}
			case "delete":
				a.recheck = func() { requireReferenceOK(t, os.Remove(path)) }
			case "escape":
				r.Source.Declaration.RelativePath = "../notes"
			case "final-change":
				a.final = func() { requireReferenceOK(t, os.WriteFile(path, []byte("late"), 0600)) }
			case "final-revoke":
				a.final = func() { a.grants = nil }
			case "cancel":
				a.recheck = cancel
			}
			var reg library.Registry
			_, err := s.RegisterText(ctx, &reg, r, a, library.AssetID{}, 0)
			if err == nil {
				t.Fatal("accepted")
			}
			if early && (!errors.Is(err, ErrNotAuthorized) || len(s.guard.originals) > 0) {
				t.Fatalf("expected denial before admission, got %v", err)
			}
			if _, ok := reg.Current(r.ProjectID, library.Location{RootID: r.Root.ID, RelativePath: r.Source.Declaration.RelativePath}); ok {
				t.Fatal("published")
			}
		})
	}
}

func TestRegisterTextCannotExtendProjectGrant(t *testing.T) {
	s, ref, access, path := referenceFixture(t)
	ctx := context.Background()
	var reg library.Registry
	loc := library.Location{RootID: ref.Root.ID, RelativePath: ref.Source.Declaration.RelativePath}
	initial := library.Observation{Location: loc, SHA256: sha256.Sum256([]byte("alpha")), Size: 5, ObservedAt: time.Now()}
	rev, err := reg.Register("other", initial, library.AssetID{}, 0)
	requireReferenceOK(t, err)
	if _, err := s.RegisterText(ctx, &reg, ref, access, rev.Asset, rev.Sequence); !errors.Is(err, library.ErrConflict) {
		t.Fatal(err)
	}
	if _, ok := reg.Current(ref.ProjectID, loc); ok {
		t.Fatal("attached another project's asset")
	}
	// Model a trusted association racing the final check of a session write.
	var local library.Registry
	mine, err := local.Register(ref.ProjectID, initial, library.AssetID{}, 0)
	requireReferenceOK(t, err)
	access.calls = 0
	access.final = func() {
		_, err := local.Register("other", initial, mine.Asset, mine.Sequence)
		requireReferenceOK(t, err)
	}
	requireReferenceOK(t, os.WriteFile(path, []byte("bravo"), 0600))
	if _, err := s.RegisterText(ctx, &local, ref, access, mine.Asset, mine.Sequence); !errors.Is(err, library.ErrConflict) {
		t.Fatal(err)
	}
	for _, project := range []string{ref.ProjectID, "other"} {
		if got, ok := local.Current(project, loc); !ok || got != mine {
			t.Fatal(project, got)
		}
	}
}
