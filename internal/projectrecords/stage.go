// Package projectrecords creates immutable review submissions without applying project-file changes.
package projectrecords

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const SubmissionSchemaVersion = "0.2"
const MaxSubmissionManifestBytes = 64 << 10

var ErrNoChange = errors.New("candidate content is identical to the current source")

type StageRequest struct {
	ProjectID        string
	TaskID           string
	ActorID          string
	AuthorityVersion string
	Source           SourceDeclaration
	Candidate        []byte
	CreatedAt        time.Time
}

type SubmissionManifest struct {
	SchemaVersion        string    `json:"schema_version"`
	SubmissionID         string    `json:"submission_id"`
	ProjectID            string    `json:"project_id"`
	TaskID               string    `json:"task_id"`
	ActorID              string    `json:"actor_id"`
	SourceID             string    `json:"source_id"`
	SourceKind           string    `json:"source_kind"`
	RootID               string    `json:"root_id"`
	RelativePath         string    `json:"relative_path"`
	BaseVersion          string    `json:"base_version"`
	BaseAuthorityVersion string    `json:"base_authority_version"`
	BaseDigest           string    `json:"base_digest"`
	CandidateVersion     string    `json:"candidate_version"`
	CandidateDigest      string    `json:"candidate_digest"`
	CandidateSize        int64     `json:"candidate_size"`
	CandidateFile        string    `json:"candidate_file"`
	State                string    `json:"state"`
	CreatedAt            time.Time `json:"created_at"`
}

type StagedSubmission struct {
	Manifest      SubmissionManifest
	DirectoryPath string
	CandidatePath string
}

// StageUpdate rechecks the base source version and writes a separate, create-only
// submission under the private staging root. It never writes to the source project.
func StageUpdate(ctx context.Context, loader *Loader, stagingRoot string, request StageRequest) (StagedSubmission, error) {
	if strings.TrimSpace(request.ProjectID) == "" || strings.TrimSpace(request.TaskID) == "" ||
		strings.TrimSpace(request.ActorID) == "" || request.CreatedAt.IsZero() {
		return StagedSubmission{}, errors.New("staged update requires project, task, actor and timestamp")
	}
	if request.Source.ExpectedVersion == "" || request.Source.ExpectedDigest == "" {
		return StagedSubmission{}, errors.New("staged update requires the exact base source version and digest")
	}
	if len(request.Candidate) > int(MaxRecordBytes) {
		return StagedSubmission{}, fmt.Errorf("candidate exceeds the %d byte limit", MaxRecordBytes)
	}
	current, err := loader.Load(ctx, request.Source)
	if err != nil {
		return StagedSubmission{}, fmt.Errorf("revalidate source before staging: %w", err)
	}
	candidateHash := sha256.Sum256(request.Candidate)
	candidateDigest := hex.EncodeToString(candidateHash[:])
	if candidateDigest == current.Digest {
		return StagedSubmission{}, ErrNoChange
	}
	root, rootPath, err := openPrivateStageRoot(stagingRoot)
	if err != nil {
		return StagedSubmission{}, err
	}
	defer root.Close()

	id, err := newSubmissionID()
	if err != nil {
		return StagedSubmission{}, err
	}
	dirName := "submission-" + id
	if err := syscall.Mkdirat(int(root.Fd()), dirName, 0o700); err != nil {
		return StagedSubmission{}, fmt.Errorf("create staged submission directory: %w", err)
	}
	dirFD, err := syscall.Openat(int(root.Fd()), dirName, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		_ = os.Remove(filepath.Join(rootPath, dirName))
		return StagedSubmission{}, err
	}
	submissionDir := os.NewFile(uintptr(dirFD), filepath.Join(rootPath, dirName))
	defer submissionDir.Close()

	authorityVersion := request.AuthorityVersion
	if authorityVersion == "" {
		authorityVersion = current.Version
	}
	if strings.TrimSpace(authorityVersion) != authorityVersion {
		_ = os.RemoveAll(filepath.Join(rootPath, dirName))
		return StagedSubmission{}, errors.New("base authority version is not canonical")
	}
	manifest := SubmissionManifest{
		SchemaVersion:        SubmissionSchemaVersion,
		SubmissionID:         id,
		ProjectID:            request.ProjectID,
		TaskID:               request.TaskID,
		ActorID:              request.ActorID,
		SourceID:             current.ID,
		SourceKind:           current.Kind,
		RootID:               current.RootID,
		RelativePath:         current.RelativePath,
		BaseVersion:          current.Version,
		BaseAuthorityVersion: authorityVersion,
		BaseDigest:           current.Digest,
		CandidateVersion:     "sha256:" + candidateDigest,
		CandidateDigest:      candidateDigest,
		CandidateSize:        int64(len(request.Candidate)),
		CandidateFile:        "candidate.bin",
		State:                "staged",
		CreatedAt:            request.CreatedAt.UTC(),
	}
	if err := validateSubmissionManifest(manifest); err != nil {
		_ = os.RemoveAll(filepath.Join(rootPath, dirName))
		return StagedSubmission{}, err
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		_ = os.RemoveAll(filepath.Join(rootPath, dirName))
		return StagedSubmission{}, err
	}
	if err := writeFileAt(dirFD, manifest.CandidateFile, request.Candidate); err != nil {
		_ = os.RemoveAll(filepath.Join(rootPath, dirName))
		return StagedSubmission{}, err
	}
	if err := writeFileAt(dirFD, "manifest.json", manifestBytes); err != nil {
		_ = os.RemoveAll(filepath.Join(rootPath, dirName))
		return StagedSubmission{}, err
	}
	if err := submissionDir.Sync(); err != nil {
		_ = os.RemoveAll(filepath.Join(rootPath, dirName))
		return StagedSubmission{}, fmt.Errorf("sync staged submission directory: %w", err)
	}
	if err := root.Sync(); err != nil {
		_ = os.RemoveAll(filepath.Join(rootPath, dirName))
		return StagedSubmission{}, fmt.Errorf("sync staging root: %w", err)
	}
	return StagedSubmission{
		Manifest:      manifest,
		DirectoryPath: filepath.Join(rootPath, dirName),
		CandidatePath: filepath.Join(rootPath, dirName, manifest.CandidateFile),
	}, nil
}

// ReadSubmission verifies a staged candidate before it is shown to a reviewer.
func ReadSubmission(stagingRoot, submissionID string) (StagedSubmission, []byte, error) {
	if len(submissionID) != 32 {
		return StagedSubmission{}, nil, errors.New("invalid submission ID")
	}
	if _, err := hex.DecodeString(submissionID); err != nil {
		return StagedSubmission{}, nil, errors.New("invalid submission ID")
	}
	root, rootPath, err := openPrivateStageRoot(stagingRoot)
	if err != nil {
		return StagedSubmission{}, nil, err
	}
	defer root.Close()
	dirName := "submission-" + submissionID
	dirFD, err := syscall.Openat(int(root.Fd()), dirName, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return StagedSubmission{}, nil, err
	}
	dir := os.NewFile(uintptr(dirFD), filepath.Join(rootPath, dirName))
	defer dir.Close()
	dirInfo, err := dir.Stat()
	if err != nil {
		return StagedSubmission{}, nil, err
	}
	if !dirInfo.IsDir() {
		return StagedSubmission{}, nil, errors.New("submission path is not a directory")
	}
	if err := requirePrivateStageOwner(dirInfo); err != nil {
		return StagedSubmission{}, nil, fmt.Errorf("unsafe submission directory: %w", err)
	}

	manifestBytes, err := readFileAt(dirFD, "manifest.json", MaxSubmissionManifestBytes)
	if err != nil {
		return StagedSubmission{}, nil, err
	}
	var manifest SubmissionManifest
	decoder := json.NewDecoder(bytes.NewReader(manifestBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return StagedSubmission{}, nil, fmt.Errorf("decode staged submission manifest: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return StagedSubmission{}, nil, errors.New("submission manifest must contain exactly one JSON value")
	}
	if err := validateSubmissionManifest(manifest); err != nil {
		return StagedSubmission{}, nil, err
	}
	if manifest.SubmissionID != submissionID {
		return StagedSubmission{}, nil, errors.New("submission directory and manifest IDs do not match")
	}
	candidate, err := readFileAt(dirFD, manifest.CandidateFile, MaxRecordBytes)
	if err != nil {
		return StagedSubmission{}, nil, err
	}
	hash := sha256.Sum256(candidate)
	digest := hex.EncodeToString(hash[:])
	if int64(len(candidate)) != manifest.CandidateSize || digest != manifest.CandidateDigest {
		return StagedSubmission{}, nil, errors.New("staged candidate size or digest mismatch")
	}
	return StagedSubmission{
		Manifest:      manifest,
		DirectoryPath: filepath.Join(rootPath, dirName),
		CandidatePath: filepath.Join(rootPath, dirName, manifest.CandidateFile),
	}, candidate, nil
}

func openPrivateStageRoot(path string) (*os.File, string, error) {
	if strings.TrimSpace(path) == "" {
		return nil, "", errors.New("empty staging root path")
	}
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return nil, "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, "", err
	}
	if resolved != abs {
		return nil, "", fmt.Errorf("%w: staging root resolves through a symlink", ErrUnsafePath)
	}
	fd, err := syscall.Open(abs, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, "", err
	}
	root := os.NewFile(uintptr(fd), abs)
	info, err := root.Stat()
	if err != nil {
		root.Close()
		return nil, "", err
	}
	if !info.IsDir() {
		root.Close()
		return nil, "", errors.New("staging root is not a directory")
	}
	if err := requirePrivateStageOwner(info); err != nil {
		root.Close()
		return nil, "", err
	}
	return root, abs, nil
}

func requirePrivateStageOwner(info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("cannot verify staging root owner on this platform")
	}
	if stat.Uid != uint32(os.Getuid()) {
		return errors.New("staging root is not owned by the current user")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return errors.New("staging root must have private permissions (mode 0700)")
	}
	return nil
}

func writeFileAt(dirFD int, name string, content []byte) error {
	fd, err := syscall.Openat(dirFD, name, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return err
	}
	file := os.NewFile(uintptr(fd), name)
	var writeErr error
	for len(content) > 0 {
		var n int
		n, writeErr = file.Write(content)
		if writeErr != nil {
			break
		}
		if n == 0 {
			writeErr = io.ErrShortWrite
			break
		}
		content = content[n:]
	}
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func readFileAt(dirFD int, name string, limit int64) ([]byte, error) {
	fd, err := syscall.Openat(dirFD, name, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), name)
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("staged submission member is not a bounded regular file")
	}
	if err := requirePrivateStageMember(info); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("staged submission member exceeds size limit")
	}
	return data, nil
}

func requirePrivateStageMember(info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("cannot verify staged file owner on this platform")
	}
	if stat.Uid != uint32(os.Getuid()) {
		return errors.New("staged file is not owned by the current user")
	}
	if info.Mode().Perm()&0o077 != 0 || info.Mode().Perm()&0o400 == 0 {
		return errors.New("staged file must be owner-readable and private")
	}
	return nil
}

func newSubmissionID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func validateSubmissionManifest(manifest SubmissionManifest) error {
	if manifest.SchemaVersion != SubmissionSchemaVersion ||
		len(manifest.SubmissionID) != 32 || strings.TrimSpace(manifest.ProjectID) == "" ||
		strings.TrimSpace(manifest.TaskID) == "" || strings.TrimSpace(manifest.ActorID) == "" ||
		strings.TrimSpace(manifest.SourceID) == "" || !validRecordKind(manifest.SourceKind) ||
		strings.TrimSpace(manifest.RootID) == "" || manifest.RelativePath == "" ||
		manifest.BaseVersion != "sha256:"+manifest.BaseDigest || !validDigest(manifest.BaseDigest) ||
		manifest.BaseAuthorityVersion == "" || strings.TrimSpace(manifest.BaseAuthorityVersion) != manifest.BaseAuthorityVersion ||
		manifest.CandidateVersion != "sha256:"+manifest.CandidateDigest ||
		!validDigest(manifest.CandidateDigest) || manifest.CandidateSize < 0 ||
		manifest.CandidateSize > MaxRecordBytes || manifest.CandidateFile != "candidate.bin" ||
		manifest.State != "staged" || manifest.CreatedAt.IsZero() {
		return errors.New("staged submission manifest is invalid")
	}
	if strings.ToLower(manifest.SubmissionID) != manifest.SubmissionID {
		return errors.New("staged submission ID must be lowercase hexadecimal")
	}
	if _, err := hex.DecodeString(manifest.SubmissionID); err != nil {
		return errors.New("staged submission ID must be lowercase hexadecimal")
	}
	if _, err := cleanRelativePath(manifest.RelativePath); err != nil {
		return err
	}
	return nil
}
