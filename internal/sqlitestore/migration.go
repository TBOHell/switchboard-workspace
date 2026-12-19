package sqlitestore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

//go:embed 001_library.sql
var migrationOne string

//go:embed 002_concepts.sql
var migrationTwo string

var ErrSchema = errors.New("unknown or inconsistent Switchboard schema")

// This migration contains only CREATE statements, without triggers or
// semicolons in literals. Verify each SQLite schema entry against the DDL.
func definitions() []string {
	return strings.Split(strings.TrimSuffix(strings.TrimSpace(migrationOne), ";"), ";\n")
}

func verifySchema(ctx context.Context, c *sql.Conn) error { return verifyVersion(ctx, c, 0) }

func verifyVersion(ctx context.Context, c *sql.Conn, required int) error {
	var app int
	if err := c.QueryRowContext(ctx, "PRAGMA application_id").Scan(&app); err != nil {
		return err
	}
	if app != 0 {
		return ErrSchema
	}
	var version int
	if err := c.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if (version != 1 && version != 2) || (required != 0 && required != version) {
		return ErrSchema
	}
	rows, err := c.QueryContext(ctx, "SELECT sql FROM sqlite_schema WHERE name NOT GLOB 'sqlite_*' ORDER BY sql COLLATE BINARY")
	if err != nil {
		return err
	}
	defer rows.Close()
	expected := definitions()
	if version == 2 {
		expected = append(expected, conceptDDL()...)
	}
	// VACUUM INTO can recreate indexes after tables, changing schema rowids.
	slices.Sort(expected)
	for rows.Next() {
		var ddl string
		if err := rows.Scan(&ddl); err != nil {
			return err
		}
		if len(expected) == 0 || ddl != expected[0] {
			return ErrSchema
		}
		expected = expected[1:]
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(expected) > 0 {
		return ErrSchema
	}
	for k, body := range []string{migrationOne, migrationTwo}[:version] {
		var checksum []byte
		var applied, n int64
		err = c.QueryRowContext(ctx, "SELECT checksum,applied_at_us,(SELECT count(*) FROM schema_migrations) FROM schema_migrations WHERE migration_id=?", k+1).Scan(&checksum, &applied, &n)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSchema
		}
		if err != nil {
			return err
		}
		want := sha256.Sum256([]byte(body))
		if n != int64(version) || applied <= 0 || !bytes.Equal(checksum, want[:]) {
			return ErrSchema
		}
	}
	return nil
}

// migrateOne is called only during explicit initialization, before publishing
// the pool. Repeating a completed migration verifies the original checksum.
func migrateOne(ctx context.Context, c *sql.Conn) error { return runMigration(ctx, c, definitions()) }

func runMigration(ctx context.Context, c *sql.Conn, ddlStatements []string) (err error) {
	if _, err = c.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_, rollbackErr := c.ExecContext(context.Background(), "ROLLBACK")
			err = errors.Join(err, rollbackErr)
		}
	}()
	var version, objects, app int
	for _, q := range []struct {
		sql  string
		dest *int
	}{
		{"PRAGMA user_version", &version}, {"PRAGMA application_id", &app}, {"SELECT count(*) FROM sqlite_schema", &objects},
	} {
		if err = c.QueryRowContext(ctx, q.sql).Scan(q.dest); err != nil {
			return err
		}
	}
	if app != 0 {
		return ErrSchema
	}
	if version == 0 && objects == 0 {
		for i, ddl := range ddlStatements {
			if _, err = c.ExecContext(ctx, ddl); err != nil {
				return fmt.Errorf("migration 1 statement %d: %w", i+1, err)
			}
		}
		checksum := sha256.Sum256([]byte(migrationOne))
		if _, err = c.ExecContext(ctx, "INSERT INTO schema_migrations VALUES(1,?,?)", checksum[:], time.Now().UTC().UnixMicro()); err != nil {
			return err
		}
		if _, err = c.ExecContext(ctx, "PRAGMA user_version=1"); err != nil {
			return err
		}
	}
	if err = verifyVersion(ctx, c, 1); err != nil {
		return err
	}
	if err = integrity(ctx, c); err != nil {
		return err
	}
	_, err = c.ExecContext(ctx, "COMMIT")
	return err
}

// Verify checks the full schema and recorded migration checksum without
// creating or repairing anything. Use before publishing a registry.
func (s *Store) Verify(ctx context.Context) error {
	return s.Read(ctx, func(c *sql.Conn) error { return verifySchema(ctx, c) })
}

func conceptDDL() []string {
	return strings.Split(strings.TrimSuffix(strings.TrimSpace(migrationTwo), ";"), ";\n")
}

// UpgradeConcepts requires an explicitly selected, quiescent catalog.
// Opening a catalog never performs this migration.
func (s *Store) UpgradeConcepts(ctx context.Context) error {
	return s.Write(ctx, func(c *sql.Conn) error { return upgradeConcepts(ctx, c, conceptDDL()) })
}

func upgradeConcepts(ctx context.Context, c *sql.Conn, ddl []string) (err error) {
	if _, err = c.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_, rollback := c.ExecContext(context.Background(), "ROLLBACK")
			err = errors.Join(err, rollback)
		}
	}()
	if err = verifyVersion(ctx, c, 1); err != nil {
		return err
	}
	for _, stmt := range ddl {
		if _, err = c.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	digest := sha256.Sum256([]byte(migrationTwo))
	if _, err = c.ExecContext(ctx, "INSERT INTO schema_migrations VALUES(2,?,?)", digest[:], time.Now().UTC().UnixMicro()); err != nil {
		return err
	}
	if _, err = c.ExecContext(ctx, "PRAGMA user_version=2"); err != nil {
		return err
	}
	if err = verifyVersion(ctx, c, 2); err != nil {
		return err
	}
	if err = integrity(ctx, c); err != nil {
		return err
	}
	_, err = c.ExecContext(ctx, "COMMIT")
	return err
}
