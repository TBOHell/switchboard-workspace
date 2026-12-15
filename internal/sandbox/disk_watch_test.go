//go:build linux && (amd64 || arm64)

package sandbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// fakeMeter returns queued readings, repeating the last one.
type fakeMeter struct {
	usedV []int64
	freeV []int64
	uerr  error
	n     int
}

func (f *fakeMeter) at(v []int64) int64 {
	if f.n < len(v) {
		return v[f.n]
	}
	return v[len(v)-1]
}

func (f *fakeMeter) used(SessionFolder) (int64, error) {
	v := f.at(f.usedV)
	return v, f.uerr
}

func (f *fakeMeter) free(string) (int64, error) {
	v := f.at(f.freeV)
	f.n++
	return v, nil
}

var testDisk = DiskLimits{SessionCap: 100, FreeFloor: 1000, Interval: time.Second}

func TestDiskLimitsValidate(t *testing.T) {
	if err := DefaultDiskLimits.validate(); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	if DefaultDiskLimits.SessionCap != 2<<30 || DefaultDiskLimits.FreeFloor != 50<<30 {
		t.Fatalf("defaults are not 2 GiB / 50 GiB: %+v", DefaultDiskLimits)
	}
	for name, d := range map[string]DiskLimits{
		"zero cap":       {SessionCap: 0, FreeFloor: 1, Interval: time.Second},
		"negative floor": {SessionCap: 1, FreeFloor: -1, Interval: time.Second},
		"interval short": {SessionCap: 1, FreeFloor: 1, Interval: time.Millisecond},
		"interval long":  {SessionCap: 1, FreeFloor: 1, Interval: 2 * time.Minute},
	} {
		if d.validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestCheck(t *testing.T) {
	for _, c := range []struct {
		name   string
		m      fakeMeter
		reason string
	}{
		{"within", fakeMeter{usedV: []int64{100}, freeV: []int64{1000}}, ""},
		{"over cap", fakeMeter{usedV: []int64{101}, freeV: []int64{5000}}, "session cap"},
		{"below floor", fakeMeter{usedV: []int64{0}, freeV: []int64{999}}, "free floor"},
		{"cannot measure", fakeMeter{usedV: []int64{0}, freeV: []int64{5000}, uerr: errors.New("x")}, "cannot measure"},
	} {
		b := check(&c.m, SessionFolder{}, testDisk)
		got := ""
		if b != nil {
			got = b.Reason
		}
		if got != c.reason {
			t.Errorf("%s: reason %q, want %q", c.name, got, c.reason)
		}
	}
}

// runWatch drives watchDisk with n ticks and then ends it.
func runWatch(m diskMeter, ticks int, pause func() error) (*Breach, []Breach) {
	tick := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	var reports []Breach
	w := DiskWatch{Limits: testDisk, OnBreach: func(b Breach) { reports = append(reports, b) }}
	done := make(chan *Breach, 1)
	go func() { done <- watchDisk(ctx, m, w, tick, pause) }()
	for i := 0; i < ticks; i++ {
		select {
		case tick <- time.Time{}:
		case b := <-done:
			cancel()
			return b, reports
		}
	}
	cancel()
	return <-done, reports
}

func TestWatchDiskPausesOnceOverCap(t *testing.T) {
	m := &fakeMeter{usedV: []int64{10, 50, 150}, freeV: []int64{5000}}
	pauses := 0
	b, reports := runWatch(m, 10, func() error { pauses++; return nil })
	if b == nil || b.Reason != "session cap" || !b.Paused || b.Used != 150 {
		t.Fatalf("breach = %+v", b)
	}
	if pauses != 1 || len(reports) != 1 || m.n != 3 {
		t.Fatalf("pauses=%d reports=%d checks=%d, want 1 1 3", pauses, len(reports), m.n)
	}
}

func TestWatchDiskRetriesPause(t *testing.T) {
	m := &fakeMeter{usedV: []int64{0}, freeV: []int64{10}}
	calls := 0
	b, reports := runWatch(m, 10, func() error {
		calls++
		if calls < 3 {
			return errors.New("no scope yet")
		}
		return nil
	})
	if b == nil || b.Reason != "free floor" || !b.Paused || b.PauseErr != nil || calls != 3 || len(reports) != 1 {
		t.Fatalf("breach=%+v calls=%d reports=%d", b, calls, len(reports))
	}
}

func TestWatchDiskReportsFailedPauseAtEnd(t *testing.T) {
	m := &fakeMeter{usedV: []int64{500}, freeV: []int64{5000}}
	b, reports := runWatch(m, 3, func() error { return errors.New("freeze refused") })
	if b == nil || b.Paused || b.PauseErr == nil || len(reports) != 1 {
		t.Fatalf("breach=%+v reports=%d", b, len(reports))
	}
}

func TestWatchDiskQuiet(t *testing.T) {
	m := &fakeMeter{usedV: []int64{1}, freeV: []int64{5000}}
	b, reports := runWatch(m, 5, func() error { t.Error("paused"); return nil })
	if b != nil || len(reports) != 0 {
		t.Fatalf("breach=%+v reports=%d", b, len(reports))
	}
}

func TestCheckFreeSpace(t *testing.T) {
	work := newWork(t)
	if err := CheckFreeSpace(work, DiskLimits{SessionCap: 1, FreeFloor: 0, Interval: time.Second}); err != nil {
		t.Fatalf("floor 0: %v", err)
	}
	err := CheckFreeSpace(work, DiskLimits{SessionCap: 1, FreeFloor: 1 << 62, Interval: time.Second})
	if !errors.Is(err, ErrDiskFloor) {
		t.Fatalf("huge floor: %v", err)
	}
	if CheckFreeSpace(filepath.Join(work, "missing"), DefaultDiskLimits) == nil {
		t.Fatal("missing folder accepted")
	}
}

func allocated(t *testing.T, p string) int64 {
	t.Helper()
	var st syscall.Stat_t
	if err := syscall.Lstat(p, &st); err != nil {
		t.Fatal(err)
	}
	return st.Blocks * 512
}

func TestSessionUsage(t *testing.T) {
	work := newWork(t)
	s, err := NewSessionFolder(work)
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "big")
	if err := os.WriteFile(outside, make([]byte, 1<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(s.Changes(), "data")
	if err := os.WriteFile(data, []byte(strings.Repeat("x", 300000)), 0o600); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(s.Changes(), "sub")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(data, filepath.Join(sub, "same")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(sub, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(s.Changes(), "dirlink")); err != nil {
		t.Fatal(err)
	}
	want := int64(0)
	for _, p := range []string{s.Changes(), data, sub, filepath.Join(sub, "link"), filepath.Join(s.Changes(), "dirlink"), s.OverlayWork()} {
		want += allocated(t, p)
	}
	got, err := sessionUsage(s)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("usage %d, want %d (hard link once, symlinks not followed)", got, want)
	}
	if got >= 1<<20 {
		t.Fatalf("usage %d includes the symlink target", got)
	}
}

func TestSessionUsageUnreadableFolders(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads mode-000 folders")
	}
	work := newWork(t)
	s, err := NewSessionFolder(work)
	if err != nil {
		t.Fatal(err)
	}
	locked := []string{filepath.Join(s.OverlayWork(), "work"), filepath.Join(s.Changes(), "hidden")}
	t.Cleanup(func() {
		for _, d := range locked {
			os.Chmod(d, 0o700)
		}
	})
	// A mode-000 folder in the overlay's internal folder is the kernel's;
	// it is counted without its contents.
	if err := os.Mkdir(locked[0], 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(locked[0], "tmp"), make([]byte, 1<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked[0], 0); err != nil {
		t.Fatal(err)
	}
	if _, err := sessionUsage(s); err != nil {
		t.Fatalf("mode-000 overlay folder: %v", err)
	}
	// One in the changes folder could hide data, so measuring fails.
	if err := os.Mkdir(locked[1], 0); err != nil {
		t.Fatal(err)
	}
	if _, err := sessionUsage(s); !errors.Is(err, syscall.EACCES) {
		t.Fatalf("mode-000 changes folder: %v", err)
	}
	if b := check(hostMeter{}, s, DefaultDiskLimits); b == nil || b.Reason != "cannot measure" {
		t.Fatalf("check = %+v", b)
	}
	if modeOf(t, locked[1]).Perm() != 0 {
		t.Fatal("measuring changed permissions")
	}
}
