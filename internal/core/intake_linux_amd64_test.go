package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

func trialIntake(t *testing.T, s Sessions, r TextReference, base string, reg *library.Registry) intake {
	t.Helper()
	dest := filepath.Join(base, "Library")
	requireReferenceOK(t, os.Mkdir(dest, 0700))
	j, err := journal.Open(filepath.Join(base, "private", "import.jsonl"))
	requireReferenceOK(t, err)
	return intake{sessions: s, registry: reg, log: j, source: r, target: projectrecords.Root{ID: "managed", Path: dest},
		authorize: func(context.Context, TextReference, projectrecords.Root) (map[library.Location]library.Presence, error) {
			return nil, nil
		}}
}

func TestManagedIntake(t *testing.T) {
	for _, mode := range []string{"success", "source", "collision", "revoked", "tamper", "target", "cancel", "missing policy", "duplicate", "replaced root", "after publish"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			s, r, _, original := referenceFixture(t)
			path := original + ".md"
			requireReferenceOK(t, os.Rename(original, path))
			r.Source.Declaration.RelativePath = "notes.md"
			i := trialIntake(t, s, r, t.TempDir(), new(library.Registry))
			p, _, err := i.preview(ctx, library.AssetID{})
			requireReferenceOK(t, err)
			confirmed := p.digest()
			switch mode {
			case "source":
				requireReferenceOK(t, os.WriteFile(path, []byte("changed"), 0600))
			case "collision":
				requireReferenceOK(t, os.Mkdir(filepath.Dir(p.Destination), 0700))
				requireReferenceOK(t, os.WriteFile(p.Destination, []byte("keep"), 0600))
			case "target":
				p.Destination = path
			case "cancel":
				cancel()
			case "missing policy":
				i.authorize = nil
			case "replaced root":
				requireReferenceOK(t, os.Rename(i.target.Path, i.target.Path+".old"))
				requireReferenceOK(t, os.Mkdir(i.target.Path, 0700))
			case "revoked", "tamper", "after publish":
				i.authorize = func(context.Context, TextReference, projectrecords.Root) (map[library.Location]library.Presence, error) {
					staged := filepath.Join(i.target.Path, ".pending-"+filepath.Base(filepath.Dir(p.Destination)), "notes.md")
					if mode == "after publish" {
						if _, err := os.Stat(p.Destination); err == nil {
							return nil, ErrNotAuthorized
						}
					} else if _, err := os.Stat(staged); err == nil {
						if mode == "revoked" {
							return nil, ErrNotAuthorized
						}
						requireReferenceOK(t, os.WriteFile(staged, []byte("wrong"), 0600))
					}
					return nil, nil
				}
			}
			rev, err := i.commit(ctx, p, confirmed, false)
			if mode != "success" && mode != "duplicate" {
				if err == nil {
					t.Fatal("unexpected import")
				}
				if _, ok := i.registry.Current(r.ProjectID, p.Location); ok {
					t.Fatal("partial registration")
				}
				if mode == "collision" {
					got, _ := os.ReadFile(p.Destination)
					if string(got) != "keep" {
						t.Fatal("overwrite")
					}
				}
				if mode == "after publish" || mode == "revoked" {
					i.authorize = func(context.Context, TextReference, projectrecords.Root) (map[library.Location]library.Presence, error) {
						return nil, nil
					}
					want := "staged"
					if mode == "after publish" {
						want = "published without registration"
					}
					if state, e := i.reviewImport(ctx, p.Asset); e != nil || state != want {
						t.Fatal(state, e)
					}
					if _, err = i.commit(ctx, p, confirmed, false); !errors.Is(err, errImportReview) {
						t.Fatal(err)
					}
				}
				return
			}
			requireReferenceOK(t, err)
			if state, e := i.reviewImport(ctx, p.Asset); e != nil || state != "verified" {
				t.Fatal(state, e)
			}
			again, err := i.commit(ctx, p, confirmed, false)
			if err != nil || rev != again || rev.Asset != p.Asset {
				t.Fatal(again, err)
			}
			for _, file := range []string{path, p.Destination} {
				data, err := os.ReadFile(file)
				if err != nil || string(data) != "alpha" {
					t.Fatal(file, err)
				}
			}
			if mode == "duplicate" {
				hidden, _, err := i.preview(ctx, library.AssetID{})
				if err != nil || len(hidden.Duplicates) != 0 {
					t.Fatal("hidden match")
				}
				i.authorize = func(context.Context, TextReference, projectrecords.Root) (map[library.Location]library.Presence, error) {
					return map[library.Location]library.Presence{p.Location: library.Present}, nil
				}
				other, _, err := i.preview(ctx, library.AssetID{})
				if err != nil || len(other.Duplicates) != 1 {
					t.Fatal(other, err)
				}
				if _, err = i.commit(ctx, other, other.digest(), false); err == nil {
					t.Fatal("implicit duplicate")
				}
				copied, err := i.commit(ctx, other, other.digest(), true)
				if err != nil || copied.Asset == rev.Asset {
					t.Fatal(copied, err)
				}
			}
		})
	}
}
