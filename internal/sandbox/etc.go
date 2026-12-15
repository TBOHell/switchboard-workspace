//go:build linux && amd64

package sandbox

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// The research profile's fixed /etc list (owner decision, 2026-12-15).
//
// A Network launch gets read-only copies of the host DNS settings and CA
// bundle, nothing else from /etc. The launcher reads each file once at
// launch into a sealed memfd and bwrap places the copy (--ro-bind-data),
// so the sandbox never holds a host inode and later host changes, such as
// a new resolv.conf after a network switch, are not seen by a running
// session. Callers cannot add to or change the list.

// etcFileMax caps each copied file. CA bundles are a few hundred KiB.
const etcFileMax = 4 << 20

// fixedNsswitch replaces the host nsswitch.conf, which may name NSS modules
// (mdns, resolve, mymachines) that reach host services over sockets the
// sandbox does not have. Plain files then DNS is all a sandbox needs.
const fixedNsswitch = "hosts: files dns\n"

// etcSource is one entry of the fixed list.
type etcSource struct {
	dests      []string // where the copy goes in the sandbox
	candidates []string // host paths, first existing one wins
	allowed    []string // the resolved host path must be inside one of these
	required   bool     // a missing file refuses the launch
}

var etcSources = []etcSource{
	{
		dests:      []string{"/etc/resolv.conf"},
		candidates: []string{"/etc/resolv.conf"},
		allowed:    []string{"/etc", "/run/systemd/resolve/stub-resolv.conf", "/run/systemd/resolve/resolv.conf"},
		required:   true,
	},
	{
		dests:      []string{"/etc/hosts"},
		candidates: []string{"/etc/hosts"},
		allowed:    []string{"/etc"},
	},
	{
		dests:      []string{"/etc/ssl/certs/ca-certificates.crt", "/etc/ssl/cert.pem"},
		candidates: []string{"/etc/ssl/certs/ca-certificates.crt", "/etc/pki/tls/certs/ca-bundle.crt", "/etc/ssl/cert.pem"},
		allowed:    []string{"/etc", "/usr/share/ca-certificates"},
		required:   true,
	},
}

// etcCopy is one file of the list, read and ready to seal.
type etcCopy struct {
	dest string
	data []byte
}

// snapshotEtc reads the fixed list. root is "/" except in unit tests, where
// it is a fake host tree; allowed paths are judged relative to it.
func snapshotEtc(root string) ([]etcCopy, error) {
	var out []etcCopy
	for _, src := range etcSources {
		data, err := readFirst(root, src)
		if err != nil {
			return nil, err
		}
		if data == nil {
			continue
		}
		for _, d := range src.dests {
			out = append(out, etcCopy{dest: d, data: data})
		}
	}
	return append(out, etcCopy{dest: "/etc/nsswitch.conf", data: []byte(fixedNsswitch)}), nil
}

func readFirst(root string, src etcSource) ([]byte, error) {
	for _, c := range src.candidates {
		data, err := readEtcFile(root, c, src.allowed)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		return data, err
	}
	if src.required {
		return nil, fmt.Errorf("research /etc list: none of %v exists", src.candidates)
	}
	return nil, nil
}

// readEtcFile opens p under root (following symlinks), then judges the path
// the open descriptor really has, so the file checked is the file read.
func readEtcFile(root, p string, allowed []string) ([]byte, error) {
	full := filepath.Join(root, p)
	fd, err := syscall.Open(full, syscall.O_RDONLY|syscall.O_CLOEXEC|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: p, Err: err}
	}
	f := os.NewFile(uintptr(fd), p)
	defer f.Close()
	real, err := os.Readlink("/proc/self/fd/" + strconv.Itoa(fd))
	if err != nil {
		return nil, err
	}
	rel := real
	if root != "/" {
		r, ok := strings.CutPrefix(real, filepath.Clean(root)+"/")
		if !ok {
			return nil, fmt.Errorf("%s resolves outside the host tree", p)
		}
		rel = "/" + r
	}
	ok := false
	for _, a := range allowed {
		if within(rel, a) {
			ok = true
			break
		}
	}
	if !ok {
		return nil, fmt.Errorf("%s resolves to %s, outside %v", p, rel, allowed)
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return nil, err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG {
		return nil, fmt.Errorf("%s is not a regular file", p)
	}
	data, err := io.ReadAll(io.LimitReader(f, etcFileMax+1))
	if err != nil {
		return nil, err
	}
	if len(data) > etcFileMax {
		return nil, fmt.Errorf("%s is larger than %d bytes", p, etcFileMax)
	}
	return data, nil
}

// etcFiles seals each copy into a memfd numbered from firstFD up. The
// caller passes the files to bwrap in order and closes them.
func etcFiles(copies []etcCopy, firstFD int) ([]dataFile, []*os.File, error) {
	var (
		meta  []dataFile
		files []*os.File
	)
	for i, c := range copies {
		f, err := sealedFile("sb-etc", c.data)
		if err != nil {
			closeAll(files)
			return nil, nil, err
		}
		files = append(files, f)
		meta = append(meta, dataFile{fd: firstFD + i, dest: c.dest})
	}
	return meta, files, nil
}
