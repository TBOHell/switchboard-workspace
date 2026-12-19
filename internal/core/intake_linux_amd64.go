package core

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

var errImportReview = errors.New("managed import requires review")

// Internal trial only. The policy must independently authorize reading the
// source and creating this destination, reject Git and overlapping roots,
// and supply only the caller's currently readable duplicate candidates.
type intake struct {
	sessions  Sessions
	registry  *library.Registry
	log       *journal.Journal
	source    TextReference
	target    projectrecords.Root
	authorize func(context.Context, TextReference, projectrecords.Root) (map[library.Location]library.Presence, error)
}

type importPlan struct {
	Device, Inode                                         uint64
	Project, Source, SourceVersion, Resource, Destination string
	Asset                                                 library.AssetID
	Location                                              library.Location
	Size                                                  int64
	SHA256                                                [32]byte
	Duplicates                                            []library.Revision
}

func (p importPlan) digest() string {
	b, _ := json.Marshal(p)
	return journal.Digest(b)
}

func (i intake) preview(ctx context.Context, id library.AssetID) (importPlan, []byte, error) {
	var zero importPlan
	r := i.source
	key, err := r.ResourceID()
	if err != nil || i.registry == nil || i.log == nil || i.authorize == nil || i.target.ID == "" || i.target.ID == r.Root.ID || overlapsRoot(r.Root.Path, i.target.Path) {
		return zero, nil, ErrNotAuthorized
	}
	name := filepath.Base(r.Source.Declaration.RelativePath)
	ext := strings.ToLower(filepath.Ext(name))
	if (ext != ".md" && ext != ".txt") || strings.HasPrefix(name, ".") || strings.TrimSpace(name) != name || strings.IndexFunc(name, func(c rune) bool { return unicode.IsControl(c) || unicode.Is(unicode.Cf, c) }) >= 0 {
		return zero, nil, ErrNotAuthorized
	}
	if err := ctx.Err(); err != nil {
		return zero, nil, err
	}
	view, err := i.authorize(ctx, r, i.target)
	if err != nil {
		return zero, nil, err
	}
	if err = i.sessions.AdmitOriginal(r.Root.Path, i.target.Path); err != nil {
		return zero, nil, err
	}
	root, err := staging.OpenManagedRoot(i.target.Path)
	if err != nil {
		return zero, nil, err
	}
	defer root.Close()
	var st syscall.Stat_t
	if err := syscall.Fstat(int(root.Fd()), &st); err != nil {
		return zero, nil, err
	}
	source := filepath.Join(r.Root.Path, r.Source.Declaration.RelativePath)
	pass, data, err := readReferenceText(source, r)
	if err != nil {
		return zero, nil, err
	}
	m := pass.Members[0]
	if id == (library.AssetID{}) {
		id, err = identity.New()
		if err != nil {
			return zero, nil, err
		}
	}
	if !identity.Valid(id) {
		return zero, nil, ErrNotAuthorized
	}
	loc := library.Location{RootID: i.target.ID, RelativePath: filepath.Join(identity.Text(id), name)}
	obs := library.Observation{Location: loc, SHA256: m.SHA256, Size: m.Size, ObservedAt: time.Now()}
	match, err := i.registry.Assess(r.ProjectID, obs, view, false, true)
	if err != nil {
		return zero, nil, err
	}
	if err := ctx.Err(); err != nil {
		return zero, nil, err
	}
	return importPlan{Device: st.Dev, Inode: st.Ino, Project: r.ProjectID, Source: source, SourceVersion: m.FileVersion, Resource: key, Destination: filepath.Join(i.target.Path, loc.RelativePath), Asset: id, Location: loc, Size: m.Size, SHA256: m.SHA256, Duplicates: match.Candidates}, data, nil
}

// commit requires the exact confirmed preview. An interrupted operation is
// never resumed automatically. The journal stores a private intent before
// publishing any bytes, separate from the registration receipt.
func (i intake) commit(ctx context.Context, p importPlan, confirmed string, distinct bool) (library.Revision, error) {
	var zero library.Revision
	if i.authorize == nil || i.log == nil || i.registry == nil || !identity.Valid(p.Asset) || confirmed != p.digest() || len(p.Duplicates) > 0 && !distinct {
		return zero, ErrNotAuthorized
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if _, err := i.authorize(ctx, i.source, i.target); err != nil {
		return zero, err
	}
	key := "managed/" + identity.Text(p.Asset)
	if rec, ok, err := i.log.Lookup(key); err != nil {
		return zero, err
	} else if ok {
		if rec.RequestDigest != confirmed {
			return zero, journal.ErrConflict
		}
		if rec.State != "completed" {
			return zero, errImportReview
		}
		return i.receipt(p, rec)
	}
	actual, data, err := i.preview(ctx, p.Asset)
	if err != nil {
		return zero, err
	}
	if actual.digest() != confirmed {
		return zero, errImportReview
	}
	root, err := staging.OpenManagedRoot(i.target.Path)
	if err != nil {
		return zero, err
	}
	defer root.Close()
	var st syscall.Stat_t
	if syscall.Fstat(int(root.Fd()), &st) != nil || st.Dev != p.Device || st.Ino != p.Inode {
		return zero, errImportReview
	}
	if _, fresh, err := i.log.Begin(key, confirmed); err != nil {
		return zero, err
	} else if !fresh {
		return zero, errImportReview
	}
	intent := key + "/intent"
	if _, _, err = i.log.Begin(intent, confirmed); err != nil {
		return zero, err
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return zero, err
	}
	if _, err = i.log.Complete(intent, raw); err != nil {
		return zero, err
	}
	check := func() error {
		current, _, err := i.preview(ctx, p.Asset)
		if err != nil {
			return err
		}
		if current.digest() != confirmed {
			return errImportReview
		}
		return nil
	}
	if err = staging.PublishManaged(root, identity.Text(p.Asset), filepath.Base(p.Destination), data, check); err != nil {
		return zero, err
	}
	if err = check(); err != nil {
		return zero, err
	}
	if err = i.verifyCopy(p); err != nil {
		return zero, err
	}
	if err = ctx.Err(); err != nil {
		return zero, err
	}
	rev, err := i.registry.RegisterReserved(p.Project, p.Asset, library.Observation{Location: p.Location, SHA256: p.SHA256, Size: p.Size, ObservedAt: time.Now()})
	if err != nil {
		return zero, err
	}
	raw, err = json.Marshal(rev)
	if err != nil {
		return zero, err
	}
	if _, err = i.log.Complete(key, raw); err != nil {
		return zero, errImportReview
	}
	return rev, nil
}

func (i intake) verifyCopy(p importPlan) error {
	pass, _, err := readReferenceText(p.Destination, TextReference{})
	if err != nil {
		return err
	}
	m := pass.Members[0]
	if m.Size != p.Size || m.SHA256 != p.SHA256 {
		return errImportReview
	}
	return nil
}

func (i intake) receipt(p importPlan, rec journal.Record) (library.Revision, error) {
	var zero, stored library.Revision
	key, err := i.source.ResourceID()
	if err != nil || key != p.Resource || p.Project != i.source.ProjectID || p.Location.RootID != i.target.ID || p.Destination != filepath.Join(i.target.Path, identity.Text(p.Asset), filepath.Base(p.Source)) {
		return zero, ErrNotAuthorized
	}
	current, ok := i.registry.Current(p.Project, p.Location)
	if !ok || !i.registered(p.Project, current) || json.Unmarshal(rec.Result, &stored) != nil || stored != current || current.Asset != p.Asset || current.Observation.SHA256 != p.SHA256 {
		return zero, errImportReview
	}
	if err := i.verifyCopy(p); err != nil {
		return zero, errImportReview
	}
	return current, nil
}

// A registration alone may be a crash between catalog commit and receipt.
// Keep it out of managed retrieval until both sides have durable evidence.
func (i intake) registered(project string, rev library.Revision) bool {
	if i.log == nil {
		return false
	}
	key := "managed/" + identity.Text(rev.Asset)
	rec, ok, err := i.log.Lookup(key)
	if err != nil || !ok || rec.State != "completed" {
		return false
	}
	p, err := i.intent(rec, rev.Asset, project)
	if err != nil || p.Location != rev.Observation.Location {
		return false
	}
	var original library.Revision
	return json.Unmarshal(rec.Result, &original) == nil && original.Asset == rev.Asset && original.Sequence == 1 && original.Observation.SHA256 == p.SHA256 && original.Observation.Size == p.Size && original.Observation.Location == p.Location
}

func (i intake) intent(rec journal.Record, asset library.AssetID, project string) (importPlan, error) {
	entry, ok, err := i.log.Lookup(rec.Key + "/intent")
	var p importPlan
	if err != nil || !ok {
		return p, errImportReview
	}
	return i.verifyIntent(rec, entry, asset, project)
}

func (i intake) verifyIntent(rec, entry journal.Record, asset library.AssetID, project string) (importPlan, error) {
	var p importPlan
	if entry.State != "completed" || entry.RequestDigest != rec.RequestDigest || json.Unmarshal(entry.Result, &p) != nil || p.digest() != rec.RequestDigest {
		return importPlan{}, errImportReview
	}
	rel := filepath.Join(identity.Text(asset), filepath.Base(p.Source))
	if p.Project != project || p.Asset != asset || p.Location.RootID != i.target.ID || p.Location.RelativePath != rel || p.Destination != filepath.Join(i.target.Path, rel) {
		return importPlan{}, errImportReview
	}
	return p, nil
}

// reviewImport only inspects evidence. Never publish, delete, register or
// complete journal records on recovery. Missing or ambiguous evidence fails closed.
func (i intake) reviewImport(ctx context.Context, asset library.AssetID) (string, error) {
	if i.authorize == nil || i.registry == nil || i.log == nil || !identity.Valid(asset) {
		return "", ErrNotAuthorized
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, err := i.authorize(ctx, i.source, i.target); err != nil {
		return "", err
	}
	rec, ok, err := i.log.Lookup("managed/" + identity.Text(asset))
	if err != nil || !ok {
		return "", errImportReview
	}
	p, err := i.intent(rec, asset, i.source.ProjectID)
	if err != nil {
		return "", err
	}
	resource, err := i.source.ResourceID()
	if err != nil || resource != p.Resource {
		return "", ErrNotAuthorized
	}
	root, err := staging.OpenManagedRoot(i.target.Path)
	if err != nil {
		return "", err
	}
	defer root.Close()
	var st syscall.Stat_t
	if syscall.Fstat(int(root.Fd()), &st) != nil || st.Dev != p.Device || st.Ino != p.Inode {
		return "", errImportReview
	}
	pending := p
	pending.Destination = filepath.Join(i.target.Path, ".pending-"+identity.Text(asset), filepath.Base(p.Source))
	staged, final := i.verifyCopy(pending), i.verifyCopy(p)
	current, registered := i.registry.Current(p.Project, p.Location)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, err := i.authorize(ctx, i.source, i.target); err != nil {
		return "", err
	}
	if rec.State == "completed" {
		if _, err := i.receipt(p, rec); err != nil || !errors.Is(staged, syscall.ENOENT) {
			return "", errImportReview
		}
		return "verified", nil
	}
	if staged == nil && errors.Is(final, syscall.ENOENT) && !registered {
		return "staged", nil
	}
	if final == nil && errors.Is(staged, syscall.ENOENT) {
		if !registered {
			return "published without registration", nil
		}
		if current.Asset == asset && current.Sequence == 1 && current.Observation.SHA256 == p.SHA256 {
			return "registered without receipt", nil
		}
	}
	return "", errImportReview
}
