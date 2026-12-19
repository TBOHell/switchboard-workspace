package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/TBOHell/switchboard-workspace/internal/core"
	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// reviewLimits bounds what Core seals from one run's changes. Larger change
// sets are refused. These values are interim; see status/open-questions.md.
var reviewLimits = staging.Limits{MaxEntries: 100000, MaxFileBytes: 1 << 30, MaxTotalBytes: 1 << 30}

// setReviews lets the owner review and apply finished runs. It needs the
// work folder, the target registry and the run records; without them
// run.review and run.apply are refused with the reason. Review does not need
// the sandbox, so blocked sessions alone do not block it.
func setReviews(server *healthipc.Server, root string, sessions core.Sessions, targets *core.Targets, runs core.RunStore, blockedReason string) {
	if targets == nil || runs == nil {
		server.SetReviewUnavailable(blockedReason)
		return
	}
	reviews, err := core.NewReviews(sessions.Work, fmt.Sprintf("uid:%d", os.Getuid()), targets, runs,
		filepath.Join(root, "staging", "apply"), reviewLimits)
	if err == nil {
		err = reviews.UseProjectManifests(filepath.Join(root, "projects"), nil)
	}
	if err != nil {
		server.SetReviewUnavailable(err.Error())
		return
	}
	server.SetReview(func(runID string) (healthipc.Review, error) {
		r, err := reviews.Review(runID)
		if err != nil {
			return healthipc.Review{}, err
		}
		return toWireReview(r), nil
	}, func(runID, digest string) (healthipc.ApplyOutcome, error) {
		res, err := reviews.Apply(runID, digest)
		return toWireApply(res), err
	})
}

func toWireReview(r core.ReviewResult) healthipc.Review {
	w := healthipc.Review{RunID: r.RunID, Project: r.Project, Target: r.Target, Path: r.Path,
		TotalBytes: r.TotalBytes, Digest: r.Digest, Stale: r.Stale, StaleReason: r.StaleReason, Git: r.Git}
	for _, c := range r.Changes {
		w.Changes = append(w.Changes, healthipc.ReviewChange{Asset: c.Asset, Revision: c.Revision, Projects: c.Projects, Before: c.Before, After: c.After, Path: c.Path, Kind: c.Kind, Type: c.Type, Size: c.Size})
	}
	if r.Applied != nil {
		a := toWireApply(*r.Applied)
		w.Applied = &a
	}
	return w
}

func toWireApply(res staging.ApplyResult) healthipc.ApplyOutcome {
	return healthipc.ApplyOutcome{Outcome: string(res.Outcome), Applied: res.Applied, Total: res.Total,
		Stale: res.Stale, Kept: res.Kept, Evidence: res.Evidence, Reason: res.Reason,
		Recovered: res.Recovered, Replayed: res.Replayed}
}

// reviewCommand runs `sb review <run-id>`. It writes nothing.
func reviewCommand(socket, runID string, stdout, stderr io.Writer) int {
	r, err := healthipc.ReviewRun(socket, runID)
	if err != nil {
		return fatal(stderr, fmt.Errorf("review %s: %w", runID, err))
	}
	printReview(stdout, r)
	return 0
}

func printReview(w io.Writer, r healthipc.Review) {
	fmt.Fprintf(w, "Run %s: target %s/%s (%s)\n", r.RunID, r.Project, r.Target, r.Path)
	if r.Applied != nil {
		// The changes are not listed again once applied; the evidence
		// folder holds the step log.
		fmt.Fprintln(w, "Already applied:")
		printApply(w, *r.Applied)
		return
	}
	if len(r.Changes) == 0 {
		fmt.Fprintln(w, "No changes kept.")
	}
	for _, c := range r.Changes {
		fmt.Fprintf(w, "  %-8s %-7s %s (%d bytes)\n", c.Kind, c.Type, c.Path, c.Size)
		if len(c.Projects) > 0 {
			fmt.Fprintf(w, "    Shared asset %s, revision %d → %d\n", c.Asset, c.Revision, c.Revision+1)
			fmt.Fprintf(w, "    Affected projects %q\n    SHA-256 %s → %s\n", c.Projects, c.Before, c.After)
		}
	}
	if len(r.Changes) > 0 {
		fmt.Fprintf(w, "Total: %d changes, %d bytes\n", len(r.Changes), r.TotalBytes)
	}
	switch {
	case r.StaleReason != "":
		fmt.Fprintf(w, "Cannot apply: the target folder changed since the run: %s\n", r.StaleReason)
	case len(r.Stale) > 0:
		fmt.Fprintln(w, "Cannot apply: these originals changed since the run:")
		for _, p := range r.Stale {
			fmt.Fprintf(w, "  %s\n", p)
		}
	case r.Git:
		fmt.Fprintln(w, "Cannot apply: Git targets are not supported yet.")
	case r.Digest != "" && len(r.Changes) > 0:
		fmt.Fprintf(w, "Digest: %s\nTo apply exactly these changes: sb apply %s %s\n", r.Digest, r.RunID, r.Digest)
	}
}

// applyCommand runs `sb apply <run-id> <digest>`. Typing the digest that
// `sb review` printed approves exactly those changes.
func applyCommand(socket, runID, digest string, stdout, stderr io.Writer) int {
	out, err := healthipc.ApplyRun(socket, runID, digest)
	if out != nil {
		printApply(stdout, *out)
	}
	if err != nil {
		return fatal(stderr, fmt.Errorf("apply %s: %w", runID, err))
	}
	return 0
}

func printApply(w io.Writer, a healthipc.ApplyOutcome) {
	note := ""
	if a.Replayed {
		note = " (recorded earlier; nothing written now)"
	}
	fmt.Fprintf(w, "Apply: %s, %d of %d changes written%s\n", a.Outcome, a.Applied, a.Total, note)
	if a.Reason != "" {
		fmt.Fprintf(w, "Reason: %s\n", a.Reason)
	}
	for _, p := range a.Stale {
		fmt.Fprintf(w, "  changed since the run, not written: %s\n", p)
	}
	for _, p := range a.Kept {
		fmt.Fprintf(w, "  kept as it was: %s\n", p)
	}
	if a.Evidence != "" {
		fmt.Fprintf(w, "Evidence (step log and copies of replaced files): %s\n", a.Evidence)
	}
}
