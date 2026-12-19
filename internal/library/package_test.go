package library

import (
	"crypto/sha256"
	"errors"
	"slices"
	"testing"
	"time"
)

func TestPackage(t *testing.T) {
	main := MemberEvidence{Path: "a", Role: "primary", Required: true, State: Present, Size: 3, SHA256: sha256.Sum256([]byte("abc")), FileVersion: "inode1-v1"}
	dep := main
	dep.Path, dep.Role, dep.FileVersion = "lib/b", "dependency", "inode2-v1"
	side := MemberEvidence{Path: "a.meta", Role: "sidecar", State: Missing}
	pass := func(m ...MemberEvidence) PackagePass { return PackagePass{"root", "save1", time.Now(), m} }
	one := pass(main)
	if _, err := ConfirmPackage(one, one); err != nil {
		t.Fatal(err)
	}
	start, end := pass(main, dep, side), pass(side, dep, main)
	got, err := ConfirmPackage(start, end)
	if err != nil || got.Members[0] != main || got.Members[2] != dep {
		t.Fatal(got, err)
	}
	end.Members[2].Size++
	if got.Members[0] != main {
		t.Fatal("aliased capture")
	}
	for name, change := range map[string]func(*PackagePass){
		"added":            func(p *PackagePass) { p.Members = append(p.Members, side) },
		"removed":          func(p *PackagePass) { p.Members = p.Members[:2] },
		"replaced":         func(p *PackagePass) { p.Members[0].FileVersion = "other" },
		"edited":           func(p *PackagePass) { p.Members[1].SHA256 = sha256.Sum256([]byte("def")) },
		"sidecar appeared": func(p *PackagePass) { p.Members[2].State = Present },
		"boundary":         func(p *PackagePass) { p.SaveBoundary = "save2" },
		"missing": func(p *PackagePass) {
			p.Members[1] = MemberEvidence{Path: dep.Path, Role: dep.Role, Required: true, State: Missing}
		},
		"unknown": func(p *PackagePass) { p.Members[2].State = Unknown },
		"alias":   func(p *PackagePass) { p.Members[2].Path = main.Path },
		"escape":  func(p *PackagePass) { p.Members[0].Path = "../file" },
	} {
		t.Run(name, func(t *testing.T) {
			next := pass(slices.Clone(start.Members)...)
			change(&next)
			if m, err := ConfirmPackage(start, next); !errors.Is(err, ErrIncomplete) || len(m.Members) > 0 {
				t.Fatal(m, err)
			}
			switch name {
			case "missing", "unknown", "alias", "escape":
				if _, err := ConfirmPackage(next, next); !errors.Is(err, ErrIncomplete) {
					t.Fatal(err)
				}
			}
		})
	}
	main.FileVersion = "inode3-v2"
	same := pass(main, dep, side)
	if m, err := ConfirmPackage(same, same); err != nil || m.Digest != got.Digest {
		t.Fatal(m, err)
	}
	side.State, side.FileVersion, side.SHA256 = Present, "inode4-v1", sha256.Sum256(nil)
	changed := pass(main, dep, side)
	if m, err := ConfirmPackage(changed, changed); err != nil || m.Digest == got.Digest {
		t.Fatal(m, err)
	}
}
