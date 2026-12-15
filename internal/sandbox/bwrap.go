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

// Overlay is a copy-on-write view of a host folder (ADR-0028). The sandbox
// sees Lower at Dest and may change it, but every change lands in the
// changes folder and Lower itself is never written. The changes folder is
// the difference to review.
//
// With Upper and Work empty the changes are kept in memory
// (--tmp-overlay): they count against the session's memory limit and are
// gone when the sandbox exits. With both set the changes are kept on disk
// in Upper; Work is the kernel's own scratch folder for that overlay and
// must be on the same filesystem as Upper.
type Overlay struct {
	Lower string // absolute host path of the original, used read-only
	Upper string // absolute host path of the changes folder; empty for memory
	Work  string // absolute host path of the overlay work folder; empty iff Upper is
	Dest  string // absolute path inside the sandbox

	// lowerFD, upperFD and workFD, when above zero, are the descriptors
	// the launcher passes for each layer. bwrap is then given
	// /proc/self/fd/N paths, so the layers are the objects the launcher
	// checked, not whatever the paths name at mount time. Only the
	// launcher sets them.
	lowerFD, upperFD, workFD int
}

// onDisk reports whether the overlay keeps its changes in a host folder.
func (o Overlay) onDisk() bool { return o.Upper != "" }

// layerPath is what bwrap is told for one overlay layer: the descriptor
// path when the launcher pinned it, else the host path.
func layerPath(path string, fd int) string {
	if fd > 0 {
		return "/proc/self/fd/" + strconv.Itoa(fd)
	}
	return path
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
	// Overlays are copy-on-write views of host folders; see Overlay.
	Overlays []Overlay
	WorkDir  string // absolute path inside the sandbox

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
	for _, o := range spec.Overlays {
		// bwrap does not close a descriptor named by a /proc/self/fd path,
		// so a pinned layer would reach the command as an open descriptor
		// of the original, and openat through it writes the original. Each
		// pinned layer is therefore also bound at Dest first: bwrap closes
		// --ro-bind-fd descriptors once the mounts are done, before the
		// command starts, and the overlay mounted next covers the binds.
		for _, fd := range []int{o.lowerFD, o.upperFD, o.workFD} {
			if fd > 0 {
				args = append(args, "--ro-bind-fd", strconv.Itoa(fd), o.Dest)
			}
		}
		args = append(args, "--overlay-src", layerPath(o.Lower, o.lowerFD))
		if o.onDisk() {
			args = append(args, "--overlay", layerPath(o.Upper, o.upperFD), layerPath(o.Work, o.workFD), o.Dest)
		} else {
			args = append(args, "--tmp-overlay", o.Dest)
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
	useFD := func(what string, fd int) error {
		if fd == 0 {
			return nil
		}
		if fd <= spec.SeccompFD || fds[fd] {
			return fmt.Errorf("%s descriptor %d collides with another descriptor", what, fd)
		}
		fds[fd] = true
		return nil
	}
	for i, m := range spec.Mounts {
		what := fmt.Sprintf("mount %d", i)
		if m.Access != ReadOnly && m.Access != ReadWrite {
			return fmt.Errorf("mount %d has no access mode", i)
		}
		if err := useFD(what, m.fd); err != nil {
			return err
		}
		if err := cleanAbs(what+" source", m.Source); err != nil {
			return err
		}
		if err := checkDest(what, m.Dest, dests); err != nil {
			return err
		}
		if err := checkSource(what, m.Source, m.Access, spec); err != nil {
			return err
		}
	}
	if err := validateOverlays(spec, dests, useFD); err != nil {
		return err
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
	if !within(spec.WorkDir, "/tmp") && !mountedAt(spec, spec.WorkDir) {
		return fmt.Errorf("work directory %s is not inside a mount or /tmp", spec.WorkDir)
	}
	return nil
}

// checkDest applies the destination rules shared by mounts and overlays
// and records dest in dests.
func checkDest(what, dest string, dests map[string]bool) error {
	if err := cleanAbs(what+" destination", dest); err != nil {
		return err
	}
	if dest == "/" || dest == "/tmp" {
		return fmt.Errorf("%s replaces %s", what, dest)
	}
	for _, r := range reservedDests {
		if within(dest, r) {
			return fmt.Errorf("%s destination %s is inside reserved %s", what, dest, r)
		}
	}
	if dests[dest] {
		return fmt.Errorf("mount destination %s used twice", dest)
	}
	dests[dest] = true
	return nil
}

// checkSource applies the host-path rules shared by mount sources and
// overlay layers. src must already be clean and absolute.
func checkSource(what, src string, access Access, spec Spec) error {
	if src == "/" {
		return fmt.Errorf("%s source is the host root", what)
	}
	inHome := within(src, spec.HostHome)
	appFiles := isFlatpakAppFiles(src)
	if appFiles && access != ReadOnly {
		return fmt.Errorf("%s source is a Flatpak application's files folder, which may only be mounted read-only", what)
	}
	for _, d := range deniedHostSources {
		if appFiles && d == "/var" {
			continue
		}
		if !inHome && within(src, d) {
			return fmt.Errorf("%s source %s is inside %s", what, src, d)
		}
		if within(d, src) {
			return fmt.Errorf("%s source %s contains %s", what, src, d)
		}
	}
	// A mount of home, the runtime directory, or any directory that
	// contains them would expose credentials and session sockets.
	if within(spec.HostHome, src) {
		return fmt.Errorf("%s source contains the home directory", what)
	}
	// Hidden top-level entries of home hold keys, tokens and app
	// configuration (.ssh, .gnupg, .config, .local and the like).
	if inHome && src != spec.HostHome {
		first, _, _ := strings.Cut(strings.TrimPrefix(src, spec.HostHome+"/"), "/")
		if strings.HasPrefix(first, ".") {
			return fmt.Errorf("%s source is inside a hidden home entry", what)
		}
	}
	if within(src, spec.HostRuntimeDir) || within(spec.HostRuntimeDir, src) {
		return fmt.Errorf("%s source overlaps the runtime directory", what)
	}
	return nil
}

// validateOverlays checks every overlay. Beyond the shared source and
// destination rules:
//   - the original (Lower) is a read-only source and may not be a Flatpak
//     application's files folder (those are mounted plainly);
//   - Upper and Work are set together, are writable sources, and neither
//     overlaps the other;
//   - no changes or work folder overlaps any original, any mount source or
//     any other overlay's changes or work folder, so the sandbox cannot
//     reach the bookkeeping of an overlay, or an original, by another
//     path;
//   - no read-write mount overlaps an original, so an original cannot be
//     changed underneath its overlay from inside the sandbox;
//   - an overlay destination does not nest with any other destination.
func validateOverlays(spec Spec, dests map[string]bool, useFD func(string, int) error) error {
	var writable []string // every Upper and Work so far
	for i, o := range spec.Overlays {
		what := fmt.Sprintf("overlay %d", i)
		for _, fd := range []int{o.lowerFD, o.upperFD, o.workFD} {
			if err := useFD(what, fd); err != nil {
				return err
			}
		}
		if err := cleanAbs(what+" original", o.Lower); err != nil {
			return err
		}
		if err := checkSource(what+" original", o.Lower, ReadOnly, spec); err != nil {
			return err
		}
		if isFlatpakAppFiles(o.Lower) {
			return fmt.Errorf("%s original is a Flatpak application's files folder; mount it read-only instead", what)
		}
		if (o.Upper == "") != (o.Work == "") {
			return fmt.Errorf("%s needs both a changes folder and a work folder, or neither", what)
		}
		if o.onDisk() {
			if o.lowerFD > 0 && (o.upperFD == 0 || o.workFD == 0) {
				return fmt.Errorf("%s layers are only partly pinned", what)
			}
			if err := cleanAbs(what+" changes folder", o.Upper); err != nil {
				return err
			}
			if err := cleanAbs(what+" work folder", o.Work); err != nil {
				return err
			}
			if err := checkSource(what+" changes folder", o.Upper, ReadWrite, spec); err != nil {
				return err
			}
			if err := checkSource(what+" work folder", o.Work, ReadWrite, spec); err != nil {
				return err
			}
			if overlaps(o.Upper, o.Work) {
				return fmt.Errorf("%s changes folder and work folder overlap", what)
			}
			for _, w := range writable {
				if overlaps(o.Upper, w) || overlaps(o.Work, w) {
					return fmt.Errorf("%s changes or work folder overlaps another overlay's", what)
				}
			}
			writable = append(writable, o.Upper, o.Work)
		} else if o.upperFD != 0 || o.workFD != 0 {
			return fmt.Errorf("%s keeps its changes in memory but has layer descriptors", what)
		}
		if err := checkDest(what, o.Dest, dests); err != nil {
			return err
		}
	}
	for i, o := range spec.Overlays {
		what := fmt.Sprintf("overlay %d", i)
		for _, w := range writable {
			if overlaps(o.Lower, w) {
				return fmt.Errorf("%s original overlaps an overlay changes or work folder", what)
			}
		}
		for j, m := range spec.Mounts {
			if m.Access == ReadWrite && overlaps(m.Source, o.Lower) {
				return fmt.Errorf("mount %d is read-write and overlaps %s original", j, what)
			}
			for _, w := range writable {
				if overlaps(m.Source, w) {
					return fmt.Errorf("mount %d source overlaps an overlay changes or work folder", j)
				}
			}
			if overlaps(m.Dest, o.Dest) {
				return fmt.Errorf("mount %d destination and %s destination nest", j, what)
			}
		}
		for j := i + 1; j < len(spec.Overlays); j++ {
			if overlaps(o.Dest, spec.Overlays[j].Dest) {
				return fmt.Errorf("%s and overlay %d destinations nest", what, j)
			}
		}
	}
	return nil
}

// overlaps reports whether either clean path is within the other.
func overlaps(a, b string) bool { return within(a, b) || within(b, a) }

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

// mountedAt reports whether p is inside a mount or overlay destination.
func mountedAt(spec Spec, p string) bool {
	for _, m := range spec.Mounts {
		if within(p, m.Dest) {
			return true
		}
	}
	for _, o := range spec.Overlays {
		if within(p, o.Dest) {
			return true
		}
	}
	return false
}
