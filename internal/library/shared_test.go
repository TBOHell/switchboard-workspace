package library

import (
	"errors"
	"testing"
	"time"
)

func TestSharedCommitChecksExactScope(t *testing.T) {
	m := new(memoryStore)
	r := registrationHistory(t, m)
	loc := Location{"root", "a"}
	if _, err := r.SharedScope("C", loc); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	scope, err := r.SharedScope("A", loc)
	if err != nil {
		t.Fatal(err)
	}
	next := observed("a", "new")
	refused := func() error { t.Fatal("wrote despite conflict"); return nil }
	invalid := next
	invalid.ObservedAt = time.Date(400000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := r.ApplyShared("A", scope, invalid, refused); err == nil {
		t.Fatal("unrepresentable timestamp")
	}
	partial := scope
	partial.Projects = []string{"A"}
	if err := r.ApplyShared("A", partial, next, refused); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	abort := errors.New("stale original")
	if err := r.ApplyShared("A", scope, next, func() error { return abort }); !errors.Is(err, abort) || len(m.events) != 5 {
		t.Fatal(err)
	}
	if _, err := r.Register("C", observed("a", "one"), scope.Status.Revision.Asset, 3); err != nil {
		t.Fatal(err)
	}
	if err := r.ApplyShared("A", scope, observed("a", "new"), refused); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	fresh, err := r.SharedScope("B", loc)
	if err != nil {
		t.Fatal(err)
	}
	writes := 0
	if err := r.ApplyShared("A", fresh, observed("a", "new"), func() error { writes++; return nil }); err != nil || writes != 1 {
		t.Fatal(err, writes)
	}
	assertRebuilt(t, r, openTestRegistry(t, m))
}
