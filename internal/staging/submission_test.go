package staging

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

var testCreated = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

func testMeta() Meta {
	return Meta{ID: "sub-1", Revision: 1, Project: "proj-1", Task: "task-1", Session: "sess-1", Actor: "agent-1", Created: testCreated}
}

// drillSubmission builds the drill scenario and returns the folders and the
// sealed submission.
func drillSubmission(t *testing.T) (fakeOverlay, string, Submission) {
	f, lower, s, _ := drillLaunch(t)
	return f, lower, s
}

// drillLaunch is drillSubmission that also returns the launch base, recorded
// before the session's changes were made.
func drillLaunch(t *testing.T) (fakeOverlay, string, Submission, LaunchBase) {
	t.Helper()
	lower, upper := t.TempDir(), t.TempDir()
	write(t, lower, "keep/a", "a\n", 0o644)
	write(t, lower, "redo/old", "r\n", 0o644)
	write(t, lower, "x", "file\n", 0o644)
	symlink(t, lower, "link", "keep/a")
	lb := launchBase(t, lower)
	write(t, upper, "keep/a", "a\nx\n", 0o600)
	write(t, upper, "new/n", "n\n", 0o644)
	write(t, upper, "redo/fresh", "f\n", 0o644)
	write(t, upper, "x/inside", "n\n", 0o644)
	write(t, upper, "link", "", 0o644) // whiteout
	f := fakeOverlay{upper: upper, whiteouts: map[string]bool{"link": true}, opaque: map[string]bool{"redo": true, "x": true}}
	s, err := sealWith(f.reader(lower, Limits{}), lower, testMeta(), lb)
	if err != nil {
		t.Fatal(err)
	}
	return f, lower, s, lb
}

func TestSubmissionRoundTripAndDigest(t *testing.T) {
	_, _, s := drillSubmission(t)
	want := []string{
		"modified file keep/a", "deleted symlink link", "added dir new", "added file new/n",
		"added file redo/fresh", "deleted file redo/old", "deleted file x", "added dir x", "added file x/inside",
	}
	if got := summary(Manifest{Changes: s.Changes}); !reflect.DeepEqual(got, want) {
		t.Fatalf("changes:\n got %q\nwant %q", got, want)
	}
	b, err := s.Encode()
	if err != nil {
		t.Fatal(err)
	}
	back, err := DecodeSubmission(b)
	if err != nil {
		t.Fatal(err)
	}
	d1, _ := s.Digest()
	d2, err := back.Digest()
	if err != nil || d1 != d2 {
		t.Fatalf("digest changed across round trip: %s %s %v", d1, d2, err)
	}
	if _, err := DecodeSubmission(append(b, '\n')); err != nil {
		t.Fatalf("one trailing newline should be accepted: %v", err)
	}

	// Every identity and content field is covered by the digest.
	mutations := map[string]func(*Submission){
		"actor":    func(s *Submission) { s.Actor = "agent-2" },
		"revision": func(s *Submission) { s.Revision = 2 },
		"created":  func(s *Submission) { s.CreatedAt = s.CreatedAt.Add(time.Second) },
		"sha":      func(s *Submission) { s.Changes[3].SHA256 = strings.Repeat("0", 64) },
		"mode":     func(s *Submission) { s.Changes[2].Mode = 0o644 },
		"base":     func(s *Submission) { s.Base[1].Fingerprint = strings.Repeat("1", 64) },
		"launch":   func(s *Submission) { s.LaunchBase = strings.Repeat("2", 64) },
	}
	for name, mutate := range mutations {
		c := s
		c.Changes = append([]Change{}, s.Changes...)
		c.Base = append([]BaseEntry{}, s.Base...)
		mutate(&c)
		d, err := c.Digest()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if d == d1 {
			t.Fatalf("%s: digest did not change", name)
		}
	}
}

func TestNewSubmissionCopiesInputs(t *testing.T) {
	m := Manifest{Changes: []Change{{Path: "a", Kind: Added, Type: Dir, Mode: 0o755}}}
	s, err := NewSubmission(testMeta(), m, launchBase(t, t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	m.Changes[0].Path = "b"
	if s.Changes[0].Path != "a" || s.Base[0].Path != "a" {
		t.Fatal("submission shares slices with its inputs")
	}
}

func TestDecodeSubmissionRefusals(t *testing.T) {
	_, _, s := drillSubmission(t)
	b, err := s.Encode()
	if err != nil {
		t.Fatal(err)
	}
	var generic map[string]any
	if err := json.Unmarshal(b, &generic); err != nil {
		t.Fatal(err)
	}
	generic["extra"] = 1
	withExtra, _ := json.Marshal(generic)
	var indented bytes.Buffer
	_ = json.Indent(&indented, b, "", " ")
	cases := map[string][]byte{
		"unknown field": withExtra,
		"trailing data": append(append([]byte{}, b...), []byte(`{}`)...),
		"not canonical": indented.Bytes(),
		"offset time":   bytes.Replace(b, []byte(`"2026-12-15T10:00:00Z"`), []byte(`"2026-12-15T11:00:00+01:00"`), 1),
		"empty":         nil,
	}
	for name, data := range cases {
		if _, err := DecodeSubmission(data); !errors.Is(err, ErrInvalidSubmission) {
			t.Errorf("%s: got %v, want ErrInvalidSubmission", name, err)
		}
	}
}

func TestSubmissionValidateRefusals(t *testing.T) {
	sha := strings.Repeat("a", 64)
	fp := strings.Repeat("b", 64)
	good := func() Submission {
		return Submission{
			Schema: submissionSchema, ID: "s", Revision: 1, Type: SubmissionType, Project: "p", Task: "t", Session: "x", Actor: "a",
			CreatedAt: testCreated,
			Changes: []Change{
				{Path: "d", Kind: Deleted, Type: File},
				{Path: "d", Kind: Added, Type: Dir, Mode: 0o755},
				{Path: "f", Kind: Modified, Type: File, Mode: 0o644, Size: 3, SHA256: sha},
				{Path: "l", Kind: Added, Type: Symlink, LinkTarget: "f"},
			},
			TotalBytes: 3,
			LaunchBase: strings.Repeat("3", 64),
			Base: []BaseEntry{
				{Path: "d", Present: true, Type: File, Mode: 0o644, Fingerprint: fp},
				{Path: "f", Present: true, Type: File, Mode: 0o644, Fingerprint: fp},
				{Path: "l"},
			},
		}
	}
	if err := good().Validate(); err != nil {
		t.Fatalf("good submission refused: %v", err)
	}
	cases := map[string]func(*Submission){
		"schema":            func(s *Submission) { s.Schema = 1 },
		"type":              func(s *Submission) { s.Type = "git" },
		"empty actor":       func(s *Submission) { s.Actor = "" },
		"control in id":     func(s *Submission) { s.ID = "a\nb" },
		"revision 0":        func(s *Submission) { s.Revision = 0 },
		"zero time":         func(s *Submission) { s.CreatedAt = time.Time{} },
		"local time":        func(s *Submission) { s.CreatedAt = testCreated.In(time.FixedZone("x", 3600)) },
		"nil changes":       func(s *Submission) { s.Changes = nil },
		"dotdot path":       func(s *Submission) { s.Changes[2].Path = "../f"; s.Base[1].Path = "../f" },
		"absolute path":     func(s *Submission) { s.Changes[2].Path = "/f" },
		"unclean path":      func(s *Submission) { s.Changes[2].Path = "f/" },
		"out of order":      func(s *Submission) { s.Changes[2], s.Changes[3] = s.Changes[3], s.Changes[2] },
		"added then delete": func(s *Submission) { s.Changes[0], s.Changes[1] = s.Changes[1], s.Changes[0] },
		"unknown kind":      func(s *Submission) { s.Changes[2].Kind = "renamed" },
		"file without sha":  func(s *Submission) { s.Changes[2].SHA256 = "" },
		"uppercase sha":     func(s *Submission) { s.Changes[2].SHA256 = strings.Repeat("A", 64) },
		"setuid mode":       func(s *Submission) { s.Changes[2].Mode = 0o4755 },
		"deletion content":  func(s *Submission) { s.Changes[0].SHA256 = sha },
		"escaping link":     func(s *Submission) { s.Changes[3].LinkTarget = "../../etc" },
		"absolute link":     func(s *Submission) { s.Changes[3].LinkTarget = "/etc/passwd" },
		"total mismatch":    func(s *Submission) { s.TotalBytes = 4 },
		"base missing":      func(s *Submission) { s.Base = s.Base[:2] },
		"base extra":        func(s *Submission) { s.Base = append(s.Base, BaseEntry{Path: "z"}) },
		"base unsorted":     func(s *Submission) { s.Base[0], s.Base[1] = s.Base[1], s.Base[0] },
		"added but present": func(s *Submission) { s.Base[2] = BaseEntry{Path: "l", Present: true, Type: Symlink, Fingerprint: fp} },
		"modified absent":   func(s *Submission) { s.Base[1] = BaseEntry{Path: "f"} },
		"absent with print": func(s *Submission) { s.Base[2].Fingerprint = fp },
		"base type differs": func(s *Submission) { s.Base[0].Type = Dir },
		"base bad print":    func(s *Submission) { s.Base[1].Fingerprint = "x" },
		"no launch base":    func(s *Submission) { s.LaunchBase = "" },
		"bad launch base":   func(s *Submission) { s.LaunchBase = "launch" },
	}
	for name, mutate := range cases {
		s := good()
		mutate(&s)
		if err := s.Validate(); !errors.Is(err, ErrInvalidSubmission) {
			t.Errorf("%s: got %v, want ErrInvalidSubmission", name, err)
		}
		if _, err := s.Digest(); err == nil {
			t.Errorf("%s: invalid submission produced a digest", name)
		}
	}
}

func TestVerifyContentDetectsTampering(t *testing.T) {
	f, lower, s := drillSubmission(t)
	if err := verifyWith(f.reader(lower, Limits{}), s); err != nil {
		t.Fatalf("untouched changes folder: %v", err)
	}
	cases := map[string]func(t *testing.T, upper string){
		"edited file": func(t *testing.T, upper string) { write(t, upper, "new/n", "N\n", 0o644) },
		"added file":  func(t *testing.T, upper string) { write(t, upper, "new/extra", "e\n", 0o644) },
		"removed":     func(t *testing.T, upper string) { os.Remove(filepath.Join(upper, "redo/fresh")) },
		"chmod":       func(t *testing.T, upper string) { os.Chmod(filepath.Join(upper, "keep/a"), 0o640) },
		"fifo": func(t *testing.T, upper string) {
			if err := syscall.Mkfifo(filepath.Join(upper, "new/p"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, tamper := range cases {
		t.Run(name, func(t *testing.T) {
			f, lower, s := drillSubmission(t)
			tamper(t, f.upper)
			if err := verifyWith(f.reader(lower, Limits{}), s); !errors.Is(err, ErrTampered) {
				t.Fatalf("got %v, want ErrTampered", err)
			}
		})
	}
}

// TestVerifyContentProductionReader runs the exported path (real whiteout and
// xattr probes) over a changes folder that needs neither.
func TestVerifyContentProductionReader(t *testing.T) {
	lower, upper := t.TempDir(), t.TempDir()
	write(t, lower, "a", "a\n", 0o644)
	lb := launchBase(t, lower)
	write(t, upper, "a", "b\n", 0o644)
	write(t, upper, "n/x", "n\n", 0o644)
	s, err := Seal(upper, lower, testMeta(), lb, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyContent(upper, lower, s, Limits{}); err != nil {
		t.Fatal(err)
	}
	write(t, upper, "a", "c\n", 0o644)
	if err := VerifyContent(upper, lower, s, Limits{}); !errors.Is(err, ErrTampered) {
		t.Fatalf("got %v, want ErrTampered", err)
	}
}

func TestApprovalBinding(t *testing.T) {
	_, _, s := drillSubmission(t)
	now := testCreated.Add(time.Hour)
	if _, err := Approve(s, s.Actor, "apply", "proj-1/originals", now, time.Hour); !errors.Is(err, ErrApproval) {
		t.Fatalf("self-approval: got %v", err)
	}
	if _, err := Approve(s, "owner", "apply", "proj-1/originals", now, 0); !errors.Is(err, ErrApproval) {
		t.Fatalf("zero lifetime: got %v", err)
	}
	a, err := Approve(s, "owner", "apply", "proj-1/originals", now, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckApproval(s, a, "apply", "proj-1/originals", now.Add(time.Minute)); err != nil {
		t.Fatalf("valid approval refused: %v", err)
	}

	changed := s
	changed.Changes = append([]Change{}, s.Changes...)
	changed.Changes[3].SHA256 = strings.Repeat("0", 64)
	nextRev := s
	nextRev.Revision = 2
	selfSigned := a
	selfSigned.Reviewer = s.Actor
	cases := []struct {
		name    string
		sub     Submission
		appr    Approval
		op, tgt string
		at      time.Time
	}{
		{"content changed", changed, a, "apply", "proj-1/originals", now},
		{"new revision", nextRev, a, "apply", "proj-1/originals", now},
		{"other operation", s, a, "publish", "proj-1/originals", now},
		{"other target", s, a, "apply", "proj-2/originals", now},
		{"expired", s, a, "apply", "proj-1/originals", now.Add(time.Hour)},
		{"before approval", s, a, "apply", "proj-1/originals", now.Add(-time.Second)},
		{"reviewer is actor", s, selfSigned, "apply", "proj-1/originals", now},
	}
	for _, c := range cases {
		if err := CheckApproval(c.sub, c.appr, c.op, c.tgt, c.at); !errors.Is(err, ErrApproval) {
			t.Errorf("%s: got %v, want ErrApproval", c.name, err)
		}
	}
}

// Inspect returns the submission with stale paths instead of failing, so a
// review can show both; Seal still refuses.
func TestInspectReportsStalePaths(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	got, stale, err := inspectWith(f.reader(lower, Limits{}), lower, testMeta(), lb)
	if err != nil || len(stale) != 0 {
		t.Fatalf("fresh: stale=%v err=%v", stale, err)
	}
	d1, _ := got.Digest()
	d2, _ := s.Digest()
	if d1 != d2 {
		t.Fatal("inspect and seal disagree on the digest")
	}
	write(t, lower, "keep/a", "owner edit\n", 0o644)
	if _, stale, err = inspectWith(f.reader(lower, Limits{}), lower, testMeta(), lb); err != nil || len(stale) != 1 || stale[0] != "keep/a" {
		t.Fatalf("stale: %v %v", stale, err)
	}
	if _, err := sealWith(f.reader(lower, Limits{}), lower, testMeta(), lb); !errors.Is(err, ErrStale) {
		t.Fatalf("seal: %v", err)
	}
}
