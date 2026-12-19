package core

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

// textHit locates the first literal match in an authorized revision.
// Line is one-based. Start and End are half-open byte offsets into UTF-8.
// Quoted material remains untrusted data.
type textHit struct {
	Revision         library.Revision
	Line, Start, End int
	Quote            string
}

// findReference is internal only. No IPC operation or implicit owner grants.
// Reopening a result requires the exact revision returned by the initial search.
func (s Sessions) findReference(ctx context.Context, reg *library.Registry, r TextReference, access ReferencePermissions, query string, expected *library.Revision) (textHit, bool, error) {
	var zero textHit
	if len(query) > int(projectrecords.MaxRecordBytes) || !utf8.ValidString(query) || strings.TrimSpace(query) == "" || strings.ContainsAny(query, "\x00\r\n") {
		return zero, false, errors.New("expected a single nonempty text search line")
	}
	rev, data, err := s.currentText(ctx, reg, r, access, expected)
	if err != nil {
		return zero, false, err
	}
	start := bytes.Index(data, []byte(query))
	if start < 0 {
		return zero, false, nil
	}
	return textHit{Revision: rev, Line: 1 + bytes.Count(data[:start], []byte{'\n'}), Start: start, End: start + len(query), Quote: string(data[start : start+len(query)])}, true, nil
}

// inspectReference reauthorizes before reading and verifies all caller-supplied
// offsets. It returns one untrusted line within the caller's byte budget.
func (s Sessions) inspectReference(ctx context.Context, reg *library.Registry, r TextReference, access ReferencePermissions, hit textHit, limit int) (string, error) {
	_, data, err := s.currentText(ctx, reg, r, access, &hit.Revision)
	if err != nil {
		return "", err
	}
	if hit.Start < 0 || hit.End <= hit.Start || hit.End > len(data) || string(data[hit.Start:hit.End]) != hit.Quote || strings.ContainsAny(hit.Quote, "\r\n") || bytes.Count(data[:hit.Start], []byte{'\n'})+1 != hit.Line {
		return "", projectrecords.ErrStaleSource
	}
	from := bytes.LastIndexByte(data[:hit.Start], '\n') + 1
	to := len(data)
	if n := bytes.IndexByte(data[hit.End:], '\n'); n >= 0 {
		to = hit.End + n
	}
	line := bytes.TrimSuffix(data[from:to], []byte{'\r'})
	if len(line) > limit {
		return "", errors.New("source line exceeds excerpt budget")
	}
	return string(line), nil
}

func (s Sessions) currentText(ctx context.Context, reg *library.Registry, r TextReference, access ReferencePermissions, expected *library.Revision) (library.Revision, []byte, error) {
	id, err := r.ResourceID()
	if err != nil || reg == nil || access == nil {
		return library.Revision{}, nil, ErrNotAuthorized
	}
	var sid string
	check := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		session, grants, err := access.ReferenceSession(ctx)
		if err != nil {
			return err
		}
		if sid == "" {
			sid = session.SessionID
		}
		needs := referenceReads(sid, r.ProjectID, id, time.Now())
		for _, need := range needs {
			decision, err := agentops.ResolvePermission(session, grants, need)
			if err != nil || !decision.Allowed {
				return ErrNotAuthorized
			}
		}
		return ctx.Err()
	}
	if err := check(); err != nil {
		return library.Revision{}, nil, err
	}
	d := r.Source.Declaration
	loc := library.Location{RootID: r.Root.ID, RelativePath: d.RelativePath}
	rev, ok := reg.Current(r.ProjectID, loc)
	if !ok {
		return library.Revision{}, nil, ErrNotAuthorized
	}
	if expected != nil && *expected != rev {
		return library.Revision{}, nil, projectrecords.ErrStaleSource
	}
	if err := s.AdmitOriginal(r.Root.Path); err != nil {
		return library.Revision{}, nil, err
	}
	path := filepath.Join(r.Root.Path, d.RelativePath)
	pass, data, readErr := readReferenceText(path, r)
	if err := check(); err != nil {
		return library.Revision{}, nil, err
	}
	if readErr != nil {
		return library.Revision{}, nil, readErr
	}
	m := pass.Members[0]
	if m.SHA256 != rev.Observation.SHA256 || m.Size != rev.Observation.Size {
		return library.Revision{}, nil, projectrecords.ErrStaleSource
	}

	if err := check(); err != nil {
		return library.Revision{}, nil, err
	}
	if err := verifyTextPath(path, m.FileVersion); err != nil {
		return library.Revision{}, nil, err
	}
	if current, ok := reg.Current(r.ProjectID, loc); !ok || current != rev {
		return library.Revision{}, nil, projectrecords.ErrStaleSource
	}
	return rev, data, nil
}
