//go:build rehearsal

package core

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/TBOHell/switchboard-workspace/internal/knowledge"
)

type labCitation struct {
	Second   bool
	Revision uint64
	Line     int
	Text     string
}

type labAnswer struct {
	Quotes         []labCitation
	Topics, Shared []string
	Method         string
	Partial        bool
}

// The first pass records exactly what the bounded selector would receive.
// Only validated numeric choices are cached, scoped to this reader and revisions.
type labSelection struct {
	request *knowledge.SelectionRequest
	raw     []byte
	key     [32]byte
	cache   map[[32]byte][]byte
	method  string
	scope   string
}

func (l *labSelection) Choose(_ context.Context, req knowledge.SelectionRequest) ([]byte, error) {
	data, _ := json.Marshal(req)
	l.key = sha256.Sum256(append([]byte(l.scope), data...))
	if prev, ok := l.cache[l.key]; ok {
		l.method = "Reused Qwen selection"
		return prev, nil
	}
	l.request = &req
	return l.raw, nil
}

func (l *labSelection) selected() {
	if l.method != "" {
		return
	}
	l.method = "Qwen suggestion"
	if len(l.cache) < 32 {
		l.cache[l.key] = l.raw
	}
}

func (out *labAnswer) cite(e knowledge.Evidence, second bool) {
	out.Quotes = append(out.Quotes, labCitation{second, e.Revision.Sequence, e.Line, e.Text})
}

func (out *labAnswer) describe(a, b *knowledge.Index) {
	out.Partial = a.Skipped
	seen := map[knowledge.ID]bool{}
	for _, e := range a.Search("") {
		for _, id := range e.Mentions {
			if !seen[id] {
				out.Topics = append(out.Topics, knowledge.Label(id))
				seen[id] = true
			}
		}
	}
	if b != nil {
		out.Partial = out.Partial || b.Skipped
		for _, link := range knowledge.Shared(a, b) {
			out.Shared = append(out.Shared, fmt.Sprintf("%s · lines %d / %d", knowledge.Label(link.Concept), link.Left.Line, link.Right.Line))
		}
	}
}

func (out *labAnswer) ask(ctx context.Context, a, b *knowledge.Index, q string, l *labSelection) {
	hits := [2][]knowledge.QuestionHit{a.Question(q), nil}
	if b != nil {
		hits[1] = b.Question(q)
	}
	// Interleave sources so the four-candidate limit leaves room for both.
	first := 0
	if len(hits[1]) > 0 && (len(hits[0]) == 0 || hits[1][0].BetterThan(hits[0][0])) {
		first = 1
	}
	var choices []string
	var refs []labCitation
	for i := 0; i < 4; i++ {
		for _, side := range []int{first, 1 - first} {
			list := hits[side]
			if i < len(list) && len(choices) < 4 {
				e := list[i]
				choices = append(choices, e.Text)
				refs = append(refs, labCitation{side == 1, e.Revision.Sequence, e.Line, e.Text})
			}
		}
	}
	if len(refs) == 0 {
		return
	}
	best := 0
	if n, err := (knowledge.LocalSelector{Runtime: l}).Select(ctx, q, choices); err == nil {
		best = n
		l.selected()
	}
	out.Quotes = append(out.Quotes, refs[best])
	for _, ref := range refs {
		if ref.Second != refs[best].Second {
			out.Quotes = append(out.Quotes, ref)
			break
		}
	}
}

func selectionScope(idx *knowledge.Index) string {
	r := idx.Revision
	return fmt.Sprintf("%q/%d/%x/", r.Asset, r.Sequence, r.Observation.SHA256)
}

func validQuestion(q string) bool {
	return len(q) <= 512 && (q == "" || strings.TrimSpace(q) != "")
}

// A missing summary can be created for a new revision. A hidden summary
// must first be restored through the existing owner controls.
func (list summaryList) reviewable(asset string) bool {
	if issue := list.Issues[asset]; issue != "" && issue != "stale" {
		return false
	}
	return list.Tokens[asset] == "" || list.Descriptions[asset] != ""
}
