package staging

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// BaseEntry records the state of one original that a change touches, taken
// when the manifest is read. Apply compares it again so a change is never
// applied to originals that moved on (staging-review-contract: stale base).
type BaseEntry struct {
	Path        string    `json:"path"`
	Present     bool      `json:"present"`
	Type        EntryType `json:"type,omitempty"`
	Mode        uint32    `json:"mode,omitempty"`
	Fingerprint string    `json:"fingerprint,omitempty"`
}

// RecordBase fingerprints the original of every path in m. Added paths are
// recorded as absent, so an original created later also makes the base stale.
// A directory's fingerprint covers its whole tree.
func RecordBase(lower string, m Manifest) ([]BaseEntry, error) {
	seen := make(map[string]bool, len(m.Changes))
	base := make([]BaseEntry, 0, len(m.Changes))
	for _, c := range m.Changes {
		if seen[c.Path] {
			continue // a type change lists a path twice
		}
		seen[c.Path] = true
		e, err := baseEntry(lower, c.Path)
		if err != nil {
			return nil, err
		}
		base = append(base, e)
	}
	sort.Slice(base, func(i, j int) bool { return base[i].Path < base[j].Path })
	return base, nil
}

// CheckBase returns the paths whose originals no longer match base. An empty
// result means the base is current.
func CheckBase(lower string, base []BaseEntry) ([]string, error) {
	var stale []string
	for _, want := range base {
		got, err := baseEntry(lower, want.Path)
		if err != nil {
			if errors.Is(err, ErrRefused) {
				stale = append(stale, want.Path)
				continue
			}
			return nil, err
		}
		if got != want {
			stale = append(stale, want.Path)
		}
	}
	return stale, nil
}

func baseEntry(lower, rel string) (BaseEntry, error) {
	full := filepath.Join(lower, filepath.FromSlash(rel))
	fi, err := lstatIn(lower, rel)
	if errors.Is(err, fs.ErrNotExist) {
		return BaseEntry{Path: rel}, nil
	}
	if err != nil {
		return BaseEntry{}, err
	}
	typ, err := entryType(rel, fi)
	if err != nil {
		return BaseEntry{}, err
	}
	fp, err := fingerprint(full, fi)
	if err != nil {
		return BaseEntry{}, err
	}
	return BaseEntry{Path: rel, Present: true, Type: typ, Mode: uint32(fi.Mode().Perm()), Fingerprint: fp}, nil
}

// fingerprint is a content digest: file bytes, symlink target, or for a
// directory the sorted names, types, modes and fingerprints of its children.
func fingerprint(full string, fi fs.FileInfo) (string, error) {
	switch typ, err := entryType(full, fi); {
	case err != nil:
		return "", err
	case typ == File:
		sum, _, err := digestFile(full)
		return sum, err
	case typ == Symlink:
		target, err := os.Readlink(full)
		if err != nil {
			return "", err
		}
		h := sha256.Sum256([]byte("link\x00" + target))
		return hex.EncodeToString(h[:]), nil
	default:
		entries, err := os.ReadDir(full) // sorted by name
		if err != nil {
			return "", err
		}
		h := sha256.New()
		h.Write([]byte("dir\x00"))
		for _, e := range entries {
			info, err := e.Info()
			if err != nil {
				return "", err
			}
			child, err := fingerprint(filepath.Join(full, e.Name()), info)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(h, "%s\x00%s\x00%s\x00", e.Name(), info.Mode(), child)
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	}
}
