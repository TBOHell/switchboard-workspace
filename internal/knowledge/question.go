package knowledge

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// questionLine references the same verified text as the concept passages.
// Unclassified lines are searchable without creating new concept identities.
type questionLine struct {
	line, offset int
	text         string
	ids          []ID
}

type QuestionHit struct {
	Evidence
	concepts, terms int
}

func (h QuestionHit) BetterThan(other QuestionHit) bool {
	if h.concepts != other.concepts {
		return h.concepts > other.concepts
	}
	return h.terms > other.terms
}

// Question returns up to four cited lines for the foreground selector.
// Known topics anchor the search. Other words refine the ranking, or
// provide whole-word retrieval when the question has no known topic.
func (i *Index) Question(q string) []QuestionHit {
	if i == nil || len(q) > 512 || !utf8.ValidString(q) {
		return nil
	}
	ids := mentions(q)
	const filler = " a an and are as at be by can could did do does for from had has have how i in is it me of on or our please should tell that the their there these this to was we were what when where which who why will with would you your "
	terms := map[string]bool{}
	for _, term := range strings.Fields(words(q)) {
		if !strings.Contains(filler, " "+term+" ") {
			terms[term] = true
		}
	}
	if len(ids) == 0 && len(terms) == 0 {
		return nil
	}
	var best []QuestionHit
	for _, line := range i.lines {
		var h QuestionHit
		for _, id := range ids {
			if slices.Contains(line.ids, id) {
				h.concepts++
			}
		}
		if len(ids) > 0 && h.concepts == 0 {
			continue
		}
		normalized := words(line.text)
		for term := range terms {
			if strings.Contains(normalized, " "+term+" ") {
				h.terms++
			}
		}
		if h.terms == 0 && h.concepts == 0 {
			continue
		}
		pos := len(best)
		for pos > 0 && h.BetterThan(best[pos-1]) {
			pos--
		}
		if pos >= 4 {
			continue
		}
		h.Evidence = Evidence{i.Revision, line.line, line.offset, line.offset + len(line.text), line.text, slices.Clone(line.ids)}
		best = slices.Insert(best, pos, h)
		if len(best) > 4 {
			best = best[:4]
		}
	}
	return best
}
