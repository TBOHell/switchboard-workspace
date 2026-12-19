// Package sqlitestore coordinates SQLite connections owned by Local Core.
// Only trusted internal repositories use these callbacks. Never forward SQL
// or a connection to a client, plugin or agent.
package sqlitestore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Limits struct {
	Readers     int
	BusyTimeout time.Duration
}

var ErrClosed = errors.New("SQLite coordinator closed")

// Each channel contains only idle, pinned physical connections. The single
// writer token serializes writes, snapshots and checkpoints. Unlike a bare
// sql.DB pool, no replacement connection can bypass initialization.
type Store struct {
	db              *sql.DB
	writer, readers chan *sql.Conn
	closing         chan struct{}
	mu              sync.Mutex
	active          sync.WaitGroup
	once            sync.Once
	closeErr        error
}

type openMode uint8

const (
	current openMode = iota
	initialize
	fixture
)

func (limits Limits) valid() bool {
	return limits.Readers >= 1 && limits.Readers <= 128 && limits.BusyTimeout >= time.Millisecond && limits.BusyTimeout%time.Millisecond == 0 && limits.BusyTimeout.Milliseconds() <= 1<<31-1
}

// openPool owns db even on error. Publish only after every connection passes.
func openPool(ctx context.Context, db *sql.DB, limits Limits, mode openMode) (*Store, error) {
	if db == nil {
		return nil, errors.New("missing database")
	}
	if !limits.valid() {
		db.Close()
		return nil, errors.New("invalid SQLite connection limits")
	}
	db.SetMaxOpenConns(1 + limits.Readers)
	s := &Store{db: db, writer: make(chan *sql.Conn, 1), readers: make(chan *sql.Conn, limits.Readers), closing: make(chan struct{})}
	for i := 0; i <= limits.Readers; i++ {
		c, err := db.Conn(ctx)
		if err != nil {
			s.Close()
			return nil, err
		}
		if i == 0 {
			s.writer <- c
		} else {
			s.readers <- c
		}
		if err := configure(ctx, c, limits.BusyTimeout, i != 0, mode); err != nil {
			s.Close()
			return nil, fmt.Errorf("SQLite connection %d: %w", i, err)
		}
		if i == 0 && mode == initialize {
			if err := migrateOne(ctx, c); err != nil {
				s.Close()
				return nil, err
			}
		}
	}
	return s, nil
}

func configure(ctx context.Context, c *sql.Conn, timeout time.Duration, reader bool, open openMode) error {
	busy := timeout.Milliseconds()
	settings := []string{fmt.Sprintf("PRAGMA busy_timeout=%d", busy), "PRAGMA trusted_schema=OFF", "PRAGMA foreign_keys=ON"}
	for _, stmt := range settings {
		if _, err := c.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	if !reader {
		// Never initialize an empty or damaged database as a side effect of open.
		var tables int
		if err := c.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&tables); err != nil {
			return err
		}
		if open == current {
			if err := verifySchema(ctx, c); err != nil {
				return err
			}
		}
		if tables == 0 && open != initialize {
			return errors.New("uninitialized database")
		}
		if err := integrity(ctx, c); err != nil {
			return err
		}
		if _, err := c.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
			return err
		}
	}
	if _, err := c.ExecContext(ctx, "PRAGMA synchronous=FULL"); err != nil {
		return err
	}
	queryOnly := 0
	if reader {
		queryOnly = 1
	}
	if _, err := c.ExecContext(ctx, fmt.Sprintf("PRAGMA query_only=%d", queryOnly)); err != nil {
		return err
	}
	var mode string
	if err := c.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil {
		return err
	}
	if mode != "wal" {
		return errors.New("WAL unavailable")
	}
	for _, p := range []struct {
		name string
		want int64
	}{
		{"foreign_keys", 1}, {"trusted_schema", 0}, {"synchronous", 2}, {"busy_timeout", busy}, {"query_only", int64(queryOnly)},
	} {
		var got int64
		if err := c.QueryRowContext(ctx, "PRAGMA "+p.name).Scan(&got); err != nil {
			return err
		}
		if got != p.want {
			return fmt.Errorf("unexpected SQLite %s setting: %d", p.name, got)
		}
	}
	return nil
}

func integrity(ctx context.Context, c *sql.Conn) error {
	var result string
	if err := c.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return errors.New("SQLite quick_check failed")
	}
	rows, err := c.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() {
		return errors.New("SQLite foreign key violation")
	}
	return rows.Err()
}

// Callbacks must finish their queries and transactions before returning.
// Do not retain connections, change settings, call Close or reenter the pool.
func (s *Store) Read(ctx context.Context, fn func(*sql.Conn) error) error {
	return s.use(ctx, s.readers, fn)
}
func (s *Store) Write(ctx context.Context, fn func(*sql.Conn) error) error {
	return s.use(ctx, s.writer, fn)
}
func (s *Store) use(ctx context.Context, idle chan *sql.Conn, fn func(*sql.Conn) error) error {
	s.mu.Lock()
	select {
	case <-s.closing:
		s.mu.Unlock()
		return ErrClosed
	default:
		s.active.Add(1)
	}
	s.mu.Unlock()
	defer s.active.Done()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.closing:
		return ErrClosed
	case c := <-idle:
		defer func() { idle <- c }()
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case <-s.closing:
			return ErrClosed
		default:
			return fn(c)
		}
	}
}

// Close rejects queued work, waits for in-flight callbacks, then releases
// pinned connections. A canceled queue wait never starts a transaction.
func (s *Store) Close() error {
	s.once.Do(func() {
		s.mu.Lock()
		close(s.closing)
		s.mu.Unlock()
		s.active.Wait()
		for _, pool := range []chan *sql.Conn{s.writer, s.readers} {
			for len(pool) > 0 {
				s.closeErr = errors.Join(s.closeErr, (<-pool).Close())
			}
		}
		s.closeErr = errors.Join(s.closeErr, s.db.Close())
	})
	return s.closeErr
}

type Checkpoint struct {
	Busy, Frames, Written int
	Elapsed               time.Duration
}

// Checkpoint makes passive progress without forcing readers to release
// their snapshots. Frames > Written can persist during a long read.
func (s *Store) Checkpoint(ctx context.Context) (Checkpoint, error) {
	var p Checkpoint
	err := s.Write(ctx, func(c *sql.Conn) error {
		start := time.Now()
		err := c.QueryRowContext(ctx, "PRAGMA wal_checkpoint(PASSIVE)").Scan(&p.Busy, &p.Frames, &p.Written)
		p.Elapsed = time.Since(start)
		if err != nil {
			return err
		}
		if p.Frames < 0 || p.Written < 0 || p.Written > p.Frames {
			return errors.New("invalid WAL checkpoint result")
		}
		return nil
	})
	return p, err
}
