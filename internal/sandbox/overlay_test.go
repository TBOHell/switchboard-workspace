package sandbox

import (
	"strings"
	"testing"
)

// overlaySpec has one read-only mount and one overlay of each kind: the
// project on disk at /work, a reference folder in memory at /ref.
func overlaySpec() Spec {
	s := baseSpec()
	s.Mounts = []Mount{{Source: "/opt/toolchain", Dest: "/opt/toolchain", Access: ReadOnly}}
	s.Overlays = []Overlay{
		{
			Lower: testHome + "/projects/demo",
			Upper: testHome + "/Switchboard/work/s1/changes",
			Work:  testHome + "/Switchboard/work/s1/overlay-work",
			Dest:  "/work",
		},
		{Lower: testHome + "/projects/ref", Dest: "/ref"},
	}
	return s
}

func TestArgsOverlays(t *testing.T) {
	got, err := Args(overlaySpec())
	if err != nil {
		t.Fatal(err)
	}
	disk := []string{"--overlay-src", testHome + "/projects/demo",
		"--overlay", testHome + "/Switchboard/work/s1/changes", testHome + "/Switchboard/work/s1/overlay-work", "/work"}
	mem := []string{"--overlay-src", testHome + "/projects/ref", "--tmp-overlay", "/ref"}
	if !containsRun(got, disk) || !containsRun(got, mem) {
		t.Fatalf("overlay args missing: %q", got)
	}
	// Overlays come after the plain mounts and before the seccomp flag.
	joined := strings.Join(got, " ")
	if strings.Index(joined, "--ro-bind /opt/toolchain") > strings.Index(joined, "--overlay-src") ||
		strings.Index(joined, "--overlay-src") > strings.Index(joined, "--seccomp") {
		t.Fatalf("overlay args out of order: %q", got)
	}
}

func TestArgsOverlaysByDescriptor(t *testing.T) {
	s := overlaySpec()
	s.Overlays[0].lowerFD, s.Overlays[0].upperFD, s.Overlays[0].workFD = 5, 6, 7
	s.Overlays[1].lowerFD = 8
	got, err := Args(s)
	if err != nil {
		t.Fatal(err)
	}
	// Each layer descriptor is also bind-mounted under the overlay so bwrap
	// closes it after setup; otherwise the command inherits a writable
	// handle on the original.
	for _, run := range [][]string{
		{"--ro-bind-fd", "5", "/work", "--ro-bind-fd", "6", "/work", "--ro-bind-fd", "7", "/work",
			"--overlay-src", "/proc/self/fd/5", "--overlay", "/proc/self/fd/6", "/proc/self/fd/7", "/work"},
		{"--ro-bind-fd", "8", "/ref", "--overlay-src", "/proc/self/fd/8", "--tmp-overlay", "/ref"},
	} {
		if !containsRun(got, run) {
			t.Fatalf("args lack %q: %q", run, got)
		}
	}
	if strings.Contains(strings.Join(got, " "), testHome+"/projects") {
		t.Fatalf("pinned layers still passed by path: %q", got)
	}
}

func TestArgsOverlayRefusals(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Spec)
	}{
		{"lower empty", func(s *Spec) { s.Overlays[0].Lower = "" }},
		{"lower relative", func(s *Spec) { s.Overlays[0].Lower = "projects/demo" }},
		{"lower is root", func(s *Spec) { s.Overlays[0].Lower = "/" }},
		{"lower is home", func(s *Spec) { s.Overlays[0].Lower = testHome }},
		{"lower contains home", func(s *Spec) { s.Overlays[0].Lower = "/home" }},
		{"lower hidden home entry", func(s *Spec) { s.Overlays[0].Lower = testHome + "/.ssh" }},
		{"lower in etc", func(s *Spec) { s.Overlays[0].Lower = "/etc/ssl" }},
		{"lower runtime", func(s *Spec) { s.Overlays[0].Lower = testRuntime + "/bus" }},
		{"lower flatpak app files", func(s *Spec) { s.Overlays[0].Lower = testAppFiles }},
		{"upper without work", func(s *Spec) { s.Overlays[0].Work = "" }},
		{"work without upper", func(s *Spec) { s.Overlays[1].Work = testHome + "/Switchboard/work/s2/w" }},
		{"upper relative", func(s *Spec) { s.Overlays[0].Upper = "changes" }},
		{"upper hidden home entry", func(s *Spec) { s.Overlays[0].Upper = testHome + "/.cache/changes" }},
		{"upper in runtime", func(s *Spec) { s.Overlays[0].Upper = testRuntime + "/changes" }},
		{"work in tmp sockets", func(s *Spec) { s.Overlays[0].Work = "/tmp/.X11-unix/w" }},
		{"upper is work", func(s *Spec) { s.Overlays[0].Work = s.Overlays[0].Upper }},
		{"work inside upper", func(s *Spec) { s.Overlays[0].Work = s.Overlays[0].Upper + "/w" }},
		{"upper inside lower", func(s *Spec) { s.Overlays[0].Upper = testHome + "/projects/demo/.sb" }},
		{"lower inside upper", func(s *Spec) { s.Overlays[0].Upper = testHome + "/projects" }},
		{"upper inside other lower", func(s *Spec) { s.Overlays[0].Upper = testHome + "/projects/ref/changes" }},
		{"shared changes folder", func(s *Spec) {
			s.Overlays[1].Upper = s.Overlays[0].Upper
			s.Overlays[1].Work = testHome + "/Switchboard/work/s2/w"
		}},
		{"mount of changes folder", func(s *Spec) {
			s.Mounts = append(s.Mounts, Mount{Source: testHome + "/Switchboard/work/s1", Dest: "/peek", Access: ReadOnly})
		}},
		{"read-write mount of original", func(s *Spec) {
			s.Mounts = append(s.Mounts, Mount{Source: testHome + "/projects/demo/src", Dest: "/src", Access: ReadWrite})
		}},
		{"read-write mount above original", func(s *Spec) {
			s.Mounts = append(s.Mounts, Mount{Source: testHome + "/projects", Dest: "/all", Access: ReadWrite})
		}},
		{"dest empty", func(s *Spec) { s.Overlays[1].Dest = "" }},
		{"dest root", func(s *Spec) { s.Overlays[1].Dest = "/" }},
		{"dest tmp", func(s *Spec) { s.Overlays[1].Dest = "/tmp" }},
		{"dest reserved", func(s *Spec) { s.Overlays[1].Dest = "/usr/local" }},
		{"dest in etc", func(s *Spec) { s.Overlays[1].Dest = "/etc" }},
		{"dest duplicates mount", func(s *Spec) { s.Overlays[1].Dest = "/opt/toolchain" }},
		{"dest duplicates overlay", func(s *Spec) { s.Overlays[1].Dest = "/work" }},
		{"dest nests in overlay", func(s *Spec) { s.Overlays[1].Dest = "/work/ref" }},
		{"dest nests over mount", func(s *Spec) { s.Overlays[1].Dest = "/opt" }},
		{"memory overlay with layer fds", func(s *Spec) { s.Overlays[1].upperFD = 9 }},
		{"partly pinned", func(s *Spec) { s.Overlays[0].lowerFD = 5 }},
		{"fd collides with seccomp", func(s *Spec) { s.Overlays[1].lowerFD = 3 }},
		{"fd used twice", func(s *Spec) {
			s.Overlays[0].lowerFD, s.Overlays[0].upperFD, s.Overlays[0].workFD = 5, 6, 7
			s.Overlays[1].lowerFD = 6
		}},
	}
	if _, err := Args(overlaySpec()); err != nil {
		t.Fatalf("base overlay spec refused: %v", err)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := overlaySpec()
			c.mutate(&s)
			if args, err := Args(s); err == nil {
				t.Fatalf("accepted: %q", args)
			}
		})
	}
}

func TestArgsWorkDirInsideOverlay(t *testing.T) {
	s := overlaySpec()
	s.WorkDir = "/ref/sub"
	if _, err := Args(s); err != nil {
		t.Fatal(err)
	}
	s.Overlays = nil
	if _, err := Args(s); err == nil {
		t.Fatal("work directory accepted with no overlay or mount at /ref")
	}
}

// overlayLayout makes an original with one file and an empty changes and
// work folder under a writable root.
