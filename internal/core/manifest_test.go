package core

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func manifestExample(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../tests/fixtures/schemas/valid/project-manifest-assets.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
func TestManifestStrict(t *testing.T) {
	raw := manifestExample(t)
	id := "fixture-project"
	if _, err := parseManifest(id, []byte(raw)); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{`"id": "fixture-project"`, `"id":"other","\u0069d":"fixture-project"`},
		{`"schema_version"`, `"Schema_version"`},
		{`"0.1"`, `"0.2"`},
		{`"default_network"`, `"unknown":true,"default_network"`},
		{`"inspect"`, `"replace"`},
		{`"replace"`, `"*"`},
		{`"active"`, `null`},
		{`"project":`, `"project":{},"project":`},
		{`"root_id": "root"`, `"root_id": "orphan"`},
		{"a.txt", "../x"},
		{"/example/notes", "/example/../x"},
		{"fixture-project", "other"},
		{"Fixture Project", "\xff"},
	} {
		bad := strings.Replace(raw, change[0], change[1], 1)
		if bad == raw {
			t.Fatal(change)
		}
		if _, err := parseManifest(id, []byte(bad)); err == nil {
			t.Errorf("accepted %q", change)
		}
	}
	for _, bad := range []string{raw + "{}", raw + " //", strings.Repeat("[", 100), "null"} {
		if _, err := parseManifest(id, []byte(bad)); err == nil {
			t.Fatal("accepted invalid manifest")
		}
	}
}
func TestManifestFiles(t *testing.T) {
	for _, scenario := range []string{"valid", "missing", "symlink", "hardlink", "fifo", "public", "large", "folder"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}
			project := filepath.Join(dir, "fixture-project")
			if err := os.Mkdir(project, 0700); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(project, "project.json")
			raw := []byte(manifestExample(t))
			var err error
			switch scenario {
			case "missing":
			case "fifo":
				err = syscall.Mkfifo(file, 0600)
			case "symlink":
				err = os.Symlink("../../elsewhere", file)
			case "large":
				err = os.WriteFile(file, bytes.Repeat([]byte(" "), 1<<20+1), 0600)
			default:
				if err = os.WriteFile(file, raw, 0600); err != nil {
					t.Fatal(err)
				}
				switch scenario {
				case "hardlink":
					err = os.Link(file, filepath.Join(project, "link"))
				case "public":
					err = os.Chmod(file, 0644)
				case "folder":
					err = os.Chmod(project, 0755)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			n, err := CheckProjectManifests(dir)
			if scenario == "valid" {
				if n != 1 || err != nil {
					t.Fatal(n, err)
				}
				if data, err := os.ReadFile(file); err != nil || !bytes.Equal(raw, data) {
					t.Fatal("manifest changed")
				}
			} else if scenario == "missing" {
				if n != 0 || err != nil {
					t.Fatal(n, err)
				}
			} else if err == nil {
				t.Fatal("accepted unsafe source")
			}
		})
	}
}
