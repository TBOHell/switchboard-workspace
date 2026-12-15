// Package seccomppolicy embeds the reviewed agent seccomp policy artifacts.
//
// agent-x86_64.bpf is compiled by scripts/seccomp/build_policy.py with the
// libseccomp version pinned in agent-x86_64.digests, and committed. CI checks
// the committed bytes (digest, behaviour under the real kernel, and equality
// with a fresh build when CI's libseccomp matches the pin). The launcher
// verifies the digest again before use; see internal/sandbox.
package seccomppolicy

import _ "embed"

// AgentX86_64BPF is the compiled agent filter: raw struct sock_filter entries.
//
//go:embed agent-x86_64.bpf
var AgentX86_64BPF []byte

// AgentX86_64Digests is the key=value digests file pinned with the policy.
//
//go:embed agent-x86_64.digests
var AgentX86_64Digests string
