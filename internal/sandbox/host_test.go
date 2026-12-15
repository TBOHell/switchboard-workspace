//go:build linux && amd64

package sandbox

// Host tests start real sandboxes through systemd-run, prlimit, env and
// bwrap. They run only when SWITCHBOARD_HOST_TESTS=1, because they need a
// user systemd manager and the host tools, and they create transient scopes.
// Each launcher duty is checked twice: with the full launch (the duty must
// hold) and with that one duty removed (the check must flip). A check that
// does not flip when its duty is removed is reported, not counted as
// evidence.
//
// The probe is this test binary: TestMain runs probe mode when
// SB_SANDBOX_PROBE is set. The binary is bind-mounted read-only at /sb/probe.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const probeEnv = "SB_SANDBOX_PROBE"

func TestMain(m *testing.M) {
	if mode := os.Getenv(probeEnv); mode != "" {
		os.Exit(probeMain(mode))
	}
	os.Exit(m.Run())
}

// probeReport is what the probe sees from inside the sandbox.
type probeReport struct {
	FDs        []string          `json:"fds"` // "N=kind" for every open descriptor
	Rlimits    map[string]string `json:"rlimits"`
	SID        int               `json:"sid"`
	Env        []string          `json:"env"`
	SysrqMask  bool              `json:"sysrq_masked"`
	CapEff     string            `json:"cap_eff"`
	IOUring    string            `json:"io_uring_setup"`
	NewUserNS  string            `json:"clone_newuser"`
	Interfaces []string          `json:"interfaces"`
	HomeSeen   string            `json:"home_stat"`
	RunSeen    string            `json:"runtime_stat"`
}

func probeMain(mode string) int {
	switch mode {
	case "report":
		r := probeReport{FDs: probeFDs()} // first, before the runtime opens anything
		r.Rlimits = map[string]string{}
		for name, res := range map[string]int{"rtprio": rlimitRtprio, "nice": rlimitNice, "memlock": rlimitMemlock} {
			var l syscall.Rlimit
			if err := syscall.Getrlimit(res, &l); err != nil {
				r.Rlimits[name] = "error"
			} else {
				r.Rlimits[name] = fmt.Sprintf("%d:%d", l.Cur, l.Max)
			}
		}
		sid, _, _ := syscall.RawSyscall(syscall.SYS_GETSID, 0, 0, 0)
		r.SID = int(sid)
		r.Env = os.Environ()
		sort.Strings(r.Env)
		var st syscall.Stat_t
		if syscall.Stat("/proc/sysrq-trigger", &st) == nil {
			r.SysrqMask = st.Mode&syscall.S_IFMT == syscall.S_IFCHR && st.Rdev == 0x103
		}
		if b, err := os.ReadFile("/proc/self/status"); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if v, ok := strings.CutPrefix(line, "CapEff:"); ok {
					r.CapEff = strings.TrimSpace(v)
				}
			}
		}
		_, _, e := syscall.Syscall(425, 1, 0, 0) // io_uring_setup(1, NULL)
		r.IOUring = errnoName(e)
		r.NewUserNS = probeNewUserNS()
		if ifs, err := net.Interfaces(); err == nil {
			for _, i := range ifs {
				r.Interfaces = append(r.Interfaces, i.Name)
			}
		}
		r.HomeSeen = statName(os.Getenv("SB_PROBE_HOME"))
		r.RunSeen = statName(os.Getenv("SB_PROBE_RUNTIME"))
		json.NewEncoder(os.Stdout).Encode(r)
		return 0
	case "hold":
		fmt.Println("ready")
		time.Sleep(60 * time.Second)
		return 0
	case "alloc":
		var keep [][]byte
		for i := 0; i < 256; i++ { // up to 4 GiB in 16 MiB chunks
			b := make([]byte, 16<<20)
			for j := 0; j < len(b); j += 4096 {
				b[j] = 1
			}
			keep = append(keep, b)
		}
		fmt.Println(len(keep))
		return 0
	case "noop":
		return 0
	}
	return 2
}

func probeFDs() []string {
	fds, err := openDescriptors()
	if err != nil {
		return []string{"error"}
	}
	var out []string
	for _, fd := range fds {
		target, err := os.Readlink("/proc/self/fd/" + strconv.Itoa(fd))
		if err != nil {
			continue // the runtime may have closed it meanwhile
		}
		kind := target
		if i := strings.IndexByte(kind, ':'); i > 0 && !strings.HasPrefix(kind, "/") {
			kind = kind[:i]
		}
		if strings.HasPrefix(target, "/memfd:") {
			kind = "memfd"
		}
		if strings.HasPrefix(target, "/") && kind != "memfd" {
			kind = "file"
		}
		out = append(out, fmt.Sprintf("%d=%s", fd, kind))
	}
	return out
}

func probeNewUserNS() string {
	cmd := exec.Command("/sb/probe")
	cmd.Env = []string{probeEnv + "=noop"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUSER}
	err := cmd.Run()
	if err == nil {
		return "ok"
	}
	var e syscall.Errno
	if errors.As(err, &e) {
		return errnoName(e)
	}
	return "error"
}

func errnoName(e syscall.Errno) string {
	switch e {
	case 0:
		return "ok"
	case syscall.EPERM:
		return "EPERM"
	case syscall.ENOSYS:
		return "ENOSYS"
	case syscall.EFAULT:
		return "EFAULT"
	case syscall.ENOSPC:
		return "ENOSPC"
	case syscall.ENOENT:
		return "ENOENT"
	}
	return "errno" + strconv.Itoa(int(e))
}

func statName(p string) string {
	if p == "" {
		return "unset"
	}
	_, err := os.Stat(p)
	if err == nil {
		return "present"
	}
	var e syscall.Errno
	if errors.As(err, &e) {
		return errnoName(e)
	}
	return "error"
}

// hostFixture is what every host test needs. Paths stay in memory; the
// tests log only key=value results, never host paths.
type hostFixture struct {
	l       *Launcher
	probe   string
	home    string
	runtime string
}

func newHostFixture(t *testing.T) hostFixture {
	t.Helper()
	if os.Getenv("SWITCHBOARD_HOST_TESTS") != "1" {
		t.Skip("host test: set SWITCHBOARD_HOST_TESTS=1 on a host with user systemd, prlimit and bwrap")
	}
	for _, p := range []string{DefaultTools.SystemdRun, DefaultTools.Systemctl, DefaultTools.Prlimit, DefaultTools.Env, DefaultTools.Bwrap} {
		if _, err := os.Stat(p); err != nil {
			t.Skipf("host test: %s missing", filepath.Base(p))
		}
	}
	if out, _ := exec.Command(DefaultTools.Systemctl, "--user", "is-system-running").Output(); len(bytes.TrimSpace(out)) == 0 {
		t.Skip("host test: no user systemd manager")
	}
	l, err := NewLauncher()
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		t.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if runtime == "" {
		runtime = fmt.Sprintf("/run/user/%d", os.Getuid())
	}
	return hostFixture{l: l, probe: exe, home: filepath.Clean(home), runtime: filepath.Clean(runtime)}
}

func (h hostFixture) spec(mode string, extra ...string) Spec {
	return Spec{
		Command: append([]string{"/sb/probe"}, extra...),
		Env: map[string]string{
			"PATH":             "/usr/bin",
			probeEnv:           mode,
			"SB_PROBE_HOME":    h.home,
			"SB_PROBE_RUNTIME": h.runtime,
		},
		Mounts:         []Mount{{Source: h.probe, Dest: "/sb/probe", ReadOnly: true}},
		WorkDir:        "/tmp",
		HostHome:       h.home,
		HostRuntimeDir: h.runtime,
	}
}

func hostLimits() Limits {
	return Limits{MemoryMax: 1 << 30, TasksMax: 256, CPUQuotaPercent: 100, RuntimeMax: 60 * time.Second}
}

// without removes flag and the n values after it, wherever it appears
// before the "--" that ends bwrap's own options.
func without(flag string, n int) func([]string) []string {
	return func(a []string) []string {
		out := make([]string, 0, len(a))
		for i := 0; i < len(a); i++ {
			if a[i] == "--" {
				return append(out, a[i:]...)
			}
			if a[i] == flag {
				i += n
				continue
			}
			out = append(out, a[i])
		}
		return out
	}
}

// withoutTriple removes one exact three-word option such as the sysrq mask.
func withoutTriple(x, y, z string) func([]string) []string {
	return func(a []string) []string {
		for i := 0; i+2 < len(a); i++ {
			if a[i] == x && a[i+1] == y && a[i+2] == z {
				return append(slices.Clone(a[:i]), a[i+3:]...)
			}
		}
		return a
	}
}

// after inserts options right after the first occurrence of flag, so a
// later --unshare-all cannot undo them.
func after(flag string, opts ...string) func([]string) []string {
	return func(a []string) []string {
		i := slices.Index(a, flag)
		if i < 0 {
			return a
		}
		return slices.Concat(a[:i+1], opts, a[i+1:])
	}
}

// prefixed inserts options at the start of bwrap's argument list.
func prefixed(opts ...string) func([]string) []string {
	return func(a []string) []string { return append(slices.Clone(opts), a...) }
}

func chain(fs ...func([]string) []string) func([]string) []string {
	return func(a []string) []string {
		for _, f := range fs {
			a = f(a)
		}
		return a
	}
}

func (h hostFixture) report(t *testing.T, opts runOptions) probeReport {
	t.Helper()
	var out, errb bytes.Buffer
	res, err := h.l.run(context.Background(), Launch{Spec: h.spec("report"), Limits: hostLimits(), Stdout: &out, Stderr: &errb}, opts)
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("probe run: err=%v exit=%d signal=%v unit_result=%s stderr=%q", err, res.ExitCode, res.Signal, res.UnitResult, firstLine(errb.String()))
	}
	if !opts.skipScope && res.UnitResult != "success" {
		t.Fatalf("unit_result=%s", res.UnitResult)
	}
	var r probeReport
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("probe output: %v", err)
	}
	return r
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	if len(line) > 160 {
		line = line[:160]
	}
	return line
}

func TestHostFullLaunchHoldsEveryDuty(t *testing.T) {
	h := newHostFixture(t)
	r := h.report(t, runOptions{})
	want := h.spec("report").Env
	var wantEnv []string
	for k, v := range want {
		wantEnv = append(wantEnv, k+"="+v)
	}
	// bwrap sets PWD to the --chdir directory itself; nothing else may appear.
	wantEnv = append(wantEnv, "PWD=/tmp")
	sort.Strings(wantEnv)
	checks := []struct {
		key string
		ok  bool
		got any
	}{
		{"fds_std_only", slices.Equal(fdNumbers(r.FDs), []string{"0", "1", "2"}), r.FDs},
		{"rlimit_rtprio", r.Rlimits["rtprio"] == "0:0", r.Rlimits["rtprio"]},
		{"rlimit_nice", r.Rlimits["nice"] == "0:0", r.Rlimits["nice"]},
		{"rlimit_memlock", r.Rlimits["memlock"] == "65536:65536", r.Rlimits["memlock"]},
		{"new_session", r.SID > 0, r.SID},
		{"env_exact", slices.Equal(r.Env, wantEnv), len(r.Env)},
		{"sysrq_masked", r.SysrqMask, r.SysrqMask},
		{"cap_eff_zero", r.CapEff == "0000000000000000", r.CapEff},
		{"io_uring_blocked", r.IOUring == "ENOSYS", r.IOUring},
		{"newuser_blocked", r.NewUserNS == "EPERM", r.NewUserNS},
		{"loopback_only", slices.Equal(r.Interfaces, []string{"lo"}), r.Interfaces},
		{"home_absent", r.HomeSeen == "ENOENT", r.HomeSeen},
		{"runtime_absent", r.RunSeen == "ENOENT", r.RunSeen},
	}
	for _, c := range checks {
		t.Logf("full_%s=%v value=%v", c.key, c.ok, c.got)
		if !c.ok {
			t.Errorf("full launch: %s failed (value %v)", c.key, c.got)
		}
	}
}

func fdNumbers(fds []string) []string {
	var n []string
	for _, f := range fds {
		num, _, _ := strings.Cut(f, "=")
		n = append(n, num)
	}
	return n
}

// TestHostNegativeControls removes one duty at a time; the matching check
// must flip. CapEff is not listed: dropping --cap-drop ALL has no visible
// effect for unprivileged bwrap (G1 drills), so it is not evidence.
func TestHostNegativeControls(t *testing.T) {
	h := newHostFixture(t)
	envKeys := func(r probeReport) []string {
		var k []string
		for _, e := range r.Env {
			name, _, _ := strings.Cut(e, "=")
			k = append(k, name)
		}
		return k
	}
	cases := []struct {
		name    string
		opts    func(t *testing.T) runOptions
		flipped func(probeReport) (bool, any)
	}{
		{"no_fd_sweep", func(t *testing.T) runOptions {
			leak(t)
			return runOptions{skipSweep: true}
		}, func(r probeReport) (bool, any) { return len(r.FDs) > 3, r.FDs }},
		{"no_seccomp", func(*testing.T) runOptions { return runOptions{editArgs: without("--seccomp", 1)} },
			func(r probeReport) (bool, any) { return r.IOUring == "EFAULT", r.IOUring }},
		{"no_disable_userns", func(*testing.T) runOptions {
			return runOptions{editArgs: chain(without("--disable-userns", 0), without("--assert-userns-disabled", 0))}
		}, func(r probeReport) (bool, any) { return r.NewUserNS == "EPERM", r.NewUserNS }}, // seccomp still blocks: defence in depth
		{"no_disable_userns_no_seccomp", func(*testing.T) runOptions {
			return runOptions{editArgs: chain(without("--disable-userns", 0), without("--assert-userns-disabled", 0), without("--seccomp", 1))}
		}, func(r probeReport) (bool, any) { return r.NewUserNS == "ok", r.NewUserNS }},
		{"no_seccomp_keeps_disable_userns", func(*testing.T) runOptions { return runOptions{editArgs: without("--seccomp", 1)} },
			func(r probeReport) (bool, any) { return r.NewUserNS == "ENOSPC", r.NewUserNS }},
		{"no_sysrq_mask", func(*testing.T) runOptions {
			return runOptions{editArgs: withoutTriple("--ro-bind", "/dev/null", "/proc/sysrq-trigger")}
		}, func(r probeReport) (bool, any) { return !r.SysrqMask, r.SysrqMask }},
		{"no_new_session", func(*testing.T) runOptions { return runOptions{editArgs: without("--new-session", 0)} },
			func(r probeReport) (bool, any) { return r.SID == 0, r.SID }},
		{"no_clearenv_no_env_i", func(*testing.T) runOptions {
			return runOptions{skipEnvClear: true, editArgs: without("--clearenv", 0)}
		}, func(r probeReport) (bool, any) { return slices.Contains(envKeys(r), "XDG_RUNTIME_DIR"), envKeys(r) }},
		{"no_clearenv_only", func(*testing.T) runOptions { return runOptions{editArgs: without("--clearenv", 0)} },
			func(r probeReport) (bool, any) { return !slices.Contains(envKeys(r), "XDG_RUNTIME_DIR"), envKeys(r) }}, // env -i still clears
		{"no_env_i_only", func(*testing.T) runOptions { return runOptions{skipEnvClear: true} },
			func(r probeReport) (bool, any) { return !slices.Contains(envKeys(r), "XDG_RUNTIME_DIR"), envKeys(r) }}, // --clearenv still clears
		{"no_pins", func(*testing.T) runOptions { return runOptions{skipPins: true} },
			func(r probeReport) (bool, any) { return r.Rlimits["memlock"] != "65536:65536", r.Rlimits }},
		{"share_net", func(*testing.T) runOptions { return runOptions{editArgs: after("--unshare-all", "--share-net")} },
			func(r probeReport) (bool, any) { return !slices.Equal(r.Interfaces, []string{"lo"}), len(r.Interfaces) }},
		{"home_bound", func(*testing.T) runOptions { return runOptions{editArgs: prefixed("--ro-bind", h.home, h.home)} },
			func(r probeReport) (bool, any) { return r.HomeSeen == "present", r.HomeSeen }},
		{"runtime_bound", func(*testing.T) runOptions { return runOptions{editArgs: prefixed("--ro-bind", h.runtime, h.runtime)} },
			func(r probeReport) (bool, any) { return r.RunSeen == "present", r.RunSeen }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := h.report(t, c.opts(t))
			ok, v := c.flipped(r)
			t.Logf("neg_%s_expected=%v value=%v", c.name, ok, v)
			if !ok {
				t.Errorf("negative control %s did not give the expected result (value %v)", c.name, v)
			}
		})
	}
}

// leak opens a pipe without close-on-exec for the length of the test.
func leak(t *testing.T) {
	var p [2]int
	if err := syscall.Pipe(p[:]); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Close(p[0]); syscall.Close(p[1]) })
}

// holdRun starts the probe in hold mode and returns once it prints ready.
type holdRun struct {
	pid  int
	tag  string
	done chan struct{}
	res  Result
	err  error
}

func (h hostFixture) startHold(t *testing.T, lim Limits, opts runOptions) *holdRun {
	t.Helper()
	tag := fmt.Sprintf("sbtag%d", time.Now().UnixNano())
	hr := &holdRun{tag: tag, done: make(chan struct{})}
	pr, pw := io.Pipe()
	pids := make(chan int, 1)
	opts.started = func(pid int) { pids <- pid }
	go func() {
		defer close(hr.done)
		hr.res, hr.err = h.l.run(context.Background(), Launch{Spec: h.spec("hold", tag), Limits: lim, Stdout: pw}, opts)
		pw.Close()
	}()
	select {
	case hr.pid = <-pids:
	case <-time.After(10 * time.Second):
		t.Fatal("chain did not start")
	}
	line, err := bufio.NewReader(pr).ReadString('\n')
	if err != nil || line != "ready\n" {
		t.Fatalf("probe not ready: %q %v", line, err)
	}
	go io.Copy(io.Discard, pr)
	return hr
}

// tagged returns the pids whose command line contains tag.
func tagged(tag string) []int {
	var pids []int
	ents, _ := os.ReadDir("/proc")
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile("/proc/" + e.Name() + "/cmdline")
		if err == nil && bytes.Contains(b, []byte(tag)) {
			pids = append(pids, pid)
		}
	}
	return pids
}

func waitGone(tag string, d time.Duration) []int {
	deadline := time.Now().Add(d)
	for {
		p := tagged(tag)
		if len(p) == 0 || time.Now().After(deadline) {
			return p
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestHostDieWithParent(t *testing.T) {
	h := newHostFixture(t)
	for _, c := range []struct {
		name     string
		opts     runOptions
		survives bool
	}{
		{"full", runOptions{}, false},
		{"neg_no_die_with_parent", runOptions{editArgs: without("--die-with-parent", 0)}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			hr := h.startHold(t, hostLimits(), c.opts)
			syscall.Kill(hr.pid, syscall.SIGKILL) // the chain's pid is bwrap by now
			left := waitGone(hr.tag, 3*time.Second)
			t.Logf("%s_survivors=%d", c.name, len(left))
			for _, p := range left {
				syscall.Kill(p, syscall.SIGKILL)
			}
			<-hr.done
			if (len(left) > 0) != c.survives {
				t.Errorf("%s: survivors=%d, want survives=%v", c.name, len(left), c.survives)
			}
		})
	}
}

func TestHostScopeLimits(t *testing.T) {
	h := newHostFixture(t)
	lim := Limits{MemoryMax: 512 << 20, TasksMax: 77, CPUQuotaPercent: 50, RuntimeMax: 60 * time.Second}
	for _, c := range []struct {
		name  string
		opts  runOptions
		scope bool
	}{
		{"full", runOptions{}, true},
		{"neg_no_scope", runOptions{skipScope: true}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			hr := h.startHold(t, lim, c.opts)
			cg := readCgroup(hr.pid)
			syscall.Kill(hr.pid, syscall.SIGKILL)
			<-hr.done
			for _, p := range waitGone(hr.tag, 3*time.Second) {
				syscall.Kill(p, syscall.SIGKILL)
			}
			got := map[string]bool{
				"in_unit_scope": cg["unit"] == hr.res.Unit+".scope" && hr.res.Unit != "",
				"memory_max":    cg["memory.max"] == strconv.FormatUint(lim.MemoryMax, 10),
				"swap_max":      cg["memory.swap.max"] == "0",
				"pids_max":      cg["pids.max"] == "77",
				"cpu_max":       cg["cpu.max"] == "50000 100000",
			}
			for k, v := range got {
				t.Logf("%s_%s=%v", c.name, k, v)
				if v != c.scope {
					t.Errorf("%s: %s=%v (cgroup %s=%q)", c.name, k, v, k, cg[strings.ReplaceAll(k, "_", ".")])
				}
			}
		})
	}
}

// readCgroup reads the limits of the cgroup pid is in. The "unit" key is
// the last path element.
func readCgroup(pid int) map[string]string {
	out := map[string]string{}
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	if err != nil {
		return out
	}
	path := ""
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if p, ok := strings.CutPrefix(line, "0::"); ok {
			path = p
		}
	}
	out["unit"] = filepath.Base(path)
	for _, f := range []string{"memory.max", "memory.swap.max", "pids.max", "cpu.max"} {
		if v, err := os.ReadFile(filepath.Join("/sys/fs/cgroup", path, f)); err == nil {
			out[f] = strings.TrimSpace(string(v))
		}
	}
	return out
}

func (h hostFixture) unitLoaded(t *testing.T, unit string) string {
	out, _ := h.l.systemctl("show", "--property=LoadState", "--", unit+".scope")
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(out), "LoadState="))
}

func TestHostRuntimeMaxEndsScope(t *testing.T) {
	h := newHostFixture(t)
	lim := hostLimits()
	lim.RuntimeMax = 2 * time.Second
	start := time.Now()
	res, err := h.l.Run(context.Background(), Launch{Spec: h.spec("hold"), Limits: lim})
	took := time.Since(start)
	load := h.unitLoaded(t, res.Unit)
	t.Logf("timeout_unit_result=%s took_s=%.1f load_after=%s", res.UnitResult, took.Seconds(), load)
	if err != nil || res.UnitResult != "timeout" || took > 20*time.Second {
		t.Fatalf("want timeout within 20s: err=%v result=%+v took=%s", err, res, took)
	}
	if load == "loaded" {
		t.Fatal("timed-out scope still loaded after reset-failed")
	}
}

func TestHostMemoryMaxEndsScope(t *testing.T) {
	h := newHostFixture(t)
	lim := hostLimits()
	lim.MemoryMax = 64 << 20
	res, err := h.l.Run(context.Background(), Launch{Spec: h.spec("alloc"), Limits: lim})
	load := h.unitLoaded(t, res.Unit)
	t.Logf("oom_unit_result=%s exit=%d signal=%d load_after=%s", res.UnitResult, res.ExitCode, int(res.Signal), load)
	if err != nil || res.UnitResult != "oom-kill" {
		t.Fatalf("want oom-kill: err=%v result=%+v", err, res)
	}
	if load == "loaded" {
		t.Fatal("oom-killed scope still loaded after reset-failed")
	}
}

func TestHostCancelEndsSandbox(t *testing.T) {
	h := newHostFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	tag := fmt.Sprintf("sbcancel%d", time.Now().UnixNano())
	pr, pw := io.Pipe()
	done := make(chan Result, 1)
	go func() {
		r, _ := h.l.Run(ctx, Launch{Spec: h.spec("hold", tag), Limits: hostLimits(), Stdout: pw})
		pw.Close()
		done <- r
	}()
	if line, err := bufio.NewReader(pr).ReadString('\n'); err != nil || line != "ready\n" {
		t.Fatalf("probe not ready: %q %v", line, err)
	}
	go io.Copy(io.Discard, pr)
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
	left := waitGone(tag, 3*time.Second)
	t.Logf("cancel_survivors=%d", len(left))
	for _, p := range left {
		syscall.Kill(p, syscall.SIGKILL)
	}
	if len(left) != 0 {
		t.Fatal("sandbox survived cancellation")
	}
}
