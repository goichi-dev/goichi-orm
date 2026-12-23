package orm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type stmtDriver struct {
	prepared, closed, open atomic.Int64
	fail                   atomic.Pointer[func(q string, reused bool) error]
	slow                   atomic.Bool
}

type stmtConn struct{ d *stmtDriver }

type stmtStmt struct {
	d      *stmtDriver
	q      string
	runs   atomic.Int64
	closed atomic.Bool
}

type oneRow struct{ done bool }

func (d *stmtDriver) Open(string) (driver.Conn, error)             { return stmtConn{d}, nil }
func (d *stmtDriver) Connect(context.Context) (driver.Conn, error) { return stmtConn{d}, nil }
func (d *stmtDriver) Driver() driver.Driver                        { return d }
func (stmtConn) Close() error                                      { return nil }
func (c stmtConn) Begin() (driver.Tx, error)                       { return c, nil }
func (stmtConn) Commit() error                                     { return nil }
func (stmtConn) Rollback() error                                   { return nil }
func (r *oneRow) Columns() []string                                { return []string{"n"} }
func (r *oneRow) Close() error                                     { return nil }
func (s *stmtStmt) NumInput() int                                  { return -1 }
func (s *stmtStmt) Exec(a []driver.Value) (driver.Result, error) {
	return driver.RowsAffected(1), s.run()
}
func (s *stmtStmt) Query(a []driver.Value) (driver.Rows, error) { return &oneRow{}, s.run() }

func (c stmtConn) Prepare(q string) (driver.Stmt, error) {
	c.d.prepared.Add(1)
	c.d.open.Add(1)
	return &stmtStmt{d: c.d, q: q}, nil
}

func (s *stmtStmt) Close() error {
	if s.closed.Swap(true) {
		return nil
	}
	s.d.closed.Add(1)
	s.d.open.Add(-1)
	return nil
}

func (s *stmtStmt) run() error {
	if s.closed.Load() {
		return fmt.Errorf("%s ran after it was closed", s.q)
	}
	if s.d.slow.Load() {
		time.Sleep(50 * time.Microsecond)
	}
	if f := s.d.fail.Load(); f != nil {
		return (*f)(s.q, s.runs.Add(1) > 0)
	}
	return nil
}

func (r *oneRow) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done, dest[0] = true, int64(7)
	return nil
}

func stmtDB(t *testing.T, n, conns int) (*DB, *stmtDriver) {
	t.Helper()
	d := &stmtDriver{}
	pool := sql.OpenDB(d)
	pool.SetMaxOpenConns(conns)
	pool.SetMaxIdleConns(conns)
	t.Cleanup(func() { pool.Close() })
	return New(pool, MySQL, CacheStatements(n)), d
}

func TestCacheStatements(t *testing.T) {
	ctx := context.Background()
	db, d := stmtDB(t, 2, 1)
	run := func(q string) {
		t.Helper()
		if n, err := Get[int64](ctx, db, Unsafe(q), 1); err != nil || n != 7 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
	wants := func(what string, prepared, open int64) {
		t.Helper()
		if p, o := d.prepared.Load(), d.open.Load(); p != prepared || o != open {
			t.Fatalf("%s: prepared %d, open %d; want %d, %d", what, p, o, prepared, open)
		}
	}
	run("SELECT a WHERE x = ?")
	wants("once", 1, 0)
	for range 20 {
		run("SELECT a WHERE x = ?")
	}
	wants("again", 2, 1)
	run("SELECT b WHERE x = ?")
	run("SELECT b WHERE x = ?")
	wants("a second statement", 4, 2)
	run("SELECT a WHERE x = ?")
	run("SELECT c WHERE x = ?")
	run("SELECT c WHERE x = ?")
	wants("a third takes the place of b", 6, 2)
	run("SELECT a WHERE x = ?")
	wants("a stays", 6, 2)
	for i := range 50 {
		run(fmt.Sprintf("SELECT %d WHERE x = ?", i))
	}
	run("SELECT a WHERE x = ?")
	wants("SQL that runs once takes no place", 56, 2)
	long := "SELECT '" + strings.Repeat("x", maxCachedSQL) + "' WHERE x = ?"
	run(long)
	run(long)
	run(long)
	wants("long SQL is not kept", 59, 2)
}

func TestCacheStatementsInTx(t *testing.T) {
	ctx := context.Background()
	db, d := stmtDB(t, 4, 1)
	const q = "SELECT a WHERE x = ?"
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	in := func() {
		t.Helper()
		err := db.Tx(ctx, func(tx *DB) error {
			for range 5 {
				if _, err := Get[int64](ctx, tx, q, 1); err != nil {
					return err
				}
			}
			return tx.Tx(ctx, func(tx *DB) error {
				_, err := tx.Exec(ctx, q, 1)
				return err
			})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	in()
	if len(db.stmts.items) != 0 {
		t.Fatal("a transaction prepared for the pool, which needs a second connection")
	}
	for range 2 {
		if _, err := Get[int64](ctx, db, q, 1); err != nil {
			t.Fatal(err)
		}
	}
	before := d.prepared.Load()
	in()
	if n := d.prepared.Load() - before; n != 2 {
		t.Fatalf("a transaction prepared %d times, want only the two savepoint statements", n)
	}
	if n := d.open.Load(); n != 1 {
		t.Fatalf("%d statements open, want 1", n)
	}
}

func TestCacheStatementsConcurrent(t *testing.T) {
	ctx := context.Background()
	db, d := stmtDB(t, 3, 8)
	d.slow.Store(true)
	var wg sync.WaitGroup
	for g := range 16 {
		wg.Go(func() {
			for i := range 300 {
				q := Unsafe(fmt.Sprintf("SELECT %d WHERE x = ?", (g+i*i)%7))
				var err error
				if i%5 == 0 {
					err = db.Tx(ctx, func(tx *DB) error {
						_, err := Get[int64](ctx, tx, q, i)
						return err
					})
				} else {
					_, err = Get[int64](ctx, db, q, i)
				}
				if err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Wait()
	if n := len(db.stmts.items); n != 3 || db.stmts.order.Len() != 3 {
		t.Errorf("%d statements kept, %d in order, want 3", n, db.stmts.order.Len())
	}
	if n := d.open.Load(); n > 3*8 {
		t.Errorf("%d statements open on 8 connections, want at most 24", n)
	}
	for _, e := range db.stmts.items {
		if st := e.Value.(*statement); st.users != 0 {
			t.Errorf("%s still has %d users", st.key.query, st.users)
		}
	}
}

func TestCacheStatementsRefused(t *testing.T) {
	for number, all := range map[uint16]bool{1615: false, 1243: false, 1461: true, 1062: false} {
		for _, inTx := range []bool{false, true} {
			ctx := context.Background()
			db, d := stmtDB(t, 4, 1)
			for _, q := range []string{"SELECT a WHERE x = ?", "SELECT b WHERE x = ?"} {
				for range 2 {
					if _, err := Get[int64](ctx, db, Unsafe(q), 1); err != nil {
						t.Fatal(err)
					}
				}
			}
			failed := 0
			fail := func(string, bool) error {
				if failed++; failed == 1 {
					return &MySQLError{Number: number, Message: "refused"}
				}
				return nil
			}
			d.fail.Store(&fail)
			get := func(db *DB) error {
				_, err := Get[int64](ctx, db, "SELECT a WHERE x = ?", 1)
				return err
			}
			var err error
			if inTx {
				err = db.Tx(ctx, get)
			} else {
				err = get(db)
			}
			kept, wantErr := 1, number == 1062
			if all {
				kept = 0
			}
			if wantErr {
				kept = 2
			}
			if (err != nil) != wantErr || len(db.stmts.items) != kept || d.open.Load() != int64(kept) {
				t.Errorf("%d inTx=%v: %v, %d kept, %d open, want %d", number, inTx, err, len(db.stmts.items), d.open.Load(), kept)
			}
			if wantErr && failed != 1 {
				t.Errorf("%d ran %d times: a statement that may have run was sent again", number, failed)
			}
		}
	}
}

func TestCacheStatementsWith(t *testing.T) {
	db, _ := stmtDB(t, 4, 2)
	pool := db.Querier().(*sql.DB)
	if db.With(pool).stmts != db.stmts {
		t.Error("With the same pool lost the statements")
	}
	other := sql.OpenDB(&stmtDriver{})
	defer other.Close()
	tx, err := other.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if db.With(other).stmts != nil || db.With(tx).stmts != nil {
		t.Error("With another database took statements of this one")
	}
}

func TestCacheStatementsMistakes(t *testing.T) {
	pool := sql.OpenDB(&stmtDriver{})
	defer pool.Close()
	for name, make := range map[string]func(){
		"zero":     func() { New(pool, MySQL, CacheStatements(0)) },
		"negative": func() { New(pool, MariaDB, CacheStatements(-1)) },
		"postgres": func() { New(pool, Postgres, CacheStatements(10)) },
		"querier":  func() { New(&captured{}, MySQL, CacheStatements(10)) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s was accepted", name)
				}
			}()
			make()
		}()
	}
}

func TestCacheStatementsTakenWhileLeaving(t *testing.T) {
	ctx := context.Background()
	db, d := stmtDB(t, 1, 1)
	const q = "SELECT a WHERE x = ?"
	db.stmts.take(ctx, q, nil, true)
	st := db.stmts.take(ctx, q, nil, true)
	for range 2 {
		if _, err := Get[int64](ctx, db, "SELECT b WHERE x = ?", 1); err != nil {
			t.Fatal(err)
		}
	}
	if !st.out {
		t.Fatal("the statement did not leave")
	}
	if _, err := st.stmt.ExecContext(ctx, 1); err != nil {
		t.Errorf("closed while in use: %v", err)
	}
	db.stmts.release(st)
	if n := d.open.Load(); n != 1 {
		t.Errorf("%d statements open, want 1", n)
	}
}

func TestCacheStatementsCancelledInTx(t *testing.T) {
	ctx := context.Background()
	db, _ := stmtDB(t, 4, 1)
	const q = "SELECT a WHERE x = ?"
	for range 2 {
		if _, err := Get[int64](ctx, db, q, 1); err != nil {
			t.Fatal(err)
		}
	}
	err := db.Tx(ctx, func(tx *DB) error {
		gone, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := Get[int64](gone, tx, q, 1); err == nil {
			t.Error("ran with a cancelled context")
		}
		_, err := Get[int64](ctx, tx, q, 1)
		return err
	})
	if err != nil {
		t.Errorf("one cancelled statement broke the next: %v", err)
	}
}

func TestCacheStatementsMakeRoomForOthers(t *testing.T) {
	ctx := context.Background()
	db, d := stmtDB(t, 4, 1)
	for range 2 {
		if _, err := Get[int64](ctx, db, "SELECT a WHERE x = ?", 1); err != nil {
			t.Fatal(err)
		}
	}
	fail := func(string, bool) error {
		if d.open.Load() > 1 {
			return &MySQLError{Number: 1461, Message: "no room"}
		}
		return nil
	}
	d.fail.Store(&fail)
	if _, err := Get[int64](ctx, db, "SELECT b WHERE x = ?", 1); err != nil {
		t.Errorf("a query beside the kept ones: %v", err)
	}
	for range 2 {
		if _, err := Get[int64](ctx, db, "SELECT a WHERE x = ?", 1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(ctx, "UPDATE a SET b = ?", 1); err != nil {
		t.Errorf("an Exec beside the kept ones: %v", err)
	}
	always := func(string, bool) error { return &MySQLError{Number: 1461, Message: "no room"} }
	d.fail.Store(&always)
	if _, err := Get[int64](ctx, db, "SELECT c WHERE x = ?", 1); err == nil {
		t.Error("the error of a server that stays full was lost")
	}
}

func TestValueKinds(t *testing.T) {
	type name string
	var none *string
	var unset *Date
	text := "a"
	now := time.Now()
	in := []any{1, uint8(2), 1.5, true, "a", name("a"), []byte("a"), []byte("1"), "", "12", "-1", "1.5", "2026-01-02", []byte(nil), nil, none, unset, &text, now, &now,
		sql.NullString{}, sql.NullString{String: "a", Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, NewDate(2026, 1, 2), json.RawMessage("{}")}
	out, kinds, ok := valueKinds(in, nil)
	if !ok || string(kinds) != "iufbssSDeddmpnnnnsttnsipS" {
		t.Errorf("got %s %t", kinds, ok)
	}
	if in[21] != (sql.NullString{String: "a", Valid: true}) || out[21] != "a" {
		t.Errorf("the caller's values changed, or the held one is not used: %v %v", in[21], out[21])
	}
	if _, _, ok := valueKinds([]any{struct{}{}}, nil); ok {
		t.Error("a value of an unknown kind took a kept statement")
	}
}

func TestValueKindsAllocs(t *testing.T) {
	values := []any{1, "a", 2.5, time.Now(), nil}
	if n := testing.AllocsPerRun(100, func() {
		var buf [64]byte
		if _, _, ok := valueKinds(values, buf[:0]); !ok {
			t.Fatal("not ok")
		}
	}); n > 1 {
		t.Errorf("%v allocations", n)
	}
}
