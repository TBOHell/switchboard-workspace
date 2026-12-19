package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

// SelectionRuntime is a trial interface for a separately authorized local runtime.
// Implementations must enforce transport limits and honor cancellation. This
// interface alone provides neither sandboxing nor authorization.
type SelectionRuntime interface {
	Choose(context.Context, SelectionRequest) ([]byte, error)
}

// Question and Candidates are untrusted text. The only accepted reply is a
// JSON array of distinct zero-based candidate numbers, in preference order.
type SelectionRequest struct {
	Task       string
	Question   string
	Candidates []string
	Count      int
}

// LocalSelector supports both existing extractive operations. Callers retain
// revision IDs, locations and evidence. No runtime is enabled by default.
type LocalSelector struct{ Runtime SelectionRuntime }

var _ Selector = LocalSelector{}
var _ HighlightSelector = LocalSelector{}
var errSelection = errors.New("local selection unavailable")

func (a LocalSelector) Select(ctx context.Context, question string, quotes []string) (int, error) {
	if strings.TrimSpace(question) == "" || len(question) > 512 || !utf8.ValidString(question) {
		return 0, errSelection
	}
	pair, err := a.choose(ctx, "passage", question, quotes, 1, 4, 2048)
	return pair[0], err
}

func (a LocalSelector) Pick(ctx context.Context, quotes []string) ([2]int, error) {
	return a.choose(ctx, "highlights", "", quotes, 2, 16, 280)
}

func (a LocalSelector) choose(ctx context.Context, task, question string, quotes []string, count, maxItems, maxBytes int) ([2]int, error) {
	var zero [2]int
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if a.Runtime == nil || len(quotes) <= count || len(quotes) > maxItems {
		return zero, errSelection
	}
	for _, q := range quotes {
		if q == "" || len(q) > maxBytes || !utf8.ValidString(q) {
			return zero, errSelection
		}
	}
	raw, err := a.Runtime.Choose(ctx, SelectionRequest{Task: task, Question: question, Candidates: append([]string(nil), quotes...), Count: count})
	if stopped := ctx.Err(); stopped != nil {
		return zero, stopped
	}
	// Decode pointers so a JSON null cannot silently become candidate zero.
	var indexes []*int
	if err != nil || len(raw) > 64 || json.Unmarshal(raw, &indexes) != nil || len(indexes) != count {
		return zero, errSelection
	}
	var result [2]int
	for n, id := range indexes {
		if id == nil || *id < 0 || *id >= len(quotes) || n == 1 && *id == result[0] {
			return zero, errSelection
		}
		result[n] = *id
	}
	return result, nil
}
