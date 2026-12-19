//go:build sqlite_trial

package sqlitestore

import "context"

// OpenFixture is for isolated driver drills with synthetic schemas only.
func OpenFixture(ctx context.Context, driver, path string, limits Limits) (*Store, error) {
	return openFile(ctx, driver, path, limits, fixture)
}
