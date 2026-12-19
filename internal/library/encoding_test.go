package library

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Identical synthetic keys for both layouts. This seeded fixture is never
// used to assign identities. No product schema or migration is installed.
func TestKeyEncodingWorkload(t *testing.T) {
	if os.Getenv("SB_DRIVER_WORKLOAD") != "1" {
		t.Skip("opt-in storage workload")
	}
	const count = 10000
	const startMicros int64 = 1700000000123456
	keys := make([][16]byte, count)
	rng := rand.New(rand.NewSource(1))
	for i := range keys {
		k := &keys[i]
		binary.BigEndian.PutUint64(k[:8], uint64(startMicros/1000+int64(i)/4)<<16)
		rng.Read(k[6:])
		k[6] = k[6]&0x0f | 0x70
		k[8] = k[8]&0x3f | 0x80
	}
	for _, driver := range sql.Drivers() {
		if driver != "sqlite" && driver != "sqlite3" {
			continue
		}
		for _, kind := range []string{"TEXT", "BLOB"} {
			t.Run(driver+"/"+kind, func(t *testing.T) {
				ctx := context.Background()
				db, err := sql.Open(driver, filepath.Join(t.TempDir(), "keys.db"))
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				c, err := db.Conn(ctx)
				if err != nil {
					t.Fatal(err)
				}
				defer c.Close()
				for _, stmt := range []string{
					"PRAGMA journal_mode=WAL", "PRAGMA synchronous=FULL", "PRAGMA foreign_keys=ON",
					"CREATE TABLE item(id " + kind + " PRIMARY KEY, created_us INTEGER NOT NULL) STRICT",
					"CREATE TABLE link(item_id " + kind + " NOT NULL REFERENCES item(id), project INTEGER NOT NULL, PRIMARY KEY(project,item_id)) STRICT",
				} {
					trialExec(t, c, stmt)
				}
				ids := make([]any, count)
				for i := range keys {
					k := keys[i][:]
					ids[i] = k
					if kind == "TEXT" {
						ids[i] = fmt.Sprintf("%x-%x-%x-%x-%x", k[:4], k[4:6], k[6:8], k[8:10], k[10:])
					}
				}
				start := time.Now()
				for i, id := range ids {
					if i%500 == 0 {
						trialExec(t, c, "BEGIN IMMEDIATE")
					}
					trialExec(t, c, "INSERT INTO item VALUES(?,?)", id, startMicros+int64(i))
					trialExec(t, c, "INSERT INTO link VALUES(?,?)", id, i%7)
					if i%500 == 499 {
						trialExec(t, c, "COMMIT")
					}
				}
				elapsed := time.Since(start)
				var pages, size int64
				if err := c.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages); err != nil {
					t.Fatal(err)
				}
				if err := c.QueryRowContext(ctx, "PRAGMA page_size").Scan(&size); err != nil {
					t.Fatal(err)
				}
				var latency []time.Duration
				for sample := 0; sample < 500; sample++ {
					i := (sample * 7919) % count
					var ts int64
					start := time.Now()
					err := c.QueryRowContext(ctx, "SELECT created_us FROM link JOIN item ON item.id=link.item_id WHERE project=? AND item_id=?", i%7, ids[i]).Scan(&ts)
					latency = append(latency, time.Since(start))
					if err != nil || ts != startMicros+int64(i) || time.UnixMicro(ts).UTC().UnixMicro() != ts {
						t.Fatal(ts, err)
					}
				}
				slices.Sort(latency)
				t.Logf("%s %s keys=%d logical_bytes=%d insert=%v join_p50=%v join_p95=%v", driver, kind, count, pages*size, elapsed, latency[249], latency[474])
			})
		}
	}
}
