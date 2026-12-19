package knowledge

import (
	"strings"
	"unicode"
)

// DescribeText extracts a short heading or a bounded set of topic words.
// The caller authorizes both the read and retaining these words as metadata.
func DescribeText(data []byte) string {
	type term struct {
		word  string
		score int
	}
	var terms []term
	positions := map[string]int{}
	const skip = " the this that and are for with from which have will has not into you your our was were its their they these those how can should would could about using use used file document text new "
	fenced := false
	var headings []string
	for n, line := range strings.SplitN(string(data), "\n", 257) {
		if n == 256 {
			break
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			fenced = !fenced
			continue
		}
		if fenced || len(line) > 2048 || strings.ContainsAny(line, "@=/\\") || strings.Contains(strings.ToLower(line), "password") {
			continue
		}
		weight := 1
		if strings.HasPrefix(line, "#") {
			weight = 4
			title := strings.TrimSpace(strings.TrimLeft(line, "#"))
			if len(headings) < 3 && len(title) > 0 && len(title) <= 40 && strings.IndexFunc(title, func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !strings.ContainsRune(" -&", r)
			}) < 0 {
				headings = append(headings, title)
			}
		}
		for _, word := range strings.FieldsFunc(line, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
			key := strings.ToLower(word)
			if len(word) < 3 || len(word) > 22 || strings.IndexFunc(word, unicode.IsDigit) >= 0 || strings.Contains(skip, " "+key+" ") {
				continue
			}
			if i, ok := positions[key]; ok {
				terms[i].score += weight
				continue
			}
			positions[key] = len(terms)
			terms = append(terms, term{word, weight})
		}
	}
	if len(headings) == 3 {
		return "“" + headings[0] + "” includes sections on “" + headings[1] + "” and “" + headings[2] + "”."
	}
	if len(headings) == 2 {
		return "This document covers “" + headings[0] + "” and “" + headings[1] + "”."
	}
	if len(headings) == 1 && len(strings.Fields(headings[0])) > 1 {
		return "This document is about “" + headings[0] + "”."
	}
	var topics []string
	for len(topics) < 3 {
		best := -1
		for i, t := range terms {
			if t.score > 0 && (best < 0 || t.score > terms[best].score) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		topics = append(topics, terms[best].word)
		terms[best].score = 0
	}
	switch len(topics) {
	case 0:
		return "This file has too little descriptive text to identify a topic."
	case 1:
		return "This document mentions " + topics[0] + "."
	case 2:
		return "This document mentions " + topics[0] + " and " + topics[1] + "."
	default:
		return "This document covers " + topics[0] + ", " + topics[1] + " and " + topics[2] + "."
	}
}
