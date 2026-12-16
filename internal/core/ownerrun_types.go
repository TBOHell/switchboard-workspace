package core

import (
	"errors"
	"io"
)

// ErrSessionsBlocked refuses a run while Core has agent sessions blocked
// (the startup checks did not pass or the work folder was refused).
var ErrSessionsBlocked = errors.New("agent sessions are blocked; refusing to run")

// ErrRunKeyUsed refuses an owner run whose idempotency key was already
// used: typing `sb run` approves one run, so a repeated request does not
// start a second one.
var ErrRunKeyUsed = errors.New("this run request was already used; type the command again to start a new run")

// OwnerRunRequest is one run the owner typed (`sb run`). The project and
// target name a registered target; Core takes the folder from its
// registry. Command[0] is absolute inside the sandbox.
type OwnerRunRequest struct {
	Key     string // the request's idempotency key; used once
	Project string
	Target  string
	Profile string
	Command []string
	Stdout  io.Writer
	Stderr  io.Writer
}

// OwnerRunResult is what the owner is told about a finished run.
type OwnerRunResult struct {
	RunID     string
	SessionID string
	GrantID   string
	// Started is false when the sandbox never started the command; the
	// exit code is then meaningless.
	Started     bool
	ExitCode    int // -1 when the command was ended by a signal
	Signal      int
	Enforcement string
	Reasons     []string
	DiskBreach  string
	// Changes is the folder holding a standard session's changes, kept
	// for review; empty when the profile keeps changes in memory.
	Changes string
}

// ErrRunCommandPath refuses an owner run whose program is not a clean
// absolute path. Nothing is recorded for it.
var ErrRunCommandPath = errors.New("the command's program is not a full path")
