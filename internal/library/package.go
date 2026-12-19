package library

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// MemberEvidence comes from an authorized capture of an explicitly declared
// package. FileVersion must cover both file identity and change metadata,
// so a replacement with identical bytes invalidates an in-flight capture.
type MemberEvidence struct {
	Path, Role  string
	Required    bool
	State       Presence
	Size        int64
	SHA256      [sha256.Size]byte
	FileVersion string
}

type PackagePass struct {
	RootID       string
	SaveBoundary string
	CheckedAt    time.Time
	Members      []MemberEvidence
}

type Manifest struct {
	RootID, SaveBoundary  string
	FirstCheck, LastCheck time.Time
	Members               []MemberEvidence
	Digest                [sha256.Size]byte
}

var ErrIncomplete = errors.New("incomplete package")

// ConfirmPackage compares two complete passes after a declared save boundary.
// Include absent optional members in both passes. Only a successful result
// can be used for a revision. Times and volatile file metadata are evidence,
// not content, so repeated checks do not change the manifest digest.
func ConfirmPackage(first, last PackagePass) (Manifest, error) {
	if !validID(first.RootID) || first.RootID != last.RootID || !validID(first.SaveBoundary) || first.SaveBoundary != last.SaveBoundary || first.CheckedAt.IsZero() || last.CheckedAt.Before(first.CheckedAt) || len(first.Members) == 0 || len(first.Members) != len(last.Members) {
		return Manifest{}, fmt.Errorf("%w: inconsistent save boundary or membership", ErrIncomplete)
	}
	ordered := func(pass PackagePass) []MemberEvidence {
		members := slices.Clone(pass.Members)
		slices.SortFunc(members, func(a, b MemberEvidence) int { return strings.Compare(a.Path, b.Path) })
		return members
	}
	a, b := ordered(first), ordered(last)
	required := false
	for i, m := range a {
		if !validMemberPath(m.Path) || !validID(m.Role) || i > 0 && a[i-1].Path == m.Path || m != b[i] {
			return Manifest{}, fmt.Errorf("%w: invalid, duplicate or changed member %q", ErrIncomplete, m.Path)
		}
		required = required || m.Required
		switch m.State {
		case Present:
			if !validID(m.FileVersion) || m.Size < 0 || m.SHA256 == ([32]byte{}) {
				return Manifest{}, fmt.Errorf("%w: insufficient evidence for %q", ErrIncomplete, m.Path)
			}
		case Missing:
			if m.Required || m.Size != 0 || m.SHA256 != ([32]byte{}) || m.FileVersion != "" {
				return Manifest{}, fmt.Errorf("%w: missing member %q", ErrIncomplete, m.Path)
			}
		default:
			return Manifest{}, fmt.Errorf("%w: inaccessible member %q", ErrIncomplete, m.Path)
		}
		a[i].FileVersion = ""
	}
	if !required {
		return Manifest{}, fmt.Errorf("%w: no required member", ErrIncomplete)
	}
	data, err := json.Marshal(a)
	if err != nil {
		return Manifest{}, err
	}
	return Manifest{RootID: first.RootID, SaveBoundary: first.SaveBoundary, FirstCheck: first.CheckedAt, LastCheck: last.CheckedAt, Members: b, Digest: sha256.Sum256(data)}, nil
}
