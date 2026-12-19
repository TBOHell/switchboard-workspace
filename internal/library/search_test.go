package library

import "testing"

func TestSearch(t *testing.T) {
	store := new(memoryStore)
	registrationHistory(t, store)
	r := openTestRegistry(t, store)
	a, _ := r.Current("A", Location{"root", "a"})
	b, _ := r.Current("A", Location{"root", "b"})
	entries := []CatalogEntry{
		{a.Asset, 1, a.Observation.Location, "text/plain", []string{"stale"}},
		{a.Asset, 3, a.Observation.Location, "text/plain", []string{"review", "draft"}},
		{a.Asset, 3, a.Observation.Location, "text/plain", []string{"draft"}},
		{b.Asset, 1, b.Observation.Location, "image/png", []string{"draft"}},
	}
	for _, tc := range []struct {
		q     SearchQuery
		count int
	}{
		{SearchQuery{Project: "A"}, 2},
		{SearchQuery{Project: "B"}, 1},
		{SearchQuery{Project: "C"}, 0},
		{SearchQuery{Project: "A", Tag: "stale"}, 0},
		{SearchQuery{Project: "A", Tag: "rev"}, 0},
		{SearchQuery{Project: "A", Name: "A", MediaType: "TEXT/plain", Tag: "Review"}, 1},
		{SearchQuery{Project: "B", MediaType: "image/png"}, 0},
		{SearchQuery{Project: "A", Name: "b", Tag: "draft"}, 1},
	} {
		got, err := r.Search(tc.q, entries)
		if err != nil || len(got) != tc.count {
			t.Fatal(tc.q, got, err)
		}
	}
	if got, err := r.Search(SearchQuery{Project: "A"}, nil); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
}
