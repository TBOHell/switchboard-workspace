package core

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/knowledge"
	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
)

const extractionMethod = "preview/seeded-terms/v1"

type savedLink struct {
	id            [16]byte
	line          int
	first, second knowledge.ID
	state         string
	ordinal       int
}
type conceptSet struct {
	id    [16]byte
	links []savedLink
}

// Derive expected coordinates from the authorized revision. No quote, query,
// session or file path is stored. All returned display labels come from Core.
func visitConcepts(index *knowledge.Index, mention func(knowledge.Evidence, knowledge.Concept, string) error, link func(savedLink) error) error {
	vocab := map[knowledge.ID]knowledge.Concept{}
	for _, c := range knowledge.Concepts() {
		vocab[c.ID] = c
	}
	for _, e := range index.Search("") {
		for _, id := range e.Mentions {
			c := vocab[id]
			aliases, _ := json.Marshal(c.Aliases)
			if err := mention(e, c, string(aliases)); err != nil {
				return err
			}
		}
		for n, id := range e.Mentions {
			for _, other := range e.Mentions[n+1:] {
				if err := link(savedLink{line: e.Line, first: id, second: other, state: "proposed"}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func insertSet(ctx context.Context, tx *sql.Tx, idx *knowledge.Index) error {
	id, err := identity.New()
	if err != nil {
		return err
	}
	rev := idx.Revision
	if _, err = tx.ExecContext(ctx, "INSERT INTO concept_sets VALUES(?,?,?,?,?,?,?)", id[:], idx.Project, rev.Asset[:], rev.Sequence, rev.Observation.SHA256[:], extractionMethod, time.Now().UTC().UnixMicro()); err != nil {
		return err
	}
	return visitConcepts(idx, func(e knowledge.Evidence, c knowledge.Concept, aliases string) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO concept_mentions VALUES(?,?,?,?,?,?,?)", id[:], c.ID[:], c.Label, aliases, e.Line, e.Start, e.End)
		return err
	}, func(l savedLink) error {
		key, err := identity.New()
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO concept_links VALUES(?,?,?,?,?,'same-line')", key[:], id[:], l.line, l.first[:], l.second[:])
		return err
	})
}

func loadSet(ctx context.Context, tx *sql.Tx, idx *knowledge.Index) (conceptSet, error) {
	var out conceptSet
	rev := idx.Revision
	var id, digest []byte
	var method string
	err := tx.QueryRowContext(ctx, "SELECT id,digest,method FROM concept_sets WHERE project=? AND asset=? AND revision=?", idx.Project, rev.Asset[:], rev.Sequence).Scan(&id, &digest, &method)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	if len(id) != 16 || !identity.Valid([16]byte(id)) || method != extractionMethod || !bytes.Equal(digest, rev.Observation.SHA256[:]) {
		return out, sqlitestore.ErrSchema
	}
	out.id = [16]byte(id)
	var mentions, links int
	err = tx.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM concept_mentions WHERE set_id=?),(SELECT count(*) FROM concept_links WHERE set_id=?)", id, id).Scan(&mentions, &links)
	if err != nil {
		return out, err
	}
	err = visitConcepts(idx, func(e knowledge.Evidence, c knowledge.Concept, aliases string) error {
		var ok int
		mentions--
		return tx.QueryRowContext(ctx, "SELECT 1 FROM concept_mentions WHERE set_id=? AND line=? AND concept=? AND start_byte=? AND end_byte=? AND label=? AND aliases=?", id, e.Line, c.ID[:], e.Start, e.End, c.Label, aliases).Scan(&ok)
	}, func(l savedLink) error {
		links--
		var key []byte
		err := tx.QueryRowContext(ctx, "SELECT id FROM concept_links WHERE set_id=? AND line=? AND first_id=? AND second_id=? AND kind='same-line'", id, l.line, l.first[:], l.second[:]).Scan(&key)
		if err != nil || len(key) != 16 || !identity.Valid([16]byte(key)) {
			return sqlitestore.ErrSchema
		}
		l.id = [16]byte(key)
		rows, err := tx.QueryContext(ctx, "SELECT id,ordinal,decision FROM concept_reviews WHERE link=? ORDER BY ordinal", key)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var event []byte
			var ordinal int
			var decision string
			if err := rows.Scan(&event, &ordinal, &decision); err != nil {
				return err
			}
			if len(event) != 16 || !identity.Valid([16]byte(event)) || ordinal != l.ordinal+1 || (decision != "accepted" && decision != "rejected") || decision == l.state {
				return sqlitestore.ErrSchema
			}
			l.ordinal, l.state = ordinal, decision
		}
		out.links = append(out.links, l)
		return rows.Err()
	})
	if err != nil {
		return conceptSet{}, err
	}
	if mentions != 0 || links != 0 {
		return conceptSet{}, sqlitestore.ErrSchema
	}
	return out, nil
}

// The rehearsal controller serializes owner actions and consumes its prompt
// on the very next request. Recheck the exact source before every commit.
type memoryAction struct {
	owner    *OwnerRead
	index    *knowledge.Index
	set      [16]byte
	link     savedLink
	decision string
}

func (a memoryAction) run(ctx context.Context, s Sessions, pool *sqlitestore.Store) (conceptSet, error) {
	var saved conceptSet
	if pool == nil || a.owner == nil || a.owner.managed == nil || a.index == nil {
		return saved, ErrNotAuthorized
	}
	current := func() error {
		var reader conceptReader
		idx, err := reader.load(ctx, s, a.owner)
		if err != nil || idx.Revision != a.index.Revision || idx.Project != a.index.Project {
			return ErrNotAuthorized
		}
		return nil
	}
	if err := current(); err != nil {
		return saved, err
	}
	use := pool.Write
	if a.decision == "inspect" {
		use = pool.Read
	}
	err := use(ctx, func(c *sql.Conn) error {
		tx, err := c.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		saved, err = loadSet(ctx, tx, a.index)
		if err != nil {
			return err
		}
		if a.decision != "inspect" && saved.id != a.set {
			return ErrNotAuthorized
		}
		switch a.decision {
		case "inspect":
		case "remember":
			if identity.Valid(saved.id) || a.index.Skipped || len(a.index.Search("")) == 0 {
				return ErrNotAuthorized
			}
			if err := insertSet(ctx, tx, a.index); err != nil {
				return err
			}
		case "accepted", "rejected":
			valid := false
			for _, l := range saved.links {
				if l == a.link && l.state != a.decision {
					valid = true
				}
			}
			if !valid {
				return ErrNotAuthorized
			}
			id, err := identity.New()
			if err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, "INSERT INTO concept_reviews VALUES(?,?,?,?,?)", id[:], a.link.id[:], a.link.ordinal+1, a.decision, time.Now().UTC().UnixMicro()); err != nil {
				return err
			}
		case "forget":
			if !identity.Valid(saved.id) {
				return ErrNotAuthorized
			}
			for _, q := range []string{"DELETE FROM concept_reviews WHERE link IN (SELECT id FROM concept_links WHERE set_id=?)", "DELETE FROM concept_links WHERE set_id=?", "DELETE FROM concept_mentions WHERE set_id=?", "DELETE FROM concept_sets WHERE id=?"} {
				if _, err := tx.ExecContext(ctx, q, saved.id[:]); err != nil {
					return err
				}
			}
		default:
			return ErrNotAuthorized
		}
		if err := current(); err != nil {
			return err
		}
		return tx.Commit()
	})
	if err != nil {
		return conceptSet{}, err
	}
	return saved, nil
}
