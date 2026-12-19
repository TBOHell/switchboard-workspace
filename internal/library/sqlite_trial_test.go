package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
)

// Candidate schema for isolated driver trials only. Installation belongs to
// the Core migration transaction, never to ordinary startup or replay.
const registrationDDL = `CREATE TABLE library_registrations_v1(
 position INTEGER PRIMARY KEY CHECK(position>0),
 payload BLOB NOT NULL,
 digest TEXT NOT NULL CHECK(length(digest)=64)
) STRICT;`

// One statement checks the high-water mark and writes both the observation
// and project association. A stale writer must observe zero affected rows.
const appendSQL = `INSERT INTO library_registrations_v1(position,payload,digest)
 SELECT ?1,?2,?3 WHERE ?1=(SELECT coalesce(max(position),0)+1 FROM library_registrations_v1);`
const replaySQL = `SELECT position,payload,digest FROM library_registrations_v1 ORDER BY position;`

type sqliteStore struct {
	ctx    context.Context
	writer *sql.Conn
}

// OpenSQLiteTrial uses a dedicated connection to an already initialized
// trial database. The caller owns its lifetime and the shutdown context.
// No driver, migration policy or production storage path is selected here.
func OpenSQLiteTrial(ctx context.Context, writer *sql.Conn) (*Registry, error) {
	if writer == nil {
		return nil, errors.New("missing registry writer")
	}
	var foreign, sync int
	var mode string
	for _, p := range []struct {
		query string
		dest  any
	}{
		{"PRAGMA foreign_keys", &foreign}, {"PRAGMA synchronous", &sync}, {"PRAGMA journal_mode", &mode},
	} {
		if err := writer.QueryRowContext(ctx, p.query).Scan(p.dest); err != nil {
			return nil, err
		}
	}
	if foreign != 1 || sync != 2 || mode != "wal" {
		return nil, errors.New("trial requires foreign keys, FULL sync and WAL")
	}
	return OpenRegistry(&sqliteStore{ctx, writer})
}

func (s *sqliteStore) Append(e Registration) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	result, err := s.writer.ExecContext(s.ctx, appendSQL, e.Position, data, journal.Digest(data))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrConflict
	}
	return nil
}

func decodeRegistration(pos uint64, data []byte, digest string, apply func(Registration) error) error {
	if journal.Digest(data) != digest {
		return errors.New("registration checksum mismatch")
	}
	var e Registration
	if err := json.Unmarshal(data, &e); err != nil {
		return err
	}
	if e.Position != pos {
		return ErrConflict
	}
	return apply(e)
}

func (s *sqliteStore) Replay(apply func(Registration) error) error {
	rows, err := s.writer.QueryContext(s.ctx, replaySQL)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var pos uint64
		var data []byte
		var digest string
		if err := rows.Scan(&pos, &data, &digest); err != nil {
			return err
		}
		if err := decodeRegistration(pos, data, digest, apply); err != nil {
			return err
		}
	}
	return rows.Err()
}

// coordinatedLedger shares the Core writer with other internal repositories.
// Replay holds a single read snapshot. ctx is the Core lifetime, never a
// request deadline carried over from the initial registry open.
type coordinatedLedger struct {
	ctx  context.Context
	pool *sqlitestore.Store
}

func OpenCoordinatedTrial(ctx context.Context, pool *sqlitestore.Store) (*Registry, error) {
	if pool == nil {
		return nil, errors.New("missing SQLite coordinator")
	}
	return OpenRegistry(&coordinatedLedger{ctx, pool})
}

func (l *coordinatedLedger) Append(e Registration) error {
	return l.pool.Write(l.ctx, func(c *sql.Conn) error { return (&sqliteStore{l.ctx, c}).Append(e) })
}
func (l *coordinatedLedger) Replay(apply func(Registration) error) error {
	return l.pool.Read(l.ctx, func(c *sql.Conn) error { return (&sqliteStore{l.ctx, c}).Replay(apply) })
}
