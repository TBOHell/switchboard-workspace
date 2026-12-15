#!/usr/bin/env python3
"""G1 database workload (fifth follow-up). Runs inside the sandbox and
exercises SQLite the way ADR-0020 proposes: WAL, synchronous=FULL, one
writer with a concurrent reader process, FTS5, a checkpoint and an
integrity check. Prints key=value results only; no paths or contents."""
import os
import sqlite3
import sys
import time

path = sys.argv[1]
for suffix in ("", "-wal", "-shm"):
    try:
        os.unlink(path + suffix)
    except FileNotFoundError:
        pass


def out(k, v):
    print(f"db_{k}={v}", flush=True)


out("sqlite_version", sqlite3.sqlite_version)
w = sqlite3.connect(path, isolation_level=None)
out("journal_mode", w.execute("PRAGMA journal_mode=WAL").fetchone()[0])
w.execute("PRAGMA synchronous=FULL")
out("synchronous", w.execute("PRAGMA synchronous").fetchone()[0])
w.execute("CREATE TABLE rec(id INTEGER PRIMARY KEY, body TEXT NOT NULL)")
try:
    w.execute("CREATE VIRTUAL TABLE rec_fts USING fts5(body)")
    out("fts5", "available")
    fts = True
except sqlite3.OperationalError:
    out("fts5", "missing")
    fts = False

# concurrent reader in a separate process, reading while the writer commits
r_fd, w_fd = os.pipe()
pid = os.fork()
if pid == 0:
    os.close(w_fd)
    os.set_blocking(r_fd, False)
    rc = sqlite3.connect(path)
    reads = errors = 0
    deadline = time.time() + 30
    while time.time() < deadline:
        try:
            rc.execute("SELECT count(*) FROM rec").fetchone()
            reads += 1
        except sqlite3.OperationalError:
            errors += 1
        try:
            if os.read(r_fd, 1) == b"":  # writer closed the pipe: done
                break
        except BlockingIOError:
            pass
        time.sleep(0.01)
    print(f"db_reader_reads_positive={'yes' if reads > 0 else 'no'}", flush=True)
    print(f"db_reader_errors={errors}", flush=True)
    os._exit(0)
os.close(r_fd)

t0 = time.time()
batches, per = 50, 200
for b in range(batches):
    w.execute("BEGIN IMMEDIATE")
    rows = [(f"record {b}-{i} sandbox drill text",) for i in range(per)]
    w.executemany("INSERT INTO rec(body) VALUES (?)", rows)
    if fts:
        w.executemany("INSERT INTO rec_fts(body) VALUES (?)", rows)
    w.execute("COMMIT")
out("commits", batches)
out("rows", w.execute("SELECT count(*) FROM rec").fetchone()[0])
out("write_seconds", f"{time.time() - t0:.2f}")
os.close(w_fd)
os.waitpid(pid, 0)
if fts:
    out("fts_hits", w.execute(
        "SELECT count(*) FROM rec_fts WHERE rec_fts MATCH 'drill'").fetchone()[0])
out("checkpoint", "|".join(map(str, w.execute(
    "PRAGMA wal_checkpoint(TRUNCATE)").fetchone())))
out("integrity", w.execute("PRAGMA integrity_check").fetchone()[0])
w.close()
r = sqlite3.connect(path)
out("reopen_rows", r.execute("SELECT count(*) FROM rec").fetchone()[0])
r.close()
out("result", "pass")
