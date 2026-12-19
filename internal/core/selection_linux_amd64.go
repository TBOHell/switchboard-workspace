package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

// importSelection lives in the trusted owner controller. It is never
// deserialized from IPC. Only a selection from the owner chooser may create it.
type importSelection struct {
	mu      sync.Mutex
	pending bool
	op      intake
	plan    importPlan
}

// Import metadata only. A preview must not expose file contents or issue
// ongoing read permission. The digest binds confirmation to this exact plan.
type importPrompt struct {
	Project, Source, Destination, Digest string
	Bytes                                int64
	Matches                              int
}

func (p importPlan) prompt() importPrompt {
	return importPrompt{Project: p.Project, Source: p.Source, Destination: p.Destination, Digest: p.digest(), Bytes: p.Size, Matches: len(p.Duplicates)}
}

// Reject Git working trees (including worktree links), bare repository
// markers and paths whose displayed spelling could hide a different target.
// Do not invoke Git, inspect sibling documents or follow aliases.
func checkImportFolder(dir string) error {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || dir == "/" || !utf8.ValidString(dir) || strings.IndexFunc(dir, func(c rune) bool { return unicode.IsControl(c) || unicode.Is(unicode.Cf, c) }) >= 0 {
		return ErrNotAuthorized
	}
	path := "/"
	for _, part := range strings.Split(dir[1:], "/") {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() || filepath.Base(path) == ".git" {
			return ErrNotAuthorized
		}
		if _, err = os.Lstat(filepath.Join(path, ".git")); !os.IsNotExist(err) {
			return ErrNotAuthorized
		}
		if _, err = os.Lstat(filepath.Join(path, "HEAD")); err == nil {
			if _, err = os.Lstat(filepath.Join(path, "objects")); !os.IsNotExist(err) {
				return ErrNotAuthorized
			}
		} else if !os.IsNotExist(err) {
			return ErrNotAuthorized
		}
	}
	return nil
}

// selectImport narrows the existing project policy. It never substitutes a
// chooser selection for the destination policy or other project authority.
func (i intake) selectImport(ctx context.Context, owner, selected string) (*importSelection, importPrompt, error) {
	var zero importPrompt
	if owner != fmt.Sprintf("uid:%d", os.Getuid()) || i.authorize == nil || !filepath.IsAbs(selected) || filepath.Clean(selected) != selected || !utf8.ValidString(selected) {
		return nil, zero, ErrNotAuthorized
	}
	source := i.source
	key, err := source.ResourceID()
	if err != nil || selected != filepath.Join(source.Root.Path, source.Source.Declaration.RelativePath) {
		return nil, zero, ErrNotAuthorized
	}
	target := i.target
	policy := i.authorize
	i.authorize = func(ctx context.Context, r TextReference, d projectrecords.Root) (map[library.Location]library.Presence, error) {
		current, err := r.ResourceID()
		if err != nil || current != key || d != target || checkImportFolder(filepath.Dir(selected)) != nil || checkImportFolder(d.Path) != nil {
			return nil, ErrNotAuthorized
		}
		return policy(ctx, r, d)
	}
	plan, _, err := i.preview(ctx, library.AssetID{})
	if err != nil {
		return nil, zero, err
	}
	return &importSelection{pending: true, op: i, plan: plan}, plan.prompt(), nil
}

func (a *importSelection) cancel() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pending = false
}

// Consume before performing any IO. Cancellation, stale prompts and errors
// all require a fresh selection. The journal handles post-crash reconciliation.
func (a *importSelection) confirm(ctx context.Context, shown importPrompt, distinct bool) (library.Revision, error) {
	a.mu.Lock()
	pending := a.pending
	a.pending = false
	a.mu.Unlock()
	if !pending || shown != a.plan.prompt() || distinct != (shown.Matches > 0) {
		return library.Revision{}, ErrNotAuthorized
	}
	return a.op.commit(ctx, a.plan, shown.Digest, distinct)
}

// selectDeclaredImport requires a current managed destination in the owner
// registry. An import cannot silently take ownership of an existing project
// source or create competing authority over declared Git material.
func (i intake) selectDeclaredImport(ctx context.Context, owner, dir, selected string) (*importSelection, importPrompt, error) {
	if i.authorize == nil {
		return nil, importPrompt{}, ErrNotAuthorized
	}
	policy := manifestPolicy{dir: dir}
	project := i.source.ProjectID
	initial, root, err := policy.authorizedRootMode(owner, project, i.target.Path, "managed")
	if err != nil || root != i.target.ID {
		return nil, importPrompt{}, ErrNotAuthorized
	}
	prior := i.authorize
	i.authorize = func(ctx context.Context, r TextReference, d projectrecords.Root) (map[library.Location]library.Presence, error) {
		projects, err := loadProjects(dir)
		if err != nil || projects[project].version != initial.version {
			return nil, ErrNotAuthorized
		}
		for id, m := range projects {
			for _, repo := range m.Repositories {
				if !filepath.IsAbs(repo.Path) || filepath.Clean(repo.Path) != repo.Path || overlapsRoot(repo.Path, d.Path) || overlapsRoot(repo.Path, selected) {
					return nil, ErrNotAuthorized
				}
			}
			for _, decl := range m.Roots {
				if overlapsRoot(decl.Locator, selected) {
					return nil, ErrNotAuthorized
				}
				if id != project && overlapsRoot(decl.Locator, d.Path) {
					return nil, ErrNotAuthorized
				}
			}
		}
		return prior(ctx, r, d)
	}
	return i.selectImport(ctx, owner, selected)
}
