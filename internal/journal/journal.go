// Package journal stores durable idempotency records in append-only JSONL.
package journal

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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

type Journal struct {
	path string
}

func Open(path string) (*Journal, error) {
	if path == "" {
		return nil, errors.New("empty journal path")
	}
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return nil, err
	}
	return &Journal{path: abs}, nil
}

func Digest(request []byte) string {
	sum := sha256.Sum256(request)
	return hex.EncodeToString(sum[:])
}

func (j *Journal) Begin(key, digest string) (Record, bool, error) {
	if key == "" || digest == "" {
		return Record{}, false, errors.New("idempotency key and digest required")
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
	rec.State = "completed"
	rec.Result = append(json.RawMessage(nil), result...)
	rec.UpdatedAt = time.Now().UTC()
	return rec, appendRecord(f, rec)
}

func (j *Journal) lock() (*os.File, func(), error) {
	lf, err := os.OpenFile(j.path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, nil, err
	}
	if err := syscall.Flock(int(lf.Fd()), syscall.LOCK_EX); err != nil {
		lf.Close()
		return nil, nil, err
	}
	f, err := os.OpenFile(j.path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		syscall.Flock(int(lf.Fd()), syscall.LOCK_UN)
		lf.Close()
		return nil, nil, err
	}
	if _, err := f.Seek(0, 2); err != nil {
		f.Close()
		syscall.Flock(int(lf.Fd()), syscall.LOCK_UN)
		lf.Close()
		return nil, nil, err
	}
	unlock := func() {
		f.Close()
		syscall.Flock(int(lf.Fd()), syscall.LOCK_UN)
		lf.Close()
	}
	return f, unlock, nil
}

func read(f *os.File) (map[string]Record, error) {
	if _, err := f.Seek(0, 0); err != nil {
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
		if rec.Key == "" || rec.RequestDigest == "" {
			return nil, errors.New("invalid journal record")
		}
		latest[rec.Key] = rec
	}
	if err := scan.Err(); err != nil {
		return nil, err
	}
	_, err := f.Seek(0, 2)
	return latest, err
}

func appendRecord(f *os.File, rec Record) error {
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("sync journal: %w", err)
	}
	return nil
}
