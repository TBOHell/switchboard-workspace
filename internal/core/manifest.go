package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
	"github.com/TBOHell/switchboard-workspace/schemas"
)

var errManifest = errors.New("invalid project manifest")

// Parse with exact JSON names before extracting the typed policy. Go struct
// decoding alone folds case and accepts duplicate keys.
func strictValue(d *json.Decoder, depth int) (any, error) {
	if depth > 64 {
		return nil, errManifest
	}
	t, err := d.Token()
	if err != nil {
		return nil, errManifest
	}
	switch t {
	case json.Delim('{'):
		m := map[string]any{}
		for d.More() {
			k, err := d.Token()
			key, ok := k.(string)
			if err != nil || !ok {
				return nil, errManifest
			}
			if strings.ContainsAny(key, "\x00\uFFFD") {
				return nil, errManifest
			}
			if _, exists := m[key]; exists {
				return nil, errManifest
			}
			v, err := strictValue(d, depth+1)
			if err != nil {
				return nil, err
			}
			m[key] = v
		}
		if end, err := d.Token(); err != nil || end != json.Delim('}') {
			return nil, errManifest
		}
		return m, nil
	case json.Delim('['):
		a := []any{}
		for d.More() {
			v, err := strictValue(d, depth+1)
			if err != nil {
				return nil, err
			}
			a = append(a, v)
		}
		if end, err := d.Token(); err != nil || end != json.Delim(']') {
			return nil, errManifest
		}
		return a, nil
	}
	if s, ok := t.(string); ok && strings.ContainsAny(s, "\x00\uFFFD") {
		return nil, errManifest
	}
	return t, nil
}

type manifestRoot struct {
	ID, Locator      string
	Mode             string `json:"base_mode"`
	Live             bool
	Include, Exclude []string
}
type ownerAsset struct {
	ID         string `json:"asset_id"`
	Root       string `json:"root_id"`
	Path       string
	Operations []string
}
type projectManifest struct {
	Project     struct{ ID, State, Name string }
	Roots       []manifestRoot `json:"asset_roots"`
	Permissions struct {
		Assets     []ownerAsset `json:"owner_assets"`
		Policy     string       `json:"policy_ref"`
		Exceptions []string
	}
	Repositories []struct{ ID, Path string }
	version      string
}

func parseManifest(project string, data []byte) (projectManifest, error) {
	var m projectManifest
	if !storableProjectID.MatchString(project) || !utf8.Valid(data) || int64(len(data)) > projectrecords.MaxRecordBytes {
		return m, errManifest
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	doc, err := strictValue(d, 0)
	if err != nil {
		return m, err
	}
	if _, err := d.Token(); err != io.EOF {
		return m, errManifest
	}
	// Schema errors may include private values. Keep them out of logs/IPC.
	if schemas.ValidateProject(doc) != nil {
		return m, errManifest
	}
	if err := json.Unmarshal(data, &m); err != nil || m.Project.ID != project {
		return projectManifest{}, errManifest
	}
	top := doc.(map[string]any)
	for section, key := range map[string]string{"instructions": "id", "records": "kind", "repositories": "id", "roles": "role_id", "asset_roots": "id", "destinations": "destination_id"} {
		container := top
		if section == "destinations" {
			container = top["gateway"].(map[string]any)
		}
		seen := map[string]bool{}
		for _, entry := range container[section].([]any) {
			id := entry.(map[string]any)[key].(string)
			if !canonicalID(id) || id == "*" || seen[id] {
				return projectManifest{}, errManifest
			}
			seen[id] = true
		}
	}
	roots := map[string]bool{}
	paths := map[string]bool{}
	for _, r := range m.Roots {
		if !filepath.IsAbs(r.Locator) || r.Locator == "/" || filepath.Clean(r.Locator) != r.Locator || paths[r.Locator] {
			return projectManifest{}, errManifest
		}
		roots[r.ID] = true
		paths[r.Locator] = true
	}
	assets := map[string]bool{}
	for _, a := range m.Permissions.Assets {
		if !roots[a.Root] || !fs.ValidPath(a.Path) || a.Path == "." || a.ID == strings.Repeat("0", 32) || assets[a.ID] {
			return projectManifest{}, errManifest
		}
		key := a.Root + "\x00" + a.Path
		if paths[key] {
			return projectManifest{}, errManifest
		}
		paths[key] = true
		assets[a.ID] = true
	}
	m.version = fmt.Sprintf("%x", sha256.Sum256(data))
	return m, nil
}

// Read a bounded private regular file through pinned directory descriptors.
// Only a missing project.json in an existing project folder is optional.
func readManifest(dir, id string) (projectManifest, error) {
	var zero projectManifest
	if !storableProjectID.MatchString(id) || !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return zero, errManifest
	}
	fd, err := syscall.Open("/", syscall.O_DIRECTORY|syscall.O_CLOEXEC|syscall.O_RDONLY, 0)
	if err != nil {
		return zero, err
	}
	defer func() { syscall.Close(fd) }()
	parts := strings.Split(strings.TrimPrefix(filepath.Join(dir, id), "/"), "/")
	for i, part := range parts {
		next, err := syscall.Openat(fd, part, syscall.O_NOFOLLOW|syscall.O_DIRECTORY|syscall.O_CLOEXEC|syscall.O_RDONLY, 0)
		if err != nil {
			return zero, fmt.Errorf("manifest directory: %w", errManifest)
		}
		syscall.Close(fd)
		fd = next
		if i >= len(parts)-2 {
			var st syscall.Stat_t
			if syscall.Fstat(fd, &st) != nil || st.Uid != uint32(os.Getuid()) || st.Mode&0077 != 0 {
				return zero, errManifest
			}
		}
	}
	file, err := syscall.Openat(fd, "project.json", syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return zero, err
	}
	f := os.NewFile(uintptr(file), "project.json")
	defer f.Close()
	var before, after syscall.Stat_t
	if syscall.Fstat(file, &before) != nil || before.Mode&syscall.S_IFMT != syscall.S_IFREG || before.Uid != uint32(os.Getuid()) || before.Nlink != 1 || before.Mode&0077 != 0 || before.Size > projectrecords.MaxRecordBytes {
		return zero, errManifest
	}
	b, err := io.ReadAll(io.LimitReader(f, projectrecords.MaxRecordBytes+1))
	if err != nil || int64(len(b)) != before.Size || syscall.Fstat(file, &after) != nil || before.Ctim != after.Ctim || before.Mtim != after.Mtim {
		return zero, errManifest
	}
	return parseManifest(id, b)
}

// loadProjects reads registry declarations only. It never probes an original
// or treats targets.json as an asset declaration.
func loadProjects(dir string) (map[string]projectManifest, error) {
	if err := checkPrivateDir(dir); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	projects := map[string]projectManifest{}
	for _, entry := range entries {
		id := entry.Name()
		if entry.Type().IsRegular() {
			continue
		}
		if !storableProjectID.MatchString(id) {
			return nil, errManifest
		}
		m, err := readManifest(dir, id)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("project %s: %w", id, err)
		}
		projects[id] = m
	}
	// Compare only explicitly bound assets. Unrelated projects can use
	// local root names without granting authority over another location.
	byPath := map[string]string{}
	byAsset := map[string]string{}
	for _, m := range projects {
		roots := map[string]string{}
		for _, root := range m.Roots {
			roots[root.ID] = root.Locator
		}
		for _, a := range m.Permissions.Assets {
			path := filepath.Join(roots[a.Root], a.Path)
			binding := a.Root + "\x00" + a.Path + "\x00" + path
			if prior, ok := byAsset[a.ID]; ok && prior != binding {
				return nil, fmt.Errorf("%w: asset has conflicting locations", errManifest)
			}
			if prior, ok := byPath[path]; ok && prior != a.ID {
				return nil, fmt.Errorf("%w: location has conflicting asset identities", errManifest)
			}
			byAsset[a.ID] = binding
			byPath[path] = a.ID
		}
	}
	return projects, nil
}

func CheckProjectManifests(dir string) (int, error) {
	projects, err := loadProjects(dir)
	return len(projects), err
}
