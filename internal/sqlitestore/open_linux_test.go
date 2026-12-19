package sqlitestore

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLocalStorageGate(t *testing.T) {
	for _, magic := range []uint32{0, 0x6969, 0xff534d42, 0x01021994, 0x65735546} {
		if localFilesystem(magic) {
			t.Fatalf("allowed remote, volatile or unknown type %x", magic)
		}
	}
	if !localFilesystem(0xef53) {
		t.Fatal("ext filesystem rejected")
	}
	for _, scenario := range []string{"missing", "empty", "symlink", "hardlink", "directory", "public", "parent", "unclean"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			check := func(err error) {
				if err != nil {
					t.Fatal(err)
				}
			}
			check(os.Chmod(dir, 0700))
			path := filepath.Join(dir, "test.db")
			if scenario != "missing" {
				check(os.WriteFile(path, []byte("preserve"), 0600))
			}
			switch scenario {
			case "empty":
				check(os.Truncate(path, 0))
			case "symlink":
				link := filepath.Join(dir, "link")
				check(os.Symlink(path, link))
				path = link
			case "hardlink":
				check(os.Link(path, filepath.Join(dir, "alias")))
			case "directory":
				path = dir
			case "public":
				check(os.Chmod(path, 0644))
			case "parent":
				check(os.Chmod(dir, 0755))
			case "unclean":
				path = dir + "/./test.db"
			}
			_, err := OpenExisting(context.Background(), "unregistered", path, Limits{2, time.Second})
			if err == nil || strings.Contains(err.Error(), "unknown driver") {
				t.Fatal("unsafe path reached driver", err)
			}
			if scenario == "missing" {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("created missing file")
				}
			}
		})
	}
}
