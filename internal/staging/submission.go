package staging

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"reflect"
	"strings"
	"syscall"
	"time"
)

// SubmissionType identifies a sandbox work-folder submission
// (staging-review-contract section 9).
const SubmissionType = "sandbox-work-folder"

const submissionSchema = 2

// Submission is the immutable record of one sandbox work-folder result: who
// produced it, the change manifest, the launch base it was sealed against
// (by digest) and, for each touched path, the original as it was at launch. Its digest binds review and approval to exactly this content;
// a changed result needs a new revision and a new approval.
type Submission struct {
	Schema     int         `json:"schema"`
	ID         string      `json:"id"`
	Revision   int         `json:"revision"`
	Type       string      `json:"type"`
	Project    string      `json:"project"`
	Task       string      `json:"task"`
	Session    string      `json:"session"`
	Actor      string      `json:"actor"`
	CreatedAt  time.Time   `json:"created_at"`
	Changes    []Change    `json:"changes"`
	TotalBytes int64       `json:"total_bytes"`
	LaunchBase string      `json:"launch_base"`
	Base       []BaseEntry `json:"base"`
}

// Meta is the caller-supplied identity of a submission.
type Meta struct {
	ID       string
	Revision int
	Project  string
	Task     string
	Session  string
	Actor    string
	Created  time.Time
}

// ErrInvalidSubmission wraps every structural problem with a submission
// record, whether built in memory or decoded from storage.
var ErrInvalidSubmission = errors.New("invalid submission")

// ErrTampered means the changes folder no longer matches the submission.
var ErrTampered = errors.New("changes folder does not match the submission")

// ErrApproval means an approval does not authorise this apply.
var ErrApproval = errors.New("approval does not match")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidSubmission, fmt.Sprintf(format, args...))
}

// NewSubmission builds and validates a submission from a manifest and the
// session's launch base. The launch base must belong to the same session,
// project and task. The base of each touched path is taken from the launch
// base; a change that does not fit it (an addition over an original that
// existed at launch, or a change to one that did not) means the originals
// moved on since launch and returns ErrStale. Slices are copied so later
// changes to m do not alter the submission.
func NewSubmission(meta Meta, m Manifest, lb LaunchBase) (Submission, error) {
	lbDigest, err := lb.Digest()
	if err != nil {
		return Submission{}, err
	}
	if lb.Session != meta.Session || lb.Project != meta.Project || lb.Task != meta.Task {
		return Submission{}, invalid("launch base belongs to another session, project or task")
	}
	base, stale := lb.baseFor(m.Changes)
	if len(stale) > 0 {
		return Submission{}, fmt.Errorf("%w since launch: %s", ErrStale, strings.Join(stale, ", "))
	}
	s := Submission{
		Schema:     submissionSchema,
		ID:         meta.ID,
		Revision:   meta.Revision,
		Type:       SubmissionType,
		Project:    meta.Project,
		Task:       meta.Task,
		Session:    meta.Session,
		Actor:      meta.Actor,
		CreatedAt:  meta.Created.UTC().Round(0),
		Changes:    append([]Change{}, m.Changes...),
		TotalBytes: m.TotalBytes,
		LaunchBase: lbDigest,
		Base:       base,
	}
	if err := s.Validate(); err != nil {
		return Submission{}, err
	}
	return s, nil
}

// Seal reads the changes folder and builds the submission against the
// session's launch base, then checks that every original the changes touch
// is still as it was at launch. An original edited after launch, a replaced
// originals folder, or a change that no longer fits the launch state all
// return ErrStale: the result must not be reviewed as if it applied to the
// current originals.
func Seal(upper, originals string, meta Meta, lb LaunchBase, limits Limits) (Submission, error) {
	r := &reader{upper: upper, lower: originals, limits: limits, isWhiteout: isDeviceWhiteout, hasAttr: hasXattr}
	return sealWith(r, originals, meta, lb)
}

func sealWith(r *reader, originals string, meta Meta, lb LaunchBase) (Submission, error) {
	s, stale, err := inspectWith(r, originals, meta, lb)
	if err != nil {
		return Submission{}, err
	}
	if len(stale) > 0 {
		return Submission{}, fmt.Errorf("%w since launch: %s", ErrStale, strings.Join(stale, ", "))
	}
	return s, nil
}

// Inspect builds the submission like Seal, but an original that changed
// since launch does not fail it: those paths are returned as stale, so a
// reviewer can see both the changes and which originals moved on. A
// submission with stale paths cannot be applied; Apply refuses it. A
// replaced or missing originals folder is still an ErrStale error.
func Inspect(upper, originals string, meta Meta, lb LaunchBase, limits Limits) (Submission, []string, error) {
	r := &reader{upper: upper, lower: originals, limits: limits, isWhiteout: isDeviceWhiteout, hasAttr: hasXattr}
	return inspectWith(r, originals, meta, lb)
}

// InspectShared checks each staged file before comparing it to an original.
func InspectShared(upper, originals string, meta Meta, lb LaunchBase, limits Limits, authorize func(string) error) (Submission, []string, error) {
	if authorize == nil {
		return Submission{}, nil, ErrApproval
	}
	r := &reader{upper: upper, lower: originals, limits: limits, isWhiteout: isDeviceWhiteout, hasAttr: hasXattr, authorizeFile: authorize}
	return inspectWith(r, originals, meta, lb)
}

func inspectWith(r *reader, originals string, meta Meta, lb LaunchBase) (Submission, []string, error) {
	if err := lb.Validate(); err != nil {
		return Submission{}, nil, err
	}
	root, err := lb.openLaunchRoot(originals)
	if err != nil {
		return Submission{}, nil, err
	}
	defer syscall.Close(root)
	m, err := r.read()
	if err != nil {
		return Submission{}, nil, err
	}
	s, err := NewSubmission(meta, m, lb)
	if err != nil {
		return Submission{}, nil, err
	}
	stale, err := checkBaseAt(root, s.Base, lb.checkBudget())
	if err != nil {
		return Submission{}, nil, err
	}
	return s, stale, nil
}

// Validate checks that the record is internally consistent: identity fields
// are set, every path is a clean relative path, changes are in manifest
// order, file and symlink fields are well formed, totals add up, and the base
// lists exactly the changed paths with presence matching each change.
func (s Submission) Validate() error {
	if s.Schema != submissionSchema {
		return invalid("unsupported schema %d", s.Schema)
	}
	if s.Type != SubmissionType {
		return invalid("unknown type %q", s.Type)
	}
	for name, v := range map[string]string{"id": s.ID, "project": s.Project, "task": s.Task, "session": s.Session, "actor": s.Actor} {
		if err := checkIdent(v); err != nil {
			return invalid("%s: %v", name, err)
		}
	}
	if s.Revision < 1 {
		return invalid("revision must be at least 1")
	}
	if s.CreatedAt.IsZero() || s.CreatedAt.Location() != time.UTC {
		return invalid("created_at must be a UTC time")
	}
	if s.Changes == nil || s.Base == nil {
		return invalid("changes and base must be present")
	}
	if !isHexDigest(s.LaunchBase) {
		return invalid("launch_base must be a SHA-256 hex digest")
	}

	// Changes: manifest order, at most a deletion then an addition per path.
	var total int64
	kinds := make(map[string][]Change, len(s.Changes))
	for i, c := range s.Changes {
		if err := checkRelPath(c.Path); err != nil {
			return invalid("change %d: %v", i, err)
		}
		if i > 0 {
			p := s.Changes[i-1]
			if p.Path > c.Path || (p.Path == c.Path && !(p.Kind == Deleted && c.Kind == Added)) {
				return invalid("change %d (%s): out of order or duplicated", i, c.Path)
			}
		}
		if err := checkChange(c); err != nil {
			return invalid("%s: %v", c.Path, err)
		}
		if c.Type == File && c.Kind != Deleted {
			total += c.Size
		}
		kinds[c.Path] = append(kinds[c.Path], c)
	}
	if total != s.TotalBytes {
		return invalid("total_bytes %d does not match the files listed (%d)", s.TotalBytes, total)
	}

	// Base: one entry per changed path, sorted, presence matching the change.
	if len(s.Base) != len(kinds) {
		return invalid("base lists %d paths, changes touch %d", len(s.Base), len(kinds))
	}
	for i, b := range s.Base {
		if i > 0 && s.Base[i-1].Path >= b.Path {
			return invalid("base %d (%s): out of order or duplicated", i, b.Path)
		}
		cs, ok := kinds[b.Path]
		if !ok {
			return invalid("base %s: no matching change", b.Path)
		}
		first := cs[0]
		wantPresent := first.Kind != Added
		if b.Present != wantPresent {
			return invalid("base %s: present=%v but the change is %s", b.Path, b.Present, first.Kind)
		}
		if !b.Present {
			if b.Type != "" || b.Mode != 0 || b.Fingerprint != "" {
				return invalid("base %s: an absent original has no type, mode or fingerprint", b.Path)
			}
			continue
		}
		if b.Type != first.Type {
			return invalid("base %s: original is a %s but the change describes a %s", b.Path, b.Type, first.Type)
		}
		if !isHexDigest(b.Fingerprint) {
			return invalid("base %s: fingerprint must be a SHA-256 hex digest", b.Path)
		}
		if b.Mode&^0o777 != 0 {
			return invalid("base %s: mode has bits beyond the permissions", b.Path)
		}
	}
	return nil
}

func checkChange(c Change) error {
	switch c.Kind {
	case Added, Modified, Deleted:
	default:
		return fmt.Errorf("unknown kind %q", c.Kind)
	}
	if c.Mode&^0o777 != 0 {
		return errors.New("mode has bits beyond the permissions")
	}
	if c.Kind == Deleted {
		switch c.Type {
		case File, Dir, Symlink:
		default:
			return fmt.Errorf("unknown type %q", c.Type)
		}
		if c.Mode != 0 || c.Size != 0 || c.SHA256 != "" || c.LinkTarget != "" {
			return errors.New("a deletion carries no content")
		}
		return nil
	}
	switch c.Type {
	case File:
		if c.Size < 0 || !isHexDigest(c.SHA256) || c.LinkTarget != "" {
			return errors.New("a file needs a size and a SHA-256 digest and no link target")
		}
	case Dir:
		if c.Size != 0 || c.SHA256 != "" || c.LinkTarget != "" {
			return errors.New("a directory carries no content")
		}
	case Symlink:
		if c.Mode != 0 || c.Size != 0 || c.SHA256 != "" {
			return errors.New("a symlink carries only its target")
		}
		if err := checkLinkTarget(c.Path, c.LinkTarget); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown type %q", c.Type)
	}
	return nil
}

// checkRelPath accepts clean slash-separated relative paths with no ".."
// component and no unsafe names.
func checkRelPath(p string) error {
	if p == "" || p == "." || path.IsAbs(p) || path.Clean(p) != p {
		return fmt.Errorf("path %q is not a clean relative path", p)
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." {
			return fmt.Errorf("path %q leaves the work folder", p)
		}
		if err := checkName(part); err != nil {
			return fmt.Errorf("path %q: %v", p, err)
		}
	}
	return nil
}

func checkIdent(v string) error {
	if v == "" {
		return errors.New("must be set")
	}
	if len(v) > 256 {
		return errors.New("longer than 256 bytes")
	}
	return checkName(v)
}

func isHexDigest(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil && strings.ToLower(s) == s
}

// Encode returns the canonical JSON form of a valid submission. The digest is
// the SHA-256 of exactly these bytes.
func (s Submission) Encode() ([]byte, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(s)
}

// Digest returns the hex SHA-256 of the canonical encoding.
func (s Submission) Digest() (string, error) {
	b, err := s.Encode()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// DecodeSubmission parses a stored submission. Unknown fields, trailing data
// and any form other than the canonical encoding are refused, so a stored
// record cannot carry content that its digest does not cover.
func DecodeSubmission(data []byte) (Submission, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var s Submission
	if err := dec.Decode(&s); err != nil {
		return Submission{}, invalid("decode: %v", err)
	}
	if dec.More() {
		return Submission{}, invalid("trailing data")
	}
	canon, err := s.Encode()
	if err != nil {
		return Submission{}, err
	}
	if !bytes.Equal(canon, bytes.TrimRight(data, "\n")) {
		return Submission{}, invalid("not in canonical form")
	}
	return s, nil
}

// VerifyContent re-reads the changes folder and fails with ErrTampered unless
// it yields exactly the submission's manifest. Apply calls it after approval
// and immediately before writing.
func VerifyContent(upper, lower string, s Submission, limits Limits) error {
	r := &reader{upper: upper, lower: lower, limits: limits, isWhiteout: isDeviceWhiteout, hasAttr: hasXattr}
	return verifyWith(r, s)
}

func verifyWith(r *reader, s Submission) error {
	if err := s.Validate(); err != nil {
		return err
	}
	m, err := r.read()
	if err != nil {
		if errors.Is(err, ErrRefused) {
			return fmt.Errorf("%w: %v", ErrTampered, err)
		}
		return err
	}
	if m.TotalBytes != s.TotalBytes || !reflect.DeepEqual(m.Changes, s.Changes) {
		return fmt.Errorf("%w: %s", ErrTampered, firstDifference(s.Changes, m.Changes))
	}
	return nil
}

func firstDifference(want, got []Change) string {
	for i := 0; i < len(want) && i < len(got); i++ {
		if want[i] != got[i] {
			return fmt.Sprintf("entry %d: recorded %s %s, found %s %s", i, want[i].Kind, want[i].Path, got[i].Kind, got[i].Path)
		}
	}
	if len(want) != len(got) {
		return fmt.Sprintf("recorded %d changes, found %d", len(want), len(got))
	}
	return "totals differ"
}

// Approval binds a reviewer's decision to one exact submission revision,
// operation and target (staging-review-contract section 5). Target names the
// originals the result may be applied to, as a project-scoped identifier.
type Approval struct {
	SubmissionID string    `json:"submission_id"`
	Revision     int       `json:"revision"`
	Digest       string    `json:"digest"`
	Reviewer     string    `json:"reviewer"`
	Operation    string    `json:"operation"`
	Target       string    `json:"target"`
	ApprovedAt   time.Time `json:"approved_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// Approve records approval of s. The reviewer must not be the submission's
// actor: an agent cannot approve its own result.
func Approve(s Submission, reviewer, operation, target string, now time.Time, ttl time.Duration) (Approval, error) {
	for name, v := range map[string]string{"reviewer": reviewer, "operation": operation, "target": target} {
		if err := checkIdent(v); err != nil {
			return Approval{}, fmt.Errorf("%w: %s: %v", ErrApproval, name, err)
		}
	}
	if reviewer == s.Actor {
		return Approval{}, fmt.Errorf("%w: the submitting actor cannot approve its own submission", ErrApproval)
	}
	if ttl <= 0 {
		return Approval{}, fmt.Errorf("%w: approval needs a positive lifetime", ErrApproval)
	}
	d, err := s.Digest()
	if err != nil {
		return Approval{}, err
	}
	now = now.UTC().Round(0)
	return Approval{
		SubmissionID: s.ID, Revision: s.Revision, Digest: d,
		Reviewer: reviewer, Operation: operation, Target: target,
		ApprovedAt: now, ExpiresAt: now.Add(ttl),
	}, nil
}

// CheckApproval fails with ErrApproval unless a approves exactly s for this
// operation on this target and has not expired at now. It does not check
// the changes folder or the originals; Apply checks those itself.
func CheckApproval(s Submission, a Approval, operation, target string, now time.Time) error {
	d, err := s.Digest()
	if err != nil {
		return err
	}
	switch {
	case a.SubmissionID != s.ID || a.Revision != s.Revision:
		return fmt.Errorf("%w: approval is for %s revision %d", ErrApproval, a.SubmissionID, a.Revision)
	case a.Digest != d:
		return fmt.Errorf("%w: submission content changed since approval", ErrApproval)
	case a.Reviewer == "" || a.Reviewer == s.Actor:
		return fmt.Errorf("%w: no independent reviewer", ErrApproval)
	case a.Operation != operation:
		return fmt.Errorf("%w: approved for operation %q, not %q", ErrApproval, a.Operation, operation)
	case a.Target != target:
		return fmt.Errorf("%w: approved for a different target", ErrApproval)
	case !now.Before(a.ExpiresAt) || now.Before(a.ApprovedAt):
		return fmt.Errorf("%w: approval is not valid at this time", ErrApproval)
	}
	return nil
}
