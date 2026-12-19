package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/library"
)

func TestSharedManifestPolicy(t *testing.T) {
	for _, test := range []string{"apply", "declared without registry", "wrong asset", "second revoked", "second missing", "paused", "wrong path", "conflict", "wrong owner", "policy changed", "malformed", "inspect other", "undeclared association", "removed declarations", "unknown policy"} {
		t.Run(test, func(t *testing.T) {
			reg := new(library.Registry)
			f, _, rev := sharedFixture(t, reg)
			f.reviews.shared = nil
			f.reviews.owner = fmt.Sprintf("uid:%d", os.Getuid())
			dir := t.TempDir()
			requireReferenceOK(t, os.Chmod(dir, 0700))
			var second string
			for _, project := range []string{"project-1", "second"} {
				requireReferenceOK(t, os.Mkdir(filepath.Join(dir, project), 0700))
				m := strings.NewReplacer("fixture-project", project, "/example/notes", f.originals, strings.Repeat("0", 31)+"1", fmt.Sprintf("%x", rev.Asset)).Replace(manifestExample(t))
				if project == "second" {
					second = m
				}
				requireReferenceOK(t, os.WriteFile(filepath.Join(dir, project, "project.json"), []byte(m), 0600))
			}
			if test == "declared without registry" {
				reg = nil
			}
			requireReferenceOK(t, f.reviews.UseProjectManifests(dir, reg))
			review, err := f.reviews.Review(reviewRunID)
			if reg == nil {
				if !errors.Is(err, ErrReviewUnavailable) {
					t.Fatal(err)
				}
				return
			}
			requireReferenceOK(t, err)
			file := filepath.Join(dir, "second", "project.json")
			switch test {
			case "undeclared association":
				requireReferenceOK(t, os.Mkdir(filepath.Join(dir, "third"), 0700))
				requireReferenceOK(t, os.WriteFile(filepath.Join(dir, "third", "project.json"), []byte(strings.Replace(second, "second", "third", 1)), 0600))
			case "removed declarations":
				requireReferenceOK(t, os.Remove(filepath.Join(dir, "project-1", "project.json")))
				requireReferenceOK(t, os.Remove(file))
				if _, err := f.reviews.Review(reviewRunID); err == nil {
					t.Fatal("downgraded review")
				}
				return
			case "wrong asset":
				second = strings.Replace(second, fmt.Sprintf("%x", rev.Asset), strings.Repeat("b", 32), 1)
			case "second revoked":
				second = strings.Replace(second, `"replace",`, "", 1)
			case "second missing":
				requireReferenceOK(t, os.Remove(file))
			case "paused":
				second = strings.Replace(second, "active", "paused", 1)
			case "wrong path":
				second = strings.Replace(second, "a.txt", "b.txt", 1)
			case "conflict":
				second = strings.Replace(second, `"root_id": "root"`, `"root_id":"another"`, 1)
			case "wrong owner":
				f.reviews.owner = "different"
			case "policy changed":
				second += " "
			case "malformed":
				second += "{}"
			case "inspect other":
				second = strings.Replace(second, `"inspect",`, "", 1)
			case "unknown policy":
				second = strings.Replace(second, `"owner_assets":`, `"policy_ref":"unknown","owner_assets":`, 1)
			}
			if test != "second missing" {
				requireReferenceOK(t, os.WriteFile(file, []byte(second), 0600))
			}
			result, err := f.reviews.Apply(reviewRunID, review.Digest)
			if test == "apply" {
				if err != nil || result.Applied != 1 {
					t.Fatal(result, err)
				}
				if got, ok := reg.Current("second", rev.Observation.Location); !ok || got.Sequence != 2 {
					t.Fatal(got)
				}
				return
			}
			if err == nil || result.Applied != 0 || readFile(t, filepath.Join(f.originals, "a.txt")) != "one" {
				t.Fatal(test, result, err)
			}
		})
	}
}

func TestReviewTargetsWithoutAssets(t *testing.T) {
	f := newReviewFixture(t)
	dir := t.TempDir()
	requireReferenceOK(t, os.Chmod(dir, 0700))
	requireReferenceOK(t, os.Mkdir(filepath.Join(dir, "project-1"), 0700))
	requireReferenceOK(t, f.reviews.UseProjectManifests(dir, nil))
	result, err := f.reviews.Review(reviewRunID)
	if err != nil || len(result.Digest) != ShortDigestLen {
		t.Fatal(result, err)
	}
	decl := strings.NewReplacer("fixture-project", "project-1", "/example/notes", f.originals).Replace(manifestExample(t))
	requireReferenceOK(t, os.WriteFile(filepath.Join(dir, "project-1", "project.json"), []byte(decl), 0600))
	if _, err := f.reviews.Apply(reviewRunID, result.Digest); !errors.Is(err, ErrReviewUnavailable) {
		t.Fatal(err)
	}
	if readFile(t, filepath.Join(f.originals, "a.txt")) != "one" {
		t.Fatal("bypassed asset authority")
	}
}
