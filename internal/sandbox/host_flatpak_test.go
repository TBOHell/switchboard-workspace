//go:build linux && amd64

package sandbox

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// hostChromium is the system Flatpak the G1 drill installed (ADR-0029).
const hostChromium = "org.chromium.Chromium"

// TestHostFlatpakAppFilesReadOnly mounts a system Flatpak application's
// files folder read-only and checks what the sandbox sees, then checks that
// nearby /var paths and a read-write mount are still refused.
func TestHostFlatpakAppFilesReadOnly(t *testing.T) {
	h := newHostFixture(t)
	src, err := FlatpakAppFiles(hostChromium, "x86_64", "stable")
	if err != nil {
		t.Skip("host test: no system Chromium Flatpak")
	}

	spec := h.spec("appfiles")
	spec.Mounts = append(spec.Mounts, Mount{Source: src, Dest: "/app", Access: ReadOnly})
	var out, errb bytes.Buffer
	res, err := h.l.Run(context.Background(), Launch{Spec: spec, Limits: hostLimits(), Stdout: &out, Stderr: &errb})
	if err != nil || res.ExitCode != 0 || res.UnitResult != "success" {
		t.Fatalf("probe run: err=%v exit=%d unit_result=%s stderr=%q", err, res.ExitCode, res.UnitResult, firstLine(errb.String()))
	}
	got := strings.TrimSpace(out.String())
	t.Logf("flatpak-app-files: %s", got)
	if want := "app_entries>0=true write_app=EROFS var=ENOENT"; got != want {
		t.Fatalf("probe = %q, want %q", got, want)
	}

	commit := filepath.Dir(src)
	refused := []struct {
		name   string
		source string
		access Access
	}{
		{"read-write", src, ReadWrite},
		{"active link", filepath.Join(filepath.Dir(commit), "active", "files"), ReadOnly},
		{"commit folder", commit, ReadOnly},
		{"apps folder", flatpakSystemApps, ReadOnly},
		{"flatpak root", filepath.Dir(flatpakSystemApps), ReadOnly},
	}
	for _, c := range refused {
		s := h.spec("noop")
		s.Mounts = append(s.Mounts, Mount{Source: c.source, Dest: "/app", Access: c.access})
		_, err := h.l.Run(context.Background(), Launch{Spec: s, Limits: hostLimits()})
		t.Logf("refused %s: %t", c.name, err != nil)
		if err == nil {
			t.Errorf("%s: launch was not refused", c.name)
		}
	}
}
