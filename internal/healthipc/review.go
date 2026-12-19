package healthipc

import (
	"errors"
	"fmt"
	"time"
)

// ActionRunReview lists a finished run's kept changes; it writes nothing.
// ActionRunApply writes them into the run's plain-file target. Typing the
// digest run.review printed is the owner's approval of exactly those
// changes; see internal/core.Reviews.
const (
	ActionRunReview = "run.review"
	ActionRunApply  = "run.apply"
)

// reviewTimeout bounds one run.review or run.apply exchange on both sides.
// Sealing and applying read and copy every changed file.
const reviewTimeout = 5 * time.Minute

// maxDigestBytes bounds the digest a run.apply request carries (a full
// SHA-256 in hex).
const maxDigestBytes = 64

// ReviewChange is one changed path of a run.
type ReviewChange struct {
	Asset    string   `json:"asset,omitempty"`
	Revision uint64   `json:"revision,omitempty"`
	Projects []string `json:"projects,omitempty"`
	Before   string   `json:"before,omitempty"`
	After    string   `json:"after,omitempty"`
	Path     string   `json:"path"`
	Kind     string   `json:"kind"`
	Type     string   `json:"type"`
	Size     int64    `json:"size"`
}

// Review is what run.review reports. Digest is empty when the changes
// cannot be applied (stale originals, a Git target, or already applied).
type Review struct {
	RunID       string         `json:"run_id"`
	Project     string         `json:"project"`
	Target      string         `json:"target"`
	Path        string         `json:"path"`
	Changes     []ReviewChange `json:"changes,omitempty"`
	TotalBytes  int64          `json:"total_bytes"`
	Digest      string         `json:"digest,omitempty"`
	Stale       []string       `json:"stale,omitempty"`
	StaleReason string         `json:"stale_reason,omitempty"`
	Git         bool           `json:"git,omitempty"`
	Applied     *ApplyOutcome  `json:"applied,omitempty"`
}

// ApplyOutcome is what an apply did. Evidence is the folder holding the
// step log and the copies of replaced originals.
type ApplyOutcome struct {
	Outcome   string   `json:"outcome"`
	Applied   int      `json:"applied"`
	Total     int      `json:"total"`
	Stale     []string `json:"stale,omitempty"`
	Kept      []string `json:"kept,omitempty"`
	Evidence  string   `json:"evidence,omitempty"`
	Reason    string   `json:"reason,omitempty"`
	Recovered bool     `json:"recovered,omitempty"`
	Replayed  bool     `json:"replayed,omitempty"`
}

// ReviewFunc reviews one run.
type ReviewFunc func(runID string) (Review, error)

// ApplyFunc applies one run's changes if digest matches them. It may return
// an outcome together with an error (stale, partial).
type ApplyFunc func(runID, digest string) (ApplyOutcome, error)

type reviewFuncs struct {
	review ReviewFunc
	apply  ApplyFunc
}

// SetReview sets the functions run.review and run.apply call. Until both
// are set they are refused with reason (see SetReviewUnavailable). It is
// safe to call while the server is serving.
func (s *Server) SetReview(review ReviewFunc, apply ApplyFunc) {
	if review == nil || apply == nil {
		s.review.Store(nil)
		return
	}
	s.review.Store(&reviewFuncs{review, apply})
}

// SetReviewUnavailable sets the reason run.review and run.apply give while
// no functions are set.
func (s *Server) SetReviewUnavailable(reason string) {
	s.reviewReason.Store(&reason)
}

func (s *Server) reviewUnavailable() string {
	if r := s.reviewReason.Load(); r != nil && *r != "" {
		return "review is not available: " + *r
	}
	return "review is not available"
}

func validateReview(req Request) string {
	name := req.Action
	switch {
	case req.RequestID == "":
		return name + " requires request_id"
	case req.RunID == "" || len(req.RunID) > maxIDBytes:
		return name + " requires a run_id of at most 128 bytes"
	case req.IdempotencyKey != "" || req.Project != "" || req.Target != "" || req.Path != "" ||
		req.Profile != "" || len(req.Command) > 0:
		return name + " takes only run_id and, for run.apply, digest"
	case name == ActionRunReview && req.Digest != "":
		return "run.review does not take a digest"
	case name == ActionRunApply && (req.Digest == "" || len(req.Digest) > maxDigestBytes):
		return "run.apply requires the digest run.review printed"
	}
	return ""
}

func (s *Server) reviewAction(req Request) Response {
	resp := Response{Version: protocolVersion, RequestID: req.RequestID}
	if msg := validateReview(req); msg != "" {
		resp.Error = msg
		return resp
	}
	f := s.review.Load()
	if f == nil {
		resp.Error = s.reviewUnavailable()
		return resp
	}
	if req.Action == ActionRunReview {
		r, err := f.review(req.RunID)
		if err != nil {
			resp.Error = err.Error()
			return resp
		}
		resp.OK, resp.State, resp.Review = true, "ready", &r
		return resp
	}
	out, err := f.apply(req.RunID, req.Digest)
	if out.Outcome != "" {
		resp.Apply = &out
	}
	if err != nil {
		resp.Error = err.Error()
		return resp
	}
	resp.OK, resp.State = true, "ready"
	return resp
}

// ReviewRun asks Core to list a run's kept changes.
func ReviewRun(path, runID string) (Review, error) {
	resp, err := reviewExchange(path, Request{Action: ActionRunReview, RunID: runID})
	if err != nil {
		return Review{}, err
	}
	if !resp.OK {
		return Review{}, errors.New(resp.Error)
	}
	if resp.Review == nil {
		return Review{}, errors.New("Core did not report the review")
	}
	return *resp.Review, nil
}

// ApplyRun asks Core to apply a run's changes. digest is the one ReviewRun
// returned. The outcome is returned with the error when Core reports one
// (an apply that found stale originals or stopped part way).
func ApplyRun(path, runID, digest string) (*ApplyOutcome, error) {
	resp, err := reviewExchange(path, Request{Action: ActionRunApply, RunID: runID, Digest: digest})
	if err != nil {
		return nil, err
	}
	if !resp.OK {
		return resp.Apply, errors.New(resp.Error)
	}
	if resp.Apply == nil {
		return nil, errors.New("Core did not report the apply")
	}
	return resp.Apply, nil
}

func reviewExchange(path string, req Request) (Response, error) {
	id, err := newID()
	if err != nil {
		return Response{}, err
	}
	req.Version, req.RequestID = protocolVersion, id
	resp, err := exchange(path, req, reviewTimeout)
	if err != nil {
		return Response{}, err
	}
	// A Core older than run.review does not echo request IDs.
	if !resp.OK && resp.Error == "unsupported action" && (resp.RequestID == "" || resp.RequestID == id) {
		return Response{}, fmt.Errorf("this Core does not support %s; restart it with the current sb", req.Action)
	}
	if resp.RequestID != id {
		return Response{}, errors.New("Core reply does not match the request")
	}
	return resp, nil
}
