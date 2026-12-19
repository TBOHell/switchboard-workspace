package healthipc

import (
	"context"
	"errors"
	"testing"
)

func TestRetrievalRejectsMixedRequests(t *testing.T) {
	var server Server
	calls := 0
	server.SetRetrieval(func(context.Context, ReferenceQuery) (ReferenceResult, error) {
		calls++
		return ReferenceResult{Excerpt: "private content"}, errors.New("private path")
	})
	req := Request{Action: actionRetrieve, RequestID: "test", Reference: &ReferenceQuery{Project: "p", Source: "s", Literal: "q"}}
	for _, change := range []func(*Request){
		func(r *Request) { r.Path = "/tmp/foreign" },
		func(r *Request) { r.Project = "foreign" },
		func(r *Request) { r.Command = []string{"run"} },
		func(r *Request) { r.RequestID = "" },
		func(r *Request) { r.Reference = nil },
	} {
		bad := req
		change(&bad)
		resp := server.retrieval(context.Background(), bad)
		if resp.OK || resp.Reference != nil || calls != 0 {
			t.Fatal(resp, calls)
		}
	}
	resp := server.retrieval(context.Background(), req)
	if resp.OK || resp.Reference != nil || resp.Error != "reference unavailable" || calls != 1 {
		t.Fatal(resp, calls)
	}
}
