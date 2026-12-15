// Package journal stores durable idempotency records in append-only JSONL.
package journal

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

var ErrConflict = errors.New("idempotency key reused with different request")
var ErrAlreadyCompleted = errors.New("operation already completed")

type Record struct {
	Key           string          `json:"key"`
	RequestDigest string          `json:"request_digest"`
	State         string          `json:"state"`
	Result        json.RawMessage `json:"result,omitempty"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type Journal struct{ path string }

func Open(path string) (*Journal, error) {
	if path == "" {
		return nil, errors.New("empty journal path")
	}
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	parent := filepath.Dir(abs)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(parent)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, errors.New("journal parent must be a real directory")
	}
	if err := requireOwner(info); err != nil {
		return nil, fmt.Errorf("unsafe journal parent: %w", err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("journal parent must be private (mode 0700)")
	}
	return &Journal{path: abs}, nil
}

func Digest(request []byte) string {
	sum := sha256.Sum256(request)
	return hex.EncodeToString(sum[:])
}

func (j *Journal) Begin(key, digest string) (Record, bool, error) {
	if key == "" || !validDigest(digest) {
		return Record{}, false, errors.New("idempotency key and 64-character SHA-256 digest required")
	}
	f, unlock, err := j.lock()
	if err != nil {
		return Record{}, false, err
	}
	defer unlock()
	latest, err := read(f)
	if err != nil {
		return Record{}, false, err
	}
	if old, ok := latest[key]; ok {
		if old.RequestDigest != digest {
			return Record{}, false, ErrConflict
		}
		return old, false, nil
	}
	rec := Record{Key: key, RequestDigest: digest, State: "pending", UpdatedAt: time.Now().UTC()}
	return rec, true, appendRecord(f, rec)
}

// Lookup returns the latest record for key without creating one. ok is false
// when no operation with that key was ever begun.
func (j *Journal) Lookup(key string) (Record, bool, error) {
	if key == "" {
		return Record{}, false, errors.New("idempotency key required")
	}
	f, unlock, err := j.lock()
	if err != nil {
		return Record{}, false, err
	}
	defer unlock()
	latest, err := read(f)
	if err != nil {
		return Record{}, false, err
	}
	rec, ok := latest[key]
	return rec, ok, nil
}

func (j *Journal) Complete(key string, result []byte) (Record, error) {
	if key == "" || !json.Valid(result) {
		return Record{}, errors.New("key required and result must be valid JSON")
	}
	f, unlock, err := j.lock()
	if err != nil {
		return Record{}, err
	}
	defer unlock()
	latest, err := read(f)
	if err != nil {
		return Record{}, err
	}
	rec, ok := latest[key]
	if !ok {
		return Record{}, errors.New("operation not found")
	}
	if rec.State == "completed" {
		if string(rec.Result) == string(result) {
			return rec, nil
		}
		return Record{}, ErrAlreadyCompleted
	}
	if rec.State != "pending" {
		return Record{}, errors.New("operation is not pending")
	}
	rec.State = "completed"
	rec.Result = append(json.RawMessage(nil), result...)
	rec.UpdatedAt = time.Now().UTC()
	return rec, appendRecord(f, rec)
}

func (j *Journal) lock() (*os.File, func(), error) {
	lockFile, err := openOwnedFile(j.path+".lock", syscall.O_CREAT|syscall.O_RDWR)
	if err != nil {
		return nil, nil, err
	}
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX); err != nil {
		lockFile.Close()
		return nil, nil, err
	}
	f, err := openOwnedFile(j.path, syscall.O_CREAT|syscall.O_RDWR)
	if err != nil {
		syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
		lockFile.Close()
		return nil, nil, err
	}
	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		f.Close()
		syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
		lockFile.Close()
		return nil, nil, err
	}
	unlock := func() {
		f.Close()
		syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
		lockFile.Close()
	}
	return f, unlock, nil
}

func openOwnedFile(path string, flags int) (*os.File, error) {
	baseFlags := flags | syscall.O_NOFOLLOW | syscall.O_CLOEXEC
	fd, err := syscall.Open(path, baseFlags|syscall.O_EXCL, 0o600)
	created := err == nil
	if errors.Is(err, syscall.EEXIST) {
		fd, err = syscall.Open(path, baseFlags&^syscall.O_CREAT, 0o600)
	}
	if err != nil {
		return nil, fmt.Errorf("open journal file without following symlinks: %w", err)
	}
	f := os.NewFile(uintptr(fd), path)
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, errors.New("journal path must be a regular file")
	}
	if err := requireOwner(info); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return nil, err
	}
	if created {
		dir, err := os.Open(filepath.Dir(path))
		if err != nil {
			f.Close()
			return nil, err
		}
		err = dir.Sync()
		dir.Close()
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("sync journal parent after file creation: %w", err)
		}
	}
	return f, nil
}

func requireOwner(info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("cannot verify owner on this platform")
	}
	if stat.Uid != uint32(os.Getuid()) {
		return errors.New("journal path is not owned by the current user")
	}
	return nil
}

func validDigest(digest string) bool {
	if len(digest) != sha256.Size*2 {
		return false
	}
	decoded, err := hex.DecodeString(digest)
	return err == nil && len(decoded) == sha256.Size
}

func read(f *os.File) (map[string]Record, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > 0 {
		var last [1]byte
		if _, err := f.ReadAt(last[:], info.Size()-1); err != nil {
			return nil, err
		}
		if last[0] != '\n' {
			return nil, errors.New("journal has an incomplete final record")
		}
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	latest := map[string]Record{}
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 1<<20)
	for scan.Scan() {
		var rec Record
		if err := json.Unmarshal(scan.Bytes(), &rec); err != nil {
			return nil, fmt.Errorf("malformed journal record: %w", err)
		}
		if rec.Key == "" || !validDigest(rec.RequestDigest) {
			return nil, errors.New("invalid journal record")
		}
		switch rec.State {
		case "pending":
			if len(rec.Result) != 0 {
				return nil, errors.New("pending journal record contains a result")
			}
		case "completed":
			if !json.Valid(rec.Result) {
				return nil, errors.New("completed journal record has invalid result")
			}
		default:
			return nil, errors.New("journal record has unknown state")
		}
		if old, exists := latest[rec.Key]; exists {
			if old.RequestDigest != rec.RequestDigest || old.State != "pending" || rec.State != "completed" {
				return nil, errors.New("invalid journal state transition")
			}
		}
		latest[rec.Key] = rec
	}
	if err := scan.Err(); err != nil {
		return nil, err
	}
	_, err = f.Seek(0, io.SeekEnd)
	return latest, err
}

func appendRecord(f *os.File, rec Record) error {
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	for len(data) > 0 {
		n, err := f.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("sync journal: %w", err)
	}
	return nil
}
