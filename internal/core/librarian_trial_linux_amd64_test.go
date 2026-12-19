package core

import (
	"context"
	"errors"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/library"
)

// This test-only adapter can suggest an association from one authorized
// passage. It receives no grant store, SQL handle or tool callbacks.
type trialSuggestion struct {
	Concept  string
	Evidence healthipc.Citation
}

type trialModel func(context.Context, string, healthipc.Citation) (trialSuggestion, error)

// Recheck the original evidence after inference. A correct citation does
// not verify the suggested concept. Nothing here writes knowledge.
func trialPropose(ctx context.Context, read healthipc.RetrievalFunc, q healthipc.ReferenceQuery, model trialModel) (trialSuggestion, error) {
	var zero trialSuggestion
	if model == nil || q.Inspect == nil {
		return zero, ErrNotAuthorized
	}
	passage, err := read(ctx, q)
	if err != nil || passage.Match == nil || passage.Excerpt == "" {
		return zero, ErrNotAuthorized
	}
	candidate, err := model(ctx, passage.Excerpt, *passage.Match)
	if err != nil {
		return zero, err
	}
	if ctx.Err() != nil || candidate.Concept == "" || candidate.Evidence != *passage.Match {
		return zero, ErrNotAuthorized
	}
	fresh, err := read(ctx, q)
	if err != nil || fresh.Match == nil || *fresh.Match != candidate.Evidence || fresh.Excerpt != passage.Excerpt {
		return zero, ErrNotAuthorized
	}
	return candidate, nil
}

func TestLibrarianEvidenceTrial(t *testing.T) {
	ctx := context.Background()
	s, r, a, _ := referenceFixture(t)
	reg := new(library.Registry)
	_, err := s.RegisterText(ctx, reg, r, a, library.AssetID{}, 0)
	requireReferenceOK(t, err)
	grantFind(a)
	read := s.OwnerRetrieval(reg, func(context.Context, string, string) (TextReference, agentops.SessionLifecycle, []agentops.PermissionGrant, error) {
		return r, a.session, a.grants, nil
	}, 10)
	q := healthipc.ReferenceQuery{Project: r.ProjectID, Source: r.Source.Declaration.ID, Literal: "alpha"}
	match, err := read(ctx, q)
	requireReferenceOK(t, err)
	q.Inspect = match.Match
	for _, mode := range []string{"unavailable", "forged", "first", "replacement", "revoked", "denied"} {
		calls := 0
		candidate, err := trialPropose(ctx, read, q, func(_ context.Context, text string, e healthipc.Citation) (trialSuggestion, error) {
			calls++
			if text != "alpha" {
				t.Fatal(text)
			}
			switch mode {
			case "unavailable":
				return trialSuggestion{}, errors.New("offline")
			case "forged":
				e.Line++
			case "revoked":
				a.grants = nil
			}
			return trialSuggestion{Concept: "Greek letters", Evidence: e}, nil
		})
		if mode == "first" || mode == "replacement" {
			if err != nil || candidate.Evidence != *match.Match {
				t.Fatal(mode, err)
			}
		} else if err == nil || candidate != (trialSuggestion{}) {
			t.Fatal(mode, candidate)
		}
		if mode == "denied" && calls != 0 {
			t.Fatal("denied content reached adapter")
		}
		if mode == "unavailable" {
			got, err := read(ctx, q)
			if err != nil || got.Excerpt != "alpha" {
				t.Fatal("offline read lost", err)
			}
		}
	}
}
