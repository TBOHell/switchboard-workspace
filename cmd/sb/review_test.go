package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/core"
	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

func TestReviewApplyUsage(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")
	t.Setenv("SWITCHBOARD_HOME", root)
	for _, args := range [][]string{{"review"}, {"review", "a", "b"}, {"apply", "a"}, {"apply", "a", "b", "c"}} {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != 2 || !strings.Contains(errb.String(), "apply <run-id> <digest>") {
			t.Errorf("run(%q) = %d, stderr %q", args, code, errb.String())
		}
	}
	var out, errb bytes.Buffer
	if code := run([]string{"review", "0123456789abcdef"}, &out, &errb); code == 0 {
		t.Fatal("review without a home succeeded")
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("review created the home: %v", err)
	}
}

func TestPrintReview(t *testing.T) {
	base := healthipc.Review{RunID: "0123456789abcdef", Project: "p", Target: "site", Path: "/x",
		Changes: []healthipc.ReviewChange{{Path: "a.txt", Kind: "modified", Type: "file", Size: 11}}, TotalBytes: 11}
	for name, tc := range map[string]struct {
		edit       func(*healthipc.Review)
		want, omit string
	}{
		"ready": {func(r *healthipc.Review) { r.Digest = "0123456789ab" }, "To apply exactly these changes: sb apply 0123456789abcdef 0123456789ab", "Cannot apply"},
		"stale": {func(r *healthipc.Review) { r.Stale = []string{"a.txt"} }, "these originals changed since the run:\n  a.txt", "sb apply"},
		"moved": {func(r *healthipc.Review) { r.StaleReason = "originals folder replaced" }, "target folder changed since the run: originals folder replaced", "sb apply"},
		"git":   {func(r *healthipc.Review) { r.Git = true }, "Git targets are not supported yet", "sb apply"},
		"applied": {func(r *healthipc.Review) {
			r.Applied = &healthipc.ApplyOutcome{Outcome: "applied", Applied: 1, Total: 1, Replayed: true}
		}, "Already applied:\nApply: applied, 1 of 1 changes written (recorded earlier", "sb apply"},
		"empty": {func(r *healthipc.Review) { r.Changes, r.TotalBytes = nil, 0 }, "No changes kept.", "sb apply"},
	} {
		r := base
		tc.edit(&r)
		var out bytes.Buffer
		printReview(&out, r)
		if !strings.Contains(out.String(), tc.want) || strings.Contains(out.String(), tc.omit) {
			t.Errorf("%s: output %q", name, out.String())
		}
	}
}

func TestToWireApply(t *testing.T) {
	w := toWireApply(staging.ApplyResult{Outcome: staging.OutcomeStale, Applied: 0, Total: 2, Stale: []string{"a"}, Evidence: "/e"})
	if w.Outcome != "stale" || w.Total != 2 || len(w.Stale) != 1 || w.Evidence != "/e" {
		t.Fatalf("wire = %+v", w)
	}
}

// TestReviewAndApplyCommandsThroughCore runs `sb review` and `sb apply`
// against a real server with fake review functions.
func TestReviewAndApplyCommandsThroughCore(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "core.sock")
	server, err := healthipc.Listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	server.SetReview(func(runID string) (healthipc.Review, error) {
		return healthipc.Review{RunID: runID, Project: "p", Target: "site", Path: "/x", Digest: "0123456789ab",
			Changes: []healthipc.ReviewChange{{Path: "c.txt", Kind: "added", Type: "file", Size: 3}}, TotalBytes: 3}, nil
	}, func(runID, digest string) (healthipc.ApplyOutcome, error) {
		if digest != "0123456789ab" {
			return healthipc.ApplyOutcome{}, errors.New("digest does not match the run's changes now; review again")
		}
		return healthipc.ApplyOutcome{Outcome: "applied", Applied: 1, Total: 1, Evidence: "/home/e/1"}, nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx) }()
	defer func() { cancel(); <-done; server.Close() }()

	var out, errb bytes.Buffer
	if code := reviewCommand(sock, "0123456789abcdef", &out, &errb); code != 0 || !strings.Contains(out.String(), "added    file    c.txt (3 bytes)") {
		t.Fatalf("review = %d, out %q, stderr %q", code, out.String(), errb.String())
	}
	out.Reset()
	if code := applyCommand(sock, "0123456789abcdef", "ffffffffffff", &out, &errb); code != 1 || !strings.Contains(errb.String(), "review again") {
		t.Fatalf("wrong digest = %d, stderr %q", code, errb.String())
	}
	if code := applyCommand(sock, "0123456789abcdef", "0123456789ab", &out, &errb); code != 0 ||
		!strings.Contains(out.String(), "Apply: applied, 1 of 1 changes written\n") || !strings.Contains(out.String(), "/home/e/1") {
		t.Fatalf("apply = %d, out %q", code, out.String())
	}
}

func TestSharedOwnerReview(t *testing.T) {
	digest := strings.Repeat("b", 64)
	result := core.ReviewResult{RunID: "r1", Digest: digest, Changes: []core.ReviewChange{{Asset: "id", Revision: 3, Projects: []string{"alpha", "b\neta"}, Path: "a.txt", Before: "old", After: "new"}}}
	var out bytes.Buffer
	printReview(&out, toWireReview(result))
	for _, want := range []string{"Shared asset id", "revision 3 → 4", `["alpha" "b\neta"]`, "old → new", "sb apply r1 " + digest} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(want, out.String())
		}
	}
}
