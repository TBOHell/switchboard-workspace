//go:build linux && amd64

package sandbox

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func overlayLayout(t *testing.T) (home, runtime, lower, upper, work, root string) {
	t.Helper()
	home, runtime, _ = symlinkLayout(t)
	lower = filepath.Join(home, "projects", "a")
	if err := os.WriteFile(filepath.Join(lower, "f"), []byte("orig"), 0o600); err != nil {
		t.Fatal(err)
	}
	root = filepath.Join(home, "Switchboard", "work")
	upper = filepath.Join(root, "s1", "changes")
	work = filepath.Join(root, "s1", "overlay-work")
	for _, d := range []string{upper, work} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return
}

func TestPreparePinsOverlayLayers(t *testing.T) {
	home, runtime, lower, upper, work, root := overlayLayout(t)
	ref := filepath.Join(home, "projects", "ref")
	if err := os.Mkdir(ref, 0o700); err != nil {
		t.Fatal(err)
	}
	spec := symlinkSpec(lower)
	spec.Mounts = []Mount{{Source: ref + "-ro", Dest: "/ro", Access: ReadOnly}}
	if err := os.Mkdir(ref+"-ro", 0o700); err != nil {
		t.Fatal(err)
	}
	spec.Overlays = []Overlay{
		{Lower: lower, Upper: upper, Work: work, Dest: "/work"},
		{Lower: ref, Dest: "/ref"},
	}
	r, files, err := layoutLauncher(home, runtime, root).prepare(spec)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll(files)
	if len(files) != 5 {
		t.Fatalf("%d pinned files, want 5", len(files))
	}
	o := r.Overlays[0]
	if r.Mounts[0].fd != 4 || o.lowerFD != 5 || o.upperFD != 6 || o.workFD != 7 || r.Overlays[1].lowerFD != 8 {
		t.Fatalf("descriptors not numbered in order: mount %d, overlays %+v", r.Mounts[0].fd, r.Overlays)
	}
	if spec.Overlays[0].lowerFD != 0 {
		t.Fatal("prepare changed the caller's overlays")
	}
	// Each descriptor is the directory that was checked.
	for i, p := range []string{lower, upper, work, ref} {
		var a, b syscall.Stat_t
		if err := syscall.Fstat(int(files[i+1].Fd()), &a); err != nil {
			t.Fatal(err)
		}
		if err := syscall.Stat(p, &b); err != nil {
			t.Fatal(err)
		}
		if a.Dev != b.Dev || a.Ino != b.Ino {
			t.Fatalf("descriptor %d is not %s", i+5, filepath.Base(p))
		}
	}
	args, err := Args(r)
	if err != nil {
		t.Fatal(err)
	}
	if !containsRun(args, []string{"--overlay-src", "/proc/self/fd/5", "--overlay", "/proc/self/fd/6", "/proc/self/fd/7", "/work"}) {
		t.Fatalf("overlay not passed by descriptor: %q", args)
	}
}

func TestPrepareOverlayRefusals(t *testing.T) {
	home, runtime, lower, upper, work, root := overlayLayout(t)
	file := filepath.Join(lower, "f")
	outside := filepath.Join(home, "projects", "elsewhere")
	if err := os.Mkdir(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "s1", "to-ssh")
	if err := os.Symlink(filepath.Join(home, ".ssh"), link); err != nil {
		t.Fatal(err)
	}
	cases := map[string]Overlay{
		"changes folder outside writable roots": {Lower: lower, Upper: outside, Work: work, Dest: "/work"},
		"work folder outside writable roots":    {Lower: lower, Upper: upper, Work: outside, Dest: "/work"},
		"original is a file":                    {Lower: file, Dest: "/work"},
		"original missing":                      {Lower: lower + "-gone", Dest: "/work"},
		"changes folder links to hidden entry":  {Lower: lower, Upper: link, Work: work, Dest: "/work"},
		"original links to hidden entry":        {Lower: link, Dest: "/work"},
		// The changes or work folder must not overlap the original.
		"changes folder is the original":     {Lower: root, Upper: root, Work: work, Dest: "/work"},
		"original holds the changes folder":  {Lower: root, Upper: upper, Work: work, Dest: "/work"},
		"original inside the changes folder": {Lower: filepath.Join(upper, "o"), Upper: upper, Work: work, Dest: "/work"},
		"original inside the work folder":    {Lower: filepath.Join(work, "o"), Upper: upper, Work: work, Dest: "/work"},
	}
	for _, d := range []string{filepath.Join(upper, "o"), filepath.Join(work, "o")} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	l := layoutLauncher(home, runtime, root)
	for name, o := range cases {
		t.Run(name, func(t *testing.T) {
			spec := symlinkSpec(lower)
			spec.Mounts = nil
			spec.Overlays = []Overlay{o}
			if _, files, err := l.prepare(spec); err == nil {
				closeAll(files)
				t.Fatal("accepted")
			}
		})
	}
	t.Run("caller set descriptor", func(t *testing.T) {
		spec := symlinkSpec(lower)
		spec.Mounts = nil
		spec.Overlays = []Overlay{{Lower: lower, Dest: "/work", lowerFD: 9}}
		if _, files, err := l.prepare(spec); err == nil {
			closeAll(files)
			t.Fatal("accepted")
		}
	})
}
