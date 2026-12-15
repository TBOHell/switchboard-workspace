//go:build linux && amd64

package sandbox

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// seccompFD is the descriptor number the filter has in the launched chain:
// it is the first and only entry of exec.Cmd.ExtraFiles.
const seccompFD = 3

// MemlockPin is the RLIMIT_MEMLOCK soft and hard limit (64 KiB, ADR-0028).
const MemlockPin = 65536

// Linux resource numbers the syscall package does not name.
const (
	rlimitMemlock = 8
	rlimitNice    = 13
	rlimitRtprio  = 14
)

// x86_64 memfd_create and its flags and seals (not in package syscall).
const (
	sysMemfdCreate   = 319
	oPath            = 0x200000 // O_PATH
	mfdCloexec       = 0x1
	mfdAllowSealing  = 0x2
	fAddSeals        = 1033
	fGetSeals        = 1034
	sealSeal         = 0x1
	sealShrink       = 0x2
	sealGrow         = 0x4
	sealWrite        = 0x8
	filterSealsFixed = sealSeal | sealShrink | sealGrow | sealWrite
)

// Tools are the absolute paths of the host programs in the launch chain.
type Tools struct {
	SystemdRun string
	Systemctl  string
	Prlimit    string
	Env        string
	Bwrap      string
}

// DefaultTools are the system copies. They are never looked up on PATH.
var DefaultTools = Tools{
	SystemdRun: "/usr/bin/systemd-run",
	Systemctl:  "/usr/bin/systemctl",
	Prlimit:    "/usr/bin/prlimit",
	Env:        "/usr/bin/env",
	Bwrap:      "/usr/bin/bwrap",
}

func (t Tools) validate() error {
	for _, p := range []struct{ name, path string }{
		{"systemd-run", t.SystemdRun}, {"systemctl", t.Systemctl},
		{"prlimit", t.Prlimit}, {"env", t.Env}, {"bwrap", t.Bwrap},
	} {
		if err := cleanAbs(p.name+" path", p.path); err != nil {
			return err
		}
	}
	return nil
}

// Limits are the systemd scope limits for one launch. All are required;
// there are no defaults. Swap is always disabled (MemorySwapMax=0).
type Limits struct {
	MemoryMax       uint64        // bytes
	TasksMax        uint64        // processes and threads
	CPUQuotaPercent uint64        // 100 = one CPU
	RuntimeMax      time.Duration // whole seconds, at least one
}

func (l Limits) validate() error {
	switch {
	case l.MemoryMax == 0:
		return errors.New("MemoryMax is required")
	case l.MemoryMax < 1<<20:
		return errors.New("MemoryMax is below 1 MiB")
	case l.TasksMax == 0:
		return errors.New("TasksMax is required")
	case l.CPUQuotaPercent == 0:
		return errors.New("CPUQuotaPercent is required")
	case l.RuntimeMax < time.Second:
		return errors.New("RuntimeMax must be at least one second")
	case l.RuntimeMax%time.Second != 0:
		return errors.New("RuntimeMax must be whole seconds")
	}
	return nil
}

func (l Limits) properties() []string {
	return []string{
		"-p", "MemoryMax=" + strconv.FormatUint(l.MemoryMax, 10),
		"-p", "MemorySwapMax=0",
		"-p", "TasksMax=" + strconv.FormatUint(l.TasksMax, 10),
		"-p", "CPUQuota=" + strconv.FormatUint(l.CPUQuotaPercent, 10) + "%",
		"-p", "RuntimeMaxSec=" + strconv.FormatInt(int64(l.RuntimeMax/time.Second), 10),
	}
}

// Launch is one sandboxed command. Spec.SeccompFD is set by the launcher.
// Nil streams read from or write to /dev/null.
type Launch struct {
	Spec   Spec
	Limits Limits
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer

	// Disk, if set, has the disk watcher check a session folder before
	// the start and every Disk.Limits.Interval while the command runs,
	// pausing (freezing) the scope on a breach. Partly enforced: see
	// DiskLimits.
	Disk *DiskWatch
}

// Result describes how the command and its scope ended.
type Result struct {
	ExitCode int            // -1 when ended by a signal
	Signal   syscall.Signal // 0 unless ended by a signal
	// Unit is the transient scope name; UnitResult is systemd's Result for
	// it ("success", "timeout", "oom-kill", ...). A scope that ended
	// cleanly is unloaded at once, which is reported as "success".
	Unit       string
	UnitResult string
	// DiskBreach is set when the disk watcher paused the session.
	DiskBreach *Breach
}

// Launcher starts commands in the ADR-0028 sandbox.
type Launcher struct {
	Tools  Tools
	Filter *Filter

	// WritableRoots are the host folders a read-write mount may come
	// from (for example the task-folder root and the high-risk scratch
	// root). With none, every mount must be read-only. Set them before
	// Startup; RunProfile refuses if they change afterwards.
	WritableRoots []string

	// WorkFolder is the Switchboard work folder. Standard sessions keep
	// their changes in session folders under it (sessions/<id>), so it
	// must be a private directory inside a writable root. Set it before
	// Startup; RunProfile refuses if it changes afterwards.
	WorkFolder string

	// diskLimits replaces DefaultDiskLimits for standard sessions. Only
	// tests set it, to use a small cap.
	diskLimits *DiskLimits

	// host is the home and runtime directory no mount may reach. It comes
	// from the account database, never from a launch request.
	host Host

	// etcHostRoot replaces "/" when reading the research /etc list. Only
	// unit tests set it, to read a fake host tree.
	etcHostRoot string
}

func (l *Launcher) etcRoot() string {
	if l.etcHostRoot == "" {
		return "/"
	}
	return l.etcHostRoot
}

// Host holds the host paths that must never reach a sandbox.
type Host struct {
	Home       string
	RuntimeDir string
}

// TrustedHost reads this user's home from the account database and uses
// the standard user runtime directory. It does not read HOME or
// XDG_RUNTIME_DIR, which the caller's environment controls.
func TrustedHost() (Host, error) {
	u, err := user.Current()
	if err != nil {
		return Host{}, fmt.Errorf("reading the account database: %w", err)
	}
	h := Host{Home: filepath.Clean(u.HomeDir), RuntimeDir: fmt.Sprintf("/run/user/%d", os.Getuid())}
	if err := h.validate(); err != nil {
		return Host{}, err
	}
	return h, nil
}

func (h Host) validate() error {
	if err := cleanAbs("host home", h.Home); err != nil {
		return err
	}
	if err := cleanAbs("host runtime directory", h.RuntimeDir); err != nil {
		return err
	}
	if h.Home == "/" || h.RuntimeDir == "/" {
		return errors.New("host home or runtime directory is /")
	}
	return nil
}

// NewLauncher loads and checks the embedded agent filter, uses the system
// tools, and reads the protected host paths with TrustedHost. It has no
// writable roots until the caller sets WritableRoots.
func NewLauncher() (*Launcher, error) {
	f, err := LoadAgentFilter()
	if err != nil {
		return nil, err
	}
	h, err := TrustedHost()
	if err != nil {
		return nil, err
	}
	return &Launcher{Tools: DefaultTools, Filter: f, host: h}, nil
}

// Run starts l.Spec in a new systemd user scope, waits for it, and reports
// the result. The chain is:
//
//	systemd-run --user --scope … -- prlimit … -- env -i -- bwrap ARGS
//
// Before starting, every inherited descriptor above 2 is marked
// close-on-exec, so the chain receives only stdin, stdout, stderr, the
// sealed filter on descriptor 3 and one pinned descriptor per mount from
// descriptor 4 on (bwrap mounts them and closes them before the command
// starts). Cancelling ctx kills the chain; bwrap's
// --die-with-parent then ends the sandbox.
//
// The scope's Description names this process as its owner (pid and start
// time), so Recover in a later launcher can tell a scope whose launcher
// died from one that is still held.
//
// Run's checks are configuration checks. Enforcement on a given host is
// shown only by the opt-in host tests.
func (l *Launcher) Run(ctx context.Context, launch Launch) (Result, error) {
	return l.run(ctx, launch, runOptions{})
}

// runOptions remove one launcher duty at a time. They exist only so the
// host tests can run negative controls; Run never sets them.
type runOptions struct {
	skipSweep    bool
	skipScope    bool
	skipPins     bool
	skipEnvClear bool
	editArgs     func([]string) []string
	started      func(pid int)
	diskMeter    diskMeter
}

func (o runOptions) meter() diskMeter {
	if o.diskMeter != nil {
		return o.diskMeter
	}
	return hostMeter{}
}

func (l *Launcher) run(ctx context.Context, launch Launch, opts runOptions) (Result, error) {
	if l.Filter == nil {
		return Result{}, errors.New("no seccomp filter")
	}
	if err := l.Tools.validate(); err != nil {
		return Result{}, err
	}
	if err := launch.Limits.validate(); err != nil {
		return Result{}, err
	}
	if launch.Disk != nil {
		if opts.skipScope {
			return Result{}, errors.New("the disk watcher needs the scope")
		}
		if err := launch.Disk.Limits.validate(); err != nil {
			return Result{}, err
		}
		if b := check(opts.meter(), launch.Disk.Session, launch.Disk.Limits); b != nil {
			return Result{}, fmt.Errorf("refusing to start: %s", b)
		}
	}
	spec, mountFiles, err := l.prepare(launch.Spec)
	if err != nil {
		return Result{}, err
	}
	defer closeAll(mountFiles)
	bargs, err := Args(spec)
	if err != nil {
		return Result{}, err
	}
	if opts.editArgs != nil {
		bargs = opts.editArgs(bargs)
	}
	unit, err := newUnitName()
	if err != nil {
		return Result{}, err
	}
	filterFile, err := sealedFile("sb-seccomp", l.Filter.Bytes())
	if err != nil {
		return Result{}, err
	}
	defer filterFile.Close()

	if !opts.skipSweep {
		if err := sweepDescriptors(); err != nil {
			return Result{}, err
		}
	}

	owner, err := selfOwner()
	if err != nil {
		return Result{}, err
	}
	argv := chainArgs(l.Tools, unit, owner, launch.Limits, bargs, opts)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Env = launcherEnv(os.Getenv)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = launch.Stdin, launch.Stdout, launch.Stderr
	cmd.ExtraFiles = append([]*os.File{filterFile}, mountFiles...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		return Result{}, err
	}
	filterFile.Close()
	closeAll(mountFiles)
	if opts.started != nil {
		opts.started(cmd.Process.Pid)
	}
	var watched chan *Breach
	stopWatch := func() {}
	if launch.Disk != nil {
		wctx, cancel := context.WithCancel(context.Background())
		ticker := time.NewTicker(launch.Disk.Limits.Interval)
		watched = make(chan *Breach, 1)
		w := *launch.Disk
		if report := w.OnBreach; report != nil {
			w.OnBreach = func(b Breach) { b.Unit = unit; report(b) }
		}
		go func() {
			watched <- watchDisk(wctx, opts.meter(), w, ticker.C, func() error {
				_, err := l.systemctl("freeze", "--", unit+".scope")
				return err
			})
		}()
		stopWatch = func() { cancel(); ticker.Stop() }
	}
	waitErr := cmd.Wait()
	stopWatch()
	var breach *Breach
	if watched != nil {
		breach = <-watched
		if breach != nil {
			breach.Unit = unit
		}
		if breach != nil && breach.Paused {
			// A frozen scope whose leader has gone is stopped here so it
			// does not stay loaded; stopping thaws it first.
			l.systemctl("stop", "--", unit+".scope")
		}
	}

	res := Result{ExitCode: -1, DiskBreach: breach}
	if !opts.skipScope {
		res.Unit = unit
	}
	if ps := cmd.ProcessState; ps != nil {
		if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			res.Signal = ws.Signal()
		} else {
			res.ExitCode = ps.ExitCode()
		}
	} else if waitErr != nil {
		return res, waitErr
	}
	if opts.skipScope {
		return res, nil
	}
	ur, err := l.finishUnit(unit)
	res.UnitResult = ur
	if err != nil {
		return res, err
	}
	return res, nil
}

// chainArgs builds the full argv. It is pure so it can be checked exactly.
func chainArgs(t Tools, unit string, owner Owner, lim Limits, bwrapArgs []string, opts runOptions) []string {
	var argv []string
	if !opts.skipScope {
		argv = append(argv, t.SystemdRun, "--user", "--scope", "--quiet",
			"--unit="+unit, "--description="+owner.description())
		argv = append(argv, lim.properties()...)
		argv = append(argv, "--")
	}
	if !opts.skipPins {
		argv = append(argv, t.Prlimit,
			"--rtprio=0:0", "--nice=0:0",
			fmt.Sprintf("--memlock=%d:%d", MemlockPin, MemlockPin), "--")
	}
	if !opts.skipEnvClear {
		argv = append(argv, t.Env, "-i", "--")
	}
	argv = append(argv, t.Bwrap)
	return append(argv, bwrapArgs...)
}

// launcherEnv is the environment for the chain's first program: only what
// systemd-run needs to reach the user manager. env -i and bwrap --clearenv
// remove it before the sandboxed command starts.
func launcherEnv(getenv func(string) string) []string {
	env := []string{"PATH=/usr/bin:/bin"}
	for _, k := range []string{"XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS"} {
		if v := getenv(k); v != "" && !strings.ContainsRune(v, 0) {
			env = append(env, k+"="+v)
		}
	}
	return env
}

var unitNamePattern = regexp.MustCompile(`^sb-sandbox-[0-9a-f]{16}$`)

func newUnitName() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	name := "sb-sandbox-" + hex.EncodeToString(b[:])
	if !unitNamePattern.MatchString(name) {
		return "", fmt.Errorf("bad unit name %q", name)
	}
	return name, nil
}

// unitState is the part of `systemctl show` the launcher reads.
type unitState struct {
	LoadState   string
	ActiveState string
	Result      string
}

func parseShow(out string) unitState {
	var s unitState
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), "=")
		if !ok {
			continue
		}
		switch k {
		case "LoadState":
			s.LoadState = v
		case "ActiveState":
			s.ActiveState = v
		case "Result":
			s.Result = v
		}
	}
	return s
}

// settled reports whether systemd has finished with the scope. A scope
// that ended cleanly is garbage-collected and reads as not-found.
func (s unitState) settled() bool {
	if s.LoadState != "loaded" {
		return true
	}
	return s.ActiveState == "inactive" || s.ActiveState == "failed"
}

// unitResult maps a settled state to the reported result.
func (s unitState) unitResult() string {
	if s.LoadState != "loaded" {
		return "success"
	}
	if s.Result == "" {
		return "unknown"
	}
	return s.Result
}

// finishUnit waits briefly for the scope to settle, reads its Result, and
// clears a failed scope so it does not stay loaded.
func (l *Launcher) finishUnit(unit string) (string, error) {
	scope := unit + ".scope"
	var st unitState
	deadline := time.Now().Add(5 * time.Second)
	for {
		out, err := l.systemctl("show", "--property=LoadState,ActiveState,Result", "--", scope)
		if err != nil {
			return "unknown", fmt.Errorf("reading scope state: %w", err)
		}
		st = parseShow(out)
		if st.settled() || time.Now().After(deadline) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !st.settled() {
		return "unknown", fmt.Errorf("scope %s did not settle (ActiveState=%s)", scope, st.ActiveState)
	}
	if st.LoadState == "loaded" {
		if _, err := l.systemctl("reset-failed", "--", scope); err != nil {
			return st.unitResult(), fmt.Errorf("clearing scope: %w", err)
		}
	}
	return st.unitResult(), nil
}

func (l *Launcher) systemctl(args ...string) (string, error) {
	cmd := exec.Command(l.Tools.Systemctl, append([]string{"--user"}, args...)...)
	cmd.Env = launcherEnv(os.Getenv)
	out, err := cmd.Output()
	return string(out), err
}

// prepare checks spec against the launcher's trusted host and writable
// roots and pins every mount source. It returns the spec to launch, with
// each mount's Source set to the path its open descriptor really has and
// its fd set, and the open descriptors in mount order, followed for a
// Network spec by the sealed copies of the fixed /etc list. The caller
// must close them.
//
// The checks run twice: on the paths as given, and on the pinned paths.
// Because bwrap mounts the pinned descriptors (--bind-fd), renaming or
// replacing a path after the check does not change what is mounted.
func (l *Launcher) prepare(in Spec) (Spec, []*os.File, error) {
	if err := l.host.validate(); err != nil {
		return Spec{}, nil, fmt.Errorf("launcher has no trusted host paths (use NewLauncher): %w", err)
	}
	spec := in
	spec.Mounts = append([]Mount(nil), in.Mounts...)
	spec.Overlays = append([]Overlay(nil), in.Overlays...)
	spec.SeccompFD = seccompFD
	if (spec.HostHome != "" && spec.HostHome != l.host.Home) ||
		(spec.HostRuntimeDir != "" && spec.HostRuntimeDir != l.host.RuntimeDir) {
		return Spec{}, nil, errors.New("launch names host paths that differ from the launcher's trusted host")
	}
	spec.HostHome, spec.HostRuntimeDir = l.host.Home, l.host.RuntimeDir
	for _, m := range spec.Mounts {
		if m.fd != 0 {
			return Spec{}, nil, errors.New("mount descriptors are set only by the launcher")
		}
	}
	for _, o := range spec.Overlays {
		if o.lowerFD != 0 || o.upperFD != 0 || o.workFD != 0 {
			return Spec{}, nil, errors.New("overlay descriptors are set only by the launcher")
		}
	}
	if in.etcFiles != nil {
		return Spec{}, nil, errors.New("/etc data files are set only by the launcher")
	}
	if _, err := Args(spec); err != nil {
		return Spec{}, nil, err
	}
	var err error
	if spec.HostHome, err = resolveOptional(spec.HostHome); err != nil {
		return Spec{}, nil, fmt.Errorf("resolving host home: %w", err)
	}
	if spec.HostRuntimeDir, err = resolveOptional(spec.HostRuntimeDir); err != nil {
		return Spec{}, nil, fmt.Errorf("resolving runtime directory: %w", err)
	}
	roots, err := resolveRoots(l.WritableRoots)
	if err != nil {
		return Spec{}, nil, err
	}
	files := make([]*os.File, 0, len(spec.Mounts))
	fail := func(err error) (Spec, []*os.File, error) {
		closeAll(files)
		return Spec{}, nil, err
	}
	for i := range spec.Mounts {
		f, real, err := pinPath(spec.Mounts[i].Source)
		if err != nil {
			return fail(fmt.Errorf("mount %d source: %w", i, err))
		}
		files = append(files, f)
		spec.Mounts[i].Source = real
		spec.Mounts[i].fd = seccompFD + 1 + i
		if isFlatpakAppFiles(real) {
			if err := checkAppFiles(f); err != nil {
				return fail(fmt.Errorf("mount %d: %w", i, err))
			}
		}
		if spec.Mounts[i].Access == ReadWrite && !insideAny(real, roots) {
			return fail(fmt.Errorf("mount %d is read-write but its source is not inside a writable root", i))
		}
	}
	// Overlay layers are pinned the same way, with descriptors numbered
	// on from the mounts. The changes and work folders must be inside a
	// writable root; the original need not be, as it is never written.
	pinDir := func(what, p string) (string, int, error) {
		f, real, err := pinPath(p)
		if err != nil {
			return "", 0, fmt.Errorf("%s: %w", what, err)
		}
		files = append(files, f)
		var st syscall.Stat_t
		if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
			return "", 0, fmt.Errorf("%s: %w", what, err)
		}
		if st.Mode&syscall.S_IFMT != syscall.S_IFDIR {
			return "", 0, fmt.Errorf("%s is not a directory", what)
		}
		return real, seccompFD + len(files), nil
	}
	for i := range spec.Overlays {
		o := &spec.Overlays[i]
		what := fmt.Sprintf("overlay %d", i)
		if o.Lower, o.lowerFD, err = pinDir(what+" original", o.Lower); err != nil {
			return fail(err)
		}
		if !o.onDisk() {
			continue
		}
		if o.Upper, o.upperFD, err = pinDir(what+" changes folder", o.Upper); err != nil {
			return fail(err)
		}
		if o.Work, o.workFD, err = pinDir(what+" work folder", o.Work); err != nil {
			return fail(err)
		}
		if !insideAny(o.Upper, roots) || !insideAny(o.Work, roots) {
			return fail(fmt.Errorf("%s changes or work folder is not inside a writable root", what))
		}
		// A changes folder inside the original (or the reverse) would let
		// the session's writes show up in its own original.
		for _, p := range []string{o.Upper, o.Work} {
			if within(p, o.Lower) || within(o.Lower, p) {
				return fail(fmt.Errorf("%s changes or work folder overlaps the original", what))
			}
		}
	}
	if spec.Network {
		copies, err := snapshotEtc(l.etcRoot())
		if err != nil {
			return fail(err)
		}
		meta, etc, err := etcFiles(copies, seccompFD+1+len(files))
		if err != nil {
			return fail(err)
		}
		files = append(files, etc...)
		spec.etcFiles = meta
	}
	if _, err := Args(spec); err != nil {
		return fail(fmt.Errorf("after resolving mount sources: %w", err))
	}
	return spec, files, nil
}

// pinPath opens p (following symlinks) without reading it, and returns the
// open descriptor and the path the kernel reports for it. It refuses an
// object that was deleted, or whose reported path now names a different
// object, so the path the checks see is the object bwrap will mount.
func pinPath(p string) (*os.File, string, error) {
	fd, err := syscall.Open(p, oPath|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, "", &os.PathError{Op: "open", Path: p, Err: err}
	}
	f := os.NewFile(uintptr(fd), p)
	real, err := os.Readlink("/proc/self/fd/" + strconv.Itoa(fd))
	if err != nil {
		f.Close()
		return nil, "", err
	}
	if strings.HasSuffix(real, " (deleted)") || !filepath.IsAbs(real) {
		f.Close()
		return nil, "", errors.New("source was removed while it was being checked")
	}
	var held, named syscall.Stat_t
	if err := syscall.Fstat(fd, &held); err != nil {
		f.Close()
		return nil, "", err
	}
	if err := syscall.Lstat(real, &named); err != nil || held.Dev != named.Dev || held.Ino != named.Ino {
		f.Close()
		return nil, "", errors.New("source changed while it was being checked")
	}
	return f, real, nil
}

// resolveRoots returns the writable roots resolved through symlinks.
func resolveRoots(roots []string) ([]string, error) {
	out := make([]string, 0, len(roots))
	for i, r := range roots {
		if err := cleanAbs(fmt.Sprintf("writable root %d", i), r); err != nil {
			return nil, err
		}
		if r == "/" {
			return nil, errors.New("writable root is /")
		}
		rr, err := filepath.EvalSymlinks(r)
		if err != nil {
			return nil, fmt.Errorf("writable root %d: %w", i, err)
		}
		out = append(out, rr)
	}
	return out, nil
}

func insideAny(p string, roots []string) bool {
	for _, r := range roots {
		if within(p, r) {
			return true
		}
	}
	return false
}

func closeAll(files []*os.File) {
	for _, f := range files {
		f.Close()
	}
}

func resolveOptional(p string) (string, error) {
	r, err := filepath.EvalSymlinks(p)
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	return r, err
}

// sealedFile returns a read-only memfd holding data, sealed against any
// change and positioned at offset 0.
func sealedFile(name string, data []byte) (*os.File, error) {
	cname, err := syscall.BytePtrFromString(name)
	if err != nil {
		return nil, err
	}
	fd, _, errno := syscall.Syscall(sysMemfdCreate, uintptr(unsafe.Pointer(cname)), mfdCloexec|mfdAllowSealing, 0)
	if errno != 0 {
		return nil, fmt.Errorf("memfd_create: %w", errno)
	}
	f := os.NewFile(fd, "memfd:"+name)
	if _, err := f.Write(data); err != nil {
		f.Close()
		return nil, err
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_FCNTL, fd, fAddSeals, filterSealsFixed); errno != 0 {
		f.Close()
		return nil, fmt.Errorf("sealing filter: %w", errno)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// sweepDescriptors marks every open descriptor above 2 close-on-exec, so
// nothing this process inherited or opened without O_CLOEXEC reaches the
// chain. Go opens its own descriptors close-on-exec already.
//
// This changes state for the whole launcher process, not only this launch,
// and is kept on purpose: os/exec cannot close inherited descriptors in the
// child, and the only alternative is a fork helper in C. The change is
// one-way and only stops inheritance by exec'd programs. Descriptors the
// launcher hands over deliberately go through cmd.ExtraFiles, which os/exec
// dup2s into place in the child and so still arrive; the tests check both.
func sweepDescriptors() error {
	fds, err := openDescriptors()
	if err != nil {
		return err
	}
	for _, fd := range fds {
		if fd <= 2 {
			continue
		}
		flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
		if errno == syscall.EBADF {
			continue // closed since listing
		}
		if errno != 0 {
			return fmt.Errorf("fcntl(%d, F_GETFD): %w", fd, errno)
		}
		if flags&syscall.FD_CLOEXEC != 0 {
			continue
		}
		if _, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_SETFD, flags|syscall.FD_CLOEXEC); errno != 0 && errno != syscall.EBADF {
			return fmt.Errorf("fcntl(%d, F_SETFD): %w", fd, errno)
		}
	}
	return nil
}

// openDescriptors lists /proc/self/fd with raw syscalls, so listing does not
// itself create runtime descriptors. The listing descriptor is excluded.
func openDescriptors() ([]int, error) {
	dfd, err := syscall.Open("/proc/self/fd", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("listing descriptors: %w", err)
	}
	defer syscall.Close(dfd)
	var fds []int
	buf := make([]byte, 4096)
	for {
		n, err := syscall.ReadDirent(dfd, buf)
		if err != nil {
			return nil, fmt.Errorf("listing descriptors: %w", err)
		}
		if n <= 0 {
			break
		}
		var names []string
		_, _, names = syscall.ParseDirent(buf[:n], -1, names)
		for _, name := range names {
			fd, err := strconv.Atoi(name)
			if err != nil || fd == dfd {
				continue
			}
			fds = append(fds, fd)
		}
	}
	return fds, nil
}
