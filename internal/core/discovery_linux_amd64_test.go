package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/library"
)

func TestManagedDiscovery(t *testing.T) {
	for _, mode := range []string{"normal", "restricted", "wrong project", "agent", "paused", "receipt missing", "root replaced", "stale", "revoked"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			s, r, _, file := referenceFixture(t)
			requireReferenceOK(t, os.Rename(file, file+".md"))
			r.Source.Declaration.RelativePath = "notes.md"
			base := t.TempDir()
			reg := new(library.Registry)
			imp := trialIntake(t, s, r, base, reg)
			dir := filepath.Join(base, "projects")
			path := trialDestination(t, imp, dir)
			raw, err := os.ReadFile(path)
			requireReferenceOK(t, err)
			plan, _, err := imp.preview(ctx, library.AssetID{})
			requireReferenceOK(t, err)
			rev, err := imp.commit(ctx, plan, plan.digest(), false)
			requireReferenceOK(t, err)
			owner := fmt.Sprintf("uid:%d", os.Getuid())
			id := fmt.Sprintf("%x", rev.Asset)
			project := r.ProjectID
			restrict := func() {
				var doc map[string]any
				requireReferenceOK(t, json.Unmarshal(raw, &doc))
				doc["permissions"].(map[string]any)["owner_assets"] = []any{map[string]any{"asset_id": id, "root_id": imp.target.ID, "path": plan.Location.RelativePath, "operations": []string{"replace"}}}
				data, err := json.Marshal(doc)
				requireReferenceOK(t, err)
				requireReferenceOK(t, os.WriteFile(path, data, 0600))
			}
			switch mode {
			case "agent":
				owner = "agent"
			case "wrong project":
				project = "other"
			case "restricted":
				restrict()
			case "paused":
				requireReferenceOK(t, os.WriteFile(path, bytes.Replace(raw, []byte("active"), []byte("paused"), 1), 0600))
			case "receipt missing":
				log := filepath.Join(base, "private", "import.jsonl")
				requireReferenceOK(t, os.Rename(log, log+".saved"))
			case "root replaced":
				requireReferenceOK(t, os.Rename(imp.target.Path, imp.target.Path+"-old"))
				requireReferenceOK(t, os.Mkdir(imp.target.Path, 0700))
			case "stale":
				requireReferenceOK(t, os.WriteFile(plan.Destination, []byte("altered"), 0600))
			}
			choices, _, err := imp.managedChoices(owner, dir, project)
			session, p, prepareErr := prepareRead(owner, dir, project, id, reg, &imp)
			if mode != "normal" && mode != "stale" && mode != "revoked" {
				if len(choices) != 0 || prepareErr == nil {
					t.Fatal("disclosed restricted asset", mode)
				}
				return
			}
			if err != nil || len(choices) != 1 || choices[0].ID != id || prepareErr != nil {
				t.Fatal(choices, err, prepareErr)
			}
			if _, _, _, err = session.Resolve(ctx, project, id); err == nil {
				t.Fatal("implicit consent")
			}
			requireReferenceOK(t, session.Approve(ctx, p))
			if mode == "revoked" {
				restrict()
				if _, _, _, err = session.Resolve(ctx, project, id); err == nil {
					t.Fatal("access survived restriction")
				}
				return
			}
			ref, _, _, err := session.Resolve(ctx, project, id)
			requireReferenceOK(t, err)
			_, data, err := s.currentText(ctx, reg, ref, boundRead{session.Resolve, project, id, p.Resource, p.Session}, &rev)
			if mode == "stale" {
				if err == nil || len(data) != 0 {
					t.Fatal("stale content disclosed")
				}
			} else if err != nil || string(data) != "alpha" {
				t.Fatal(err)
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(raw, after) {
				t.Fatal("manifest changed")
			}
		})
	}
}
