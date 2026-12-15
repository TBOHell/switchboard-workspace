package sandbox

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"

	seccomppolicy "github.com/TBOHell/switchboard-workspace/policy/seccomp"
)

// These tests evaluate the embedded filter in Go. They are unit evidence about
// the filter's decisions, not host-enforcement evidence: the kernel-side check
// is scripts/seccomp/test_policy.py, run in CI against the same bytes.

const hi = uint64(1) << 32

var (
	allow        = Decision{Action: "allow"}
	kill         = Decision{Action: "kill"}
	eperm        = Decision{Action: "errno", Errno: errnoEPERM}
	enosys       = Decision{Action: "errno", Errno: errnoENOSYS}
	eafnosupport = Decision{Action: "errno", Errno: errnoEAFNOSUPPORT}
)

func mustLoad(t *testing.T) *Filter {
	t.Helper()
	f, err := LoadAgentFilter()
	if err != nil {
		t.Fatalf("LoadAgentFilter: %v", err)
	}
	return f
}

func TestEmbeddedFilterMatchesPinnedDigest(t *testing.T) {
	f := mustLoad(t)
	want, err := digestValue(seccomppolicy.AgentX86_64Digests, "bpf_sha256")
	if err != nil {
		t.Fatal(err)
	}
	if f.SHA256() != want {
		t.Fatalf("digest %s, want %s", f.SHA256(), want)
	}
	if f.Instructions()*8 != len(seccomppolicy.AgentX86_64BPF) {
		t.Fatalf("instruction count %d does not cover %d bytes", f.Instructions(), len(seccomppolicy.AgentX86_64BPF))
	}
	b := f.Bytes()
	b[0] ^= 0xFF
	if f.Bytes()[0] == b[0] {
		t.Fatal("Bytes returned the internal slice, not a copy")
	}
}

func digestsFor(raw []byte) string {
	sum := sha256.Sum256(raw)
	return "bpf_sha256=" + hex.EncodeToString(sum[:]) + "\n"
}

func encode(prog ...instruction) []byte {
	out := make([]byte, 0, len(prog)*8)
	for _, in := range prog {
		var b [8]byte
		binary.LittleEndian.PutUint16(b[0:], in.code)
		b[2], b[3] = in.jt, in.jf
		binary.LittleEndian.PutUint32(b[4:], in.k)
		out = append(out, b[:]...)
	}
	return out
}

func TestLoadRefusesTamperedOrWeakFilters(t *testing.T) {
	good := seccomppolicy.AgentX86_64BPF
	flipped := append([]byte{}, good...)
	flipped[len(flipped)-1] ^= 1
	allowAll := encode(instruction{code: opRetK, k: retAllow})
	cases := []struct {
		name    string
		raw     []byte
		digests string
		want    string
	}{
		{"one byte changed", flipped, seccomppolicy.AgentX86_64Digests, "does not match pinned"},
		{"truncated", good[:len(good)-4], seccomppolicy.AgentX86_64Digests, "does not match pinned"},
		{"no digest line", good, "# nothing\n", "no valid bpf_sha256"},
		{"digest named twice", good, digestsFor(good) + digestsFor(good), "twice"},
		{"partial instruction with matching digest", good[:len(good)-4], digestsFor(good[:len(good)-4]), "whole number"},
		{"allow-all filter with matching digest", allowAll, digestsFor(allowAll), "behaviour check failed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := loadFilter(c.raw, c.digests)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want containing %q", err, c.want)
			}
		})
	}
}

func TestDecodeRejectsMalformedPrograms(t *testing.T) {
	ret := instruction{code: opRetK, k: retAllow}
	long := make([]instruction, maxInstructions+1)
	for i := range long {
		long[i] = ret
	}
	cases := map[string][]byte{
		"empty":             nil,
		"unknown opcode":    encode(instruction{code: 0x61}, ret), // LDX MEM, not emitted by libseccomp
		"unaligned load":    encode(instruction{code: opLdWAbs, k: 2}, ret),
		"load out of range": encode(instruction{code: opLdWAbs, k: 64}, ret),
		"jump past end":     encode(instruction{code: opJeqK, jt: 1}, ret),
		"ja past end":       encode(instruction{code: opJa, k: 1}, ret),
		"no final return":   encode(ret, instruction{code: opLdWAbs}),
		"too many":          encode(long...),
		"shift too wide":    encode(instruction{code: opAluRshK, k: 32}, ret),
	}
	for name, raw := range cases {
		if _, err := decodeProgram(raw); err == nil {
			t.Errorf("%s: decoded without error", name)
		}
	}
}

func TestEvaluatorSemantics(t *testing.T) {
	// if nr == 7 { if args[0] high word has bit 0 set -> errno 5 } else allow
	raw := encode(
		instruction{code: opLdWAbs, k: 0},
		instruction{code: opJeqK, k: 7, jt: 0, jf: 3},
		instruction{code: opLdWAbs, k: 20},
		instruction{code: opJsetK, k: 1, jt: 0, jf: 1},
		instruction{code: opRetK, k: retErrno | 5},
		instruction{code: opRetK, k: retAllow},
	)
	p, err := decodeProgram(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		d    seccompData
		want Decision
	}{
		{seccompData{nr: 7, args: [6]uint64{hi}}, Decision{Action: "errno", Errno: 5}},
		{seccompData{nr: 7, args: [6]uint64{1}}, allow},
		{seccompData{nr: 8, args: [6]uint64{hi}}, allow},
	} {
		if got := decide(p.run(c.d)); got != c.want {
			t.Errorf("%+v: got %v want %v", c.d, got, c.want)
		}
	}
}

// TestPolicyChecksMirrorKernelTest repeats every case in test_policy.py. The
// "same" cases there (unchanged by the filter) must be allowed here.
func TestPolicyChecksMirrorKernelTest(t *testing.T) {
	f := mustLoad(t)
	const (
		getpid, socket, socketpair, ioctl, ptrace = 39, 41, 53, 16, 101
		mount, keyctl, unshare, ioUringSetup      = 165, 250, 272, 425
		clone3, memfdSecret, modifyLdt, persona   = 435, 447, 154, 135
		clone                                     = 56
		tiocsti, tioclinux, fionread              = 0x5412, 0x541C, 0x541B
		cloneNewuser, sigchld                     = 0x10000000, 17
	)
	cases := []struct {
		label string
		nr    int32
		args  []uint64
		want  Decision
	}{
		{"getpid", getpid, nil, allow},
		{"fork (clone without CLONE_NEWUSER)", clone, []uint64{sigchld}, allow},
		{"clone with CLONE_NEWUSER", clone, []uint64{cloneNewuser | sigchld}, eperm},
		{"clone3", clone3, nil, enosys},
		{"io_uring_setup", ioUringSetup, []uint64{1}, enosys},
		{"memfd_secret", memfdSecret, nil, enosys},
		{"modify_ldt", modifyLdt, nil, enosys},
		{"unshare", unshare, nil, eperm},
		{"mount", mount, nil, eperm},
		{"ptrace", ptrace, nil, eperm},
		{"keyctl", keyctl, nil, eperm},
		{"personality", persona, []uint64{0xFFFFFFFF}, eperm},
		{"ioctl FIONREAD", ioctl, []uint64{3, fionread}, allow},
		{"ioctl TIOCSTI", ioctl, []uint64{3, tiocsti}, eperm},
		{"ioctl TIOCSTI with high bits", ioctl, []uint64{3, hi | tiocsti}, eperm},
		{"ioctl TIOCLINUX", ioctl, []uint64{3, tioclinux}, eperm},
		{"socket AF_UNIX", socket, []uint64{1, 1}, allow},
		{"socket AF_INET", socket, []uint64{2, 2}, allow},
		{"socket AF_INET6", socket, []uint64{10, 2}, allow},
		{"socket AF_NETLINK route", socket, []uint64{16, 3, 0}, allow},
		{"socket AF_NETLINK audit", socket, []uint64{16, 3, 9}, eperm},
		{"socket AF_NETLINK audit with high bits", socket, []uint64{16, 3, hi | 9}, eperm},
		{"socket AF_PACKET", socket, []uint64{17, 3}, eafnosupport},
		{"socket AF_ALG", socket, []uint64{38, 5}, eafnosupport},
		{"socket AF_VSOCK", socket, []uint64{40, 1}, eafnosupport},
		{"socket family 99", socket, []uint64{99, 1}, eafnosupport},
		{"socket AF_UNIX with high bits", socket, []uint64{hi | 1, 1}, eafnosupport},
		{"socketpair AF_UNIX", socketpair, []uint64{1, 1}, allow},
		{"x32 ABI call", x32SyscallBit | getpid, nil, kill},
	}
	for _, c := range cases {
		if got := f.Decide(c.nr, c.args...); got != c.want {
			t.Errorf("%s: got %v, want %v", c.label, got, c.want)
		}
	}
}

type policyFile struct {
	Allow  map[string][]string `json:"allow"`
	Refuse []struct {
		Name  string `json:"name"`
		Errno string `json:"errno"`
	} `json:"refuse"`
	ArgumentRules []struct {
		Syscall string `json:"syscall"`
	} `json:"argument_rules"`
	NeverAllow []struct {
		Name string `json:"name"`
	} `json:"never_allow"`
}

func readPolicy(t *testing.T) (policyFile, map[string]int32) {
	t.Helper()
	raw, err := os.ReadFile("../../policy/seccomp/agent-x86_64.json")
	if err != nil {
		t.Fatal(err)
	}
	var p policyFile
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	fh, err := os.Open("../../policy/seccomp/agent-x86_64.syscalls")
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	table := map[string]int32{}
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, num, ok := strings.Cut(line, " ")
		n, err := strconv.Atoi(num)
		if !ok || err != nil {
			t.Fatalf("bad table line %q", line)
		}
		table[name] = int32(n)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return p, table
}

// TestEveryPolicyNameHasItsDecision checks the compiled filter against the
// reviewed JSON for every named call, and that numbers the policy does not
// name fall through to ENOSYS.
func TestEveryPolicyNameHasItsDecision(t *testing.T) {
	f := mustLoad(t)
	p, table := readPolicy(t)
	errnos := map[string]uint16{"EPERM": errnoEPERM, "ENOSYS": errnoENOSYS, "EAFNOSUPPORT": errnoEAFNOSUPPORT}
	named := map[int32]bool{}
	nr := func(name string) int32 {
		n, ok := table[name]
		if !ok {
			t.Fatalf("%s is missing from the syscall table; run scripts/seccomp/syscall_table.py", name)
		}
		named[n] = true
		return n
	}
	count := 0
	for _, group := range p.Allow {
		for _, name := range group {
			if got := f.Decide(nr(name)); got != allow {
				t.Errorf("allowed %s: got %v", name, got)
			}
			count++
		}
	}
	for _, r := range p.Refuse {
		e, ok := errnos[r.Errno]
		if !ok {
			t.Fatalf("refuse %s uses errno %s, which this test does not know", r.Name, r.Errno)
		}
		if got := f.Decide(nr(r.Name)); got != (Decision{Action: "errno", Errno: e}) {
			t.Errorf("refused %s: got %v, want %s", r.Name, got, r.Errno)
		}
		count++
	}
	for _, r := range p.NeverAllow {
		if got := f.Decide(nr(r.Name)); got != enosys {
			t.Errorf("never-allowed %s: got %v, want ENOSYS", r.Name, got)
		}
		count++
	}
	for _, r := range p.ArgumentRules {
		nr(r.Syscall) // argument cases are covered by the targeted tests
	}
	if count < 300 {
		t.Fatalf("only %d names checked; policy file not read as expected", count)
	}
	for n := int32(0); n < 1024; n++ {
		if !named[n] {
			if got := f.Decide(n); got != enosys {
				t.Errorf("unnamed syscall %d: got %v, want ENOSYS", n, got)
			}
		}
		if got := f.Decide(x32SyscallBit | n); got != kill {
			t.Errorf("x32 syscall %d: got %v, want kill", n, got)
		}
	}
}

func TestArgumentRulesAcrossValues(t *testing.T) {
	f := mustLoad(t)
	const socket, ioctl, clone = 41, 16, 56
	for fam := uint64(0); fam < 128; fam++ {
		want := eafnosupport
		switch fam {
		case 1, 2, 10, 16:
			want = allow
		}
		if got := f.Decide(socket, fam, 1, 0); got != want {
			t.Errorf("socket family %d: got %v want %v", fam, got, want)
		}
		if got := f.Decide(socket, hi|fam, 1, 0); got != eafnosupport {
			t.Errorf("socket family %d with high bits: got %v", fam, got)
		}
	}
	for _, fam := range []uint64{0xFFFFFFFF, 1 << 31, ^uint64(0)} {
		if got := f.Decide(socket, fam, 1, 0); got != eafnosupport {
			t.Errorf("socket family %#x: got %v", fam, got)
		}
	}
	for proto := uint64(0); proto < 64; proto++ {
		want := allow
		if proto == 9 {
			want = eperm
		}
		if got := f.Decide(socket, 16, 3, proto); got != want {
			t.Errorf("netlink protocol %d: got %v want %v", proto, got, want)
		}
		if got := f.Decide(socket, 16, 3, hi|proto); got != want {
			t.Errorf("netlink protocol %d with high bits: got %v want %v", proto, got, want)
		}
	}
	for _, cmd := range []uint64{0x5412, 0x541C} {
		for _, high := range []uint64{0, hi, 0xFFFFFFFF << 32} {
			if got := f.Decide(ioctl, 0, high|cmd); got != eperm {
				t.Errorf("ioctl %#x: got %v", high|cmd, got)
			}
		}
	}
	for _, cmd := range []uint64{0, 0x5411, 0x5413, 0x541B, 0x541D, hi | 0x5411} {
		if got := f.Decide(ioctl, 0, cmd); got != allow {
			t.Errorf("ioctl %#x: got %v, want allow", cmd, got)
		}
	}
	// clone flags are 64-bit: CLONE_NEWUSER with any other bits is refused.
	for _, other := range []uint64{0, 17, 0x00010000 | 0x00000100, hi, 0xFFFFFFFF << 32, ^uint64(0x10000000)} {
		if got := f.Decide(clone, other|0x10000000); got != eperm {
			t.Errorf("clone %#x: got %v, want EPERM", other|0x10000000, got)
		}
		if got := f.Decide(clone, other&^0x10000000); got != allow {
			t.Errorf("clone %#x: got %v, want allow", other&^0x10000000, got)
		}
	}
}

func TestOtherArchitecturesAreKilled(t *testing.T) {
	f := mustLoad(t)
	for _, arch := range []uint32{0x40000003, 0xC00000B7, 0x40000028, 0, 0xFFFFFFFF} {
		for _, nr := range []int32{0, 1, 20, 39, 59} {
			d := seccompData{nr: nr, arch: arch}
			if got := decide(f.prog.run(d)); got != kill {
				t.Errorf("arch %#x nr %d: got %v, want kill", arch, nr, got)
			}
		}
	}
}
