package core

import (
	"context"
	"fmt"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"os"
	"path/filepath"
	"testing"
)

func TestManagedRevision(t *testing.T) {
	ctx := context.Background()
	s, r, _, file := referenceFixture(t)
	requireReferenceOK(t, os.Rename(file, file+".md"))
	r.Source.Declaration.RelativePath = "notes.md"
	base := t.TempDir()
	reg := new(library.Registry)
	imp := trialIntake(t, s, r, base, reg)
	dir := filepath.Join(base, "projects")
	trialDestination(t, imp, dir)
	plan, _, err := imp.preview(ctx, library.AssetID{})
	requireReferenceOK(t, err)
	first, err := imp.commit(ctx, plan, plan.digest(), false)
	requireReferenceOK(t, err)
	id := fmt.Sprintf("%x", first.Asset)
	project := r.ProjectID
	open := func() *OwnerRead {
		o, p, err := prepareRead(fmt.Sprintf("uid:%d", os.Getuid()), dir, project, id, reg, &imp)
		requireReferenceOK(t, err)
		requireReferenceOK(t, o.Approve(ctx, p))
		return o
	}
	for _, data := range []string{"second", "third"} {
		o, other := open(), open()
		requireReferenceOK(t, os.WriteFile(plan.Destination, []byte(data), 0600))
		e, err := s.reviewEdit(ctx, o)
		requireReferenceOK(t, err)
		if s.confirmEdit(ctx, other, e) == nil {
			t.Fatal("cross-session approval")
		}
		requireReferenceOK(t, s.confirmEdit(ctx, o, e))
		for _, session := range []*OwnerRead{o, other} {
			if _, _, _, err := session.Resolve(ctx, project, id); err == nil {
				t.Fatal("stale consent")
			}
		}
	}
	history := reg.ExclusiveHistory(project, plan.Location)
	if len(history) != 3 || history[0] != first || history[2].Asset != first.Asset {
		t.Fatal(history)
	}
	records, err := imp.log.Snapshot()
	requireReferenceOK(t, err)
	if !verifiedHistory(records, project, first, history) {
		t.Fatal("lost chain")
	}
	delete(records, editKey(first))
	if verifiedHistory(records, project, first, history) {
		t.Fatal("accepted gap")
	}
	results, err := reg.Search(library.SearchQuery{Project: project}, []library.CatalogEntry{{Asset: first.Asset, Sequence: 1, Location: plan.Location}})
	requireReferenceOK(t, err)
	if len(results) != 0 {
		t.Fatal("stale catalog match")
	}
}
