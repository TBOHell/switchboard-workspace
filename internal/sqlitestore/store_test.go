package sqlitestore

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"os"
	"testing"
	"time"
)

// This connector only exercises queue ownership and shutdown. The isolated
// candidate tests exercise the actual SQLite settings, queries and WAL.
type connector struct{}
type connection struct{}

func (connector) Driver() driver.Driver                        { return nil }
func (connector) Connect(context.Context) (driver.Conn, error) { return connection{}, nil }
func (connection) Prepare(string) (driver.Stmt, error)         { return nil, driver.ErrSkip }
func (connection) Close() error                                { return nil }
func (connection) Begin() (driver.Tx, error)                   { return nil, driver.ErrSkip }

func queueFixture(t *testing.T) *Store {
	t.Helper()
	db := sql.OpenDB(connector{})
	s := &Store{db: db, writer: make(chan *sql.Conn, 1), readers: make(chan *sql.Conn, 2), closing: make(chan struct{})}
	for _, pool := range []chan *sql.Conn{s.writer, s.readers, s.readers} {
		c, err := db.Conn(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		pool <- c
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestQueueAndShutdown(t *testing.T) {
	s := queueFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	entered := make(chan struct{}, 3)
	release := make(chan struct{})
	finished := make(chan error, 3)
	hold := func(*sql.Conn) error {
		entered <- struct{}{}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-release:
			return nil
		}
	}
	go func() { finished <- s.Write(ctx, hold) }()
	for i := 0; i < 2; i++ {
		go func() { finished <- s.Read(ctx, hold) }()
	}
	for i := 0; i < 3; i++ {
		select {
		case <-entered:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	unexpected := func(*sql.Conn) error { return errors.New("unexpected callback") }
	for _, use := range []func(context.Context, func(*sql.Conn) error) error{s.Read, s.Write} {
		queued, stop := context.WithTimeout(ctx, 10*time.Millisecond)
		err := use(queued, unexpected)
		stop()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	}
	pending := make(chan error, 1)
	go func() { pending <- s.Write(ctx, unexpected) }()
	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()
	if err := <-pending; !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
	select {
	case <-closed:
		t.Fatal("closed with active leases")
	default:
	}
	close(release)
	for i := 0; i < 3; i++ {
		if err := <-finished; err != nil {
			t.Fatal(err)
		}
	}
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
	if err := s.Read(ctx, unexpected); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCallbackFailureReleasesWriter(t *testing.T) {
	s := queueFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	marker := errors.New("write refused")
	if err := s.Write(ctx, func(*sql.Conn) error { return marker }); err != marker {
		t.Fatal(err)
	}
	if err := s.Write(ctx, func(*sql.Conn) error { return nil }); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := s.Write(ctx, func(*sql.Conn) error { return marker }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
func TestInvalidLimits(t *testing.T) {
	for _, limits := range []Limits{{}, {0, time.Second}, {1, 0}, {-1, time.Millisecond}, {1, time.Microsecond}, {1, 1000 * time.Hour}, {129, time.Second}} {
		if _, err := openPool(context.Background(), sql.OpenDB(connector{}), limits, current); err == nil {
			t.Fatal(limits)
		}
	}
}

func TestSnapshotRefusesUnsafeDestinations(t *testing.T) {
	s := queueFixture(t)
	dir := t.TempDir()
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Snapshot(context.Background(), dir); err == nil {
		t.Fatal("public directory accepted")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Snapshot(ctx, dir); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
}
