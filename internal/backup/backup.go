// Package backup creates verified, local backup bundles for Switchboard records.
package backup

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

const (
	manifestName  = "manifest.json"
	formatVersion = 1
	maxFileBytes  = 16 << 20
	maxTotalBytes = 64 << 20
	// maxTrailingBytes bounds the data read after the end-of-archive marker.
	// Tar writers may pad the archive to a record boundary (10240 bytes for
	// GNU tar) with zero bytes; anything longer, or any non-zero byte, is
	// rejected so a crafted bundle cannot force unbounded decompression.
	maxTrailingBytes = 64 << 10
)

type Input struct {
	SourcePath  string
	ArchivePath string
}

type Entry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	Files     []Entry   `json:"files"`
}

type payload struct {
	entry Entry
	data  []byte
}

func Create(destination string, inputs []Input) error {
	return create(destination, inputs, nil, nil)
}

// CreateChecked binds capture to an independently prepared inventory.
// The caller coordinates writers and decides which authoritative records belong.
func CreateChecked(destination string, inputs []Input, expected []Entry) error {
	if len(expected) == 0 {
		return errors.New("missing snapshot inventory")
	}
	return create(destination, inputs, expected, nil)
}

func checkInventory(files, expected []Entry) error {
	if len(files) != len(expected) {
		return errors.New("snapshot coverage mismatch")
	}
	remaining := make(map[string]Entry, len(files))
	for _, f := range files {
		remaining[f.Path] = f
	}
	for _, e := range expected {
		if got, ok := remaining[e.Path]; !ok || got != e {
			return errors.New("unexpected or missing snapshot content")
		}
		delete(remaining, e.Path)
	}
	return nil
}

// SealChecked sends the compressed archive directly through a caller-supplied
// encryption writer. Close must finalize authentication without closing dst.
func SealChecked(destination string, inputs []Input, expected []Entry, seal func(io.Writer) (io.WriteCloser, error)) error {
	if len(expected) == 0 || seal == nil {
		return errors.New("inventory and encryption required")
	}
	return create(destination, inputs, expected, seal)
}

func create(destination string, inputs []Input, expected []Entry, seal func(io.Writer) (io.WriteCloser, error)) error {
	if destination == "" || len(inputs) == 0 {
		return errors.New("backup destination and at least one input are required")
	}
	abs, err := filepath.Abs(filepath.Clean(destination))
	if err != nil {
		return err
	}
	if _, err := os.Lstat(abs); err == nil {
		return errors.New("backup destination already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	items := make([]payload, 0, len(inputs))
	seen := map[string]bool{manifestName: true}
	var total int64
	for _, input := range inputs {
		name, err := cleanArchivePath(input.ArchivePath)
		if err != nil {
			return err
		}
		if seen[name] {
			return fmt.Errorf("duplicate backup path: %s", name)
		}
		seen[name] = true
		data, err := readSource(input.SourcePath)
		if err != nil {
			return err
		}
		total += int64(len(data))
		if total > maxTotalBytes {
			return errors.New("backup exceeds total size limit")
		}
		sum := sha256.Sum256(data)
		items = append(items, payload{entry: Entry{Path: name, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}, data: data})
	}
	manifest := Manifest{Version: formatVersion, CreatedAt: time.Now().UTC()}
	for _, item := range items {
		manifest.Files = append(manifest.Files, item.entry)
	}
	if expected != nil {
		if err := checkInventory(manifest.Files, expected); err != nil {
			return err
		}
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	if _, err := ensureSafeParent(abs); err != nil {
		return err
	}
	f, err := os.OpenFile(abs, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(abs)
		}
	}()
	var dst io.Writer = f
	var encrypted io.WriteCloser
	if seal != nil {
		encrypted, err = seal(f)
		if err != nil {
			return err
		}
		if encrypted == nil {
			return errors.New("missing encryption writer")
		}
		dst = encrypted
	}
	gz := gzip.NewWriter(dst)
	tw := tar.NewWriter(gz)
	write := func(name string, data []byte) error {
		header := &tar.Header{Name: name, Mode: 0o600, Size: int64(len(data)), Typeflag: tar.TypeReg, ModTime: manifest.CreatedAt}
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}
	if err := write(manifestName, manifestBytes); err != nil {
		return err
	}
	for _, item := range items {
		if err := write(item.entry.Path, item.data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	if encrypted != nil {
		if err := encrypted.Close(); err != nil {
			return err
		}
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(abs))
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := dir.Sync(); err != nil {
		return err
	}
	ok = true
	return nil
}

// Restore writes a verified bundle into a new recovery directory. It never merges
// with or overwrites an existing destination.
func Restore(bundlePath, destination string) (Manifest, error) {
	return restore(bundlePath, destination, nil, nil)
}

// RestoreChecked requires a trusted inventory kept independently of the
// archive. Matching the embedded manifest alone cannot detect a partial set.
func RestoreChecked(bundlePath, destination string, expected []Entry) (Manifest, error) {
	if len(expected) == 0 {
		return Manifest{}, errors.New("missing snapshot inventory")
	}
	return restore(bundlePath, destination, expected, nil)
}

// UnsealChecked requires a decryptor that authenticates through end of stream.
// Only a complete verified stream may publish a new recovery directory.
func UnsealChecked(bundlePath, destination string, expected []Entry, unseal func(io.Reader) (io.Reader, error)) (Manifest, error) {
	if len(expected) == 0 || unseal == nil {
		return Manifest{}, errors.New("inventory and decryption required")
	}
	return restore(bundlePath, destination, expected, unseal)
}

func restore(bundlePath, destination string, expected []Entry, unseal func(io.Reader) (io.Reader, error)) (Manifest, error) {
	if bundlePath == "" || destination == "" {
		return Manifest{}, errors.New("bundle and recovery destination are required")
	}
	abs, err := filepath.Abs(filepath.Clean(destination))
	if err != nil {
		return Manifest{}, err
	}
	if _, err := os.Lstat(abs); err == nil {
		return Manifest{}, errors.New("recovery destination already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return Manifest{}, err
	}
	f, err := openRegularNoFollow(bundlePath)
	if err != nil {
		return Manifest{}, err
	}
	defer f.Close()
	var src io.Reader = f
	if unseal != nil {
		src, err = unseal(f)
		if err != nil {
			return Manifest{}, err
		}
		if src == nil {
			return Manifest{}, errors.New("missing decryption reader")
		}
	}
	gz, err := gzip.NewReader(src)
	if err != nil {
		return Manifest{}, err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	h, err := tr.Next()
	if err != nil {
		return Manifest{}, fmt.Errorf("read backup manifest: %w", err)
	}
	if h.Name != manifestName || h.Typeflag != tar.TypeReg || h.Size > 1<<20 {
		return Manifest{}, errors.New("backup manifest must be the first regular archive entry")
	}
	manifestBytes, err := io.ReadAll(io.LimitReader(tr, (1<<20)+1))
	if err != nil || int64(len(manifestBytes)) != h.Size {
		return Manifest{}, errors.New("invalid backup manifest data")
	}
	var manifest Manifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return Manifest{}, err
	}
	if manifest.Version != formatVersion {
		return Manifest{}, fmt.Errorf("unsupported backup format version: %d", manifest.Version)
	}
	entries := make(map[string]Entry, len(manifest.Files))
	for _, entry := range manifest.Files {
		name, err := cleanArchivePath(entry.Path)
		if err != nil {
			return Manifest{}, err
		}
		if name != entry.Path || name == manifestName || entry.Size < 0 || entry.Size > maxFileBytes || len(entry.SHA256) != 64 {
			return Manifest{}, errors.New("invalid manifest entry")
		}
		if _, exists := entries[name]; exists {
			return Manifest{}, errors.New("duplicate manifest entry")
		}
		entries[name] = entry
	}
	if len(entries) == 0 {
		return Manifest{}, errors.New("backup contains no files")
	}
	if expected != nil {
		if err := checkInventory(manifest.Files, expected); err != nil {
			return Manifest{}, err
		}
	}
	parent, err := ensureSafeParent(abs)
	if err != nil {
		return Manifest{}, err
	}
	stage, err := os.MkdirTemp(parent, ".switchboard-restore-*")
	if err != nil {
		return Manifest{}, err
	}
	defer os.RemoveAll(stage)
	seen := map[string]bool{}
	var total int64
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Manifest{}, err
		}
		name, err := cleanArchivePath(h.Name)
		if err != nil {
			return Manifest{}, err
		}
		if name != h.Name {
			return Manifest{}, errors.New("non-canonical archive path")
		}
		entry, ok := entries[name]
		if !ok || seen[name] || h.Typeflag != tar.TypeReg || h.Size != entry.Size {
			return Manifest{}, fmt.Errorf("unexpected or invalid archive entry: %s", h.Name)
		}
		data, err := io.ReadAll(io.LimitReader(tr, maxFileBytes+1))
		if err != nil || int64(len(data)) != entry.Size {
			return Manifest{}, fmt.Errorf("invalid data for archive entry: %s", name)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != entry.SHA256 {
			return Manifest{}, fmt.Errorf("checksum mismatch: %s", name)
		}
		total += int64(len(data))
		if total > maxTotalBytes {
			return Manifest{}, errors.New("restored backup exceeds total size limit")
		}
		target := filepath.Join(stage, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return Manifest{}, err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return Manifest{}, err
		}
		_, writeErr := out.Write(data)
		syncErr := out.Sync()
		closeErr := out.Close()
		if writeErr != nil {
			return Manifest{}, writeErr
		}
		if syncErr != nil {
			return Manifest{}, syncErr
		}
		if closeErr != nil {
			return Manifest{}, closeErr
		}
		seen[name] = true
	}
	if len(seen) != len(entries) {
		return Manifest{}, errors.New("backup is missing one or more manifest files")
	}
	if err := syncDirectories(stage); err != nil {
		return Manifest{}, fmt.Errorf("sync restored directory tree: %w", err)
	}
	if err := verifyTrailingPadding(gz); err != nil {
		return Manifest{}, err
	}
	if _, err := os.Lstat(abs); err == nil {
		return Manifest{}, errors.New("recovery destination appeared during restore")
	} else if !errors.Is(err, os.ErrNotExist) {
		return Manifest{}, err
	}
	if err := os.Rename(stage, abs); err != nil {
		return Manifest{}, err
	}
	if dir, err := os.Open(parent); err == nil {
		syncErr := dir.Sync()
		dir.Close()
		if syncErr != nil {
			return Manifest{}, syncErr
		}
	}
	return manifest, nil
}

func readSource(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("backup source is not a regular file: %s", path)
	}
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, fmt.Errorf("backup source changed while opening: %s", path)
	}
	if opened.Size() > maxFileBytes {
		return nil, fmt.Errorf("backup source exceeds per-file limit: %s", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != opened.Size() || len(data) > maxFileBytes {
		return nil, fmt.Errorf("backup source changed or exceeded size limit while reading: %s", path)
	}
	return data, nil
}

func cleanArchivePath(name string) (string, error) {
	if name == "" || strings.ContainsRune(name, 0) || strings.Contains(name, "\\") || strings.HasPrefix(name, "/") {
		return "", errors.New("invalid archive path")
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(name)))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errors.New("archive path escapes recovery directory")
	}
	return clean, nil
}

func ensureSafeParent(destination string) (string, error) {
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return "", err
	}
	info, err := os.Lstat(parent)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return "", errors.New("backup parent must be a real directory")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Getuid()) {
		return "", errors.New("backup parent must be owned by the current user")
	}
	if info.Mode().Perm()&0o022 != 0 {
		return "", errors.New("backup parent must not be group- or world-writable")
	}
	return parent, nil
}

func syncDirectories(root string) error {
	var dirs []string
	if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	}); err != nil {
		return err
	}
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	for _, path := range dirs {
		dir, err := os.Open(path)
		if err != nil {
			return err
		}
		err = dir.Sync()
		dir.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func openRegularNoFollow(path string) (*os.File, error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, errors.New("backup bundle must be a regular file, not a symlink or special file")
	}
	return f, nil
}

// verifyTrailingPadding reads the rest of the decompressed stream after the
// end-of-archive marker. It accepts at most maxTrailingBytes of zero padding
// and reads to the end of the stream so gzip verifies its checksum and length.
func verifyTrailingPadding(r io.Reader) error {
	buf := make([]byte, 32<<10)
	var n int64
	limited := io.LimitReader(r, maxTrailingBytes+1)
	for {
		m, err := limited.Read(buf)
		for _, b := range buf[:m] {
			if b != 0 {
				return errors.New("backup has unexpected data after the archive")
			}
		}
		n += int64(m)
		if n > maxTrailingBytes {
			return errors.New("backup has too much data after the archive")
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("verify backup compression stream: %w", err)
		}
	}
}
