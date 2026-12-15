package sandbox

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// This file is a small classic-BPF evaluator for seccomp filters. It lets the
// loader and the tests check what the embedded filter decides for a given
// syscall without installing it, so behaviour is tested on any host. It is
// deliberately strict: it accepts only the instruction forms the kernel's
// seccomp checker accepts that libseccomp emits, and rejects everything else.

const (
	// seccompDataSize is sizeof(struct seccomp_data).
	seccompDataSize = 64
	// maxInstructions is BPF_MAXINSNS, the kernel's per-filter limit.
	maxInstructions = 4096

	auditArchX86_64 = 0xC000003E
	x32SyscallBit   = 0x40000000

	retKillProcess = 0x80000000
	retKillThread  = 0x00000000
	retErrno       = 0x00050000
	retAllow       = 0x7FFF0000
	retActionMask  = 0xFFFF0000
	retDataMask    = 0x0000FFFF
)

// Classic BPF opcodes used by seccomp filters.
const (
	opLdWAbs  = 0x20 // A = data[k] (32-bit)
	opJa      = 0x05
	opJeqK    = 0x15
	opJgtK    = 0x25
	opJgeK    = 0x35
	opJsetK   = 0x45
	opAluAndK = 0x54
	opAluOrK  = 0x44
	opAluRshK = 0x74
	opRetK    = 0x06
	opRetA    = 0x16
	opLdImm   = 0x00
)

type instruction struct {
	code uint16
	jt   uint8
	jf   uint8
	k    uint32
}

type program []instruction

// seccompData mirrors struct seccomp_data for x86_64.
type seccompData struct {
	nr   int32
	arch uint32
	ip   uint64
	args [6]uint64
}

func (d seccompData) word(off uint32) uint32 {
	var b [seccompDataSize]byte
	binary.LittleEndian.PutUint32(b[0:], uint32(d.nr))
	binary.LittleEndian.PutUint32(b[4:], d.arch)
	binary.LittleEndian.PutUint64(b[8:], d.ip)
	for i, a := range d.args {
		binary.LittleEndian.PutUint64(b[16+8*i:], a)
	}
	return binary.LittleEndian.Uint32(b[off:])
}

// decodeProgram parses raw sock_filter bytes and checks them the way the
// kernel would before accepting a seccomp filter: whole instructions, a
// length within limits, known opcodes, aligned in-range loads, forward jumps
// that stay inside the program, and a return as the last instruction.
func decodeProgram(raw []byte) (program, error) {
	if len(raw) == 0 || len(raw)%8 != 0 {
		return nil, fmt.Errorf("filter is %d bytes, not a whole number of 8-byte instructions", len(raw))
	}
	n := len(raw) / 8
	if n > maxInstructions {
		return nil, fmt.Errorf("filter has %d instructions, more than the kernel limit %d", n, maxInstructions)
	}
	p := make(program, n)
	for i := range p {
		b := raw[i*8:]
		p[i] = instruction{
			code: binary.LittleEndian.Uint16(b[0:]),
			jt:   b[2],
			jf:   b[3],
			k:    binary.LittleEndian.Uint32(b[4:]),
		}
	}
	for i, in := range p {
		switch in.code {
		case opLdWAbs:
			if in.k%4 != 0 || in.k >= seccompDataSize {
				return nil, fmt.Errorf("instruction %d loads offset %d outside seccomp_data", i, in.k)
			}
		case opJeqK, opJgtK, opJgeK, opJsetK:
			if i+1+int(in.jt) >= n || i+1+int(in.jf) >= n {
				return nil, fmt.Errorf("instruction %d jumps past the end", i)
			}
		case opJa:
			if uint64(i)+1+uint64(in.k) >= uint64(n) {
				return nil, fmt.Errorf("instruction %d jumps past the end", i)
			}
		case opAluAndK, opAluOrK, opAluRshK, opRetK, opRetA, opLdImm:
			if in.code == opAluRshK && in.k >= 32 {
				return nil, fmt.Errorf("instruction %d shifts by %d", i, in.k)
			}
		default:
			return nil, fmt.Errorf("instruction %d has unsupported opcode %#x", i, in.code)
		}
	}
	if last := p[n-1].code; last != opRetK && last != opRetA {
		return nil, errors.New("filter does not end with a return")
	}
	return p, nil
}

// run evaluates the program for one syscall and returns the seccomp action
// value. Jumps are forward-only (checked by decodeProgram), so it terminates.
func (p program) run(d seccompData) uint32 {
	var a uint32
	for pc := 0; pc < len(p); pc++ {
		in := p[pc]
		switch in.code {
		case opLdWAbs:
			a = d.word(in.k)
		case opLdImm:
			a = in.k
		case opAluAndK:
			a &= in.k
		case opAluOrK:
			a |= in.k
		case opAluRshK:
			a >>= in.k
		case opJa:
			pc += int(in.k)
		case opJeqK, opJgtK, opJgeK, opJsetK:
			var hit bool
			switch in.code {
			case opJeqK:
				hit = a == in.k
			case opJgtK:
				hit = a > in.k
			case opJgeK:
				hit = a >= in.k
			case opJsetK:
				hit = a&in.k != 0
			}
			if hit {
				pc += int(in.jt)
			} else {
				pc += int(in.jf)
			}
		case opRetK:
			return in.k
		case opRetA:
			return a
		}
	}
	// Unreachable for a decoded program: the last instruction returns.
	return retKillProcess
}

// Decision is a seccomp outcome in readable form.
type Decision struct {
	Action string // "allow", "errno", "kill" or "other"
	Errno  uint16 // set when Action is "errno"
}

func decide(ret uint32) Decision {
	switch ret & retActionMask {
	case retAllow:
		return Decision{Action: "allow"}
	case retErrno:
		return Decision{Action: "errno", Errno: uint16(ret & retDataMask)}
	case retKillProcess, retKillThread:
		return Decision{Action: "kill"}
	default:
		return Decision{Action: "other"}
	}
}

func (d Decision) String() string {
	if d.Action == "errno" {
		return fmt.Sprintf("errno(%d)", d.Errno)
	}
	return d.Action
}
