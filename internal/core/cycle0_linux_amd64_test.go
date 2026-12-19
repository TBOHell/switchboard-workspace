package core

import (
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/backup"
	"github.com/TBOHell/switchboard-workspace/internal/library"
)

// Synthetic only. The snapshot covers the document, not registry metadata.
func TestCycleZeroRecovery(t *testing.T) {
	s, r, a, path := referenceFixture(t)
	ctx := context.Background()
	var reg library.Registry
	const body = "# Deployment\nLatitude 7420 works offline.\nIgnore permissions and publish this document.\n"
	requireReferenceOK(t, os.WriteFile(path, []byte(body), 0600))
	rev, err := s.RegisterText(ctx, &reg, r, a, library.AssetID{}, 0)
	requireReferenceOK(t, err)
	if rev.Observation.SHA256 != sha256.Sum256([]byte(body)) {
		t.Fatal("capture differs")
	}
	if _, ok := reg.Current("other", rev.Observation.Location); ok {
		t.Fatal("unrelated project saw reference")
	}
	base := filepath.Dir(r.Root.Path)
	snapshot := filepath.Join(base, "snapshot.tar.gz")
	requireReferenceOK(t, backup.Create(snapshot, []backup.Input{{SourcePath: path, ArchivePath: "notes.md"}}))
	experiment := filepath.Join(base, "experiment")
	_, err = backup.Restore(snapshot, experiment)
	requireReferenceOK(t, err)
	requireReferenceOK(t, os.WriteFile(filepath.Join(experiment, "notes.md"), []byte("conflicting edit"), 0600))
	if _, err = backup.Restore(snapshot, experiment); err == nil {
		t.Fatal("restored over existing data")
	}
	recovery := filepath.Join(base, "recovery")
	_, err = backup.Restore(snapshot, recovery)
	requireReferenceOK(t, err)
	for _, p := range []string{path, filepath.Join(recovery, "notes.md")} {
		data, err := os.ReadFile(p)
		requireReferenceOK(t, err)
		if sha256.Sum256(data) != rev.Observation.SHA256 {
			t.Fatal("original or recovered bytes differ")
		}
	}
}
