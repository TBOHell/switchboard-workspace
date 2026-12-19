//go:build sqlite_trial

package core

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/knowledge"
	"github.com/TBOHell/switchboard-workspace/internal/library"
)

// Disposable relational evaluation only. No catalog migration, project
// permissions or live file access. Fixture revisions stand for separately
// authorized current sources. Persist evidence coordinates, never raw quotes.
func TestConceptPersistence(t *testing.T) {
	ctx := context.Background()
	for _, driver := range sql.Drivers() {
		t.Run(driver, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "concepts.db")
			open := func() *sql.DB {
				db, err := sql.Open(driver, path)
				requireReferenceOK(t, err)
				db.SetMaxOpenConns(1)
				return db
			}
			db := open()
			tx, err := db.BeginTx(ctx, nil)
			requireReferenceOK(t, err)
			defer tx.Rollback()
			exec := func(query string, args ...any) {
				_, err := tx.ExecContext(ctx, query, args...)
				requireReferenceOK(t, err)
			}
			exec("CREATE TABLE concept(id BLOB PRIMARY KEY,label TEXT UNIQUE NOT NULL) STRICT")
			exec("CREATE TABLE alias(term TEXT PRIMARY KEY COLLATE NOCASE,concept BLOB NOT NULL) STRICT")
			exec("CREATE TABLE mention(project TEXT,asset BLOB,revision INTEGER,digest BLOB,concept BLOB,line INTEGER,start INTEGER,end INTEGER,PRIMARY KEY(project,asset,revision,concept,start)) STRICT")
			exec("CREATE TABLE edge(project TEXT,asset BLOB,revision INTEGER,start INTEGER,a BLOB,b BLOB,kind TEXT,state TEXT,PRIMARY KEY(project,asset,revision,start,a,b)) STRICT")
			for _, c := range knowledge.Concepts() {
				exec("INSERT INTO concept VALUES(?,?)", c.ID[:], c.Label)
				for _, name := range append(c.Aliases, c.Label) {
					exec("INSERT INTO alias VALUES(?,?)", name, c.ID[:])
				}
			}
			add := func(text string) *knowledge.Index {
				id, err := identity.New()
				requireReferenceOK(t, err)
				data := []byte(text)
				rev := library.Revision{Asset: id, Sequence: 1, Observation: library.Observation{SHA256: sha256.Sum256(data), Size: int64(len(data))}}
				index, err := knowledge.Extract(ctx, "p", rev, data)
				requireReferenceOK(t, err)
				for _, e := range index.Search("") {
					for n, c := range e.Mentions {
						exec("INSERT INTO mention VALUES(?,?,?,?,?,?,?,?)", index.Project, id[:], rev.Sequence, rev.Observation.SHA256[:], c[:], e.Line, e.Start, e.End)
						for _, other := range e.Mentions[n+1:] {
							exec("INSERT INTO edge VALUES(?,?,?,?,?,?,'same-line','proposed')", index.Project, id[:], rev.Sequence, e.Start, c[:], other[:])
						}
					}
				}
				return index
			}
			a := add("PKE and source links")
			b := add("Progressive Knowledge Enrichment")
			if len(knowledge.Shared(a, b)) != 1 {
				t.Fatal("missing shared topic")
			}
			requireReferenceOK(t, tx.Commit())
			requireReferenceOK(t, db.Close())
			db = open()
			defer db.Close()
			// Bind BOTH sides to current independently supplied project revisions.
			lookup := func(project string, x, y library.Revision) int {
				var count int
				err := db.QueryRowContext(ctx, `SELECT count(*) FROM alias
 JOIN mention l ON l.concept=alias.concept
 JOIN mention r ON l.project=r.project AND l.concept=r.concept
 JOIN edge e ON e.project=l.project AND e.asset=l.asset AND e.revision=l.revision AND e.start=l.start AND e.a=l.concept
 JOIN mention witness ON witness.project=l.project AND witness.asset=l.asset AND witness.revision=l.revision AND witness.start=l.start AND witness.concept=e.b AND witness.digest=l.digest
 WHERE alias.term=? AND e.kind='same-line' AND e.state='proposed'
 AND l.project=? AND l.asset=? AND l.revision=? AND l.digest=?
 AND r.asset=? AND r.revision=? AND r.digest=? AND l.asset<>r.asset`,
					"pke", project, x.Asset[:], x.Sequence, x.Observation.SHA256[:], y.Asset[:], y.Sequence, y.Observation.SHA256[:]).Scan(&count)
				requireReferenceOK(t, err)
				return count
			}
			x, y := a.Revision, b.Revision
			if lookup("p", x, y) != 1 || lookup("foreign", x, y) != 0 || lookup("p", x, x) != 0 {
				t.Fatal("incorrect retrieval scope")
			}
			x.Sequence++
			if lookup("p", x, y) != 0 {
				t.Fatal("stale left source")
			}
			y.Observation.SHA256[0] ^= 1
			if lookup("p", a.Revision, y) != 0 {
				t.Fatal("stale right source")
			}
			_, err = db.ExecContext(ctx, "UPDATE edge SET state='rejected' WHERE project=? AND asset=? AND state='proposed'", "p", a.Revision.Asset[:])
			requireReferenceOK(t, err)
			if lookup("p", a.Revision, b.Revision) != 0 {
				t.Fatal("rejected link resurfaced")
			}
		})
	}
}
