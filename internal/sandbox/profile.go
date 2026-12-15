//go:build linux && amd64

package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"
)

// Profile names one of the four sandbox profiles in
// docs/specifications/sandbox-manager.md.
type Profile string

const (
	ProfileReadOnly Profile = "read-only-inspection"
	ProfileStandard Profile = "standard-scoped-task"
	ProfileResearch Profile = "approved-research"
	ProfileHighRisk Profile = "high-risk"
)

// WorkDest is where every profile mounts its work folder.
const WorkDest = "/work"

// ProfileSettings are the fixed choices for one profile. Every profile
// also keeps the base protections of Launcher.Run: the seccomp filter
// (io_uring blocked), the rlimit pins, a cleared environment, no home
// directory, no runtime directory, and die-with-parent.
type ProfileSettings struct {
	WorkWritable bool // the work folder is mounted read-write
	Network      bool // the host network is shared (not mediated)
	Throwaway    bool // the work folder is a fresh copy, deleted after the run
	Limits       Limits
}

// profileTable holds the values the owner approved on 2026-12-15.
var profileTable = map[Profile]ProfileSettings{
	ProfileReadOnly: {
		Limits: Limits{MemoryMax: 1 << 30, TasksMax: 64, CPUQuotaPercent: 100, RuntimeMax: 15 * time.Minute},
	},
	ProfileStandard: {
		WorkWritable: true,
		Limits:       Limits{MemoryMax: 2 << 30, TasksMax: 256, CPUQuotaPercent: 200, RuntimeMax: 60 * time.Minute},
	},
	ProfileResearch: {
		Network: true,
		Limits:  Limits{MemoryMax: 2 << 30, TasksMax: 256, CPUQuotaPercent: 200, RuntimeMax: 60 * time.Minute},
	},
	ProfileHighRisk: {
		WorkWritable: true,
		Throwaway:    true,
		Limits:       Limits{MemoryMax: 1 << 30, TasksMax: 128, CPUQuotaPercent: 100, RuntimeMax: 30 * time.Minute},
	},
}

// Settings returns the fixed settings for p.
func Settings(p Profile) (ProfileSettings, error) {
	s, ok := profileTable[p]
	if !ok {
		return ProfileSettings{}, fmt.Errorf("unknown sandbox profile %q", p)
	}
	return s, nil
}

// Enforcement levels for a run label.
type Level string

const (
	Enforced       Level = "enforced"
	PartlyEnforced Level = "partly-enforced"
	NotEnforced    Level = "not-enforced"
)

// Label says how far a run was held by the sandbox. It is computed from
// what the launcher did, never from configuration alone. It describes the
// sandbox, not whether the command itself succeeded.
type Label struct {
	Level   Level
	Reasons []string
}

// Reasons used in labels.
const (
	ReasonNotStarted      = "sandbox did not start"
	ReasonNotReady        = "startup checks did not pass"
	ReasonNetwork         = "network not mediated: no Gateway yet"
	ReasonScopeUnreadable = "scope state unreadable after the run"
	ReasonFlatpak         = "app runs in its own Flatpak sandbox, not the Switchboard launcher"
)

// FlatpakLabel is the label for an app that keeps its own Flatpak sandbox
// and is not started by this launcher (ADR-0028).
func FlatpakLabel() Label {
	return Label{Level: PartlyEnforced, Reasons: []string{ReasonFlatpak}}
}

// label is the only place a run label is decided.
//
//   - Enforced: this launcher started the sandbox, the startup checks
//     passed, the scope result was read, and nothing in the profile is
//     outside the launcher's control.
//   - Partly enforced: the sandbox started, but a check is missing or the
//     profile has a part nothing enforces (the unmediated network).
//   - Not enforced: the sandbox never started.
func label(ready *Readiness, s ProfileSettings, started bool, runErr error) Label {
	if !started {
		return Label{Level: NotEnforced, Reasons: []string{ReasonNotStarted}}
	}
	var reasons []string
	if ready == nil || !ready.ok {
		reasons = append(reasons, ReasonNotReady)
	}
	if runErr != nil {
		reasons = append(reasons, ReasonScopeUnreadable)
	}
	if s.Network {
		reasons = append(reasons, ReasonNetwork)
	}
	if len(reasons) > 0 {
		return Label{Level: PartlyEnforced, Reasons: reasons}
	}
	return Label{Level: Enforced}
}

// Readiness is proof that Startup ran on this launcher: recovery finished
// and the canary sandbox started and ended cleanly. Its fields are
// unexported so it cannot be made from configuration.
type Readiness struct {
	ok       bool
	launcher *Launcher
	filter   *Filter
	tools    Tools
	host     Host
	roots    []string
	checked  time.Time
}

// Checked is when the startup checks passed.
func (r *Readiness) Checked() time.Time { return r.checked }

// canaryLimits are small on purpose: the canary only has to start and end.
func canaryLimits() Limits {
	return Limits{MemoryMax: 64 << 20, TasksMax: 16, CPUQuotaPercent: 50, RuntimeMax: 30 * time.Second}
}

// Startup must run once when Switchboard starts, before any session. It
// recovers sandbox scopes left by a dead launcher, calls audit once for
// every scope it killed or cleared, and then runs a canary sandbox. Any
// failure returns an error and no Readiness, which means no new sessions:
// there is no lower-assurance fallback.
//
// The canary shows that the launch chain starts and its scope ends
// cleanly on this host now. It is not evidence for each duty; the opt-in
// host tests are.
func (l *Launcher) Startup(ctx context.Context, audit func(Recovered)) (*Readiness, error) {
	if audit == nil {
		return nil, errors.New("startup needs an audit callback for recovery")
	}
	done, err := l.Recover()
	for _, r := range done {
		if r.Action != RecoverLeftRunning {
			audit(r)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("restart recovery: %w", err)
	}
	return l.preflight(ctx)
}

func (l *Launcher) preflight(ctx context.Context) (*Readiness, error) {
	if l.Filter == nil {
		return nil, errors.New("no seccomp filter")
	}
	res, err := l.Run(ctx, Launch{
		Spec: Spec{
			Command: []string{"/usr/bin/true"},
			Env:     map[string]string{"PATH": "/usr/bin"},
			WorkDir: "/tmp",
		},
		Limits: canaryLimits(),
	})
	if err != nil {
		return nil, fmt.Errorf("canary sandbox: %w", err)
	}
	if res.ExitCode != 0 || res.Signal != 0 || res.UnitResult != "success" {
		return nil, fmt.Errorf("canary sandbox: exit=%d signal=%v unit_result=%s", res.ExitCode, res.Signal, res.UnitResult)
	}
	return &Readiness{ok: true, launcher: l, filter: l.Filter, tools: l.Tools, host: l.host,
		roots: slices.Clone(l.WritableRoots), checked: time.Now()}, nil
}

// ProfileLaunch is one command to run under a profile.
type ProfileLaunch struct {
	Profile Profile
	// Work is the host folder mounted at /work: the project for the
	// read-only and research profiles, the task folder for the standard
	// profile, and the folder to copy for the high-risk profile.
	Work    string
	Command []string // Command[0] must be an absolute path inside the sandbox
	Env     map[string]string
	// ScratchRoot is the host folder the high-risk copy is made in. It is
	// required for the high-risk profile and ignored otherwise, and must
	// be inside one of the launcher's WritableRoots.
	ScratchRoot string
	Stdin       io.Reader
	Stdout      io.Writer
	Stderr      io.Writer
}

// ProfileResult is the outcome of RunProfile.
type ProfileResult struct {
	Result Result
	Label  Label
	// Copy is the host path of the high-risk throwaway copy, kept until
	// Cleanup runs so the caller can collect output from it.
	Copy    string
	Cleanup func() error
}

// Copy limits for the high-risk profile.
const (
	copyMaxBytes = 1 << 30
	copyMaxFiles = 100000
)

// RunProfile runs pl under its profile. It refuses without a Readiness
// from Startup on this launcher; it never runs with weaker protection.
// The returned Cleanup is always set and must be called; for the
// high-risk profile it deletes the throwaway copy.
func (l *Launcher) RunProfile(ctx context.Context, ready *Readiness, pl ProfileLaunch) (ProfileResult, error) {
	pr := ProfileResult{Label: label(ready, ProfileSettings{}, false, nil), Cleanup: func() error { return nil }}
	if ready == nil || !ready.ok {
		return pr, errors.New("startup checks have not passed; refusing to run")
	}
	if ready.launcher != l || ready.filter != l.Filter || ready.tools != l.Tools ||
		ready.host != l.host || !slices.Equal(ready.roots, l.WritableRoots) {
		return pr, errors.New("readiness belongs to a different launcher setup; run Startup again")
	}
	s, err := Settings(pl.Profile)
	if err != nil {
		return pr, err
	}
	access := ReadOnly
	if s.WorkWritable {
		access = ReadWrite
	}
	spec := Spec{
		Command: pl.Command,
		Env:     pl.Env,
		Mounts:  []Mount{{Source: pl.Work, Dest: WorkDest, Access: access}},
		WorkDir: WorkDest,
		Network: s.Network,
	}
	if s.Throwaway {
		// The original must pass the mount rules as a read-only mount, or
		// a copy could carry refused files in. Only the copy is writable,
		// and the launcher checks it against the writable roots.
		orig := spec
		orig.Mounts = []Mount{{Source: pl.Work, Dest: WorkDest, Access: ReadOnly}}
		checked, files, err := l.prepare(orig)
		if err != nil {
			return pr, err
		}
		closeAll(files)
		// Refuse a scratch root outside the writable roots before copying
		// anything into it, not only when the copy is mounted.
		if err := l.checkScratchRoot(pl.ScratchRoot); err != nil {
			return pr, err
		}
		cp, cleanup, err := throwawayCopy(checked.Mounts[0].Source, pl.ScratchRoot, copyMaxBytes, copyMaxFiles)
		if err != nil {
			return pr, fmt.Errorf("high-risk copy: %w", err)
		}
		pr.Copy, pr.Cleanup = cp, cleanup
		spec.Mounts[0].Source = cp
	}
	started := false
	res, runErr := l.run(ctx, Launch{Spec: spec, Limits: s.Limits, Stdin: pl.Stdin, Stdout: pl.Stdout, Stderr: pl.Stderr},
		runOptions{started: func(int) { started = true }})
	pr.Result = res
	pr.Label = label(ready, s, started, runErr)
	return pr, runErr
}

// checkScratchRoot refuses a scratch root that is not inside one of the
// launcher's writable roots once symlinks are resolved.
func (l *Launcher) checkScratchRoot(root string) error {
	if err := cleanAbs("scratch root", root); err != nil {
		return err
	}
	rr, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("scratch root: %w", err)
	}
	roots, err := resolveRoots(l.WritableRoots)
	if err != nil {
		return err
	}
	if !insideAny(rr, roots) {
		return errors.New("scratch root is not inside a writable root")
	}
	return nil
}

// throwawayCopy copies the tree at src into a new folder under root and
// returns its path and a function that deletes it. Only directories and
// regular files are copied, with permission bits only (no setuid, setgid
// or sticky). A symlink or special file anywhere refuses the whole copy,
// as does going over maxBytes or maxFiles; nothing is skipped silently.
func throwawayCopy(src, root string, maxBytes int64, maxFiles int) (string, func() error, error) {
	if err := cleanAbs("scratch root", root); err != nil {
		return "", nil, err
	}
	rr, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", nil, fmt.Errorf("scratch root: %w", err)
	}
	if within(rr, src) || within(src, rr) {
		return "", nil, errors.New("scratch root and work folder overlap")
	}
	dst, err := os.MkdirTemp(rr, "sb-highrisk-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() error { return removeTree(dst) }
	var bytes int64
	files := 0
	err = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		perm := info.Mode().Perm()
		switch {
		case info.IsDir():
			if rel == "." {
				return os.Chmod(dst, perm|0o700)
			}
			// Owner access is kept so the copy and its cleanup can work.
			return os.Mkdir(target, perm|0o700)
		case info.Mode().IsRegular():
			files++
			if files > maxFiles {
				return fmt.Errorf("more than %d files", maxFiles)
			}
			if bytes+info.Size() > maxBytes {
				return fmt.Errorf("more than %d bytes", maxBytes)
			}
			n, err := copyFile(p, target, perm, maxBytes-bytes)
			bytes += n
			return err
		default:
			return fmt.Errorf("%s is not a regular file or directory (%s)", rel, info.Mode().Type())
		}
	})
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return dst, cleanup, nil
}

func copyFile(src, dst string, perm fs.FileMode, budget int64) (int64, error) {
	in, err := os.OpenFile(src, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return 0, err
	}
	if !st.Mode().IsRegular() {
		return 0, fmt.Errorf("%s changed to a non-regular file", filepath.Base(src))
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return 0, err
	}
	// One byte over the budget shows a file that grew while copying.
	n, err := io.Copy(out, io.LimitReader(in, budget+1))
	if err == nil && n > budget {
		err = errors.New("file grew past the copy limit")
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(dst, perm)
	}
	return n, err
}

// removeTree deletes p even if the sandboxed command removed owner
// permissions from folders inside it.
func removeTree(p string) error {
	if err := os.RemoveAll(p); err == nil {
		return nil
	}
	restoreAccess(p)
	return os.RemoveAll(p)
}

func restoreAccess(dir string) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return
	}
	os.Chmod(dir, 0o700)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() {
			restoreAccess(filepath.Join(dir, e.Name()))
		}
	}
}
