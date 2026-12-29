package orm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type openDriver struct{}

type openConn struct{}

var (
	openLive  atomic.Int64
	openFails atomic.Pointer[error]
)

func init() { sql.Register("orm-open", openDriver{}) }

func (openDriver) Open(string) (driver.Conn, error) {
	if err := openFails.Load(); err != nil {
		return nil, *err
	}
	openLive.Add(1)
	return openConn{}, nil
}

func (openConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("no statements") }
func (openConn) Begin() (driver.Tx, error)           { return openConn{}, nil }
func (openConn) Commit() error                       { return nil }
func (openConn) Rollback() error                     { return nil }
func (openConn) Close() error                        { openLive.Add(-1); return nil }
func (openConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(1), nil
}

type pingConn struct{ openConn }

func (pingConn) Ping(context.Context) error { return errors.New("the server is starting") }

type pingDriver struct{}

func (pingDriver) Open(string) (driver.Conn, error) { openLive.Add(1); return pingConn{}, nil }

func TestOpenClose(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "orm-open", "x", Postgres, Pool(PoolConfig{MaxOpen: 7, MaxIdle: 6, MaxIdleTime: 5, MaxLifetime: 4}))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB := db.Querier().(*sql.DB)
	if n := sqlDB.Stats().MaxOpenConnections; n != 7 {
		t.Errorf("MaxOpen is %d", n)
	}
	for field, want := range map[string]int64{"maxIdleCount": 6, "maxIdleTime": 5, "maxLifetime": 4} {
		if got := reflect.ValueOf(sqlDB).Elem().FieldByName(field).Int(); got != want {
			t.Errorf("%s of the pool is %d, want %d", field, got, want)
		}
	}
	if err := db.Tx(ctx, func(tx *DB) error {
		if err := tx.Close(); !errors.Is(err, errNotOpened) {
			t.Errorf("Close in a transaction: %v", err)
		}
		return tx.Tx(ctx, func(inner *DB) error {
			if err := inner.Close(); !errors.Is(err, errNotOpened) {
				t.Errorf("Close in a savepoint: %v", err)
			}
			return nil
		})
	}); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("orm-open", "y")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	for name, d := range map[string]*DB{"With": db.With(other), "New": New(sqlDB, Postgres)} {
		if err := d.Close(); !errors.Is(err, errNotOpened) {
			t.Errorf("Close of %s: %v", name, err)
		}
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		t.Fatalf("a refused Close closed the pool: %v", err)
	}
	for range 2 {
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err := sqlDB.PingContext(ctx); err == nil {
		t.Error("the pool is open after Close")
	}
	if n := openLive.Load(); n != 0 {
		t.Errorf("%d connections left", n)
	}
}

func TestCloseInBatch(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "orm-open", "x", D1, D1Batch(func(context.Context, []BatchStatement) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Batch(ctx, func(b *DB) error {
		if err := b.Close(); !errors.Is(err, errNotOpened) {
			t.Errorf("Close in a batch: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Querier().(*sql.DB).PingContext(ctx); err != nil {
		t.Errorf("the batch closed the pool: %v", err)
	}
}

func TestOpenRefused(t *testing.T) {
	ctx := context.Background()
	send := D1Batch(func(context.Context, []BatchStatement) error { return nil })
	for want, open := range map[string]func() (*DB, error){
		"needs orm.Postgres": func() (*DB, error) { return Open(ctx, "orm-open", "x", Dialect{}) },
		"unknown driver":     func() (*DB, error) { return Open(ctx, "orm-none", "x", Postgres) },
		"only for orm.D1":    func() (*DB, error) { return Open(ctx, "orm-open", "x", SQLite, send) },
		"pgx keeps":          func() (*DB, error) { return Open(ctx, "orm-open", "x", Postgres, CacheStatements(5)) },
		"at least one":       func() (*DB, error) { return Open(ctx, "orm-open", "x", MySQL, CacheStatements(0)) },
		"negative":           func() (*DB, error) { return Open(ctx, "orm-open", "x", MySQL, Pool(PoolConfig{MaxOpen: -1})) },
		"is negative":        func() (*DB, error) { return Open(ctx, "orm-open", "x", MySQL, Pool(PoolConfig{MaxLifetime: -1})) },
		"9 connections idle": func() (*DB, error) {
			return Open(ctx, "orm-open", "x", MySQL, Pool(PoolConfig{MaxOpen: 5, MaxIdle: 9}))
		},
		"setting of Pool":      func() (*DB, error) { return Open(ctx, "orm-open", "x", MySQL, Pool(PoolConfig{MaxIdle: -1})) },
		"leave it at zero":     func() (*DB, error) { return Open(ctx, "orm-open", "x", MySQL, Pool(PoolConfig{MaxIdleTime: -1})) },
		"orm: Open: sql: unkn": func() (*DB, error) { return Open(ctx, "orm-none", "u:pw@h/d", MySQL) },
	} {
		db, err := open()
		if err == nil || db != nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, %v", want, db, err)
		}
	}
	func() {
		defer func() {
			if r, _ := recover().(string); !strings.Contains(r, "Pool is only for Open") {
				t.Errorf("New with Pool: %v", r)
			}
		}()
		New(&sql.DB{}, Postgres, Pool(PoolConfig{MaxOpen: 5}))
	}()
	sql.Register("orm-ping", pingDriver{})
	before := openLive.Load()
	if _, err := Open(ctx, "orm-ping", "x", Postgres); err == nil || !strings.Contains(err.Error(), "the server is starting") {
		t.Errorf("a failed ping: %v", err)
	}
	for range 100 {
		if openLive.Load() == before {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if n := openLive.Load(); n != before {
		t.Errorf("%d connections left after a failed ping", n-before)
	}
}

type codedErr struct{ text string }

func (e codedErr) Error() string  { return e.text }
func (codedErr) SQLState() string { return "28P01" }

func TestOpenErrorHidesPassword(t *testing.T) {
	for _, c := range []struct {
		d         Dialect
		dsn, text string
		hidden    bool
	}{
		{Postgres, "postgres://u:SEKRET@h/db", `parse "postgres://u:SEKRET@h/db": no`, true},
		{Postgres, "postgres://u:SEKRET/db", `invalid port ":SEKRET" after host`, true},
		{Postgres, "postgres://u:12/SEKRET@h/db", "database=SEKRET@h/db", true},
		{Postgres, "postgres://u:a%2FSEKRET@h/db", "lookup a/SEKRET", true},
		{Postgres, "postgres://postgres:postgres@h/%zz", `parse "postgres://postgres:postgres@h/%zz": no`, true},
		{Postgres, "postgres://u@h/db?password=SEKRET&sslmode=x", "password SEKRET", true},
		{Postgres, "host=h password=my SEKRET user=u", `missing "=" after "SEKRET"`, true},
		{Postgres, "host=h password='SEKRET user=u", `unterminated 'SEKRET user=u`, true},
		{Postgres, "host=h PASSWORD = SEKRET", "SEKRET", true},
		{Postgres, "postgres://u:/a?SEKRET+b@h/db", `missing "=" after "SEKRET"`, true},
		{Postgres, "u:SEKRET@h/db", `missing "=" after "u:SEKRET@h/db"`, true},
		{MySQL, "u:SEKRET/db", "default addr for network 'u:SEKRET' unknown", true},
		{MySQL, "u:S/T@tcp(h)", "default addr for network 'u:S' unknown", true},
		{MySQL, "u:SEKRETtcp(127.0.0.1:1)/db", "unknown network u:SEKRETtcp", true},
		{SQLite, "file:x.db?_pragma=key('SEKRET')", "near SEKRET", true},
		{SQLite, "file:x.db?_auth_pass=SEKRET", "SEKRET", true},
		{Postgres, "postgres://app:RN2gqb:nKU@NK%gM@db.local/x", `parse "postgres://app:xxxxx@NK%gM@db.local/x": no`, true},
		{MySQL, "app:=*ZQBVkw/Yb=R%4v@tcp(db:3306)/x", `invalid dbname "Yb=R%4v@tcp(db:3306)/x"`, true},

		{Postgres, "postgres://postgres:postgres@h/postgres", `lookup h: user "postgres"`, false},
		{Postgres, "postgres://localhost:5432/db", "dial tcp 127.0.0.1:5432", false},
		{Postgres, "postgres://u@localhost:5432/db", "dial tcp 127.0.0.1:5432", false},
		{Postgres, "postgres://[::1]:5432/db", "dial tcp [::1]:5432", false},
		{Postgres, "postgres://host1:5432,host2:5433/db", "lookup host2:5433", false},
		{Postgres, "postgres://u:SEKRET@localhost:5432/db", "lookup localhost: no such host", false},
		{Postgres, "host=localhost port=x password=SEKRET", `wrong value for "port": "x"`, false},
		{Postgres, "host=h password=SEKRET sslmode=bogus", `"bogus" is not supported`, false},
		{Postgres, "host=::1 port=x user=u password=SEK@RET", `wrong value for "port": "x"`, false},
		{Postgres, "host=h sslkey=client.pem passfile=pass.txt", "open client.pem, pass.txt: no such file", false},
		{MySQL, "u:SEKRET@tcp(db.local:3306)/db", "dial tcp db.local:3306: refused", false},
		{MySQL, "tcp(127.0.0.1:3306)/db", "dial tcp 127.0.0.1:3306: refused", false},
		{SQLite, "file:app.db?mode=ro", "unable to open app.db", false},
	} {
		err := openErr(c.d, c.dsn, fmt.Errorf("%s: %w", c.text, io.ErrUnexpectedEOF))
		if got := !strings.Contains(err.Error(), c.text); got != c.hidden {
			t.Errorf("%s with %q: hidden is %v: %v", c.dsn, c.text, got, err)
		}
		if errors.Is(err, io.ErrUnexpectedEOF) == c.hidden || c.hidden && strings.Contains(fmt.Sprintf("%#v %+v", err, err), "SEKRET") {
			t.Errorf("%s: %#v", c.dsn, err)
		}
	}
	slow := openErr(Postgres, "postgres://u:SEKRET@h/db", fmt.Errorf("SEKRET: %w", context.DeadlineExceeded))
	if !errors.Is(slow, context.DeadlineExceeded) || strings.Contains(slow.Error(), "SEKRET") {
		t.Errorf("a timeout: %v", slow)
	}
	coded := openErr(Postgres, "postgres://u:password@h/db", codedErr{"password authentication failed"})
	if !strings.Contains(coded.Error(), "authentication failed") {
		t.Errorf("the server's answer is left out: %v", coded)
	}
}

func TestErrNoRows(t *testing.T) {
	if ErrNoRows != sql.ErrNoRows {
		t.Error("ErrNoRows is not sql.ErrNoRows")
	}
}
