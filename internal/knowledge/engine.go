// Package knowledge links already authorized text to a small trial vocabulary.
// Callers must check permission and freshness again before releasing evidence.
package knowledge

import (
	"context"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/TBOHell/switchboard-workspace/internal/library"
)

type ID [16]byte
type Concept struct {
	ID      ID
	Label   string
	Aliases []string
}

// Fixed seed IDs survive application restarts, renames and model changes.
// Terms are explicit aliases, never inferred synonyms from a shared document.
var vocabulary = []Concept{
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0x99, 0x7f, 0xe4, 0xbf, 0xb8, 0x1d, 0x70, 0xca, 0xae, 0x33, 0xa2}, "Latitude 7420", []string{"Latitude", "7420"}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x71, 0xdb, 0xa4, 0x4, 0x1d, 0xc0, 0xc3, 0x67, 0x1c, 0xd2}, "Progressive Knowledge Enrichment", []string{"PKE"}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x76, 0xd9, 0x92, 0x43, 0xff, 0xf7, 0x99, 0xaf, 0xa1, 0x7f}, "Knowledge Engine", []string{"M3"}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x78, 0xd9, 0x84, 0x70, 0xce, 0x3c, 0x76, 0xf5, 0x8, 0xd1}, "Local AI Librarian", []string{"Librarian", "Local Librarian"}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x70, 0xb6, 0xaa, 0x51, 0x68, 0xf, 0xfa, 0x91, 0x8, 0x7d}, "Recovery", []string{"restore", "restoration"}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x7e, 0x6a, 0x98, 0x92, 0x53, 0xf2, 0x76, 0x67, 0x9, 0x22}, "Backup", []string{"backups"}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x73, 0xcc, 0xaf, 0xb0, 0x23, 0x76, 0xe8, 0x7e, 0xc9, 0xce}, "Source links", []string{"source-linked", "source link"}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x78, 0x92, 0x94, 0x50, 0x6a, 0x14, 0x31, 0x8d, 0xf1, 0xde}, "Inference", []string{"inference-dependent"}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x7e, 0x13, 0x84, 0xc0, 0xb8, 0xe6, 0x79, 0x9, 0xab, 0x7e}, "Library", []string{}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x7f, 0xb6, 0x8d, 0xd9, 0x94, 0x7f, 0xe6, 0x5, 0x51, 0x96}, "SQLite", []string{}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x70, 0xa5, 0xa8, 0xa2, 0x3d, 0x56, 0x9f, 0xad, 0x2b, 0x23}, "Offline", []string{"offline-first"}},
	{ID{0x1, 0xa2, 0x8a, 0xd2, 0x5f, 0xa5, 0x78, 0x37, 0xb2, 0x20, 0xbc, 0x50, 0x6e, 0xd1, 0x63, 0xc3}, "Asset identity", []string{"asset IDs", "asset ID", "asset identities"}},
}

func Concepts() []Concept {
	out := slices.Clone(vocabulary)
	for i := range out {
		out[i].Aliases = slices.Clone(out[i].Aliases)
	}
	return out
}

type Evidence struct {
	Revision         library.Revision
	Line, Start, End int
	Text             string
	Mentions         []ID
}

type Index struct {
	Project  string
	Revision library.Revision
	passages []Evidence
	lines    []questionLine
	Skipped  bool
}

func words(s string) string {
	return " " + strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	}), " ") + " "
}

func mentions(s string) []ID {
	normalized := words(s)
	var found []ID
	for _, c := range vocabulary {
		match := strings.Contains(normalized, words(c.Label))
		for _, alias := range c.Aliases {
			if strings.Contains(normalized, words(alias)) {
				match = true
				break
			}
		}
		if match {
			found = append(found, c.ID)
		}
	}
	return found
}

// Extract keeps line citations in original UTF-8 byte coordinates. Limits
// bound the preview's work and are not production indexing thresholds.
func Extract(ctx context.Context, project string, rev library.Revision, data []byte) (*Index, error) {
	if project == "" || rev.Sequence == 0 || len(data) > 1<<20 || !utf8.Valid(data) || int64(len(data)) != rev.Observation.Size || sha256.Sum256(data) != rev.Observation.SHA256 {
		return nil, errors.New("invalid knowledge source")
	}
	idx := &Index{Project: project, Revision: rev}
	offset := 0
	for n, line := range strings.Split(string(data), "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(idx.passages) >= 256 || n >= 4096 {
			idx.Skipped = true
			break
		}
		text := strings.TrimSuffix(line, "\r")
		if len(text) > 2048 {
			idx.Skipped = true
		} else if text != "" {
			ids := mentions(text)
			idx.lines = append(idx.lines, questionLine{n + 1, offset, text, ids})
			if len(ids) > 0 {
				idx.passages = append(idx.passages, Evidence{rev, n + 1, offset, offset + len(text), text, ids})
			}
		}
		offset += len(line) + 1
	}
	return idx, nil
}

func Label(id ID) string {
	for _, c := range vocabulary {
		if c.ID == id {
			return c.Label
		}
	}
	return ""
}

// Search ranks lines containing more named concepts first. A shared line
// indicates co-mention only. It establishes no causal or factual relation.
func (i *Index) Search(question string) []Evidence {
	if len(question) > 512 || !utf8.ValidString(question) {
		return nil
	}
	ids := mentions(question)
	if strings.TrimSpace(question) != "" && len(ids) == 0 {
		return nil
	}
	var result []Evidence
	score := func(e Evidence) int {
		n := 0
		for _, id := range ids {
			if slices.Contains(e.Mentions, id) {
				n++
			}
		}
		return n
	}
	for _, e := range i.passages {
		if len(ids) == 0 || score(e) > 0 {
			e.Mentions = slices.Clone(e.Mentions)
			result = append(result, e)
		}
	}
	slices.SortStableFunc(result, func(a, b Evidence) int { return score(b) - score(a) })
	return result
}

type Link struct {
	Concept     ID
	Left, Right Evidence
}

// Shared requires two independently authorized indexes from the same project.
// Return the first witness on each side for each shared concept.
func Shared(a, b *Index) []Link {
	if a.Project != b.Project || a.Revision.Asset == b.Revision.Asset {
		return nil
	}
	var links []Link
	for _, c := range vocabulary {
		left, right := a.Search(c.Label), b.Search(c.Label)
		if len(left) > 0 && len(right) > 0 {
			links = append(links, Link{c.ID, left[0], right[0]})
		}
	}
	return links
}

// Selector can propose a passage number only. It receives no paths, tools,
// credentials or ability to introduce uncited text into the result.
type Selector interface {
	Select(context.Context, string, []string) (int, error)
}
type Selection struct {
	Evidence Evidence
	Proposed bool
	Fallback bool
}

func (i *Index) Select(ctx context.Context, question string, model Selector) (Selection, error) {
	if err := ctx.Err(); err != nil {
		return Selection{}, err
	}
	hits := i.Search(question)
	if len(hits) == 0 {
		return Selection{}, errors.New("no supporting passage")
	}
	result := Selection{Evidence: hits[0]}
	if model == nil || len(hits) == 1 {
		return result, nil
	}
	var quotes []string
	for _, e := range hits[:min(len(hits), 4)] {
		quotes = append(quotes, e.Text)
	}
	n, err := model.Select(ctx, question, quotes)
	if ctx.Err() != nil {
		return Selection{}, ctx.Err()
	}
	if err != nil || n < 0 || n >= len(quotes) {
		result.Fallback = true
		return result, nil
	}
	return Selection{Evidence: hits[n], Proposed: true}, nil
}
