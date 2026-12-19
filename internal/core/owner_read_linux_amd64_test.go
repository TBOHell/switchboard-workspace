package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/library"
)

func TestOwnerReadLifecycle(t *testing.T) {
	ctx := context.Background()
	s, r, a, _ := referenceFixture(t)
	reg := new(library.Registry)
	rev, err := s.RegisterText(ctx, reg, r, a, library.AssetID{}, 0)
	requireReferenceOK(t, err)
	asset := fmt.Sprintf("%x", rev.Asset)
	dir := t.TempDir()
	requireReferenceOK(t, os.Chmod(dir, 0700))
	requireReferenceOK(t, os.Mkdir(filepath.Join(dir, r.ProjectID), 0700))
	path := filepath.Join(dir, r.ProjectID, "project.json")
	raw := strings.NewReplacer("fixture-project", r.ProjectID, "/example/notes", r.Root.Path, strings.Repeat("0", 31)+"1", asset, "a.txt", "notes").Replace(manifestExample(t))
	write := func(body string) { t.Helper(); requireReferenceOK(t, os.WriteFile(path, []byte(body), 0600)) }
	write(raw)
	owner := fmt.Sprintf("uid:%d", os.Getuid())
	prepare := func() (*OwnerRead, ReadPrompt) {
		t.Helper()
		o, p, err := PrepareOwnerRead(owner, dir, r.ProjectID, asset, reg)
		requireReferenceOK(t, err)
		return o, p
	}
	if _, _, err := PrepareOwnerRead("someone", dir, r.ProjectID, asset, reg); err == nil {
		t.Fatal("foreign principal")
	}
	for _, tc := range []string{"revoke", "pending", "changed", "replay", "altered", "cancel", "lost", "other", "success"} {
		t.Run(tc, func(t *testing.T) {
			write(raw)
			o, p := prepare()
			retrieve := s.OwnerRetrieval(reg, o.Resolve, 100)
			q := healthipc.ReferenceQuery{Project: r.ProjectID, Source: asset, Literal: "alpha"}
			denied := func() {
				t.Helper()
				if res, err := retrieve(ctx, q); err == nil || res != (healthipc.ReferenceResult{}) {
					t.Fatal(res, err)
				}
			}
			denied()
			switch tc {
			case "pending":
				o.Revoke()
			case "changed":
				write(raw + " ")
			case "replay":
				_, p = prepare()
			case "altered":
				p.RelativePath = "other"
			case "cancel":
				cancelled, cancel := context.WithCancel(ctx)
				cancel()
				if o.Approve(cancelled, p) == nil {
					t.Fatal("cancelled approval")
				}
				denied()
				return
			default:
				requireReferenceOK(t, o.Approve(ctx, p))
				if o.Approve(ctx, p) == nil {
					t.Fatal("approved twice")
				}
				result, err := retrieve(ctx, q)
				if err != nil || result.Match == nil {
					t.Fatal(result, err)
				}
				q.Inspect = result.Match
				switch tc {
				case "revoke":
					o.Revoke()
					o.Revoke()
				case "lost":
					write(strings.Replace(raw, "active", "paused", 1))
					denied()
					write(raw)
				case "other":
					q.Project = "other"
				case "success":
					result, err = retrieve(ctx, q)
					if err != nil || result.Excerpt != "alpha" {
						t.Fatal(result, err)
					}
					return
				}
				denied()
				return
			}
			if o.Approve(ctx, p) == nil {
				t.Fatal("unexpected approval")
			}
			denied()
		})
	}
}

func TestOwnerDocumentState(t *testing.T) {
	ctx := context.Background()
	s, r, a, path := referenceFixture(t)
	reg := new(library.Registry)
	rev, err := s.RegisterText(ctx, reg, r, a, library.AssetID{}, 0)
	requireReferenceOK(t, err)
	asset := fmt.Sprintf("%x", rev.Asset)
	dir := t.TempDir()
	requireReferenceOK(t, os.Chmod(dir, 0700))
	requireReferenceOK(t, os.Mkdir(filepath.Join(dir, r.ProjectID), 0700))
	m := strings.NewReplacer("fixture-project", r.ProjectID, "/example/notes", r.Root.Path, strings.Repeat("0", 31)+"1", asset, "a.txt", "notes").Replace(manifestExample(t))
	manifest := filepath.Join(dir, r.ProjectID, "project.json")
	requireReferenceOK(t, os.WriteFile(manifest, []byte(m), 0600))
	o, p, err := PrepareOwnerRead(fmt.Sprintf("uid:%d", os.Getuid()), dir, r.ProjectID, asset, reg)
	requireReferenceOK(t, err)
	check := func(want string) {
		t.Helper()
		if got := s.checkOwnerDocument(ctx, o); got != want {
			t.Fatalf("state %q, want %q", got, want)
		}
		if current, ok := reg.Current(r.ProjectID, rev.Observation.Location); !ok || current != rev {
			t.Fatal("status changed revision")
		}
	}
	check("unavailable")
	requireReferenceOK(t, o.Approve(ctx, p))
	check("current")
	requireReferenceOK(t, os.WriteFile(path, []byte("bravo"), 0600))
	check("changed")
	requireReferenceOK(t, os.Rename(path, path+".held"))
	check("missing")
	requireReferenceOK(t, os.Symlink(path+".held", path))
	check("unavailable")
	requireReferenceOK(t, os.Rename(path, path+".link"))
	requireReferenceOK(t, os.WriteFile(path, []byte("alpha"), 0600))
	check("current")
	requireReferenceOK(t, os.WriteFile(manifest, []byte(strings.Replace(m, "active", "paused", 1)), 0600))
	check("unavailable")
	requireReferenceOK(t, os.Rename(path, path+".other"))
	check("unavailable")
}
