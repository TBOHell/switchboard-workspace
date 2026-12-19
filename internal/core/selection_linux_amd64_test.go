package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

func TestImportSelection(t *testing.T) {
	for _, mode := range []string{"double", "wrong owner", "different path", "no policy", "cancel", "changed", "tampered destination", "old preview", "duplicate choice", "revoked", "git source", "git target", "bare", "git after preview", "symlink"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			s, r, _, path := referenceFixture(t)
			selected := path + ".md"
			requireReferenceOK(t, os.Rename(path, selected))
			r.Source.Declaration.RelativePath = "notes.md"
			i := trialIntake(t, s, r, t.TempDir(), new(library.Registry))
			owner := fmt.Sprintf("uid:%d", os.Getuid())
			revoked := false
			i.authorize = func(context.Context, TextReference, projectrecords.Root) (map[library.Location]library.Presence, error) {
				if revoked {
					return nil, ErrNotAuthorized
				}
				return nil, nil
			}
			initialDeny := true
			switch mode {
			case "wrong owner":
				owner = "uid:other"
			case "different path":
				selected += ".txt"
			case "no policy":
				i.authorize = nil
			case "git source":
				requireReferenceOK(t, os.Mkdir(filepath.Join(r.Root.Path, ".git"), 0700))
			case "git target":
				requireReferenceOK(t, os.WriteFile(filepath.Join(i.target.Path, ".git"), []byte("gitdir: elsewhere"), 0600))
			case "bare":
				requireReferenceOK(t, os.WriteFile(filepath.Join(r.Root.Path, "HEAD"), nil, 0600))
				requireReferenceOK(t, os.Mkdir(filepath.Join(r.Root.Path, "objects"), 0700))
			case "symlink":
				link := filepath.Join(t.TempDir(), "linked")
				requireReferenceOK(t, os.Symlink(r.Root.Path, link))
				i.source.Root.Path = link
				selected = filepath.Join(link, "notes.md")
			default:
				initialDeny = false
			}
			selection, prompt, err := i.selectImport(ctx, owner, selected)
			if initialDeny {
				if err == nil || selection != nil || prompt != (importPrompt{}) {
					t.Fatal("unsafe selection")
				}
				return
			}
			requireReferenceOK(t, err)
			if prompt.Source != selected || prompt.Bytes != 5 || prompt.Project != r.ProjectID || prompt.Matches != 0 {
				t.Fatal(prompt)
			}
			shown := prompt
			switch mode {
			case "double":
				var wg sync.WaitGroup
				var accepted atomic.Int32
				for n := 0; n < 8; n++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						if _, err := selection.confirm(ctx, prompt, false); err == nil {
							accepted.Add(1)
						}
					}()
				}
				wg.Wait()
				if accepted.Load() != 1 {
					t.Fatal(accepted.Load())
				}
				data, err := os.ReadFile(prompt.Destination)
				if err != nil || string(data) != "alpha" {
					t.Fatal(err)
				}
				return
			case "cancel":
				selection.cancel()
			case "changed":
				requireReferenceOK(t, os.WriteFile(selected, []byte("bravo"), 0600))
			case "tampered destination":
				shown.Destination = selected
			case "old preview":
				_, shown, err = i.selectImport(ctx, owner, selected)
				requireReferenceOK(t, err)
			case "revoked":
				revoked = true
			case "git after preview":
				requireReferenceOK(t, os.Mkdir(filepath.Join(r.Root.Path, ".git"), 0700))
			}
			if _, err := selection.confirm(ctx, shown, mode == "duplicate choice"); err == nil {
				t.Fatal("unexpected approval")
			}
			revoked = false
			if _, err := selection.confirm(ctx, prompt, false); err == nil {
				t.Fatal("reused selection")
			}
			if _, err := os.Lstat(prompt.Destination); !os.IsNotExist(err) {
				t.Fatal("wrote destination")
			}
		})
	}
}

// Use a private copy of the fixture with no pre-existing asset rights.
func trialDestination(t *testing.T, i intake, dir string) string {
	t.Helper()
	requireReferenceOK(t, os.MkdirAll(filepath.Join(dir, i.source.ProjectID), 0700))
	var doc map[string]any
	requireReferenceOK(t, json.Unmarshal([]byte(manifestExample(t)), &doc))
	doc["project"].(map[string]any)["id"] = i.source.ProjectID
	delete(doc["permissions"].(map[string]any), "owner_assets")
	root := doc["asset_roots"].([]any)[0].(map[string]any)
	root["base_mode"] = "managed"
	root["locator"] = i.target.Path
	root["id"] = i.target.ID
	raw, err := json.Marshal(doc)
	requireReferenceOK(t, err)
	file := filepath.Join(dir, i.source.ProjectID, "project.json")
	requireReferenceOK(t, os.WriteFile(file, raw, 0600))
	return file
}

func TestDeclaredImport(t *testing.T) {
	ctx := context.Background()
	s, r, _, source := referenceFixture(t)
	selected := source + ".txt"
	requireReferenceOK(t, os.Rename(source, selected))
	r.Source.Declaration.RelativePath = filepath.Base(selected)
	owner := fmt.Sprintf("uid:%d", os.Getuid())
	for _, mode := range []string{"active", "paused", "changed", "other root", "missing"} {
		t.Run(mode, func(t *testing.T) {
			base := t.TempDir()
			i := trialIntake(t, s, r, base, new(library.Registry))
			dir := filepath.Join(base, "projects")
			path := trialDestination(t, i, dir)
			raw, err := os.ReadFile(path)
			requireReferenceOK(t, err)
			if mode == "paused" {
				requireReferenceOK(t, os.WriteFile(path, bytes.Replace(raw, []byte("active"), []byte("paused"), 1), 0600))
			}
			if mode == "missing" {
				dir = filepath.Join(base, "unknown")
			}
			selection, prompt, err := i.selectDeclaredImport(ctx, owner, dir, selected)
			if mode == "paused" || mode == "missing" {
				if err == nil {
					t.Fatal("unauthorized destination")
				}
				return
			}
			requireReferenceOK(t, err)
			switch mode {
			case "changed":
				requireReferenceOK(t, os.WriteFile(path, append(raw, ' '), 0600))
			case "other root":
				other := i
				other.source.ProjectID = "other"
				trialDestination(t, other, dir)
			}
			_, err = selection.confirm(ctx, prompt, false)
			if (err == nil) != (mode == "active") {
				t.Fatal(mode, err)
			}
		})
	}
}
