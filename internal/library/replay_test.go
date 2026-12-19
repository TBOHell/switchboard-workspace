package library

import (
	"errors"
	"reflect"
	"sync"
	"testing"
)

type memoryStore struct {
	events                []Registration
	failBefore, failAfter bool
}

func (m *memoryStore) Append(e Registration) error {
	if m.failBefore {
		return errors.New("write failed")
	}
	m.events = append(m.events, e)
	if m.failAfter {
		return errors.New("lost acknowledgement")
	}
	return nil
}
func (m *memoryStore) Replay(apply func(Registration) error) error {
	for _, e := range m.events {
		if err := apply(e); err != nil {
			return err
		}
	}
	return nil
}

func openTestRegistry(t *testing.T, s Store) *Registry {
	t.Helper()
	r, err := OpenRegistry(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func registrationHistory(t *testing.T, s Store) *Registry {
	t.Helper()
	r := openTestRegistry(t, s)
	var rev Revision
	for i, body := range []string{"one", "one", "one", "two", "one"} {
		project := "A"
		if i >= 2 {
			project = "B"
		}
		var err error
		rev, err = r.Register(project, observed("a", body), rev.Asset, rev.Sequence)
		if err != nil {
			t.Fatal(err)
		}
	}
	copyRev, err := r.Register("A", observed("b", "one"), AssetID{}, 0)
	if err != nil || copyRev.Asset == rev.Asset || rev.Sequence != 3 || r.position != 5 {
		t.Fatal(copyRev, rev, err)
	}
	return r
}
func assertRebuilt(t *testing.T, before, after *Registry) {
	t.Helper()
	if before.position != after.position || !reflect.DeepEqual(before.ids, after.ids) {
		t.Fatal("identity index mismatch")
	}
	for loc, a := range before.locations {
		b := after.locations[loc]
		if b == nil || a.origin != b.origin || !reflect.DeepEqual(a.projects, b.projects) || len(a.history) != len(b.history) {
			t.Fatal("association or history mismatch")
		}
		x, y := a.location, b.location
		if !x.CheckedAt.Equal(y.CheckedAt) || !x.Revision.Observation.ObservedAt.Equal(y.Revision.Observation.ObservedAt) {
			t.Fatal("location time mismatch")
		}
		y.CheckedAt = x.CheckedAt
		y.Revision.Observation.ObservedAt = x.Revision.Observation.ObservedAt
		if x != y {
			t.Fatal("location mismatch")
		}
		for i, v := range a.history {
			got := b.history[i]
			if !got.Observation.ObservedAt.Equal(v.Observation.ObservedAt) {
				t.Fatal("time mismatch")
			}
			got.Observation.ObservedAt = v.Observation.ObservedAt
			if got != v {
				t.Fatal("revision mismatch")
			}
		}
	}
}
func TestRebuild(t *testing.T) {
	m := new(memoryStore)
	r := registrationHistory(t, m)
	assertRebuilt(t, r, openTestRegistry(t, m))
	for _, mutate := range []func([]Registration){
		func(e []Registration) { e[0].Position++ },
		func(e []Registration) { e[1].Previous = 0 },
		func(e []Registration) { e[1].Project = "A" },
		func(e []Registration) { e[2].Asset = AssetID{} },
		func(e []Registration) { e[3].Observation.Location.RelativePath = "../x" },
		func(e []Registration) { e[4].Asset = e[0].Asset },
	} {
		bad := &memoryStore{events: append([]Registration(nil), m.events...)}
		mutate(bad.events)
		if got, err := OpenRegistry(bad); err == nil || got != nil {
			t.Fatal("published corrupt replay")
		}
	}
}
func TestUncertainCommit(t *testing.T) {
	for _, committed := range []bool{false, true} {
		m := new(memoryStore)
		r := registrationHistory(t, m)
		m.failBefore, m.failAfter = !committed, committed
		o := observed("a", "three")
		last, _ := r.Current("A", o.Location)
		if _, err := r.Register("C", o, last.Asset, last.Sequence); !errors.Is(err, ErrReload) {
			t.Fatal(err)
		}
		if _, ok := r.Current("A", o.Location); ok {
			t.Fatal("read stale cache")
		}
		if _, err := r.Register("D", o, last.Asset, last.Sequence); !errors.Is(err, ErrReload) {
			t.Fatal(err)
		}
		rebuilt := openTestRegistry(t, m)
		got, ok := rebuilt.Current("C", o.Location)
		if ok != committed || ok && got.Sequence != 4 {
			t.Fatal(got, ok)
		}
	}
}
func TestConcurrentRegistration(t *testing.T) {
	m := new(memoryStore)
	r := openTestRegistry(t, m)
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := r.Register("A", observed("a", "one"), AssetID{}, 0)
			if err != nil && !errors.Is(err, ErrConflict) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if len(m.events) != 1 {
		t.Fatal(len(m.events))
	}
	assertRebuilt(t, r, openTestRegistry(t, m))
}
