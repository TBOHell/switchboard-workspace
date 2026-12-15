//go:build linux && amd64

package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func goodLimits() Limits {
	return Limits{MemoryMax: 2 << 30, TasksMax: 512, CPUQuotaPercent: 200, RuntimeMax: 30 * time.Minute}
}

func TestLimitsRefusals(t *testing.T) {
	if err := goodLimits().validate(); err != nil {
		t.Fatalf("good limits refused: %v", err)
	}
	cases := map[string]func(*Limits){
		"no memory":        func(l *Limits) { l.MemoryMax = 0 },
		"tiny memory":      func(l *Limits) { l.MemoryMax = 4096 },
		"no tasks":         func(l *Limits) { l.TasksMax = 0 },
		"no cpu":           func(l *Limits) { l.CPUQuotaPercent = 0 },
		"no runtime":       func(l *Limits) { l.RuntimeMax = 0 },
		"sub-second":       func(l *Limits) { l.RuntimeMax = 500 * time.Millisecond },
		"fractional":       func(l *Limits) { l.RuntimeMax = 1500 * time.Millisecond },
		"negative runtime": func(l *Limits) { l.RuntimeMax = -time.Second },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			l := goodLimits()
			mutate(&l)
			if err := l.validate(); err == nil {
				t.Fatalf("limits %+v accepted", l)
			}
		})
	}
}

func TestChainArgsExactLayout(t *testing.T) {
	got := chainArgs(DefaultTools, "sb-sandbox-0123456789abcdef", Owner{PID: 4242, StartTime: 987654}, goodLimits(), []string{"--unshare-all", "--", "/bin/true"}, runOptions{})
	want := []string{
		"/usr/bin/systemd-run", "--user", "--scope", "--quiet", "--unit=sb-sandbox-0123456789abcdef",
		"--description=switchboard-sandbox owner=4242:987654",
		"-p", "MemoryMax=2147483648", "-p", "MemorySwapMax=0", "-p", "TasksMax=512",
		"-p", "CPUQuota=200%", "-p", "RuntimeMaxSec=1800", "--",
		"/usr/bin/prlimit", "--rtprio=0:0", "--nice=0:0", "--memlock=65536:65536", "--",
		"/usr/bin/env", "-i", "--",
		"/usr/bin/bwrap", "--unshare-all", "--", "/bin/true",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("chain\n got %q\nwant %q", got, want)
	}
}

func TestChainArgsNegativeControlsRemoveOneDuty(t *testing.T) {
	b := []string{"--", "/bin/true"}
	l := goodLimits()
	if got := chainArgs(DefaultTools, "u", Owner{PID: 1, StartTime: 1}, l, b, runOptions{skipPins: true}); strings.Contains(strings.Join(got, " "), "prlimit") {
		t.Fatalf("skipPins kept prlimit: %q", got)
	}
	if got := chainArgs(DefaultTools, "u", Owner{PID: 1, StartTime: 1}, l, b, runOptions{skipEnvClear: true}); strings.Contains(strings.Join(got, " "), "/usr/bin/env") {
		t.Fatalf("skipEnvClear kept env -i: %q", got)
	}
	if got := chainArgs(DefaultTools, "u", Owner{PID: 1, StartTime: 1}, l, b, runOptions{skipScope: true}); got[0] != "/usr/bin/prlimit" {
		t.Fatalf("skipScope kept systemd-run: %q", got)
	}
}

func TestToolsMustBeAbsolute(t *testing.T) {
	tools := DefaultTools
	tools.Bwrap = "bwrap"
	if err := tools.validate(); err == nil {
		t.Fatal("relative bwrap path accepted")
	}
	if err := DefaultTools.validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLauncherEnvPassesOnlyBusVariables(t *testing.T) {
	host := map[string]string{
		"XDG_RUNTIME_DIR":          "/run/user/1000",
		"DBUS_SESSION_BUS_ADDRESS": "unix:path=/run/user/1000/bus",
		"SSH_AUTH_SOCK":            "/run/user/1000/ssh",
		"HOME":                     "/home/user",
		"LD_PRELOAD":               "/x.so",
	}
	got := launcherEnv(func(k string) string { return host[k] })
	want := []string{"PATH=/usr/bin:/bin", "XDG_RUNTIME_DIR=/run/user/1000", "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("env %q, want %q", got, want)
	}
	if got := launcherEnv(func(string) string { return "" }); !reflect.DeepEqual(got, []string{"PATH=/usr/bin:/bin"}) {
		t.Fatalf("empty host env gave %q", got)
	}
}

func TestUnitNamesAreRandomAndWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 64; i++ {
		n, err := newUnitName()
		if err != nil {
			t.Fatal(err)
		}
		if !unitNamePattern.MatchString(n) || seen[n] {
			t.Fatalf("bad or repeated unit name %q", n)
		}
		seen[n] = true
	}
}

func TestParseShowAndSettling(t *testing.T) {
	cases := []struct {
		out     string
		settled bool
		result  string
	}{
		{"LoadState=not-found\nActiveState=inactive\nResult=success\n", true, "success"},
		{"LoadState=loaded\nActiveState=failed\nResult=oom-kill\n", true, "oom-kill"},
		{"LoadState=loaded\nActiveState=failed\nResult=timeout\n", true, "timeout"},
		{"LoadState=loaded\nActiveState=deactivating\nResult=success\n", false, "success"},
		{"LoadState=loaded\nActiveState=inactive\n", true, "unknown"},
	}
	for _, c := range cases {
		s := parseShow(c.out)
		if s.settled() != c.settled || s.unitResult() != c.result {
			t.Errorf("%q: settled=%v result=%q, want %v %q", c.out, s.settled(), s.unitResult(), c.settled, c.result)
		}
	}
}

func TestSealedFileHoldsFilterAndRefusesChanges(t *testing.T) {
	f, err := LoadAgentFilter()
	if err != nil {
		t.Fatal(err)
	}
	mf, err := sealedFile("sb-seccomp-test", f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	defer mf.Close()
	got, err := io.ReadAll(mf)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(f.Bytes()) {
		t.Fatal("memfd contents differ from the filter")
	}
	seals, _, errno := syscall.Syscall(syscall.SYS_FCNTL, mf.Fd(), fGetSeals, 0)
	if errno != 0 || seals != filterSealsFixed {
		t.Fatalf("seals %#x errno %v, want %#x", seals, errno, filterSealsFixed)
	}
	if _, err := mf.WriteAt([]byte{0}, 0); err == nil {
		t.Fatal("write to sealed filter succeeded")
	}
	if err := mf.Truncate(0); err == nil {
		t.Fatal("truncate of sealed filter succeeded")
	}
	flags, _, _ := syscall.Syscall(syscall.SYS_FCNTL, mf.Fd(), syscall.F_GETFD, 0)
	if flags&syscall.FD_CLOEXEC == 0 {
		t.Fatal("memfd is not close-on-exec in the launcher")
	}
}

// leakedPipe opens a pipe without O_CLOEXEC, the kind of descriptor a
// child must not inherit.
func leakedPipe(t *testing.T) [2]int {
	t.Helper()
	var p [2]int
	if err := syscall.Pipe(p[:]); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Close(p[0]); syscall.Close(p[1]) })
	for _, fd := range p {
		if fdFlags(t, fd)&syscall.FD_CLOEXEC != 0 {
			t.Fatalf("test setup: fd %d already close-on-exec", fd)
		}
	}
	return p
}

func fdFlags(t *testing.T, fd int) uintptr {
	t.Helper()
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
	if errno != 0 {
		t.Fatalf("fcntl(%d): %v", fd, errno)
	}
	return flags
}

// childSees reports which of fds the child shell can see, started through
// the closer or (control) directly.
func childSees(t *testing.T, throughCloser bool, fds []int, extra []*os.File) string {
	t.Helper()
	script := ""
	for _, fd := range fds {
		script += fmt.Sprintf("[ -e /proc/self/fd/%d ] && echo %d; ", fd, fd)
	}
	script += "true"
	argv := []string{"/bin/sh", "-c", script}
	cmd := exec.Command(argv[0], argv[1:]...)
	if throughCloser {
		path, args := closerArgs(argv, len(extra))
		cmd = exec.Command(path)
		cmd.Args = args
	}
	cmd.ExtraFiles = extra
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child: %v: %s", err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestCloserStopsInheritanceInTheChildOnly(t *testing.T) {
	p := leakedPipe(t)
	if got := childSees(t, false, p[:], nil); got == "" {
		t.Fatal("control: a direct child did not inherit the leaked pipe, so the test proves nothing")
	}
	if got := childSees(t, true, p[:], nil); got != "" {
		t.Fatalf("child started through the closer inherited fds %q", got)
	}
	for _, fd := range p {
		if fdFlags(t, fd)&syscall.FD_CLOEXEC != 0 {
			t.Fatalf("launch changed fd %d in the parent", fd)
		}
	}
}

func TestCloserKeepsExtraFilesWorking(t *testing.T) {
	p := leakedPipe(t)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	argv := []string{"/bin/sh", "-c", fmt.Sprintf("echo handed-over >&3; [ -e /proc/self/fd/%d ] && exit 9; true", p[0])}
	path, args := closerArgs(argv, 1)
	cmd := exec.Command(path)
	cmd.Args = args
	cmd.ExtraFiles = []*os.File{w}
	if err := cmd.Run(); err != nil {
		w.Close()
		t.Fatalf("child could not use the handed-over descriptor: %v", err)
	}
	w.Close()
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "handed-over\n" {
		t.Fatalf("read %q through the handed-over descriptor", got)
	}
}

func TestCloserRefusesBadKeepCount(t *testing.T) {
	for _, keep := range []string{"x", "-1", "1025"} {
		cmd := exec.Command("/proc/self/exe")
		cmd.Args = []string{fdCloserName, keep, "/bin/true"}
		err := cmd.Run()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 127 {
			t.Fatalf("keep %q: got %v, want exit 127", keep, err)
		}
	}
}

func TestOpenDescriptorsListsAPipe(t *testing.T) {
	var p [2]int
	if err := syscall.Pipe2(p[:], syscall.O_CLOEXEC); err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(p[0])
	defer syscall.Close(p[1])
	fds, err := openDescriptors()
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, fd := range fds {
		if fd == p[0] || fd == p[1] {
			found++
		}
	}
	if found != 2 {
		t.Fatalf("pipe descriptors %v not in listing %v", p, fds)
	}
}

// symlinkLayout makes a fake home with a hidden entry and a workspace whose
// symlinks point at refused places.
func symlinkLayout(t *testing.T) (home, runtime, work string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home = filepath.Join(root, "home")
	runtime = filepath.Join(root, "runtime")
	work = filepath.Join(root, "work")
	for _, d := range []string{filepath.Join(home, ".ssh"), filepath.Join(home, "projects", "a"), runtime, work} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	links := map[string]string{
		"to-ssh":     filepath.Join(home, ".ssh"),
		"to-home":    home,
		"to-runtime": runtime,
		"to-root":    "/",
		"to-proc":    "/proc/self",
		"to-project": filepath.Join(home, "projects", "a"),
	}
	for name, target := range links {
		if err := os.Symlink(target, filepath.Join(work, name)); err != nil {
			t.Fatal(err)
		}
	}
	return home, runtime, work
}

func symlinkSpec(src string) Spec {
	return Spec{
		Command: []string{"/usr/bin/true"},
		Env:     map[string]string{"PATH": "/usr/bin"},
		Mounts:  []Mount{{Source: src, Dest: "/work", Access: ReadOnly}},
		WorkDir: "/work",
	}
}

// layoutLauncher is a launcher whose trusted host is the fake layout.
func layoutLauncher(home, runtime string, roots ...string) *Launcher {
	return &Launcher{Tools: DefaultTools, WritableRoots: roots, host: Host{Home: home, RuntimeDir: runtime}}
}

func TestPrepareRefusesSymlinksToRefusedPaths(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	l := layoutLauncher(home, runtime)
	for _, link := range []string{"to-ssh", "to-home", "to-runtime", "to-root", "to-proc"} {
		t.Run(link, func(t *testing.T) {
			spec := symlinkSpec(filepath.Join(work, link))
			spec.HostHome, spec.HostRuntimeDir = home, runtime
			if _, err := Args(withFD(spec)); err != nil {
				t.Fatalf("lexical check should pass the link itself: %v", err)
			}
			if r, files, err := l.prepare(spec); err == nil {
				closeAll(files)
				t.Fatalf("link %s resolved to %s and was accepted", link, r.Mounts[0].Source)
			}
		})
	}
}

func withFD(s Spec) Spec {
	s.SeccompFD = seccompFD
	return s
}

func TestPreparePinsOrdinaryTargets(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	spec := symlinkSpec(filepath.Join(work, "to-project"))
	r, files, err := layoutLauncher(home, runtime).prepare(spec)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll(files)
	if want := filepath.Join(home, "projects", "a"); r.Mounts[0].Source != want {
		t.Fatalf("source %s, want %s", r.Mounts[0].Source, want)
	}
	if r.Mounts[0].fd != seccompFD+1 || len(files) != 1 {
		t.Fatalf("fd %d with %d files", r.Mounts[0].fd, len(files))
	}
	if r.HostHome != home || r.HostRuntimeDir != runtime || r.SeccompFD != seccompFD {
		t.Fatalf("host not filled from the launcher: %+v", r)
	}
	if spec.Mounts[0].Source == r.Mounts[0].Source || spec.Mounts[0].fd != 0 {
		t.Fatal("prepare changed the caller's mounts")
	}
	var a, b syscall.Stat_t
	if err := syscall.Fstat(int(files[0].Fd()), &a); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Stat(filepath.Join(home, "projects", "a"), &b); err != nil {
		t.Fatal(err)
	}
	if a.Dev != b.Dev || a.Ino != b.Ino {
		t.Fatal("pinned descriptor is not the checked directory")
	}
	args, err := Args(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(args, " "), "--ro-bind-fd 4 /work") {
		t.Fatalf("pinned mount not passed by descriptor: %q", args)
	}
}

func TestPrepareResolvesHomeLink(t *testing.T) {
	home, runtime, _ := symlinkLayout(t)
	homeLink := filepath.Join(filepath.Dir(home), "home-link")
	if err := os.Symlink(home, homeLink); err != nil {
		t.Fatal(err)
	}
	// Home given through a link; the mount names the real .ssh directory.
	l := layoutLauncher(homeLink, runtime)
	if r, files, err := l.prepare(symlinkSpec(filepath.Join(home, ".ssh"))); err == nil {
		closeAll(files)
		t.Fatalf("real .ssh accepted when home was given through a link: %s", r.Mounts[0].Source)
	}
}

func TestPrepareRequiresExistingSources(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	if _, _, err := layoutLauncher(home, runtime).prepare(symlinkSpec(filepath.Join(work, "missing"))); err == nil {
		t.Fatal("missing mount source accepted")
	}
	// An absent home is kept as given; it still guards lexically.
	r, files, err := layoutLauncher(filepath.Join(home, "absent-home"), runtime).prepare(symlinkSpec(work))
	if err != nil || r.HostHome != filepath.Join(home, "absent-home") {
		t.Fatalf("absent home: %v %q", err, r.HostHome)
	}
	closeAll(files)
}

func TestPrepareRefusesUntrustedHostAndDescriptors(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	l := layoutLauncher(home, runtime)
	cases := map[string]func(*Spec){
		"other home":    func(s *Spec) { s.HostHome = filepath.Join(work, "fake-home") },
		"other runtime": func(s *Spec) { s.HostRuntimeDir = filepath.Join(work, "fake-run") },
		"caller fd":     func(s *Spec) { s.Mounts[0].fd = 9 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s := symlinkSpec(work)
			mutate(&s)
			if _, files, err := l.prepare(s); err == nil {
				closeAll(files)
				t.Fatal("accepted")
			}
		})
	}
	// The same paths the launcher holds are accepted.
	s := symlinkSpec(work)
	s.HostHome, s.HostRuntimeDir = home, runtime
	_, files, err := l.prepare(s)
	if err != nil {
		t.Fatalf("matching host refused: %v", err)
	}
	closeAll(files)
	// A launcher built without NewLauncher has no trusted host.
	if _, _, err := (&Launcher{Tools: DefaultTools}).prepare(symlinkSpec(work)); err == nil {
		t.Fatal("launcher without a host accepted")
	}
}

func TestPrepareWritableMountsMustBeInsideRoots(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	project := filepath.Join(home, "projects", "a")
	rw := func(src string) Spec {
		s := symlinkSpec(src)
		s.Mounts[0].Access = ReadWrite
		return s
	}
	// No roots: nothing may be writable, though it may be read.
	if _, files, err := layoutLauncher(home, runtime).prepare(rw(project)); err == nil {
		closeAll(files)
		t.Fatal("writable mount accepted with no writable roots")
	}
	if _, files, err := layoutLauncher(home, runtime).prepare(symlinkSpec(project)); err != nil {
		t.Fatalf("read-only mount refused: %v", err)
	} else {
		closeAll(files)
	}
	l := layoutLauncher(home, runtime, work)
	// A link inside the root that leads outside it is judged by its target.
	if _, files, err := l.prepare(rw(filepath.Join(work, "to-project"))); err == nil {
		closeAll(files)
		t.Fatal("writable mount reached outside the root through a link")
	}
	inside := filepath.Join(work, "inside")
	if err := os.Mkdir(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	r, files, err := l.prepare(rw(inside))
	if err != nil {
		t.Fatalf("writable mount inside the root refused: %v", err)
	}
	closeAll(files)
	if args, _ := Args(r); !strings.Contains(strings.Join(args, " "), "--bind-fd 4 /work") {
		t.Fatalf("writable mount not passed by descriptor: %q", args)
	}
	for _, bad := range [][]string{{"/"}, {"relative"}, {filepath.Join(work, "no-such-root")}} {
		if _, files, err := layoutLauncher(home, runtime, bad...).prepare(symlinkSpec(project)); err == nil {
			closeAll(files)
			t.Errorf("writable roots %q accepted", bad)
		}
	}
}

// The checked path and the mounted object are the same object: a rename
// after pinning moves the pin with it, and a removed source is refused.
func TestPinPathFollowsTheObject(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	if err := os.Mkdir(a, 0o700); err != nil {
		t.Fatal(err)
	}
	f, real, err := pinPath(a)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if want, _ := filepath.EvalSymlinks(a); real != want {
		t.Fatalf("real %s, want %s", real, want)
	}
	// Swap: move the checked directory away and put a link to / in its place.
	if err := os.Rename(a, filepath.Join(dir, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/", a); err != nil {
		t.Fatal(err)
	}
	var held, root syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &held); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Stat("/", &root); err != nil {
		t.Fatal(err)
	}
	if held.Dev == root.Dev && held.Ino == root.Ino {
		t.Fatal("pinned descriptor followed the swapped path")
	}
	now, err := os.Readlink("/proc/self/fd/" + strconv.Itoa(int(f.Fd())))
	if err != nil || !strings.HasSuffix(now, "/moved") {
		t.Fatalf("pin did not follow the rename: %q %v", now, err)
	}

	gone := filepath.Join(dir, "gone")
	if err := os.Mkdir(gone, 0o700); err != nil {
		t.Fatal(err)
	}
	fd, err := syscall.Open(gone, oPath|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fd)
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.Readlink("/proc/self/fd/" + strconv.Itoa(fd)); !strings.HasSuffix(got, " (deleted)") {
		t.Fatalf("kernel did not mark the removed source: %q", got)
	}
	if f, _, err := pinPath(gone); err == nil {
		f.Close()
		t.Fatal("missing source pinned")
	}
}

func TestRunRefusesBeforeStarting(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	f, err := LoadAgentFilter()
	if err != nil {
		t.Fatal(err)
	}
	// Tools that do not exist: any attempt to start would fail differently.
	tools := Tools{SystemdRun: "/nonexistent/sr", Systemctl: "/nonexistent/sc", Prlimit: "/nonexistent/p", Env: "/nonexistent/e", Bwrap: "/nonexistent/b"}
	l := &Launcher{Tools: tools, Filter: f, host: Host{Home: home, RuntimeDir: runtime}}
	writable := symlinkSpec(work)
	writable.Mounts[0].Access = ReadWrite
	cases := map[string]Launch{
		"link to ssh":       {Spec: symlinkSpec(filepath.Join(work, "to-ssh")), Limits: goodLimits()},
		"no limits":         {Spec: symlinkSpec(work)},
		"bad spec":          {Spec: Spec{}, Limits: goodLimits()},
		"missing link":      {Spec: symlinkSpec(filepath.Join(work, "nope")), Limits: goodLimits()},
		"writable no roots": {Spec: writable, Limits: goodLimits()},
	}
	for name, launch := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := l.Run(context.Background(), launch)
			if err == nil || strings.Contains(err.Error(), "/nonexistent/") {
				t.Fatalf("want a refusal before start, got %v", err)
			}
		})
	}
	if _, err := (&Launcher{Tools: tools, host: l.host}).Run(context.Background(), Launch{Spec: symlinkSpec(work), Limits: goodLimits()}); err == nil {
		t.Fatal("launcher without a filter accepted")
	}
	if _, err := (&Launcher{Tools: tools, Filter: f}).Run(context.Background(), Launch{Spec: symlinkSpec(work), Limits: goodLimits()}); err == nil || strings.Contains(err.Error(), "/nonexistent/") {
		t.Fatalf("launcher without a host: %v", err)
	}
}

func TestPrepareAddsEtcOnlyForNetwork(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	l := layoutLauncher(home, runtime)
	l.etcHostRoot = fakeEtc(t)

	r, files, err := l.prepare(symlinkSpec(work))
	if err != nil {
		t.Fatal(err)
	}
	closeAll(files)
	if len(r.etcFiles) != 0 || len(files) != 1 {
		t.Fatalf("offline launch got /etc files: %+v, %d files", r.etcFiles, len(files))
	}

	spec := symlinkSpec(work)
	spec.Mounts = append(spec.Mounts, Mount{Source: work, Dest: "/ref", Access: ReadOnly})
	spec.Network = true
	r, files, err = l.prepare(spec)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll(files)
	if len(r.etcFiles) != 5 || len(files) != 2+5 {
		t.Fatalf("network launch: %d data files, %d files", len(r.etcFiles), len(files))
	}
	for i, d := range r.etcFiles {
		if d.fd != seccompFD+1+2+i {
			t.Fatalf("data file %d fd %d does not follow the mounts", i, d.fd)
		}
	}
	if spec.etcFiles != nil {
		t.Fatal("prepare changed the caller's spec")
	}
	args, err := Args(r)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(strings.Join(args, " "), "--ro-bind-data "); n != 5 {
		t.Fatalf("%d --ro-bind-data flags: %q", n, args)
	}
}

func TestPrepareRefusesCallerEtcFiles(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	l := layoutLauncher(home, runtime)
	l.etcHostRoot = fakeEtc(t)
	spec := symlinkSpec(work)
	spec.Network = true
	spec.etcFiles = []dataFile{}
	if _, files, err := l.prepare(spec); err == nil {
		closeAll(files)
		t.Fatal("caller-set data files accepted")
	}
}

func TestPrepareRefusesBadEtcAndClosesPins(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	l := layoutLauncher(home, runtime)
	root := fakeEtc(t)
	replaceWithLink(t, root, "etc/resolv.conf", "../home/user/.ssh/id_ed25519")
	l.etcHostRoot = root
	spec := symlinkSpec(work)
	spec.Network = true
	before, err := openDescriptors()
	if err != nil {
		t.Fatal(err)
	}
	if _, files, err := l.prepare(spec); err == nil {
		closeAll(files)
		t.Fatal("bad resolv.conf link accepted")
	}
	after, err := openDescriptors()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) > len(before) {
		t.Fatalf("refused prepare leaked descriptors: %v -> %v", before, after)
	}
}
