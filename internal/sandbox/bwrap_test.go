package sandbox

import (
	"reflect"
	"strings"
	"testing"
)

// Test paths are fictional; they never name a real host account.
const (
	testHome    = "/home/user"
	testRuntime = "/run/user/1000"
)

func baseSpec() Spec {
	return Spec{
		Command: []string{"/usr/bin/env"},
		Env:     map[string]string{"PATH": "/usr/bin", "HOME": "/work", "LANG": "C.UTF-8"},
		Mounts: []Mount{
			{Source: testHome + "/projects/demo", Dest: "/work"},
			{Source: "/opt/toolchain", Dest: "/opt/toolchain", ReadOnly: true},
		},
		WorkDir:        "/work",
		SeccompFD:      3,
		HostHome:       testHome,
		HostRuntimeDir: testRuntime,
	}
}

func TestArgsExactLayout(t *testing.T) {
	got, err := Args(baseSpec())
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"--unshare-all", "--unshare-user", "--disable-userns", "--assert-userns-disabled",
		"--die-with-parent", "--new-session", "--clearenv", "--cap-drop", "ALL",
		"--setenv", "HOME", "/work",
		"--setenv", "LANG", "C.UTF-8",
		"--setenv", "PATH", "/usr/bin",
		"--ro-bind", "/usr", "/usr",
		"--symlink", "usr/bin", "/bin",
		"--symlink", "usr/bin", "/sbin",
		"--symlink", "usr/lib", "/lib",
		"--symlink", "usr/lib64", "/lib64",
		"--proc", "/proc",
		"--dev", "/dev",
		"--ro-bind", "/dev/null", "/proc/sysrq-trigger",
		"--tmpfs", "/tmp",
		"--bind", testHome + "/projects/demo", "/work",
		"--ro-bind", "/opt/toolchain", "/opt/toolchain",
		"--seccomp", "3",
		"--chdir", "/work",
		"--", "/usr/bin/env",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("args differ\n got: %q\nwant: %q", got, want)
	}
}

func TestArgsNeverShareHostState(t *testing.T) {
	s := baseSpec()
	s.Command = []string{"/usr/bin/sh", "-c", "--share-net"}
	got, err := Args(s)
	if err != nil {
		t.Fatal(err)
	}
	sep := -1
	for i, a := range got {
		if a == "--" {
			sep = i
			break
		}
	}
	if sep < 0 {
		t.Fatal("no -- separator")
	}
	opts := got[:sep]
	for _, banned := range []string{"--share-net", "--bind-try", "--dev-bind", "--dev-bind-try", "--cap-add", "--unshare-user-try", "--userns", "--userns2", "--as-pid-1"} {
		for _, a := range opts {
			if a == banned {
				t.Errorf("bwrap options contain %s", banned)
			}
		}
	}
	// The sysrq mask must come after --proc, or the fresh /proc would hide it.
	proc, mask := -1, -1
	for i := 0; i+2 < len(opts); i++ {
		if opts[i] == "--proc" {
			proc = i
		}
		if opts[i] == "--ro-bind" && opts[i+1] == "/dev/null" && opts[i+2] == "/proc/sysrq-trigger" {
			mask = i
		}
	}
	if proc < 0 || mask < proc {
		t.Errorf("sysrq-trigger mask missing or before --proc (proc=%d mask=%d)", proc, mask)
	}
	// The command arguments, including one that looks like a flag, follow --.
	if !reflect.DeepEqual(got[sep+1:], s.Command) {
		t.Errorf("command after -- = %q", got[sep+1:])
	}
}

func TestArgsAllowsWorkDirUnderTmpAndNoMounts(t *testing.T) {
	s := baseSpec()
	s.Mounts = nil
	s.Env = nil
	s.WorkDir = "/tmp/scratch"
	s.SeccompFD = 7
	got, err := Args(s)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(got, " ")
	if !strings.Contains(joined, "--seccomp 7 --chdir /tmp/scratch -- /usr/bin/env") {
		t.Errorf("unexpected tail: %s", joined)
	}
	if strings.Contains(joined, "--setenv") || strings.Contains(joined, "--bind ") {
		t.Errorf("unexpected env or mount: %s", joined)
	}
}

func TestArgsRefusals(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Spec)
	}{
		{"no command", func(s *Spec) { s.Command = nil }},
		{"relative command", func(s *Spec) { s.Command = []string{"env"} }},
		{"unclean command", func(s *Spec) { s.Command = []string{"/usr/bin/../bin/env"} }},
		{"NUL in argument", func(s *Spec) { s.Command = []string{"/usr/bin/env", "a\x00b"} }},
		{"empty workdir", func(s *Spec) { s.WorkDir = "" }},
		{"relative workdir", func(s *Spec) { s.WorkDir = "work" }},
		{"workdir outside mounts", func(s *Spec) { s.WorkDir = "/srv" }},
		{"workdir prefix but not inside", func(s *Spec) { s.WorkDir = "/workshop" }},
		{"seccomp fd 0", func(s *Spec) { s.SeccompFD = 0 }},
		{"seccomp fd 2", func(s *Spec) { s.SeccompFD = 2 }},
		{"seccomp fd negative", func(s *Spec) { s.SeccompFD = -1 }},
		{"home missing", func(s *Spec) { s.HostHome = "" }},
		{"home is root", func(s *Spec) { s.HostHome = "/" }},
		{"home relative", func(s *Spec) { s.HostHome = "home/user" }},
		{"runtime missing", func(s *Spec) { s.HostRuntimeDir = "" }},
		{"runtime is root", func(s *Spec) { s.HostRuntimeDir = "/" }},
		{"bad env name", func(s *Spec) { s.Env["A-B"] = "x" }},
		{"empty env name", func(s *Spec) { s.Env[""] = "x" }},
		{"env NUL value", func(s *Spec) { s.Env["X"] = "a\x00" }},
		{"LD_PRELOAD", func(s *Spec) { s.Env["LD_PRELOAD"] = "/x.so" }},
		{"LD_LIBRARY_PATH", func(s *Spec) { s.Env["LD_LIBRARY_PATH"] = "/x" }},
		{"SSH_AUTH_SOCK", func(s *Spec) { s.Env["SSH_AUTH_SOCK"] = "/x" }},
		{"DBUS session", func(s *Spec) { s.Env["DBUS_SESSION_BUS_ADDRESS"] = "unix:path=/x" }},
		{"WAYLAND_DISPLAY", func(s *Spec) { s.Env["WAYLAND_DISPLAY"] = "wayland-0" }},
		{"XDG_RUNTIME_DIR", func(s *Spec) { s.Env["XDG_RUNTIME_DIR"] = testRuntime }},
		{"LISTEN_FDS", func(s *Spec) { s.Env["LISTEN_FDS"] = "1" }},
		{"mount home", func(s *Spec) { s.Mounts[0].Source = testHome }},
		{"mount home parent", func(s *Spec) { s.Mounts[0].Source = "/home" }},
		{"mount host root", func(s *Spec) { s.Mounts[0].Source = "/" }},
		{"mount ssh dir", func(s *Spec) { s.Mounts[0].Source = testHome + "/.ssh" }},
		{"mount inside hidden entry", func(s *Spec) { s.Mounts[0].Source = testHome + "/.config/app" }},
		{"mount runtime dir", func(s *Spec) { s.Mounts[0].Source = testRuntime }},
		{"mount inside run", func(s *Spec) { s.Mounts[0].Source = "/run/dbus" }},
		{"mount var run", func(s *Spec) { s.Mounts[0].Source = "/var/run" }},
		{"mount proc", func(s *Spec) { s.Mounts[0].Source = "/proc/1" }},
		{"mount sys", func(s *Spec) { s.Mounts[0].Source = "/sys" }},
		{"mount dev", func(s *Spec) { s.Mounts[0].Source = "/dev/dri" }},
		{"mount boot", func(s *Spec) { s.Mounts[0].Source = "/boot" }},
		{"unclean source", func(s *Spec) { s.Mounts[0].Source = testHome + "/projects/../.ssh" }},
		{"relative source", func(s *Spec) { s.Mounts[0].Source = "projects/demo" }},
		{"source NUL", func(s *Spec) { s.Mounts[0].Source = "/opt/a\x00" }},
		{"dest root", func(s *Spec) { s.Mounts[0].Dest = "/" }},
		{"dest tmp", func(s *Spec) { s.Mounts[0].Dest = "/tmp" }},
		{"dest usr", func(s *Spec) { s.Mounts[0].Dest = "/usr" }},
		{"dest inside usr", func(s *Spec) { s.Mounts[0].Dest = "/usr/local" }},
		{"dest proc sysrq", func(s *Spec) { s.Mounts[0].Dest = "/proc/sysrq-trigger" }},
		{"dest dev", func(s *Spec) { s.Mounts[0].Dest = "/dev/shm" }},
		{"dest lib64", func(s *Spec) { s.Mounts[0].Dest = "/lib64" }},
		{"dest relative", func(s *Spec) { s.Mounts[0].Dest = "work" }},
		{"duplicate dest", func(s *Spec) { s.Mounts[1].Dest = "/work" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := baseSpec()
			c.mutate(&s)
			if got, err := Args(s); err == nil {
				t.Fatalf("accepted: %q", got)
			}
		})
	}
}

func TestArgsAllowsOrdinaryHomeSubdirectories(t *testing.T) {
	for _, src := range []string{
		testHome + "/projects/demo",
		testHome + "/work.ssh", // only a leading dot marks a hidden entry
		testHome + "/projects/.cache-not-top-level",
		"/home/user2/shared", // a sibling of home is not inside it
		"/srv/data",
	} {
		s := baseSpec()
		s.Mounts[0].Source = src
		if _, err := Args(s); err != nil {
			t.Errorf("%s refused: %v", src, err)
		}
	}
}

func TestArgsDoesNotChangeSpec(t *testing.T) {
	s := baseSpec()
	before := baseSpec()
	if _, err := Args(s); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, before) {
		t.Error("Args changed its input")
	}
}
