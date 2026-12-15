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
	"crypto/tls"
	"crypto/x509"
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

// launcherModeEnv makes the test binary act as a launcher process that
// starts one hold sandbox and then waits to be killed. Restart recovery
// tests use it to leave a scope behind whose owner has died.
const launcherModeEnv = "SB_TEST_LAUNCHER"

func TestMain(m *testing.M) {
	if mode := os.Getenv(probeEnv); mode != "" {
		os.Exit(probeMain(mode))
	}
	if tag := os.Getenv(launcherModeEnv); tag != "" {
		os.Exit(launcherMain(tag))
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
	case "fdescape":
		// Tries to create a file through every inherited descriptor above
		// 2, as a directory for openat. Reports outcomes only.
		var outs []string
		ents, _ := os.ReadDir("/proc/self/fd")
		for _, e := range ents {
			fd, err := strconv.Atoi(e.Name())
			if err != nil || fd <= 2 {
				continue
			}
			nfd, err := syscall.Openat(fd, "sb-probe-escape", syscall.O_CREAT|syscall.O_WRONLY|syscall.O_CLOEXEC, 0o644)
			if err == syscall.EBADF {
				continue // the listing's own descriptor, closed by now
			}
			if err == nil {
				syscall.Close(nfd)
			}
			outs = append(outs, fmt.Sprintf("%d=%s", fd, errName(err)))
		}
		fmt.Println("fdescape=" + strings.Join(outs, ","))
		return 0
	case "fill":
		// Writes SB_PROBE_FILL_MIB MiB into the working directory in
		// 16 MiB files and reports how far it got. Under a RAM overlay
		// the written pages count against the session's memory limit.
		want, _ := strconv.Atoi(os.Getenv("SB_PROBE_FILL_MIB"))
		buf := bytes.Repeat([]byte{1}, 16<<20)
		mib := 0
		for i := 0; mib < want; i++ {
			if err := os.WriteFile(fmt.Sprintf("sb-fill-%d", i), buf, 0o644); err != nil {
				fmt.Printf("fill=%s mib=%d\n", errName(err), mib)
				return 0
			}
			mib += 16
		}
		fmt.Printf("fill=done mib=%d\n", mib)
		return 0
	case "write":
		// Tries to create a file in the working directory (/work).
		err := os.WriteFile("sb-probe-wrote", []byte("x"), 0o644)
		var e syscall.Errno
		switch {
		case err == nil:
			fmt.Println("write=ok")
		case errors.As(err, &e):
			fmt.Println("write=" + errnoName(e))
		default:
			fmt.Println("write=error")
		}
		return 0
	case "etc":
		json.NewEncoder(os.Stdout).Encode(probeEtc())
		return 0
	case "appfiles":
		// Reports what the sandbox sees of a read-only mount at /app.
		// Counts and outcomes only, never names.
		n := -1
		if ents, err := os.ReadDir("/app"); err == nil {
			n = len(ents)
		}
		fmt.Printf("app_entries>0=%t write_app=%s var=%s\n", n > 0, errName(os.WriteFile("/app/sb-probe-wrote", []byte("x"), 0o644)), statName("/var"))
		return 0
	case "overlay":
		// Reads, changes, adds and deletes in the working folder, which
		// is an overlay in the overlay host tests. Fixed test data only.
		before, _ := os.ReadFile("f")
		change := errName(os.WriteFile("f", []byte("new"), 0o644))
		add := errName(os.WriteFile("g", []byte("added"), 0o644))
		del := errName(os.Remove("gone"))
		after, _ := os.ReadFile("f")
		fmt.Printf("before=%s change=%s add=%s delete=%s after=%s gone=%s\n", before, change, add, del, after, statName("gone"))
		return 0
	}
	return 2
}

// etcReport is what the probe sees of /etc and name lookups. It holds
// file names, counts and outcomes only; never addresses or file contents.
type etcReport struct {
	FDs         []string `json:"fds"`
	Entries     []string `json:"etc_entries"` // every path under /etc
	Nsswitch    bool     `json:"nsswitch_fixed"`
	Certs       int      `json:"ca_certs"`
	CertPemSame bool     `json:"cert_pem_same"`
	WriteResolv string   `json:"write_resolv"`
	ReplaceEtc  string   `json:"replace_resolv"`
	DNS         string   `json:"dns"`
	TLS         string   `json:"tls"`
}

func probeEtc() etcReport {
	r := etcReport{FDs: probeFDs()}
	filepath.WalkDir("/etc", func(p string, d os.DirEntry, err error) error {
		if err == nil && p != "/etc" {
			r.Entries = append(r.Entries, p)
		}
		return nil
	})
	sort.Strings(r.Entries)
	if b, err := os.ReadFile("/etc/nsswitch.conf"); err == nil {
		r.Nsswitch = string(b) == fixedNsswitch
	}
	ca, _ := os.ReadFile("/etc/ssl/certs/ca-certificates.crt")
	r.Certs = bytes.Count(ca, []byte("-----BEGIN CERTIFICATE-----"))
	pem, _ := os.ReadFile("/etc/ssl/cert.pem")
	r.CertPemSame = len(ca) > 0 && bytes.Equal(ca, pem)
	r.WriteResolv = errName(func() error {
		f, err := os.OpenFile("/etc/resolv.conf", os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			return err
		}
		return f.Close()
	}())
	r.ReplaceEtc = errName(os.Rename("/etc/hosts", "/etc/resolv.conf"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if addrs, err := net.DefaultResolver.LookupHost(ctx, probeLookupName); err == nil && len(addrs) > 0 {
		r.DNS = "ok"
	} else {
		r.DNS = "fail"
	}
	d := &tls.Dialer{NetDialer: &net.Dialer{Timeout: 10 * time.Second}}
	if c, err := d.DialContext(ctx, "tcp", probeLookupName+":443"); err == nil {
		c.Close()
		r.TLS = "ok"
	} else {
		var ue x509.UnknownAuthorityError
		if errors.As(err, &ue) {
			r.TLS = "unknown_authority"
		} else {
			r.TLS = "fail"
		}
	}
	return r
}

// probeLookupName is a public name reserved for documentation (RFC 2606).
const probeLookupName = "example.com"

func errName(err error) string {
	var e syscall.Errno
	switch {
	case err == nil:
		return "ok"
	case errors.As(err, &e):
		return errnoName(e)
	default:
		return "error"
	}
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
	case syscall.EROFS:
		return "EROFS"
	case syscall.EACCES:
		return "EACCES"
	case syscall.EBUSY:
		return "EBUSY"
	case syscall.EXDEV:
		return "EXDEV"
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
	h, err := loadFixture()
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func loadFixture() (hostFixture, error) {
	l, err := NewLauncher()
	if err != nil {
		return hostFixture{}, err
	}
	exe, err := os.Executable()
	if err != nil {
		return hostFixture{}, err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return hostFixture{}, err
	}
	// The fixture uses the paths the launcher trusts (passwd home and
	// /run/user/<uid>), so the probe checks the same paths the launcher guards.
	return hostFixture{l: l, probe: exe, home: l.host.Home, runtime: l.host.RuntimeDir}, nil
}

// launcherMain starts one hold sandbox without --die-with-parent, so the
// sandbox outlives this process when the test kills it. The probe's
// "ready" line goes to stdout.
func launcherMain(tag string) int {
	h, err := loadFixture()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	_, err = h.l.run(context.Background(), Launch{Spec: h.spec("hold", tag), Limits: hostLimits(), Stdout: os.Stdout},
		runOptions{editArgs: without("--die-with-parent", 0)})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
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
		Mounts:         []Mount{{Source: h.probe, Dest: "/sb/probe", Access: ReadOnly}},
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
		{"no_fd_closer", func(t *testing.T) runOptions {
			leak(t)
			return runOptions{skipCloser: true}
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

// startOrphanable starts a launcher subprocess holding one sandbox and
// returns the subprocess, the sandbox tag and the sandbox's unit name.
func (h hostFixture) startOrphanable(t *testing.T) (*exec.Cmd, string, string) {
	t.Helper()
	tag := fmt.Sprintf("sborphan%d", time.Now().UnixNano())
	cmd := exec.Command(h.probe, "-test.run=^$")
	cmd.Env = append(os.Environ(), launcherModeEnv+"="+tag)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
		for _, p := range waitGone(tag, 0) {
			syscall.Kill(p, syscall.SIGKILL)
		}
	})
	ready := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(out).ReadString('\n')
		ready <- line
		io.Copy(io.Discard, out)
	}()
	select {
	case line := <-ready:
		if line != "ready\n" {
			t.Fatalf("orphanable probe not ready: %q", line)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("orphanable probe did not start")
	}
	pids := tagged(tag)
	if len(pids) == 0 {
		t.Fatal("orphanable sandbox has no tagged processes")
	}
	unit := strings.TrimSuffix(readCgroup(pids[0])["unit"], ".scope")
	if !unitNamePattern.MatchString(unit) {
		t.Fatalf("orphanable sandbox is not in a sandbox scope: %q", unit)
	}
	return cmd, tag, unit
}

func actionFor(rs []Recovered, unit string) string {
	for _, r := range rs {
		if r.Unit == unit {
			return r.Action
		}
	}
	return "absent"
}

func TestHostRecoverEndsOrphanedScopes(t *testing.T) {
	h := newHostFixture(t)

	// A sandbox this process owns. Recover must never touch it.
	mine := h.startHold(t, hostLimits(), runOptions{})
	mineUnit := strings.TrimSuffix(readCgroup(mine.pid)["unit"], ".scope")
	t.Cleanup(func() {
		syscall.Kill(mine.pid, syscall.SIGKILL)
		<-mine.done
		for _, p := range waitGone(mine.tag, 3*time.Second) {
			syscall.Kill(p, syscall.SIGKILL)
		}
	})

	launcher, tag, orphan := h.startOrphanable(t)

	// Owner alive: both scopes are left running.
	rs, err := h.l.Recover()
	if err != nil {
		t.Fatalf("recover with live owners: %v", err)
	}
	aliveOrphan, aliveMine := actionFor(rs, orphan), actionFor(rs, mineUnit)
	t.Logf("owner_alive_action=%s own_scope_action=%s owner_alive_survivors=%d", aliveOrphan, aliveMine, len(tagged(tag)))
	if aliveOrphan != RecoverLeftRunning || aliveMine != RecoverLeftRunning || len(tagged(tag)) == 0 {
		t.Fatalf("live owners: orphan=%s mine=%s", aliveOrphan, aliveMine)
	}

	// Kill the launcher. Without --die-with-parent the sandbox outlives it:
	// this is the state a launcher crash leaves behind.
	launcher.Process.Kill()
	launcher.Wait()
	time.Sleep(300 * time.Millisecond)
	before := len(tagged(tag))
	t.Logf("after_owner_death_survivors=%d orphan_load=%s", before, h.unitLoaded(t, orphan))
	if before == 0 {
		t.Fatal("precondition: sandbox did not outlive its launcher")
	}

	rs, err = h.l.Recover()
	if err != nil {
		t.Fatalf("recover after owner death: %v", err)
	}
	deadOrphan, deadMine := actionFor(rs, orphan), actionFor(rs, mineUnit)
	left := waitGone(tag, 3*time.Second)
	load := h.unitLoaded(t, orphan)
	t.Logf("owner_dead_action=%s own_scope_action=%s owner_dead_survivors=%d orphan_load_after=%s own_alive=%v",
		deadOrphan, deadMine, len(left), load, len(tagged(mine.tag)) > 0)
	if deadOrphan != RecoverKilled || len(left) != 0 || load == "loaded" {
		t.Errorf("orphan not recovered: action=%s survivors=%d load=%s", deadOrphan, len(left), load)
	}
	if deadMine != RecoverLeftRunning || len(tagged(mine.tag)) == 0 {
		t.Errorf("own scope touched: action=%s", deadMine)
	}

	// A second pass finds nothing left of the orphan.
	rs, err = h.l.Recover()
	if err != nil {
		t.Fatalf("second recover: %v", err)
	}
	t.Logf("second_pass_orphan_action=%s", actionFor(rs, orphan))
	if a := actionFor(rs, orphan); a != "absent" {
		t.Errorf("second pass saw the orphan again: %s", a)
	}
}

// The owner check is what keeps a live sandbox running: treat the owner
// as dead and the same scope is killed.
func TestHostRecoverNegativeIgnoreOwner(t *testing.T) {
	h := newHostFixture(t)
	hr := h.startHold(t, hostLimits(), runOptions{})
	unit := strings.TrimSuffix(readCgroup(hr.pid)["unit"], ".scope")
	r, err := h.l.recoverScope(unit+".scope", func(Owner) bool { return false })
	left := waitGone(hr.tag, 3*time.Second)
	t.Logf("neg_ignore_owner_action=%s survivors=%d", r.Action, len(left))
	for _, p := range left {
		syscall.Kill(p, syscall.SIGKILL)
	}
	syscall.Kill(hr.pid, syscall.SIGKILL)
	<-hr.done
	if err != nil || r.Action != RecoverKilled || len(left) != 0 {
		t.Fatalf("ignoring the owner should kill the live sandbox: action=%s survivors=%d err=%v", r.Action, len(left), err)
	}
}
