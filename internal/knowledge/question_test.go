package knowledge

import (
	"strings"
	"testing"
)

func TestQuestionBeyondVocabulary(t *testing.T) {
	text := "Cooling fans\r\nCooling cooling cooling\r\nCafé cooling schedule\r\nCaféteria schedules\r\nCafé schedule\nCafé\nCafé"
	idx := fixture(t, "p", text)
	hits := idx.Question("What is the CAFÉ cooling schedule?")
	if len(hits) != 4 {
		t.Fatal(len(hits))
	}
	for i, line := range []int{3, 5, 1, 2} {
		h := hits[i]
		if h.Line != line || text[h.Start:h.End] != h.Text || h.Revision != idx.Revision {
			t.Fatal(h)
		}
	}
	if len(idx.Search("")) != 0 {
		t.Fatal("keywords entered concept memory")
	}
	for _, q := range []string{"", "what is the?", "cool", "coolant", strings.Repeat("x", 513)} {
		if len(idx.Question(q)) != 0 {
			t.Fatal(q)
		}
	}
}

func TestQuestionAnchorsAndLimits(t *testing.T) {
	idx := fixture(t, "p", "Recovery\nCooling schedule\nRestore cooling schedule\n"+strings.Repeat("z", 2049)+" excluded")
	hits := idx.Question("What is the recovery cooling schedule?")
	if len(hits) != 2 || hits[0].Line != 3 || hits[1].Line != 1 {
		t.Fatal(hits)
	}
	hits[0].Mentions[0] = ID{}
	if len(idx.Question("restore")) != 2 || !idx.Skipped || len(idx.Question("excluded")) > 0 {
		t.Fatal("alias or scan boundary")
	}
}
