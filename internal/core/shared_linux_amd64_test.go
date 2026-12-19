package core

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

type reviewPolicy struct {
	versions map[string]string
	seen     []SharedRequest
	refuseAt int
}

func (p *reviewPolicy) AuthorizeInspection(owner string, target Target) (string, error) {
	if owner != "uid:1000" || target.ProjectID != "project-1" {
		return "", ErrNotAuthorized
	}
	return "root", nil
}
func (p *reviewPolicy) AuthorizeReplacement(req SharedRequest) (string, error) {
	p.seen = append(p.seen, req)
	if len(p.seen) == p.refuseAt {
		return "", ErrNotAuthorized
	}
	return p.versions[req.Project], nil
}

func sharedFixture(t *testing.T, reg *library.Registry) (*reviewFixture, *reviewPolicy, library.Revision) {
	t.Helper()
	f := newReviewFixture(t)
	requireReferenceOK(t, os.Remove(filepath.Join(f.folder.Changes(), "c.txt")))
	o := library.Observation{Location: library.Location{RootID: "root", RelativePath: "a.txt"}, Size: 3, SHA256: sha256.Sum256([]byte("one")), ObservedAt: time.Now()}
	rev, err := reg.Register("second", o, library.AssetID{}, 0)
	requireReferenceOK(t, err)
	_, err = reg.Register("project-1", o, rev.Asset, rev.Sequence)
	requireReferenceOK(t, err)
	p := &reviewPolicy{versions: map[string]string{"project-1": "a", "second": "b"}}
	requireReferenceOK(t, f.reviews.RequireSharedReview(reg, p))
	return f, p, rev
}

func TestSharedReviewApply(t *testing.T) {
	var reg library.Registry
	f, p, rev := sharedFixture(t, &reg)
	got, err := f.reviews.Review(reviewRunID)
	requireReferenceOK(t, err)
	projects := []string{"project-1", "second"}
	if len(got.Digest) != 64 || len(got.Changes) != 1 || !slices.Equal(got.Changes[0].Projects, projects) || got.Changes[0].Revision != 1 {
		t.Fatal(got)
	}
	if _, err := f.reviews.Apply(reviewRunID, got.Digest[:12]); !errors.Is(err, ErrDigestMismatch) {
		t.Fatal(err)
	}
	result, err := f.reviews.Apply(reviewRunID, got.Digest)
	requireReferenceOK(t, err)
	if result.Outcome != staging.OutcomeApplied || result.Applied != 1 || len(p.seen) != 8 {
		t.Fatal(result, p.seen)
	}
	for i, req := range p.seen {
		if req.Project != projects[i%2] || req.Owner != "uid:1000" || req.Asset != rev.Asset || req.Before != rev.Observation.SHA256 || req.After != sha256.Sum256([]byte("one, edited")) || req.Submission == "" || req.RootPath != f.originals {
			t.Fatal(req)
		}
	}
	for _, project := range projects {
		current, ok := reg.Current(project, rev.Observation.Location)
		if !ok || current.Asset != rev.Asset || current.Sequence != 2 || current.Observation.SHA256 != p.seen[0].After {
			t.Fatal(current)
		}
	}
	again, err := f.reviews.Apply(reviewRunID, got.Digest)
	if err != nil || !again.Replayed {
		t.Fatal(again, err)
	}
}

func TestSharedApprovalInvalidation(t *testing.T) {
	for _, scenario := range []string{"deny", "policy", "association", "revision", "same bytes", "staged", "mixed", "late revoke", "mode", "binary"} {
		t.Run(scenario, func(t *testing.T) {
			var reg library.Registry
			f, p, rev := sharedFixture(t, &reg)
			got, err := f.reviews.Review(reviewRunID)
			requireReferenceOK(t, err)
			original := filepath.Join(f.originals, "a.txt")
			upper := filepath.Join(f.folder.Changes(), "a.txt")
			switch scenario {
			case "deny":
				delete(p.versions, "second")
			case "policy":
				p.versions["second"] = "updated"
			case "association":
				p.versions["third"] = "c"
				_, err = reg.Register("third", rev.Observation, rev.Asset, 1)
			case "revision":
				o := rev.Observation
				o.SHA256 = sha256.Sum256([]byte("new"))
				_, err = reg.Register("second", o, rev.Asset, 1)
			case "same bytes":
				tmp := filepath.Join(f.originals, "replacement")
				requireReferenceOK(t, os.WriteFile(tmp, []byte("one"), 0600))
				err = os.Rename(tmp, original)
			case "staged":
				err = os.WriteFile(upper, []byte("different"), 0600)
			case "mixed":
				err = os.WriteFile(filepath.Join(f.folder.Changes(), "b.txt"), []byte("more"), 0600)
			case "mode":
				err = os.Chmod(upper, 0700)
			case "binary":
				err = os.WriteFile(upper, []byte{0}, 0600)
			case "late revoke":
				p.refuseAt = 6
			}
			requireReferenceOK(t, err)
			result, err := f.reviews.Apply(reviewRunID, got.Digest)
			if err == nil || result.Applied != 0 {
				t.Fatal(result, err)
			}
			data, err := os.ReadFile(original)
			if err != nil || string(data) != "one" {
				t.Fatal(string(data), err)
			}
			if scenario == "deny" {
				if r, err := f.reviews.Review(reviewRunID); !errors.Is(err, ErrNotAuthorized) || len(r.Changes) != 0 {
					t.Fatal(r, err)
				}
			}
		})
	}
}

type failingSharedStore struct{ fail bool }

func (*failingSharedStore) Replay(func(library.Registration) error) error { return nil }
func (s *failingSharedStore) Append(library.Registration) error {
	if s.fail {
		return errors.New("lost acknowledgement")
	}
	return nil
}
func TestSharedCommitUncertain(t *testing.T) {
	store := new(failingSharedStore)
	reg, err := library.OpenRegistry(store)
	requireReferenceOK(t, err)
	f, _, rev := sharedFixture(t, reg)
	review, err := f.reviews.Review(reviewRunID)
	requireReferenceOK(t, err)
	store.fail = true
	result, err := f.reviews.Apply(reviewRunID, review.Digest)
	if !errors.Is(err, staging.ErrPartial) || result.Applied != 1 || result.Outcome != staging.OutcomePartial || result.Evidence == "" {
		t.Fatal(result, err)
	}
	if _, ok := reg.Current("second", rev.Observation.Location); ok {
		t.Fatal("uncertain cache still readable")
	}
	path := filepath.Join(f.originals, "a.txt")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "one, edited" {
		t.Fatal(string(data), err)
	}
	requireReferenceOK(t, os.WriteFile(path, []byte("owner edit"), 0600))
	again, err := f.reviews.Apply(reviewRunID, review.Digest)
	if err == nil || !again.Replayed || again.Outcome != staging.OutcomePartial {
		t.Fatal(again, err)
	}
	data, err = os.ReadFile(path)
	if err != nil || string(data) != "owner edit" {
		t.Fatal(string(data), err)
	}
}
