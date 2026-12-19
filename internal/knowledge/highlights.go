package knowledge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/TBOHell/switchboard-workspace/internal/library"
)

// HighlightSelector can only propose two indexes into a bounded list of
// untrusted sentences. It has no authority to write, execute, or cite paths.
type HighlightSelector interface {
	Pick(context.Context, []string) ([2]int, error)
}

var ErrNoHighlights = errors.New("two distinct cited sentences unavailable")

type Highlights struct {
	Sentences       [2]Evidence
	SelectedByModel bool
}

// PickHighlights is an extractive trial. Preserve original byte coordinates
// and sentence order. Abstain on fragments rather than completing them.
// Caller must authorize reading and separately authorize any model invocation.
func PickHighlights(ctx context.Context, rev library.Revision, data []byte, model HighlightSelector) (Highlights, error) {
	if err := ctx.Err(); err != nil {
		return Highlights{}, err
	}
	if rev.Sequence == 0 || len(data) > 1<<20 || !utf8.Valid(data) || int64(len(data)) != rev.Observation.Size || sha256.Sum256(data) != rev.Observation.SHA256 {
		return Highlights{}, ErrNoHighlights
	}
	const limit = 16
	var choices []Evidence
	seen := map[string]bool{}
	offset := 0
	fenced := false
	for line := 1; offset < len(data) && len(choices) < limit; line++ {
		if err := ctx.Err(); err != nil {
			return Highlights{}, err
		}
		end := bytes.IndexByte(data[offset:], '\n')
		if end < 0 {
			end = len(data) - offset
		}
		start := offset
		offset += end + 1
		if end > 4096 {
			continue
		}
		raw := string(data[start : start+end])
		text := strings.TrimSpace(raw)
		if strings.HasPrefix(text, "```") || strings.HasPrefix(text, "~~~") {
			fenced = !fenced
			continue
		}
		if fenced || text == "" || strings.ContainsAny(text[:1], "#>|*-") {
			continue
		}
		from := 0
		for pos, r := range raw {
			if r != '.' && r != '?' && r != '!' {
				continue
			}
			stop := pos + 1
			if stop < len(raw) {
				next, _ := utf8.DecodeRuneInString(raw[stop:])
				if !unicode.IsSpace(next) {
					continue
				}
			}
			piece := raw[from:stop]
			sentence := strings.TrimSpace(piece)
			begin := start + from + strings.Index(piece, sentence)
			from = stop
			key := strings.ToLower(sentence)
			if len(sentence) > 280 || len(strings.Fields(sentence)) < 3 || seen[key] || strings.IndexFunc(sentence, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0 {
				continue
			}
			seen[key] = true
			choices = append(choices, Evidence{Revision: rev, Line: line, Start: begin, End: begin + len(sentence), Text: sentence})
			if len(choices) == limit {
				break
			}
		}
	}
	if len(choices) < 2 {
		return Highlights{}, ErrNoHighlights
	}
	pair := [2]int{0, 1}
	selected := false
	if model != nil && len(choices) > 2 {
		quotes := make([]string, len(choices))
		for n, e := range choices {
			quotes[n] = e.Text
		}
		answer, err := model.Pick(ctx, quotes)
		if err == nil && answer[0] >= 0 && answer[1] >= 0 && answer[0] < len(choices) && answer[1] < len(choices) && answer[0] != answer[1] {
			pair = answer
			selected = true
		}
	}
	if err := ctx.Err(); err != nil {
		return Highlights{}, err
	}
	if pair[0] > pair[1] {
		pair[0], pair[1] = pair[1], pair[0]
	}
	return Highlights{[2]Evidence{choices[pair[0]], choices[pair[1]]}, selected}, nil
}
