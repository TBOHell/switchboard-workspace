// Package projectrecords loads explicitly declared project records without scanning or following symlinks.
package projectrecords

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const MaxRecordBytes int64 = 1 << 20

var (
	ErrStaleSource = errors.New("project record changed since its expected version")
	ErrUnsafePath  = errors.New("unsafe project record path")
)

type Root struct {
	ID   string
	Path string
}

type SourceDeclaration struct {
	ID              string
	Kind            string
	RootID          string
	RelativePath    string
	ExpectedVersion string
	ExpectedDigest  string
}

type LoadedRecord struct {
	ID           string
	Kind         string
	RootID       string
	RelativePath string
	Locator      string
	Version      string
	Digest       string
	Size         int64
	ModifiedAt   time.Time
	LoadedAt     time.Time
	Content      []byte
}

type rootHandle struct {
	path string
	file *os.File
}

// Loader pins declared roots with open directory descriptors. Close the loader
// when the project context is released. Calls to Close must not race with Load.
type Loader struct {
	mu       sync.RWMutex
	roots    map[string]rootHandle
	maxBytes int64
	closed   bool
}

func NewLoader(roots []Root, maxBytes int64) (*Loader, error) {
	if len(roots) == 0 {
		return nil, errors.New("at least one project record root is required")
	}
	if maxBytes <= 0 {
		maxBytes = MaxRecordBytes
	}
	if maxBytes > MaxRecordBytes {
		return nil, fmt.Errorf("record limit cannot exceed %d bytes", MaxRecordBytes)
	}
	loader := &Loader{roots: make(map[string]rootHandle, len(roots)), maxBytes: maxBytes}
	for _, root := range roots {
		if strings.TrimSpace(root.ID) == "" || strings.TrimSpace(root.Path) == "" {
			loader.Close()
			return nil, errors.New("record roots require an ID and path")
		}
		if _, exists := loader.roots[root.ID]; exists {
			loader.Close()
			return nil, fmt.Errorf("duplicate project record root ID %q", root.ID)
		}
		abs, err := filepath.Abs(filepath.Clean(root.Path))
		if err != nil {
			loader.Close()
			return nil, err
		}
		resolved, err := filepath.EvalSymlinks(abs)
		if err != nil {
			loader.Close()
			return nil, fmt.Errorf("resolve record root %q: %w", root.ID, err)
		}
		if resolved != abs {
			loader.Close()
			return nil, fmt.Errorf("%w: record root %q resolves through a symlink", ErrUnsafePath, root.ID)
		}
		fd, err := syscall.Open(abs, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if err != nil {
			loader.Close()
			return nil, fmt.Errorf("open record root %q: %w", root.ID, err)
		}
		file := os.NewFile(uintptr(fd), abs)
		info, err := file.Stat()
		if err != nil {
			file.Close()
			loader.Close()
			return nil, err
		}
		if !info.IsDir() {
			file.Close()
			loader.Close()
			return nil, fmt.Errorf("record root %q is not a directory", root.ID)
		}
		if err := requireOwnedPrivateRoot(info); err != nil {
			file.Close()
			loader.Close()
			return nil, fmt.Errorf("unsafe record root %q: %w", root.ID, err)
		}
		loader.roots[root.ID] = rootHandle{path: abs, file: file}
	}
	return loader, nil
}

func (l *Loader) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return nil
	}
	l.closed = true
	var errs []error
	for id, root := range l.roots {
		if err := root.file.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close record root %q: %w", id, err))
		}
		delete(l.roots, id)
	}
	return errors.Join(errs...)
}

func (l *Loader) LoadDeclared(ctx context.Context, declarations []SourceDeclaration) ([]LoadedRecord, error) {
	if len(declarations) == 0 {
		return nil, errors.New("at least one explicit project record declaration is required")
	}
	seen := make(map[string]bool, len(declarations))
	loaded := make([]LoadedRecord, 0, len(declarations))
	for _, declaration := range declarations {
		if seen[declaration.ID] {
			return nil, fmt.Errorf("duplicate declared source ID %q", declaration.ID)
		}
		seen[declaration.ID] = true
		record, err := l.Load(ctx, declaration)
		if err != nil {
			return nil, fmt.Errorf("load declared source %q: %w", declaration.ID, err)
		}
		loaded = append(loaded, record)
	}
	return loaded, nil
}

func (l *Loader) Load(ctx context.Context, declaration SourceDeclaration) (LoadedRecord, error) {
	if l == nil {
		return LoadedRecord{}, errors.New("nil project record loader")
	}
	if ctx == nil {
		return LoadedRecord{}, errors.New("nil load context")
	}
	if strings.TrimSpace(declaration.ID) == "" || !validRecordKind(declaration.Kind) || declaration.RootID == "" {
		return LoadedRecord{}, errors.New("record declaration requires ID, supported kind and root ID")
	}
	if err := validateExpectedVersion(declaration.ExpectedVersion, declaration.ExpectedDigest); err != nil {
		return LoadedRecord{}, err
	}
	components, err := cleanRelativePath(declaration.RelativePath)
	if err != nil {
		return LoadedRecord{}, err
	}
	l.mu.RLock()
	if l.closed {
		l.mu.RUnlock()
		return LoadedRecord{}, errors.New("project record loader is closed")
	}
	root, ok := l.roots[declaration.RootID]
	if !ok {
		l.mu.RUnlock()
		return LoadedRecord{}, fmt.Errorf("unknown project record root %q", declaration.RootID)
	}
	dupFD, err := syscall.Dup(int(root.file.Fd()))
	l.mu.RUnlock()
	if err != nil {
		return LoadedRecord{}, fmt.Errorf("duplicate record root descriptor: %w", err)
	}
	defer syscall.Close(dupFD)

	file, err := openDeclaredFile(dupFD, components, declaration.RelativePath)
	if err != nil {
		return LoadedRecord{}, err
	}
	defer file.Close()

	before, err := file.Stat()
	if err != nil {
		return LoadedRecord{}, err
	}
	if !before.Mode().IsRegular() {
		return LoadedRecord{}, fmt.Errorf("%w: declared source is not a regular file", ErrUnsafePath)
	}
	if before.Size() > l.maxBytes {
		return LoadedRecord{}, fmt.Errorf("record %q exceeds the %d byte limit", declaration.ID, l.maxBytes)
	}
	content, err := readWithContext(ctx, file, l.maxBytes)
	if err != nil {
		return LoadedRecord{}, err
	}
	after, err := file.Stat()
	if err != nil {
		return LoadedRecord{}, err
	}
	if !os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return LoadedRecord{}, errors.New("project record changed while it was being read")
	}
	digestBytes := sha256.Sum256(content)
	digest := hex.EncodeToString(digestBytes[:])
	version := "sha256:" + digest
	if declaration.ExpectedDigest != "" && declaration.ExpectedDigest != digest {
		return LoadedRecord{}, fmt.Errorf("%w: expected digest %s, current digest %s", ErrStaleSource, declaration.ExpectedDigest, digest)
	}
	if declaration.ExpectedVersion != "" && declaration.ExpectedVersion != version {
		return LoadedRecord{}, fmt.Errorf("%w: expected version %s, current version %s", ErrStaleSource, declaration.ExpectedVersion, version)
	}
	return LoadedRecord{
		ID:           declaration.ID,
		Kind:         declaration.Kind,
		RootID:       declaration.RootID,
		RelativePath: declaration.RelativePath,
		Locator:      declaration.RootID + "/" + declaration.RelativePath,
		Version:      version,
		Digest:       digest,
		Size:         int64(len(content)),
		ModifiedAt:   after.ModTime().UTC(),
		LoadedAt:     time.Now().UTC(),
		Content:      content,
	}, nil
}

func openDeclaredFile(rootFD int, components []string, displayPath string) (*os.File, error) {
	currentFD, err := syscall.Dup(rootFD)
	if err != nil {
		return nil, err
	}
	for index, component := range components {
		last := index == len(components)-1
		flags := syscall.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_CLOEXEC
		if last {
			flags |= syscall.O_NONBLOCK
		} else {
			flags |= syscall.O_DIRECTORY
		}
		nextFD, openErr := syscall.Openat(currentFD, component, flags, 0)
		syscall.Close(currentFD)
		if openErr != nil {
			return nil, fmt.Errorf("open declared project record %q: %w", displayPath, openErr)
		}
		if last {
			file := os.NewFile(uintptr(nextFD), displayPath)
			info, statErr := file.Stat()
			if statErr != nil {
				file.Close()
				return nil, statErr
			}
			if !info.Mode().IsRegular() {
				file.Close()
				return nil, fmt.Errorf("%w: declared source is not a regular file", ErrUnsafePath)
			}
			return file, nil
		}
		currentFD = nextFD
	}
	return nil, ErrUnsafePath
}

func readWithContext(ctx context.Context, file *os.File, maxBytes int64) ([]byte, error) {
	var content []byte
	buffer := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := file.Read(buffer)
		if n > 0 {
			if int64(len(content))+int64(n) > maxBytes {
				return nil, fmt.Errorf("project record exceeds the %d byte limit", maxBytes)
			}
			content = append(content, buffer[:n]...)
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return content, nil
}

func cleanRelativePath(value string) ([]string, error) {
	if value == "" || strings.ContainsRune(value, 0) || strings.Contains(value, "\\") || strings.HasPrefix(value, "/") {
		return nil, fmt.Errorf("%w: record path must be a relative slash-separated path", ErrUnsafePath)
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(value)))
	if clean != value || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return nil, fmt.Errorf("%w: record path is not canonical or escapes its root", ErrUnsafePath)
	}
	components := strings.Split(clean, "/")
	for _, component := range components {
		if component == "" || component == "." || component == ".." {
			return nil, fmt.Errorf("%w: invalid path component", ErrUnsafePath)
		}
	}
	return components, nil
}

func validateExpectedVersion(version, digest string) error {
	if digest != "" && !validDigest(digest) {
		return errors.New("expected record digest must be a lowercase SHA-256 value")
	}
	if version != "" {
		if !strings.HasPrefix(version, "sha256:") || !validDigest(strings.TrimPrefix(version, "sha256:")) {
			return errors.New("expected record version must use sha256:<lowercase-digest>")
		}
		if digest != "" && strings.TrimPrefix(version, "sha256:") != digest {
			return errors.New("expected record version and digest disagree")
		}
	}
	return nil
}

func validRecordKind(kind string) bool {
	switch kind {
	case "instruction", "start_card", "decision", "open_question", "route", "handoff", "checkpoint", "task_context":
		return true
	default:
		return false
	}
}

func validDigest(digest string) bool {
	if len(digest) != 64 || strings.ToLower(digest) != digest {
		return false
	}
	decoded, err := hex.DecodeString(digest)
	return err == nil && len(decoded) == sha256.Size
}

func requireOwnedPrivateRoot(info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("cannot verify record root owner on this platform")
	}
	if stat.Uid != uint32(os.Getuid()) {
		return errors.New("record root is not owned by the current user")
	}
	if info.Mode().Perm()&0o022 != 0 {
		return errors.New("record root must not be group/world-writable")
	}
	return nil
}
