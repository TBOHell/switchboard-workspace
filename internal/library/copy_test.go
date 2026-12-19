package library

import (
	"errors"
	"testing"
	"time"
)

func TestReviewedCopy(t *testing.T) {
	m := new(memoryStore)
	r := registrationHistory(t, m)
	prior, _ := r.Status("A", Location{"root", "a"})
	origin := CopySource{prior.Revision.Asset, 2, prior.Position}
	o := observed("copy", "two")
	for _, bad := range []CopySource{{}, {origin.Asset, 1, origin.Position}, {origin.Asset, 0, origin.Position}, {origin.Asset, 4, origin.Position}, {origin.Asset, 2, origin.Position - 1}} {
		if _, err := r.RegisterCopy("A", o, bad); !errors.Is(err, ErrConflict) {
			t.Fatal(bad, err)
		}
	}
	if _, err := r.RegisterCopy("C", o, origin); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	rev, err := r.RegisterCopy("A", o, origin)
	if err != nil || rev.Asset == origin.Asset || rev.Sequence != 1 || len(m.events) != 6 {
		t.Fatal(rev, err)
	}
	if _, err := r.Register("C", observed("copy", "two"), rev.Asset, 1); err != nil {
		t.Fatal(err)
	}
	r = openTestRegistry(t, m)
	for _, p := range []string{"A", "B", "C"} {
		got, ok := r.CopyOrigin(p, rev.Asset)
		if ok != (p == "A") || ok && got != origin {
			t.Fatal(p, got, ok)
		}
	}
	if err := r.MarkMissing("A", prior, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.RegisterCopy("A", observed("another", "two"), origin); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if got, ok := openTestRegistry(t, m).CopyOrigin("A", rev.Asset); !ok || got != origin {
		t.Fatal(got, ok)
	}
	m.events[5].Copy.Sequence = 3
	if got, err := OpenRegistry(m); err == nil || got != nil {
		t.Fatal("accepted wrong source revision")
	}
}
