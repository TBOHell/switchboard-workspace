package library

import "testing"

func TestMatchEvidence(t *testing.T) {
	r := registrationHistory(t, new(memoryStore))
	a, b := Location{"root", "a"}, Location{"root", "b"}
	for _, tc := range []struct {
		name, path, body        string
		state                   Presence
		continuous, informative bool
		want                    MatchKind
		seq                     uint64
	}{
		{"unchanged", "a", "one", Present, true, true, Unchanged, 3},
		{"edit", "a", "three", Present, true, true, Changed, 3},
		{"revert", "a", "two", Present, true, true, Reverted, 2},
		{"replacement", "a", "one", Present, false, true, Review, 3},
		{"move", "new", "one", Missing, false, true, PossibleMove, 3},
		{"copy", "new", "one", Present, false, true, PossibleCopy, 3},
		{"prior copy", "new", "two", Present, false, true, PossibleCopy, 2},
		{"prior missing", "new", "two", Missing, false, true, Review, 2},
		{"offline", "new", "one", Unknown, false, true, Review, 3},
		{"missing changed", "new", "new", Missing, false, true, Review, 0},
		{"tiny", "new", "one", Present, false, false, Independent, 0},
		{"independent", "new", "new", Present, false, true, Independent, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := r.Assess("A", observed(tc.path, tc.body), map[Location]Presence{a: tc.state}, tc.continuous, tc.informative)
			if err != nil || got.Kind != tc.want || tc.seq == 0 && len(got.Candidates) != 0 || tc.seq > 0 && (len(got.Candidates) != 1 || got.Candidates[0].Sequence != tc.seq) {
				t.Fatal(got, err)
			}
		})
	}
	view := map[Location]Presence{a: Missing, b: Present}
	for _, project := range []string{"A", "B", "C"} {
		got, err := r.Assess(project, observed("new", "one"), view, false, true)
		if err != nil || got.Kind != map[string]MatchKind{"A": Review, "B": PossibleMove, "C": Independent}[project] || len(got.Candidates) != map[string]int{"A": 2, "B": 1, "C": 0}[project] {
			t.Fatal(project, got, err)
		}
	}
	if r.position != 5 {
		t.Fatal("assessment changed registry")
	}
}
