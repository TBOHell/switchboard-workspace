package core

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectcontext"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

// TextReference is trusted Core configuration for one resolved non-Git
// location. Never construct it from a client path or a sandbox run target.
type TextReference struct {
	ProjectID string
	Root      projectrecords.Root
	Source    projectcontext.SourceMetadata
}

// ResourceID binds both approvals to the exact declaration, including
// its authority version. file.read does not accept a configuration digest.
func (r TextReference) ResourceID() (string, error) {
	d := r.Source.Declaration
	fields := []string{r.ProjectID, r.Root.ID, r.Root.Path, d.ID, d.RelativePath, r.Source.AuthorityVersion}
	for _, v := range fields {
		if !utf8.ValidString(v) || v == "" || v == "*" || strings.TrimSpace(v) != v || strings.ContainsRune(v, 0) {
			return "", errors.New("invalid reference binding")
		}
	}
	if d.Kind != "referenced-text" || d.RootID != r.Root.ID || !filepath.IsAbs(r.Root.Path) || filepath.Clean(r.Root.Path) != r.Root.Path || r.Root.Path == "/" || !fs.ValidPath(d.RelativePath) || d.RelativePath == "." {
		return "", errors.New("expected a declared relative text source under a canonical root")
	}
	return fmt.Sprintf("referenced-text:%x", sha256.Sum256([]byte(strings.Join(fields, "\x00")))), nil
}

// ReferencePermissions retrieves current grants for the authenticated
// caller's managed session. Core checks again before publishing a revision.
type ReferencePermissions interface {
	ReferenceSession(context.Context) (agentops.SessionLifecycle, []agentops.PermissionGrant, error)
}

func (s Sessions) RegisterText(ctx context.Context, registry *library.Registry, r TextReference, permissions ReferencePermissions, expected library.AssetID, sequence uint64) (library.Revision, error) {
	var zero library.Revision
	id, err := r.ResourceID()
	if err != nil {
		return zero, err
	}
	if registry == nil || permissions == nil {
		return zero, ErrNotAuthorized
	}
	var sessionID string
	authorize := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		session, grants, err := permissions.ReferenceSession(ctx)
		if err != nil {
			return err
		}
		if sessionID == "" {
			sessionID = session.SessionID
		}
		for kind, op := range map[string]agentops.PermissionOperation{"file": agentops.PermissionFileRead, "asset": agentops.PermissionAssetWrite} {
			decision, err := agentops.ResolvePermission(session, grants, agentops.AuthorizationRequest{SessionID: sessionID, ProjectID: r.ProjectID, Resource: agentops.PermissionResource{Kind: kind, ID: id}, Operation: op, At: time.Now()})
			if err != nil {
				return err
			}
			if !decision.Allowed {
				return ErrNotAuthorized
			}
		}
		return ctx.Err()
	}
	if err := authorize(); err != nil {
		return zero, err
	}
	if err := s.AdmitOriginal(r.Root.Path); err != nil {
		return zero, err
	}
	d := r.Source.Declaration
	path := filepath.Join(r.Root.Path, d.RelativePath)
	first, err := captureText(path, r)
	if err != nil {
		return zero, err
	}
	if err := authorize(); err != nil {
		return zero, err
	}
	last, err := captureText(path, r)
	if err != nil {
		return zero, err
	}
	if _, err := library.ConfirmPackage(first, last); err != nil {
		return zero, errors.Join(projectrecords.ErrStaleSource, err)
	}
	if err := authorize(); err != nil {
		return zero, err
	}
	member := last.Members[0]
	if err := verifyTextPath(path, member.FileVersion); err != nil {
		return zero, err
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	return registry.RegisterForProject(r.ProjectID, library.Observation{
		Location: library.Location{RootID: r.Root.ID, RelativePath: d.RelativePath},
		SHA256:   member.SHA256, Size: member.Size, ObservedAt: last.CheckedAt,
	}, expected, sequence)
}

func textVersion(st syscall.Stat_t) string {
	return fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d", st.Dev, st.Ino, st.Size, st.Mtim.Sec, st.Mtim.Nsec, st.Ctim.Sec, st.Ctim.Nsec)
}

func verifyTextPath(path, version string) error {
	fd, st, err := pinText(path)
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	if textVersion(st) != version {
		return projectrecords.ErrStaleSource
	}
	return nil
}

func captureText(path string, r TextReference) (library.PackagePass, error) {
	pass, _, err := readReferenceText(path, r)
	return pass, err
}

// Keep verified bytes and file evidence from the same pinned read.
func readReferenceText(path string, r TextReference) (library.PackagePass, []byte, error) {
	var zero library.PackagePass
	fd, before, err := pinText(path)
	if err != nil {
		return zero, nil, err
	}
	defer syscall.Close(fd)
	f, err := os.Open(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		return zero, nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, projectrecords.MaxRecordBytes+1))
	if err != nil {
		return zero, nil, err
	}
	if int64(len(data)) != before.Size || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return zero, nil, errors.New("unstable or invalid text")
	}
	sum := sha256.Sum256(data)
	d := r.Source.Declaration
	digest := fmt.Sprintf("%x", sum)
	if d.ExpectedDigest != "" && d.ExpectedDigest != digest || d.ExpectedVersion != "" && d.ExpectedVersion != "sha256:"+digest {
		return zero, nil, projectrecords.ErrStaleSource
	}
	version := textVersion(before)
	if err := verifyTextPath(path, version); err != nil {
		return zero, nil, err
	}
	return library.PackagePass{RootID: r.Root.ID, SaveBoundary: "explicit-text", CheckedAt: time.Now().UTC(),
		Members: []library.MemberEvidence{{Path: d.RelativePath, Role: "primary", Required: true, State: library.Present, Size: before.Size, SHA256: sum, FileVersion: version}},
	}, data, nil
}

// Walk from / without following even intermediate symlinks. Pin the
// leaf with O_PATH before opening for reading to avoid device/FIFO opens.
func pinText(path string) (int, syscall.Stat_t, error) {
	const oPath = 0x200000
	var st syscall.Stat_t
	fd, err := syscall.Open("/", oPath|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, st, err
	}
	defer func() {
		if fd >= 0 {
			syscall.Close(fd)
		}
	}()
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		next, err := syscall.Openat(fd, part, oPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if err != nil {
			return -1, st, err
		}
		syscall.Close(fd)
		fd = next
	}
	if err := syscall.Fstat(fd, &st); err != nil {
		return -1, st, err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Nlink != 1 || st.Size < 0 || st.Size > projectrecords.MaxRecordBytes {
		return -1, st, errors.New("expected one bounded regular file without aliases")
	}
	result := fd
	fd = -1
	return result, st, nil
}
