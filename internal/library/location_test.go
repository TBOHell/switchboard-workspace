package library

import (
	"errors"
	"testing"
	"time"
)

func TestMissingAndConfirmedMove(t *testing.T) {
	m := new(memoryStore)
	r := registrationHistory(t, m)
	old := Location{"root", "a"}
	prior, _ := r.Status("A", old)
	cat := []CatalogEntry{{Asset: prior.Revision.Asset, Sequence: 3, Location: old}}
	if err := r.MarkMissing("C", prior, time.Now()); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if err := r.MarkMissing("A", prior, prior.CheckedAt.Add(-time.Second)); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if err := r.MarkMissing("A", prior, time.Now()); err != nil {
		t.Fatal(err)
	}
	r = openTestRegistry(t, m)
	missing, ok := r.Status("B", old)
	if !ok || missing.State != Missing || missing.Revision.Asset != prior.Revision.Asset {
		t.Fatal(missing)
	}
	if _, ok := r.Status("C", old); ok {
		t.Fatal("unrelated project")
	}
	if _, ok := r.Current("A", old); ok {
		t.Fatal("missing shown as current")
	}
	if _, err := r.Register("A", observed("a", "one"), prior.Revision.Asset, 3); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	assertHidden := func() {
		got, err := r.Search(SearchQuery{Project: "A"}, cat)
		if err != nil || len(got) != 0 {
			t.Fatal(got, err)
		}
	}
	assertHidden()
	for _, o := range []Observation{observed("b", "one"), observed("c", "other"), observed("../x", "one"), prior.Revision.Observation} {
		if err := r.ConfirmLocation("A", missing, o); !errors.Is(err, ErrConflict) {
			t.Fatal(o, err)
		}
	}
	if len(m.events) != 6 {
		t.Fatal("conflict changed registry")
	}
	next := observed("c", "one")
	if err := r.ConfirmLocation("A", missing, next); err != nil {
		t.Fatal(err)
	}
	r = openTestRegistry(t, m)
	assertHidden()
	if _, ok := r.Status("B", old); ok {
		t.Fatal("old path still active")
	}
	moved, ok := r.Status("B", next.Location)
	if !ok || moved.State != Present || moved.Revision.Asset != prior.Revision.Asset || moved.Revision.Sequence != 3 || r.locations[next.Location].history[2].Observation.Location != old {
		t.Fatal(moved)
	}
	cat[0].Location = next.Location
	if got, err := r.Search(SearchQuery{Project: "B"}, cat); err != nil || len(got) != 1 || got[0].Observation.Location != next.Location {
		t.Fatal(got, err)
	}
	match, err := r.Assess("B", observed("c", "two"), map[Location]Presence{next.Location: Present}, true, true)
	if err != nil || match.Kind != Reverted || match.Candidates[0].Observation.Location != (Location{}) {
		t.Fatal(match, err)
	}
	if err := r.MarkMissing("A", moved, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := r.ConfirmLocation("A", missing, observed("a", "one")); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	again, _ := r.Status("A", next.Location)
	if err := r.ConfirmLocation("B", again, observed("c", "one")); err != nil {
		t.Fatal(err)
	}
	if err := r.MarkMissing("A", moved, time.Now()); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if rev, err := r.Register("B", observed("c", "three"), moved.Revision.Asset, 3); err != nil || rev.Sequence != 4 {
		t.Fatal(rev, err)
	}
	assertRebuilt(t, r, openTestRegistry(t, m))
}

func TestLocationUncertainAndCorrupt(t *testing.T) {
	m := new(memoryStore)
	r := registrationHistory(t, m)
	loc := Location{"root", "a"}
	prior, _ := r.Status("A", loc)
	m.failAfter = true
	if err := r.MarkMissing("A", prior, time.Now()); !errors.Is(err, ErrReload) {
		t.Fatal(err)
	}
	if _, ok := r.Status("A", loc); ok {
		t.Fatal("uncertain read")
	}
	if got, _ := openTestRegistry(t, m).Status("A", loc); got.State != Missing {
		t.Fatal(got)
	}
	tr := m.events[5].Transition
	for _, bad := range []LocationTransition{{loc, prior.Position, Unknown}, {loc, prior.Position + 1, Missing}, {Location{"root", "b"}, prior.Position, Missing}} {
		m.events[5].Transition = &bad
		if got, err := OpenRegistry(m); err == nil || got != nil {
			t.Fatal("accepted invalid transition")
		}
	}
	m.events[5].Transition = tr
}
