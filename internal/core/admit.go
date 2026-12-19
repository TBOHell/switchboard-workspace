package core

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

// ErrWorkNotVerified is returned when a folder is offered for registration
// but Core did not verify a work folder at startup.
var ErrWorkNotVerified = errors.New("the work folder was not verified at startup; registration refused")

// workGuard keeps the work folder check true after startup. Core verified
// the work folder against the Switchboard home and the originals known at
// startup; every folder registered later goes through admit, which runs the
// same check (home.EnsureWork) with the new folder added before the folder
// is accepted. The launcher's writable root is the verified work folder.
type workGuard struct {
	mu        sync.Mutex
	work      string
	home      string
	originals []string
	ensure    func(work, switchboardHome string, originals []string) error
	original  func(original, switchboardHome string) error
}

func (g *workGuard) admit(paths ...string) error {
	if g == nil {
		return ErrWorkNotVerified
	}
	if len(paths) == 0 {
		return errors.New("no folder to register")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, p := range paths {
		if err := g.original(p, g.home); err != nil {
			return fmt.Errorf("registration refused: %w", err)
		}
	}
	candidate := slices.Clone(g.originals)
	for _, p := range paths {
		if !slices.Contains(candidate, p) {
			candidate = append(candidate, p)
		}
	}
	if err := g.ensure(g.work, g.home, candidate); err != nil {
		return fmt.Errorf("registration refused: %w", err)
	}
	g.originals = candidate
	return nil
}

// AdmitOriginal checks folders a project registration would add (the
// original and any folder Switchboard writes task copies to) against the
// verified work folder, and records them so later registrations are checked
// against them too. A folder that overlaps the work folder, in either
// direction and through symlinks, is refused and not recorded, and so is
// a folder that overlaps the Switchboard home. Core must
// call it before a registration is accepted; repository.NewAdmittingRegistry
// takes it as its admission check.
func (s Sessions) AdmitOriginal(paths ...string) error {
	return s.guard.admit(paths...)
}
