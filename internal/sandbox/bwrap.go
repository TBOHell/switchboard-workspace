package sandbox

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Access is how a mount may be used inside the sandbox. The zero value is
// AccessUnset, which Args refuses: every mount must say whether it is
// writable, so a forgotten field can never mean read-write.
type Access int

const (
	AccessUnset Access = iota
	ReadOnly
	ReadWrite
)

// Mount is one explicit bind mount into the sandbox.
type Mount struct {
	Source string // absolute host path
	Dest   string // absolute path inside the sandbox
	Access Access

	// fd, when above zero, is the descriptor number the launcher passes
	// to bwrap for this mount. bwrap then mounts the object that
	// descriptor holds (--bind-fd), not whatever Source names at mount
	// time. Only the launcher sets it.
	fd int
}

// dataFile is one launcher-owned file placed read-only in the sandbox from
// a sealed in-memory copy (--ro-bind-data). Only the launcher creates them,
// and only from the fixed research list (see etc.go).
type dataFile struct {
	fd   int
	dest string
}

// Spec is everything the caller chooses about one sandboxed command. Nothing
// is inherited: the environment is exactly Env, the filesystem is the fixed
// read-only system view plus Mounts, and there is no network but loopback
// unless Network is set.
type Spec struct {
	Command []string          // Command[0] must be an absolute path inside the sandbox
	Env     map[string]string // the complete environment
	Mounts  []Mount
	WorkDir string // absolute path inside the sandbox

	// Network shares the host network namespace (--share-net). It is off
	// by default. Nothing mediates the shared network: no Gateway and no
	// allowlist. Launcher.Run adds, for a Network launch only, read-only
	// copies of the fixed /etc list (DNS settings and the CA bundle) taken
	// at launch; nothing else from the host /etc is present.
	Network bool

	// etcFiles are the launcher's copies of the fixed /etc list. Callers
	// cannot set them; Args refuses them without Network.
	etcFiles []dataFile

	// SeccompFD is the descriptor number bwrap reads the filter from. The
	// launcher must pass exactly this descriptor and close every other
	// inherited one except stdin, stdout and stderr.
	SeccompFD int

	// Host paths that must never be mounted, nor any path that contains
	// them: the user's home directory and the user runtime directory (where
	// the session bus, Wayland, PipeWire and agent sockets live).
	HostHome       string
	HostRuntimeDir string
}

// fixedArgs are the ADR-0028 namespace, privilege and session flags. They are
// not configurable. --share-net is emitted only for Spec.Network, directly
// after --unshare-all (bwrap applies the flags in order).
var fixedArgs = []string{
	"--unshare-all",
	"--unshare-user",
	"--disable-userns",
	"--assert-userns-disabled",
	"--die-with-parent",
	"--new-session",
	"--clearenv",
	"--cap-drop", "ALL",
}

// systemArgs give a read-only /usr with the usual merged-/usr symlinks, a
// fresh /proc and /dev, a private /tmp, and mask /proc/sysrq-trigger.
var systemArgs = []string{
	"--ro-bind", "/usr", "/usr",
	"--symlink", "usr/bin", "/bin",
	"--symlink", "usr/bin", "/sbin",
	"--symlink", "usr/lib", "/lib",
	"--symlink", "usr/lib64", "/lib64",
	"--proc", "/proc",
	"--dev", "/dev",
	"--ro-bind", "/dev/null", "/proc/sysrq-trigger",
	"--tmpfs", "/tmp",
}

// reservedDests may not be mount destinations, nor may anything below them,
// because a mount there would replace part of the fixed system view. /etc
// belongs to the launcher: it holds only the fixed research list.
var reservedDests = []string{"/usr", "/bin", "/sbin", "/lib", "/lib64", "/proc", "/dev", "/etc"}

// etcDests are the only places a launcher data file may go.
var etcDests = map[string]bool{
	"/etc/resolv.conf":                   true,
	"/etc/hosts":                         true,
	"/etc/nsswitch.conf":                 true,
	"/etc/ssl/certs/ca-certificates.crt": true,
	"/etc/ssl/cert.pem":                  true,
}

// deniedHostSources may not be mount sources, nor anything below them, nor
// any folder that contains them. /etc holds host configuration and
// secrets, /var holds service state and /var/run, /root is root's home,
// and the /tmp socket folders reach the X11 and ICE session servers.
//
// One exception: a source inside the host home is judged only by the home
// rules, because some systems keep home under /var (for example
// /var/home on image-based distributions).
var deniedHostSources = []string{
	"/proc", "/sys", "/dev", "/run", "/var", "/boot", "/etc", "/root",
	"/tmp/.X11-unix", "/tmp/.ICE-unix",
}

// flatpakAppFiles is the one source allowed under /var (ADR-0029): the
// files folder of one commit of a system-installed Flatpak application,
// named by its commit, never by the "active" link. It may only be mounted
// read-only. Nothing above or below it, and no runtime, repo or user data
// folder, matches.
var flatpakAppFiles = regexp.MustCompile(`^/var/lib/flatpak/app/` +
	`[A-Za-z_][A-Za-z0-9_-]*(\.[A-Za-z_][A-Za-z0-9_-]*){2,}/` + // application ID
	`[a-z0-9_]+/` + // architecture
	`[A-Za-z0-9_][A-Za-z0-9_.-]*/` + // branch
	`[0-9a-f]{64}/files$`) // commit

// isFlatpakAppFiles reports whether p has the shape of a Flatpak
// application's files folder.
func isFlatpakAppFiles(p string) bool {
	return flatpakAppFiles.MatchString(p) && filepath.Clean(p) == p
}

// deniedEnv names reach host services or change how programs load code.
var deniedEnv = map[string]bool{
	"SSH_AUTH_SOCK":            true,
	"GPG_AGENT_INFO":           true,
	"DBUS_SESSION_BUS_ADDRESS": true,
	"DBUS_SYSTEM_BUS_ADDRESS":  true,
	"WAYLAND_DISPLAY":          true,
	"DISPLAY":                  true,
	"XAUTHORITY":               true,
	"XDG_RUNTIME_DIR":          true,
	"PULSE_SERVER":             true,
	"PIPEWIRE_REMOTE":          true,
	"SYSTEMD_EXEC_PID":         true,
	"NOTIFY_SOCKET":            true,
	"LISTEN_FDS":               true,
	"LISTEN_PID":               true,
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Args returns the bwrap argument list (without the bwrap path itself) for
// spec, or an error if any part of spec is unsafe or malformed. Validation
// refuses; it never drops or rewrites a requested item.
//
// The path checks are lexical. bwrap follows symlinks in mount sources, so
// a path checked here could name something else by mount time. Launcher.Run
// therefore opens every mount source, checks the path the open descriptor
// really has, and has bwrap mount the descriptor (--bind-fd), so what is
// checked is what is mounted.
func Args(spec Spec) ([]string, error) {
	if err := validate(spec); err != nil {
		return nil, err
	}
	args := append([]string{}, fixedArgs[0])
	if spec.Network {
		args = append(args, "--share-net")
	}
	args = append(args, fixedArgs[1:]...)
	names := make([]string, 0, len(spec.Env))
	for k := range spec.Env {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		args = append(args, "--setenv", k, spec.Env[k])
	}
	args = append(args, systemArgs...)
	for _, d := range spec.etcFiles {
		args = append(args, "--ro-bind-data", strconv.Itoa(d.fd), d.dest)
	}
	for _, m := range spec.Mounts {
		flag := "--bind"
		if m.Access == ReadOnly {
			flag = "--ro-bind"
		}
		if m.fd > 0 {
			args = append(args, flag+"-fd", strconv.Itoa(m.fd), m.Dest)
		} else {
			args = append(args, flag, m.Source, m.Dest)
		}
	}
	args = append(args,
		"--seccomp", strconv.Itoa(spec.SeccompFD),
		"--chdir", spec.WorkDir,
		"--")
	return append(args, spec.Command...), nil
}

func validate(spec Spec) error {
	if len(spec.Command) == 0 {
		return errors.New("no command")
	}
	for _, a := range spec.Command {
		if strings.ContainsRune(a, 0) {
			return errors.New("command argument contains NUL")
		}
	}
	if err := cleanAbs("command path", spec.Command[0]); err != nil {
		return err
	}
	if err := cleanAbs("work directory", spec.WorkDir); err != nil {
		return err
	}
	if spec.SeccompFD < 3 {
		return fmt.Errorf("seccomp descriptor %d would collide with standard streams", spec.SeccompFD)
	}
	if err := cleanAbs("host home", spec.HostHome); err != nil {
		return err
	}
	if spec.HostHome == "/" {
		return errors.New("host home is /")
	}
	if err := cleanAbs("host runtime directory", spec.HostRuntimeDir); err != nil {
		return err
	}
	if spec.HostRuntimeDir == "/" {
		return errors.New("host runtime directory is /")
	}
	for k, v := range spec.Env {
		if !envName.MatchString(k) {
			return fmt.Errorf("environment name %q is not valid", k)
		}
		if deniedEnv[k] || strings.HasPrefix(k, "LD_") {
			return fmt.Errorf("environment variable %s is not allowed in the sandbox", k)
		}
		if strings.ContainsRune(v, 0) {
			return fmt.Errorf("environment variable %s contains NUL", k)
		}
	}
	dests := map[string]bool{}
	fds := map[int]bool{}
	for i, m := range spec.Mounts {
		if m.Access != ReadOnly && m.Access != ReadWrite {
			return fmt.Errorf("mount %d has no access mode", i)
		}
		if m.fd != 0 {
			if m.fd <= spec.SeccompFD || fds[m.fd] {
				return fmt.Errorf("mount %d descriptor %d collides with another descriptor", i, m.fd)
			}
			fds[m.fd] = true
		}
		if err := cleanAbs(fmt.Sprintf("mount %d source", i), m.Source); err != nil {
			return err
		}
		if err := cleanAbs(fmt.Sprintf("mount %d destination", i), m.Dest); err != nil {
			return err
		}
		if m.Dest == "/" || m.Dest == "/tmp" {
			return fmt.Errorf("mount %d replaces %s", i, m.Dest)
		}
		for _, r := range reservedDests {
			if within(m.Dest, r) {
				return fmt.Errorf("mount %d destination %s is inside reserved %s", i, m.Dest, r)
			}
		}
		if dests[m.Dest] {
			return fmt.Errorf("mount destination %s used twice", m.Dest)
		}
		dests[m.Dest] = true
		if m.Source == "/" {
			return fmt.Errorf("mount %d source is the host root", i)
		}
		inHome := within(m.Source, spec.HostHome)
		appFiles := isFlatpakAppFiles(m.Source)
		if appFiles && m.Access != ReadOnly {
			return fmt.Errorf("mount %d source is a Flatpak application's files folder, which may only be mounted read-only", i)
		}
		for _, d := range deniedHostSources {
			if appFiles && d == "/var" {
				continue
			}
			if !inHome && within(m.Source, d) {
				return fmt.Errorf("mount %d source %s is inside %s", i, m.Source, d)
			}
			if within(d, m.Source) {
				return fmt.Errorf("mount %d source %s contains %s", i, m.Source, d)
			}
		}
		// A mount of home, the runtime directory, or any directory that
		// contains them would expose credentials and session sockets.
		if within(spec.HostHome, m.Source) {
			return fmt.Errorf("mount %d source contains the home directory", i)
		}
		// Hidden top-level entries of home hold keys, tokens and app
		// configuration (.ssh, .gnupg, .config, .local and the like).
		if inHome && m.Source != spec.HostHome {
			first, _, _ := strings.Cut(strings.TrimPrefix(m.Source, spec.HostHome+"/"), "/")
			if strings.HasPrefix(first, ".") {
				return fmt.Errorf("mount %d source is inside a hidden home entry", i)
			}
		}
		if within(m.Source, spec.HostRuntimeDir) || within(spec.HostRuntimeDir, m.Source) {
			return fmt.Errorf("mount %d source overlaps the runtime directory", i)
		}
	}
	if len(spec.etcFiles) > 0 && !spec.Network {
		return errors.New("/etc data files are only for a network launch")
	}
	etcSeen := map[string]bool{}
	for i, d := range spec.etcFiles {
		if d.fd <= spec.SeccompFD || fds[d.fd] {
			return fmt.Errorf("data file %d descriptor %d collides with another descriptor", i, d.fd)
		}
		fds[d.fd] = true
		if !etcDests[d.dest] {
			return fmt.Errorf("data file %d destination %q is not on the fixed /etc list", i, d.dest)
		}
		if etcSeen[d.dest] {
			return fmt.Errorf("data file destination %s used twice", d.dest)
		}
		etcSeen[d.dest] = true
	}
	if !within(spec.WorkDir, "/tmp") && !mountedAt(spec.Mounts, spec.WorkDir) {
		return fmt.Errorf("work directory %s is not inside a mount or /tmp", spec.WorkDir)
	}
	return nil
}

// cleanAbs requires an absolute, already-clean path without NUL.
func cleanAbs(what, p string) error {
	if p == "" {
		return fmt.Errorf("%s is empty", what)
	}
	if strings.ContainsRune(p, 0) {
		return fmt.Errorf("%s contains NUL", what)
	}
	if !filepath.IsAbs(p) || filepath.Clean(p) != p {
		return fmt.Errorf("%s %q is not a clean absolute path", what, p)
	}
	return nil
}

// within reports whether p equals dir or is below it. Both must be clean.
func within(p, dir string) bool {
	if dir == "/" {
		return true
	}
	return p == dir || strings.HasPrefix(p, dir+"/")
}

func mountedAt(mounts []Mount, p string) bool {
	for _, m := range mounts {
		if within(p, m.Dest) {
			return true
		}
	}
	return false
}
