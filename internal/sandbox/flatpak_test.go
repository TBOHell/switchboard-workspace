package sandbox

import (
	"strings"
	"testing"
)

func TestIsFlatpakAppFiles(t *testing.T) {
	if !isFlatpakAppFiles(testAppFiles) {
		t.Fatal("valid app files path not recognised")
	}
	for _, p := range []string{
		testAppFiles + "/",
		testAppFiles + "/.",
		"/var/lib/flatpak/app/org.example.App/x86_64/stable/active/files",
		"/var/lib/flatpak/app/org.example.App/x86_64/./" + strings.Repeat("a", 64) + "/files",
	} {
		if isFlatpakAppFiles(p) {
			t.Errorf("%q accepted", p)
		}
	}
}

func TestFlatpakAppFilesRefusesBadNames(t *testing.T) {
	for _, parts := range [][3]string{
		{"", "x86_64", "stable"},
		{"..", "x86_64", "stable"},
		{"org.example.App/../..", "x86_64", "stable"},
		{"org.example.App", "x86_64/..", "stable"},
		{"org.example.App", "x86_64", "."},
	} {
		if _, err := FlatpakAppFiles(parts[0], parts[1], parts[2]); err == nil || !strings.Contains(err.Error(), "single folder name") {
			t.Errorf("%q: err = %v", parts, err)
		}
	}
}
