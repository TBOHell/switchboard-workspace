package healthipc

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"
)

// ReferenceQuery cannot carry authority or a filesystem path. A citation
// requests inspection of a prior match against the same literal query.
type ReferenceQuery struct {
	Project string    `json:"project"`
	Source  string    `json:"source"`
	Literal string    `json:"literal"`
	Inspect *Citation `json:"inspect,omitempty"`
}

type Citation struct {
	Resource string `json:"resource"`
	Asset    string `json:"asset"`
	Sequence uint64 `json:"sequence"`
	SHA256   string `json:"sha256"`
	Line     int    `json:"line"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
}

type ReferenceResult struct {
	Match   *Citation `json:"match,omitempty"`
	Excerpt string    `json:"excerpt,omitempty"`
}

type RetrievalFunc func(context.Context, ReferenceQuery) (ReferenceResult, error)

const actionRetrieve = "reference.retrieve"

// SetRetrieval accepts only a handler bound to the local owner's authority.
// Never install a managed agent's session on the owner socket.
func (s *Server) SetRetrieval(f RetrievalFunc) { s.retrieve.Store(&f) }

func (s *Server) retrieval(ctx context.Context, req Request) Response {
	resp := Response{Version: protocolVersion, RequestID: req.RequestID, Error: "reference unavailable"}
	f := s.retrieve.Load()
	q := req.Reference
	if f == nil || *f == nil || q == nil || q.Project == "" || q.Source == "" || q.Literal == "" || req.RequestID == "" || req.Project != "" || req.Target != "" || req.Path != "" || req.RunID != "" || req.Digest != "" || req.IdempotencyKey != "" || req.Profile != "" || req.Command != nil {
		return resp
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	result, err := (*f)(ctx, *q)
	if err != nil || ctx.Err() != nil {
		return resp
	}
	resp.OK, resp.Error, resp.State, resp.Reference = true, "", "ready", &result
	return resp
}

func Retrieve(path string, q ReferenceQuery) (ReferenceResult, error) {
	var zero ReferenceResult
	if !utf8.ValidString(q.Project) || !utf8.ValidString(q.Source) || !utf8.ValidString(q.Literal) {
		return zero, errors.New("invalid reference text")
	}
	id, err := newID()
	if err != nil {
		return zero, err
	}
	resp, err := exchange(path, Request{Version: protocolVersion, RequestID: id, Action: actionRetrieve, Reference: &q}, 3*time.Second)
	if err != nil {
		return zero, err
	}
	if resp.RequestID != id || !resp.OK || resp.Reference == nil {
		return zero, errors.New("reference unavailable")
	}
	return *resp.Reference, nil
}
