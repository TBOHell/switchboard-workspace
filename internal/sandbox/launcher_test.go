//go:build linux && amd64

package sandbox

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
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

func TestSweepMarksLeakedDescriptorsCloseOnExec(t *testing.T) {
	var p [2]int
	if err := syscall.Pipe(p[:]); err != nil { // no O_CLOEXEC: a leak
		t.Fatal(err)
	}
	defer syscall.Close(p[0])
	defer syscall.Close(p[1])
	for _, fd := range p {
		flags, _, _ := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
		if flags&syscall.FD_CLOEXEC != 0 {
			t.Fatalf("test setup: fd %d already close-on-exec", fd)
		}
	}
	if err := sweepDescriptors(); err != nil {
		t.Fatal(err)
	}
	for _, fd := range p {
		flags, _, _ := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
		if flags&syscall.FD_CLOEXEC == 0 {
			t.Fatalf("fd %d still inheritable after sweep", fd)
		}
	}
	for _, fd := range []int{0, 1, 2} {
		flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
		if errno == 0 && flags&syscall.FD_CLOEXEC != 0 {
			t.Fatalf("sweep marked standard descriptor %d", fd)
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

func symlinkSpec(home, runtime, src string) Spec {
	return Spec{
		Command:        []string{"/usr/bin/true"},
		Env:            map[string]string{"PATH": "/usr/bin"},
		Mounts:         []Mount{{Source: src, Dest: "/work"}},
		WorkDir:        "/work",
		SeccompFD:      seccompFD,
		HostHome:       home,
		HostRuntimeDir: runtime,
	}
}

func TestResolveSpecRefusesSymlinksToRefusedPaths(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	for _, link := range []string{"to-ssh", "to-home", "to-runtime", "to-root", "to-proc"} {
		t.Run(link, func(t *testing.T) {
			spec := symlinkSpec(home, runtime, filepath.Join(work, link))
			if _, err := Args(spec); err != nil {
				t.Fatalf("lexical check should pass the link itself: %v", err)
			}
			r, err := resolveSpec(spec)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Args(r); err == nil {
				t.Fatalf("link %s resolved to %s and was accepted", link, r.Mounts[0].Source)
			}
		})
	}
}

func TestResolveSpecKeepsOrdinaryTargets(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	spec := symlinkSpec(home, runtime, filepath.Join(work, "to-project"))
	r, err := resolveSpec(spec)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "projects", "a"); r.Mounts[0].Source != want {
		t.Fatalf("source %s, want %s", r.Mounts[0].Source, want)
	}
	if _, err := Args(r); err != nil {
		t.Fatal(err)
	}
	if spec.Mounts[0].Source == r.Mounts[0].Source {
		t.Fatal("resolveSpec changed the caller's mounts")
	}
}

func TestResolveSpecResolvesHomeLink(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	homeLink := filepath.Join(filepath.Dir(home), "home-link")
	if err := os.Symlink(home, homeLink); err != nil {
		t.Fatal(err)
	}
	// Home given through a link; the mount names the real .ssh directory.
	spec := symlinkSpec(homeLink, runtime, filepath.Join(home, ".ssh"))
	if _, err := Args(spec); err != nil {
		t.Fatalf("lexically the paths do not overlap: %v", err)
	}
	r, err := resolveSpec(spec)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Args(r); err == nil {
		t.Fatal("real .ssh accepted when home was given through a link")
	}
	_ = work
}

func TestResolveSpecRequiresExistingSources(t *testing.T) {
	home, runtime, work := symlinkLayout(t)
	if _, err := resolveSpec(symlinkSpec(home, runtime, filepath.Join(work, "missing"))); err == nil {
		t.Fatal("missing mount source accepted")
	}
	spec := symlinkSpec(filepath.Join(home, "absent-home"), runtime, work)
	r, err := resolveSpec(spec)
	if err != nil || r.HostHome != spec.HostHome {
		t.Fatalf("absent home: %v %q", err, r.HostHome)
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
	l := &Launcher{Tools: tools, Filter: f}
	cases := map[string]Launch{
		"link to ssh":  {Spec: symlinkSpec(home, runtime, filepath.Join(work, "to-ssh")), Limits: goodLimits()},
		"no limits":    {Spec: symlinkSpec(home, runtime, work)},
		"bad spec":     {Spec: Spec{}, Limits: goodLimits()},
		"missing link": {Spec: symlinkSpec(home, runtime, filepath.Join(work, "nope")), Limits: goodLimits()},
	}
	for name, launch := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := l.Run(context.Background(), launch)
			if err == nil || strings.Contains(err.Error(), "/nonexistent/") {
				t.Fatalf("want a refusal before start, got %v", err)
			}
		})
	}
	if _, err := (&Launcher{Tools: tools}).Run(context.Background(), Launch{Spec: symlinkSpec(home, runtime, work), Limits: goodLimits()}); err == nil {
		t.Fatal("launcher without a filter accepted")
	}
}
