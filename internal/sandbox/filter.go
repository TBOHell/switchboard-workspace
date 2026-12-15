// Package sandbox builds the bubblewrap launch for agent work (ADR-0028).
//
// It loads and checks the embedded seccomp filter, builds the bwrap argument
// list from an explicit specification, and starts the sandbox (Launcher.Run):
// a systemd user scope with resource limits, RLIMIT pins through prlimit, a
// cleared environment, inherited descriptors marked close-on-exec, the filter
// passed through a sealed memfd, and the scope Result read and reset
// afterwards. Unit tests check the filter bytes, the argument lists and the
// refusals; they are not evidence of host enforcement. Host enforcement is
// checked only by the opt-in host tests (SWITCHBOARD_HOST_TESTS=1), each duty
// with a negative control.
package sandbox

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	seccomppolicy "github.com/TBOHell/switchboard-workspace/policy/seccomp"
)

// Errno values the agent policy uses (x86_64 Linux).
const (
	errnoEPERM        = 1
	errnoENOSYS       = 38
	errnoEAFNOSUPPORT = 97
)

// Filter is a checked, compiled seccomp filter ready to hand to bwrap.
type Filter struct {
	raw    []byte
	prog   program
	sha256 string
}

// Bytes returns a copy of the raw sock_filter bytes.
func (f *Filter) Bytes() []byte { return bytes.Clone(f.raw) }

// SHA256 returns the hex digest of the filter bytes.
func (f *Filter) SHA256() string { return f.sha256 }

// Instructions returns the number of BPF instructions.
func (f *Filter) Instructions() int { return len(f.prog) }

// Decide evaluates the filter for one x86_64 syscall without installing it.
func (f *Filter) Decide(nr int32, args ...uint64) Decision {
	d := seccompData{nr: nr, arch: auditArchX86_64}
	copy(d.args[:], args)
	return decide(f.prog.run(d))
}

// LoadAgentFilter returns the embedded agent filter after checking its digest
// against the pinned digests file, its structure, and a set of behavioural
// sentinels. Any failure refuses the filter; there is no fallback filter.
func LoadAgentFilter() (*Filter, error) {
	return loadFilter(seccomppolicy.AgentX86_64BPF, seccomppolicy.AgentX86_64Digests)
}

func loadFilter(raw []byte, digests string) (*Filter, error) {
	want, err := digestValue(digests, "bpf_sha256")
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return nil, fmt.Errorf("seccomp filter digest %s does not match pinned %s", got, want)
	}
	prog, err := decodeProgram(raw)
	if err != nil {
		return nil, fmt.Errorf("seccomp filter rejected: %w", err)
	}
	f := &Filter{raw: bytes.Clone(raw), prog: prog, sha256: got}
	if err := f.checkSentinels(); err != nil {
		return nil, fmt.Errorf("seccomp filter behaviour check failed: %w", err)
	}
	return f, nil
}

// digestValue reads key=value from the digests file, ignoring comments.
func digestValue(digests, key string) (string, error) {
	var found string
	for _, line := range strings.Split(digests, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if ok && k == key {
			if found != "" {
				return "", fmt.Errorf("digests file names %s twice", key)
			}
			found = v
		}
	}
	if len(found) != 64 {
		return "", fmt.Errorf("digests file has no valid %s", key)
	}
	return found, nil
}

// checkSentinels evaluates behaviour the launcher relies on. The full
// per-name behaviour is covered by tests; these are the properties whose loss
// would silently weaken a running sandbox, so they are checked on every load.
func (f *Filter) checkSentinels() error {
	type sentinel struct {
		label string
		data  seccompData
		want  Decision
	}
	allow := Decision{Action: "allow"}
	kill := Decision{Action: "kill"}
	eperm := Decision{Action: "errno", Errno: errnoEPERM}
	enosys := Decision{Action: "errno", Errno: errnoENOSYS}
	x86 := func(nr int32, args ...uint64) seccompData {
		d := seccompData{nr: nr, arch: auditArchX86_64}
		copy(d.args[:], args)
		return d
	}
	checks := []sentinel{
		{"getpid allowed", x86(39), allow},
		{"x32 ABI killed", x86(x32SyscallBit | 39), kill},
		{"other architecture killed", seccompData{nr: 20, arch: 0x40000003}, kill}, // i386 getpid
		{"io_uring_setup blocked", x86(425), enosys},
		{"clone3 blocked", x86(435), enosys},
		{"clone with CLONE_NEWUSER refused", x86(56, 0x10000000|17), eperm},
		{"unshare refused", x86(272), eperm},
		{"ioctl TIOCSTI refused", x86(16, 0, 0x5412), eperm},
		{"unknown syscall number gets ENOSYS", x86(999), enosys},
	}
	for _, c := range checks {
		if got := decide(f.prog.run(c.data)); got != c.want {
			return fmt.Errorf("%s: got %v, want %v", c.label, got, c.want)
		}
	}
	return nil
}
