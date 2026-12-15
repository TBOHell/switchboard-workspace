package sandbox

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// flatpakSystemApps is where a system-wide Flatpak install keeps its
// applications. A per-user install (under the home) is not supported.
const flatpakSystemApps = "/var/lib/flatpak/app"

// FlatpakAppFiles returns the files folder of the commit that the system
// Flatpak install currently marks active for one application. The result
// names the commit, so a later update does not change what a launch that
// already resolved it mounts. It reads the "active" link only; it never
// runs flatpak. Mount the result read-only (ADR-0029).
func FlatpakAppFiles(appID, arch, branch string) (string, error) {
	for _, part := range []string{appID, arch, branch} {
		if part == "" || part == "." || part == ".." || filepath.Base(part) != part {
			return "", fmt.Errorf("flatpak application name part %q is not a single folder name", part)
		}
	}
	dir := filepath.Join(flatpakSystemApps, appID, arch, branch)
	commit, err := os.Readlink(filepath.Join(dir, "active"))
	if err != nil {
		return "", fmt.Errorf("flatpak application is not installed system-wide: %w", err)
	}
	p := filepath.Join(dir, commit, "files")
	if !isFlatpakAppFiles(p) {
		return "", errors.New("flatpak active link does not name a commit folder")
	}
	return p, nil
}

// checkAppFiles refuses a pinned Flatpak files folder unless it is a
// directory owned by root that neither group nor others may write, as a
// system install leaves it. Anyone who could change it could change the
// code an agent runs.
func checkAppFiles(f *os.File) error {
	var st syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
		return err
	}
	switch {
	case st.Mode&syscall.S_IFMT != syscall.S_IFDIR:
		return errors.New("flatpak application files source is not a directory")
	case st.Uid != 0:
		return errors.New("flatpak application files source is not owned by root")
	case st.Mode&0o022 != 0:
		return errors.New("flatpak application files source is writable by group or others")
	}
	return nil
}
