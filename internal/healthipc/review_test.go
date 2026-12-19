package healthipc

import (
	"errors"
	"strings"
	"testing"
)

func TestReviewAndApplyRoundTrip(t *testing.T) {
	server, path := startServer(t)
	var gotRun, gotDigest string
	server.SetReview(func(runID string) (Review, error) {
		gotRun = runID
		return Review{RunID: runID, Target: "t1", Changes: []ReviewChange{{Asset: "id", Revision: 2, Projects: []string{"one", "two"}, Before: "original", After: "new", Path: "a.txt", Kind: "modified", Type: "file", Size: 3}}, TotalBytes: 3, Digest: "0123456789ab"}, nil
	}, func(runID, digest string) (ApplyOutcome, error) {
		gotRun, gotDigest = runID, digest
		return ApplyOutcome{Outcome: "applied", Applied: 1, Total: 1, Evidence: "/e/1"}, nil
	})
	r, err := ReviewRun(path, "0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	if gotRun != "0123456789abcdef" || r.Digest != "0123456789ab" || len(r.Changes) != 1 || r.Changes[0].Path != "a.txt" || strings.Join(r.Changes[0].Projects, ",") != "one,two" || r.Changes[0].Revision != 2 || r.Changes[0].After != "new" {
		t.Fatalf("review = %+v (run %q)", r, gotRun)
	}
	out, err := ApplyRun(path, "0123456789abcdef", "0123456789ab")
	if err != nil {
		t.Fatal(err)
	}
	if gotDigest != "0123456789ab" || out.Outcome != "applied" || out.Evidence != "/e/1" {
		t.Fatalf("apply = %+v (digest %q)", out, gotDigest)
	}
}

func TestApplyReturnsOutcomeWithError(t *testing.T) {
	server, path := startServer(t)
	server.SetReview(func(string) (Review, error) { return Review{}, nil },
		func(string, string) (ApplyOutcome, error) {
			return ApplyOutcome{Outcome: "stale", Total: 2, Stale: []string{"a.txt"}}, errors.New("originals changed")
		})
	out, err := ApplyRun(path, "0123456789abcdef", "0123456789ab")
	if err == nil || !strings.Contains(err.Error(), "originals changed") {
		t.Fatalf("err = %v", err)
	}
	if out == nil || out.Outcome != "stale" || len(out.Stale) != 1 {
		t.Fatalf("outcome = %+v", out)
	}
}

func TestReviewUnavailable(t *testing.T) {
	server, path := startServer(t)
	server.SetReviewUnavailable("no work folder")
	_, err := ReviewRun(path, "0123456789abcdef")
	if err == nil || err.Error() != "review is not available: no work folder" {
		t.Fatalf("err = %v", err)
	}
	if _, err := ApplyRun(path, "0123456789abcdef", "0123456789ab"); err == nil {
		t.Fatal("apply worked while unavailable")
	}
}

func TestReviewValidation(t *testing.T) {
	server, path := startServer(t)
	called := false
	server.SetReview(func(string) (Review, error) { called = true; return Review{}, nil },
		func(string, string) (ApplyOutcome, error) { called = true; return ApplyOutcome{}, nil })
	for _, tc := range []struct{ line, want string }{
		{`{"version":1,"action":"run.review","run_id":"0123456789abcdef"}`, "requires request_id"},
		{`{"version":1,"action":"run.review","request_id":"r"}`, "requires a run_id"},
		{`{"version":1,"action":"run.review","request_id":"r","run_id":"x","digest":"ab"}`, "does not take a digest"},
		{`{"version":1,"action":"run.review","request_id":"r","run_id":"x","project":"p"}`, "takes only run_id"},
		{`{"version":1,"action":"run.apply","request_id":"r","run_id":"x"}`, "requires the digest"},
		{`{"version":1,"action":"run.apply","request_id":"r","run_id":"x","digest":"` + strings.Repeat("a", 65) + `"}`, "requires the digest"},
		{`{"version":1,"action":"run.apply","request_id":"r","run_id":"x","digest":"ab","command":["sh"]}`, "takes only run_id"},
		{`{"version":1,"action":"run.apply","request_id":"r","run_id":"x","digest":"ab","idempotency_key":"k"}`, "takes only run_id"},
		{`{"version":1,"action":"run.apply","request_id":"r","run_id":"x","digest":"ab","approve":true}`, "invalid request"},
		{`{"version":1,"action":"target.add","request_id":"r","idempotency_key":"k","project":"p","target":"t","path":"/x","run_id":"x"}`, "does not take a profile, command, run_id or digest"},
		{`{"version":1,"action":"run.start","request_id":"r","idempotency_key":"k","target":"t","profile":"research","command":["true"],"digest":"ab"}`, "run_id or digest"},
	} {
		resp := rawExchange(t, path, tc.line)
		if resp.OK || !strings.Contains(resp.Error, tc.want) {
			t.Errorf("%s: resp = %+v, want error containing %q", tc.line, resp, tc.want)
		}
	}
	if called {
		t.Fatal("a refused request reached the review functions")
	}
}
