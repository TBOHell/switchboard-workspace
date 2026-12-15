//go:build linux && amd64

package sandbox

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"
)

// The descriptor closer stops descriptors the launcher process holds from
// reaching the sandbox chain, without changing anything in the launcher.
//
// The launcher does not start the chain directly. It starts its own
// executable (/proc/self/exe) with argv[0] set to fdCloserName. The init
// function below sees that name before any other code of this package runs,
// closes every descriptor from 3+keep upwards in that child only, and then
// execs the real chain. Descriptors 0-2 and the keep descriptors handed over
// through exec.Cmd.ExtraFiles (the seccomp filter and the pinned mounts) stay.
//
// Before, the launcher marked every descriptor in its own process
// close-on-exec, which changed state for the whole process. The closer is
// child-specific and stronger: a descriptor opened in the parent after the
// listing, or by another goroutine during the launch, is still closed,
// because the closing happens after fork in the child.
//
// Limits: package init order means init functions of packages this binary
// links that do not depend on this package may run in the child before the
// closer. That is the binary's own code. Nothing outside the binary runs
// before the descriptors are closed.
const fdCloserName = "switchboard-fd-closer"

// maxKeep bounds the keep count read from argv.
const maxKeep = 1024

// sysCloseRange is the close_range(2) system call number on x86_64 (Linux 5.9).
const sysCloseRange = 436

func init() {
	if len(os.Args) >= 3 && os.Args[0] == fdCloserName {
		runFDCloser(os.Args[1:])
	}
}

// closerArgs wraps a chain so it starts through the closer. keep is the
// number of ExtraFiles the chain is handed.
func closerArgs(argv []string, keep int) (path string, args []string) {
	args = append([]string{fdCloserName, strconv.Itoa(keep)}, argv...)
	return "/proc/self/exe", args
}

// runFDCloser never returns: it execs args[1:] or exits 127.
func runFDCloser(args []string) {
	keep, err := strconv.Atoi(args[0])
	if err != nil || keep < 0 || keep > maxKeep {
		closerFail(fmt.Errorf("bad keep count %q", args[0]))
	}
	if err := closeFrom(3 + keep); err != nil {
		closerFail(err)
	}
	argv := args[1:]
	closerFail(syscall.Exec(argv[0], argv, os.Environ()))
}

func closerFail(err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", fdCloserName, err)
	os.Exit(127)
}

// closeFrom closes every descriptor from low upwards in this process. It is
// only called in the closer child.
func closeFrom(low int) error {
	_, _, errno := syscall.Syscall(sysCloseRange, uintptr(low), ^uintptr(0), 0)
	if errno == 0 {
		return nil
	}
	if errno != syscall.ENOSYS {
		return fmt.Errorf("close_range: %w", errno)
	}
	fds, err := openDescriptors()
	if err != nil {
		return err
	}
	for _, fd := range fds {
		if fd < low {
			continue
		}
		if err := syscall.Close(fd); err != nil && !errors.Is(err, syscall.EBADF) {
			return fmt.Errorf("close(%d): %w", fd, err)
		}
	}
	return nil
}
