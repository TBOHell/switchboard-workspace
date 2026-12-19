package library

import (
	"crypto/sha256"
	"errors"
	"testing"
	"time"
)

func observed(path, data string) Observation {
	return Observation{Location{"root", path}, sha256.Sum256([]byte(data)), int64(len(data)), time.Now()}
}
func TestReferencedHistory(t *testing.T) {
	var r Registry
	o := observed("notes/a", "one")
	first, err := r.Register("A", o, AssetID{}, 0)
	if err != nil || first.Sequence != 1 || first.Asset == (AssetID{}) {
		t.Fatal(first, err)
	}
	if _, ok := r.Current("B", o.Location); ok {
		t.Fatal("visible before association")
	}
	same, err := r.Register("B", observed("notes/a", "one"), first.Asset, 1)
	if err != nil || same != first {
		t.Fatal(same, err)
	}
	copyRev, err := r.Register("A", observed("notes/b", "one"), AssetID{}, 0)
	if err != nil || copyRev.Asset == first.Asset {
		t.Fatal("merged identical files", err)
	}
	changed, err := r.Register("A", observed("notes/a", "two"), first.Asset, 1)
	if err != nil || changed.Sequence != 2 || changed.Asset != first.Asset {
		t.Fatal(changed, err)
	}
	if _, err = r.Register("C", o, first.Asset, 1); !errors.Is(err, ErrConflict) {
		t.Fatal("stale update", err)
	}
	if _, ok := r.Current("C", o.Location); ok {
		t.Fatal("stale request associated project")
	}
	if got, ok := r.Current("B", o.Location); !ok || got != changed {
		t.Fatal("shared revision missing")
	}
	reverted, err := r.Register("B", observed("notes/a", "one"), first.Asset, 2)
	if err != nil || reverted.Sequence != 3 || r.locations[o.Location].history[0] != first {
		t.Fatal("lost history", err)
	}
}
func TestInvalidRegistration(t *testing.T) {
	var r Registry
	for _, path := range []string{"", ".", "../x", "/x", "a//b", "a\x00b"} {
		if _, err := r.Register("A", observed(path, ""), AssetID{}, 0); err == nil {
			t.Errorf("accepted %q", path)
		}
	}
	if len(r.locations) != 0 {
		t.Fatal("invalid input mutated registry")
	}
}
