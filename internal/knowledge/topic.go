package knowledge

import (
	"context"
	"strings"
	"unicode/utf8"
)

// ResolveTopic expands only complete, explicit aliases. A longer literal
// query mentioning one concept must not broaden an Everything search.
func ResolveTopic(query string) string {
	return lookupTopic(query).Label
}

func lookupTopic(query string) Concept {
	if len(query) > 512 || !utf8.ValidString(query) {
		return Concept{}
	}
	q := words(query)
	for _, c := range vocabulary {
		if q == words(c.Label) {
			return c
		}
		for _, alias := range c.Aliases {
			if q == words(alias) {
				return c
			}
		}
	}
	return Concept{}
}

// TopicLine finds the first witness in an already authorized text snapshot.
// The line number is a navigation hint. Recheck the source on opening it.
func TopicLine(ctx context.Context, text, query string) (int, error) {
	concept := lookupTopic(query)
	if concept.Label == "" {
		return 0, ctx.Err()
	}
	terms := []string{words(concept.Label)}
	for _, alias := range concept.Aliases {
		terms = append(terms, words(alias))
	}
	for line := 1; text != ""; line++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		var part string
		part, text, _ = strings.Cut(text, "\n")
		if part == "" {
			continue
		}
		normalized := words(part)
		for _, term := range terms {
			if strings.Contains(normalized, term) {
				return line, nil
			}
		}
	}
	return 0, nil
}
