//go:build linux && (amd64 || arm64)

package sandbox

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"time"
)

// The disk watcher (ADR-0028) keeps disk-backed sessions inside two
// limits: each session's folder may hold at most SessionCap bytes, and the
// disk holding the work folder must keep FreeFloor bytes free. New disk
// sessions are refused below the floor (CheckFreeSpace). A running session
// is checked every Interval and paused (its scope frozen) once it goes
// over either limit.
//
// This is a polling check, so it is only Partly enforced: a session can
// write as fast as the disk allows between two checks and overshoot the
// cap by that much. A hard cap needs a quota-capable file system or root,
// which the launcher does not have.

// DiskLimits are the disk watcher's limits.
type DiskLimits struct {
	SessionCap int64         // bytes a session folder may hold
	FreeFloor  int64         // bytes that must stay free on the work folder's disk
	Interval   time.Duration // time between checks of a running session
}

// DefaultDiskLimits are the ADR-0028 values: 2 GiB per session, 50 GiB
// free, checked every 2 seconds.
var DefaultDiskLimits = DiskLimits{SessionCap: 2 << 30, FreeFloor: 50 << 30, Interval: 2 * time.Second}

func (d DiskLimits) validate() error {
	if d.SessionCap <= 0 || d.FreeFloor < 0 {
		return errors.New("disk limits: session cap must be positive and free floor not negative")
	}
	if d.Interval < 10*time.Millisecond || d.Interval > time.Minute {
		return errors.New("disk limits: check interval must be between 10ms and 1m")
	}
	return nil
}

// ErrDiskFloor refuses a new disk session when free space on the work
// folder's disk is below the floor.
var ErrDiskFloor = errors.New("free disk space is below the floor; refusing to start a session with changes on disk")

// CheckFreeSpace refuses (ErrDiskFloor) when the disk holding work has
// less than d.FreeFloor bytes free for the current user.
func CheckFreeSpace(work string, d DiskLimits) error {
	if err := d.validate(); err != nil {
		return err
	}
	free, err := freeBytes(work)
	if err != nil {
		return err
	}
	if free < d.FreeFloor {
		return fmt.Errorf("%w (%d MiB free, floor %d MiB)", ErrDiskFloor, free>>20, d.FreeFloor>>20)
	}
	return nil
}

// Breach says why a watched session was paused.
type Breach struct {
	Reason   string // "session cap", "free floor" or "cannot measure"
	Used     int64  // bytes in the session folder at the check (-1 if unknown)
	Free     int64  // bytes free on the disk at the check (-1 if unknown)
	Err      error  // the measuring error, for "cannot measure"
	Paused   bool   // the scope was frozen
	PauseErr error  // the last failed pause attempt, if any
	Unit     string // the session's scope, without ".scope"; set by the launcher
}

func (b Breach) String() string {
	s := fmt.Sprintf("disk watcher: %s (used %d MiB, free %d MiB)", b.Reason, mib(b.Used), mib(b.Free))
	if b.Err != nil {
		s += ": " + b.Err.Error()
	}
	return s
}

func mib(n int64) int64 {
	if n < 0 {
		return -1
	}
	return n >> 20
}

// DiskWatch asks the launcher to watch a session folder while the command
// runs. OnBreach, if set, is called once, from the watcher's goroutine,
// after the session is paused (or pausing has failed); a caller usually
// cancels the run's context there or asks the user what to do.
type DiskWatch struct {
	Session  SessionFolder
	Limits   DiskLimits
	OnBreach func(Breach)
}

// diskMeter measures a session folder and the free space under it. The
// unit tests replace it.
type diskMeter interface {
	used(s SessionFolder) (int64, error)
	free(path string) (int64, error)
}

type hostMeter struct{}

func (hostMeter) used(s SessionFolder) (int64, error) { return sessionUsage(s) }
func (hostMeter) free(p string) (int64, error)        { return freeBytes(p) }

// check measures once and returns a breach, or nil while within limits.
func check(m diskMeter, s SessionFolder, d DiskLimits) *Breach {
	used, uerr := m.used(s)
	free, ferr := m.free(s.Dir())
	if uerr != nil {
		return &Breach{Reason: "cannot measure", Used: -1, Free: free, Err: uerr}
	}
	if ferr != nil {
		return &Breach{Reason: "cannot measure", Used: used, Free: -1, Err: ferr}
	}
	if used > d.SessionCap {
		return &Breach{Reason: "session cap", Used: used, Free: free}
	}
	if free < d.FreeFloor {
		return &Breach{Reason: "free floor", Used: used, Free: free}
	}
	return nil
}

// watchDisk checks the session on every tick until ctx ends. On the first
// breach it calls pause, retrying on later ticks while pause fails (the
// scope may not exist yet), and reports the breach once, when pause has
// succeeded or ctx ends. It returns the breach, or nil.
func watchDisk(ctx context.Context, m diskMeter, w DiskWatch, tick <-chan time.Time, pause func() error) *Breach {
	var b *Breach
	report := func() {
		if w.OnBreach != nil {
			w.OnBreach(*b)
		}
	}
	for {
		select {
		case <-ctx.Done():
			if b != nil {
				report()
			}
			return b
		case <-tick:
		}
		if b == nil {
			b = check(m, w.Session, w.Limits)
			if b == nil {
				continue
			}
		}
		if err := pause(); err != nil {
			b.PauseErr = err
			continue
		}
		b.Paused = true
		b.PauseErr = nil
		report()
		return b
	}
}

func freeBytes(path string) (int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return -1, fmt.Errorf("free space: %w", err)
	}
	return int64(st.Bavail) * int64(st.Bsize), nil
}

// sessionUsage is the disk space allocated to everything in a session
// folder, each inode counted once. It walks through descriptors opened
// without following symlinks, starting from the work folder, and never
// changes permissions. A folder in "changes" it cannot read fails the
// measurement, so the session is paused rather than hiding data behind
// it; in the overlay's internal folder, which the kernel keeps at mode
// 000 and uses only for in-flight copies, such folders are counted
// without their contents.
func sessionUsage(s SessionFolder) (int64, error) {
	dir, err := s.open()
	if err != nil {
		return 0, err
	}
	defer syscall.Close(dir)
	seen := map[[2]uint64]bool{}
	var total int64
	for _, name := range []string{sessionChanges, sessionOverlay} {
		n, err := usageAt(dir, name, name == sessionChanges, seen, 0)
		total += n
		if err != nil {
			return total, fmt.Errorf("%s: %w", name, err)
		}
	}
	return total, nil
}

// usageAt adds up name in dir and, for a directory, everything below it.
func usageAt(dir int, name string, strict bool, seen map[[2]uint64]bool, depth int) (int64, error) {
	if depth > maxRemoveDepth {
		return 0, errors.New("folders nested too deeply")
	}
	p, err := syscall.Openat(dir, name, sessionOPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if errors.Is(err, syscall.ENOENT) {
		return 0, nil // removed since the listing
	}
	if err != nil {
		return 0, fmt.Errorf("open %q: %w", name, err)
	}
	defer syscall.Close(p)
	var st syscall.Stat_t
	if err := syscall.Fstat(p, &st); err != nil {
		return 0, fmt.Errorf("inspect %q: %w", name, err)
	}
	var total int64
	key := [2]uint64{uint64(st.Dev), st.Ino}
	if !seen[key] {
		seen[key] = true
		total = st.Blocks * 512
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFDIR {
		return total, nil
	}
	child, err := syscall.Openat(p, ".", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		if !strict && errors.Is(err, syscall.EACCES) {
			return total, nil
		}
		return total, fmt.Errorf("open folder %q: %w", name, err)
	}
	defer syscall.Close(child)
	names, err := readDirNames(child)
	if err != nil {
		if !strict && errors.Is(err, syscall.EACCES) {
			return total, nil
		}
		return total, fmt.Errorf("%s/%w", name, err)
	}
	for _, n := range names {
		sub, err := usageAt(child, n, strict, seen, depth+1)
		total += sub
		if err != nil {
			return total, fmt.Errorf("%s/%w", name, err)
		}
	}
	return total, nil
}
