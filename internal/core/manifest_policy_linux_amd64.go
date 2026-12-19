package core

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/TBOHell/switchboard-workspace/internal/library"
)

// Only Core's authenticated local owner can exercise these declarations.
// Session authorization is independent and never consults owner_assets.
type manifestPolicy struct{ dir string }

type manifestRouting struct {
	service   sharedReview
	policy    manifestPolicy
	protected map[string]bool
}

func overlapsRoot(a, b string) bool {
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}

func (p manifestPolicy) authorizedRoot(owner, project, path string) (projectManifest, string, error) {
	return p.authorizedRootMode(owner, project, path, "referenced")
}

func (p manifestPolicy) authorizedRootMode(owner, project, path, mode string) (projectManifest, string, error) {
	var zero projectManifest
	if owner != fmt.Sprintf("uid:%d", os.Getuid()) {
		return zero, "", ErrNotAuthorized
	}
	m, err := readManifest(p.dir, project)
	if err != nil || m.Project.State != "active" || m.Permissions.Policy != "" || len(m.Permissions.Exceptions) != 0 {
		return zero, "", ErrNotAuthorized
	}
	for _, repo := range m.Repositories {
		if !filepath.IsAbs(repo.Path) || filepath.Clean(repo.Path) != repo.Path || overlapsRoot(path, repo.Path) {
			return zero, "", ErrNotAuthorized
		}
	}
	id := ""
	for _, root := range m.Roots {
		if !overlapsRoot(root.Locator, path) {
			continue
		}
		if root.Locator != path || root.Mode != mode || root.Live || len(root.Include) != 0 || len(root.Exclude) != 0 {
			return zero, "", ErrNotAuthorized
		}
		id = root.ID
	}
	if id == "" {
		return zero, "", ErrNotAuthorized
	}
	return m, id, nil
}

func (p manifestPolicy) AuthorizeInspection(owner string, target Target) (string, error) {
	m, root, err := p.authorizedRoot(owner, target.ProjectID, target.Path)
	if err != nil {
		return "", err
	}
	for _, a := range m.Permissions.Assets {
		if a.Root == root && slices.Contains(a.Operations, "inspect") {
			return root, nil
		}
	}
	return "", ErrNotAuthorized
}

func (p manifestPolicy) AuthorizeReplacement(req SharedRequest) (string, error) {
	m, root, err := p.authorizedRoot(req.Owner, req.Project, req.RootPath)
	if err != nil || root != req.Location.RootID {
		return "", ErrNotAuthorized
	}
	for _, a := range m.Permissions.Assets {
		if a.Root == root && a.Path == req.Location.RelativePath && a.ID == fmt.Sprintf("%x", req.Asset) &&
			slices.Contains(a.Operations, "inspect") && slices.Contains(a.Operations, "replace") && slices.Contains(a.Operations, "register_revision") {
			return m.version, nil
		}
	}
	return "", ErrNotAuthorized
}

// UseProjectManifests protects declared roots even before a durable registry
// exists. A missing registry never permits an ordinary apply to an asset.
func (r *Reviews) UseProjectManifests(dir string, reg *library.Registry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.manifests != nil || r.shared != nil || !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return ErrReviewUnavailable
	}
	if err := checkPrivateDir(dir); err != nil {
		return err
	}
	policy := manifestPolicy{dir}
	projects, err := loadProjects(dir)
	if err != nil {
		return err
	}
	r.manifests = &manifestRouting{service: sharedReview{registry: reg, policy: policy}, policy: policy, protected: map[string]bool{}}
	r.manifests.remember(projects)
	return nil
}

func (r *Reviews) routeReview(v *reviewed) error {
	v.shared = r.shared
	if r.manifests == nil {
		return nil
	}
	projects, err := loadProjects(r.manifests.policy.dir)
	if err != nil {
		return err
	}
	r.manifests.remember(projects)
	for path := range r.manifests.protected {
		if !overlapsRoot(v.target.Path, path) {
			continue
		}
		if r.manifests.service.registry == nil {
			return fmt.Errorf("%w: declared asset requires the Asset Registry", ErrReviewUnavailable)
		}
		v.shared = &r.manifests.service
		break
	}
	return nil
}

// Never downgrade a known asset root to ordinary file approval if a
// declaration disappears during the service lifetime.
func (m *manifestRouting) remember(projects map[string]projectManifest) {
	for _, project := range projects {
		for _, root := range project.Roots {
			m.protected[root.Locator] = true
		}
	}
}

func (p manifestPolicy) checkMembership(scope library.SharedScope) error {
	projects, err := loadProjects(p.dir)
	if err != nil {
		return ErrNotAuthorized
	}
	id := fmt.Sprintf("%x", scope.Status.Revision.Asset)
	for project, m := range projects {
		for _, a := range m.Permissions.Assets {
			if a.ID == id && !slices.Contains(scope.Projects, project) {
				return ErrNotAuthorized
			}
		}
	}
	return nil
}

// A grant for another file under this root cannot authorize comparing bytes.
func (r *Reviews) checkAssetInspection(v *reviewed, path string) error {
	loc := library.Location{RootID: v.sharedRoot, RelativePath: path}
	scope, err := v.shared.registry.SharedScope(v.run.ProjectID, loc)
	if err != nil {
		return ErrNotAuthorized
	}
	p := r.manifests.policy
	if err := p.checkMembership(scope); err != nil {
		return err
	}
	for _, project := range scope.Projects {
		m, root, err := p.authorizedRoot(r.owner, project, v.target.Path)
		if err != nil || root != loc.RootID {
			return ErrNotAuthorized
		}
		if !slices.ContainsFunc(m.Permissions.Assets, func(a ownerAsset) bool {
			return a.Root == root && a.Path == path && a.ID == fmt.Sprintf("%x", scope.Status.Revision.Asset) && slices.Contains(a.Operations, "inspect")
		}) {
			return ErrNotAuthorized
		}
	}
	return nil
}
