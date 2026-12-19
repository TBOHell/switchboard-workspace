package library

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Synthetic comparison only. Reopening SQLite clears connection-local caches,
// while the OS page cache may remain warm throughout the run.
func TestDriverWorkload(t *testing.T) {
	if os.Getenv("SB_DRIVER_WORKLOAD") != "1" {
		t.Skip("opt-in driver workload")
	}
	for _, name := range sql.Drivers() {
		if name != "sqlite" && name != "sqlite3" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "workload.db")
			db, err := sql.Open(name, path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			c, err := db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			for _, stmt := range []string{"PRAGMA journal_mode=WAL", "PRAGMA synchronous=FULL", "PRAGMA foreign_keys=ON", registrationDDL, "CREATE VIRTUAL TABLE docs USING fts5(body)"} {
				trialExec(t, c, stmt)
			}
			r, err := OpenSQLiteTrial(ctx, c)
			if err != nil {
				t.Fatal(err)
			}
			const samples = 500
			start := time.Now()
			for i := 1; i <= samples; i++ {
				o := observed(fmt.Sprintf("notes/%04d.txt", i), fmt.Sprintf("project %d", i))
				o.ObservedAt = time.Unix(1700000000+int64(i), 0).UTC()
				if _, err := r.Register("project", o, AssetID{}, 0); err != nil {
					t.Fatal(err)
				}
			}
			t.Logf("FULL registrations/s %.1f", samples/time.Since(start).Seconds())
			const rows = 10000
			texts := []string{"design review café drawing", "func main() { return }", "research notes Δοκιμή", "材料 tables 2026-12"}
			start = time.Now()
			for batch := 0; batch < rows; batch += 500 {
				trialExec(t, c, "BEGIN IMMEDIATE")
				for i := batch; i < batch+500; i++ {
					trialExec(t, c, "INSERT INTO docs(body) VALUES(?)", fmt.Sprintf("%s topic%d", texts[i%len(texts)], i%100))
				}
				trialExec(t, c, "COMMIT")
			}
			t.Logf("FTS rows/s %.1f", rows/time.Since(start).Seconds())
			info, err := os.Stat(path + "-wal")
			if err != nil {
				t.Fatal(err)
			}
			start = time.Now()
			var busy, frames, written int
			if err := c.QueryRowContext(ctx, "PRAGMA wal_checkpoint(FULL)").Scan(&busy, &frames, &written); err != nil || busy != 0 || frames != written {
				t.Fatal(busy, frames, written, err)
			}
			t.Logf("WAL bytes %d, FULL checkpoint %v", info.Size(), time.Since(start))
			if err := c.Close(); err != nil {
				t.Fatal(err)
			}
			for _, q := range []struct {
				label, stmt string
				arg         func(int) any
				want        int
			}{
				{"metadata", "SELECT position FROM library_registrations_v1 WHERE position=?", func(i int) any { return i%samples + 1 }, 0},
				{"FTS", "SELECT count(*) FROM docs WHERE docs MATCH ?", func(i int) any { return fmt.Sprintf("topic%d", i%100) }, rows / 100},
			} {
				for _, reopen := range []bool{true, false} {
					db.SetMaxIdleConns(1)
					if reopen {
						db.SetMaxIdleConns(0)
					}
					var times []time.Duration
					for i := 0; i < samples; i++ {
						arg := q.arg(i)
						start = time.Now()
						var got int
						err := db.QueryRowContext(ctx, q.stmt, arg).Scan(&got)
						times = append(times, time.Since(start))
						want := q.want
						if q.label == "metadata" {
							want = arg.(int)
						}
						if err != nil || got != want {
							t.Fatal(got, want, err)
						}
					}
					slices.Sort(times)
					t.Logf("%s reopen=%t n=%d p50=%v p95=%v p99=%v", q.label, reopen, samples, times[249], times[474], times[494])
				}
			}
		})
	}
}
