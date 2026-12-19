package library

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
)

// OpenDurable verifies migration 1 and rebuilds the registry from a single
// snapshot. Core owns the pool and supplies its lifetime context.
func OpenDurable(ctx context.Context, pool *sqlitestore.Store) (*Registry, error) {
	if pool == nil || ctx == nil {
		return nil, errors.New("missing database or Core context")
	}
	if err := pool.Verify(ctx); err != nil {
		return nil, err
	}
	return OpenRegistry(&ledger{ctx, pool})
}

type ledger struct {
	ctx  context.Context
	pool *sqlitestore.Store
}

const columns = `position,event_id,asset_id,project_id,previous_sequence,
root_id,relative_path,sha256,byte_size,observed_at_us,kind,
source_position,source_asset,source_sequence,from_root,from_path,checksum`

// Append uses the same position compare-and-swap as in the driver trial.
// A membership change and any corresponding revision are one immutable row.
const appendEvent = `INSERT INTO asset_registrations (` + columns + `)
SELECT ?1,?2,?3,?4,?5,?6,?7,?8,?9,?10,?11,?12,?13,?14,?15,?16,?17
WHERE ?1=(SELECT coalesce(max(position),0)+1 FROM asset_registrations)`

func (l *ledger) Append(e Registration) error {
	id, err := identity.New()
	if err != nil {
		return err
	}
	o := e.Observation
	kind := "register"
	var source, asset, sequence, root, path any
	switch {
	case e.Copy != nil:
		kind = "copy"
		source, asset, sequence = e.Copy.Position, e.Copy.Asset[:], e.Copy.Sequence
	case e.Transition != nil:
		tr := e.Transition
		switch tr.State {
		case Missing:
			kind = "missing"
		case Present:
			kind = "confirm"
		default:
			return ErrConflict
		}
		source, root, path = tr.ExpectedPosition, tr.From.RootID, tr.From.RelativePath
	}
	return l.pool.Write(l.ctx, func(c *sql.Conn) error {
		res, err := c.ExecContext(l.ctx, appendEvent, e.Position, id[:], e.Asset[:], e.Project, e.Previous,
			o.Location.RootID, o.Location.RelativePath, o.SHA256[:], o.Size, o.ObservedAt.UnixMicro(),
			kind, source, asset, sequence, root, path, eventChecksum(id, e))
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrConflict
		}
		return nil
	})
}

// A versioned, length-delimited digest detects damaged replay data. It
// cannot authenticate a database against an attacker able to rewrite it.
func eventChecksum(id [16]byte, e Registration) []byte {
	h := sha256.New()
	number := func(n uint64) { h.Write(binary.BigEndian.AppendUint64(nil, n)) }
	text := func(v string) { number(uint64(len(v))); h.Write([]byte(v)) }
	text("switchboard/library/1")
	h.Write(id[:])
	number(e.Position)
	h.Write(e.Asset[:])
	text(e.Project)
	number(e.Previous)
	o := e.Observation
	text(o.Location.RootID)
	text(o.Location.RelativePath)
	h.Write(o.SHA256[:])
	number(uint64(o.Size))
	number(uint64(o.ObservedAt.UnixMicro()))
	switch {
	case e.Copy != nil:
		text("copy")
		number(e.Copy.Position)
		h.Write(e.Copy.Asset[:])
		number(e.Copy.Sequence)
	case e.Transition != nil:
		text("location")
		number(uint64(e.Transition.State))
		number(e.Transition.ExpectedPosition)
		text(e.Transition.From.RootID)
		text(e.Transition.From.RelativePath)
	default:
		text("register")
	}
	return h.Sum(nil)
}

func (l *ledger) Replay(apply func(Registration) error) error {
	return l.pool.Read(l.ctx, func(c *sql.Conn) error {
		rows, err := c.QueryContext(l.ctx, "SELECT "+columns+" FROM asset_registrations ORDER BY position")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			e, err := readEvent(rows)
			if err != nil {
				return err
			}
			if err := apply(e); err != nil {
				return err
			}
		}
		return rows.Err()
	})
}

func readEvent(rows *sql.Rows) (Registration, error) {
	var e Registration
	var event, asset, hash, sourceAsset, digest []byte
	var source, sequence sql.NullInt64
	var root, path sql.NullString
	var kind string
	var micros int64
	o := &e.Observation
	err := rows.Scan(&e.Position, &event, &asset, &e.Project, &e.Previous,
		&o.Location.RootID, &o.Location.RelativePath, &hash, &o.Size, &micros, &kind, &source,
		&sourceAsset, &sequence, &root, &path, &digest)
	if err != nil {
		return Registration{}, err
	}
	if len(event) != 16 || len(asset) != 16 || len(hash) != 32 {
		return Registration{}, ErrConflict
	}
	e.Asset = AssetID(asset)
	o.SHA256 = [32]byte(hash)
	o.ObservedAt = time.UnixMicro(micros).UTC()
	if !identity.Valid([16]byte(event)) || !identity.Valid(e.Asset) {
		return Registration{}, ErrConflict
	}
	switch kind {
	case "register":
	case "copy":
		if len(sourceAsset) != 16 || source.Int64 <= 0 || sequence.Int64 <= 0 {
			return Registration{}, ErrConflict
		}
		e.Copy = &CopySource{AssetID(sourceAsset), uint64(sequence.Int64), uint64(source.Int64)}
	case "missing", "confirm":
		if source.Int64 <= 0 || !root.Valid || !path.Valid {
			return Registration{}, ErrConflict
		}
		state := Missing
		if kind == "confirm" {
			state = Present
		}
		e.Transition = &LocationTransition{Location{root.String, path.String}, uint64(source.Int64), state}
	default:
		return Registration{}, ErrConflict
	}
	if !bytes.Equal(digest, eventChecksum([16]byte(event), e)) {
		return Registration{}, errors.New("registration checksum mismatch")
	}
	return e, nil
}
