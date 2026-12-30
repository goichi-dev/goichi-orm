// Package orm is goichi-orm: SQL for Postgres, MySQL/MariaDB, SQLite and D1 with the
// placeholders people already know, results scanned into typed structs, and
// transactions that cannot be left open.
//
//	import orm "github.com/goichi-dev/goichi-orm"
//
//	db, err := orm.Open(ctx, "pgx", dsn, orm.Postgres)
//	users, err := orm.Select[User](ctx, db, "SELECT * FROM users WHERE id IN (?)", ids)
//
// It works on database/sql, so the driver is yours (pgx's stdlib, lib/pq,
// go-sql-driver/mysql, modernc.org/sqlite) and so is everything else that speaks database/sql:
// New takes a *sql.DB you have, and sqlx shares it and its transactions through With.
package orm

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	kindPostgres byte = iota + 1
	kindMySQL
	kindSQLite
)

var (
	// Postgres writes placeholders as $1, $2 and knows dollar-quoted strings.
	Postgres = Dialect{kind: kindPostgres, name: "postgres"}
	// MySQL (8.0.19 or later): ? placeholders, backslash escapes, # comments.
	MySQL = Dialect{kind: kindMySQL, name: "mysql"}
	// MariaDB reads SQL as MySQL does; only the upsert syntax differs.
	MariaDB = Dialect{kind: kindMySQL, name: "mariadb", maria: true}
	// SQLite (3.35 or later): ? placeholders, times kept as UTC text.
	SQLite = Dialect{kind: kindSQLite, name: "sqlite"}
	// D1 is SQLite at Cloudflare: 100 values a statement, no transactions.
	D1 = Dialect{kind: kindSQLite, name: "d1", d1: true}
)

// Dialect is the SQL flavour of a database: Postgres, MySQL, MariaDB, SQLite or D1.
type Dialect struct {
	kind  byte
	name  string
	maria bool
	d1    bool
}

// String returns "postgres", "mysql", "mariadb", "sqlite" or "d1".
func (d Dialect) String() string { return d.name }

// Querier runs SQL. *sql.DB, *sql.Conn and *sql.Tx satisfy it, and so do
// sqlx's DB and Tx.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type beginner interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
}

// Query describes one statement for the OnQuery hook. SQL is the statement as
// sent, with placeholders; the values are never included, only their count.
// Err is the driver's, and a database may quote a value in it, as MySQL does in
// "Duplicate entry 'x' for key": keep it out of logs that must not hold
// personal data.
type Query struct {
	SQL      string
	Args     int
	Duration time.Duration
	Err      error
}

// Option changes a DB made by Open or New.
type Option func(*config)

type config struct {
	onQuery     func(Query)
	onRepeat    func(Repeat)
	repeatLimit int
	readOnly    bool

	cacheStatements bool
	statementLimit  int

	batch func(context.Context, []BatchStatement) error

	pool *PoolConfig

	// wall is the time zone that timestamps without one are read in.
	wall    *time.Location
	wallSet bool
	// opened is the pool that Open made, for Close.
	opened *sql.DB
}

// OnQuery calls fn after every statement, for logs and metrics. fn runs on the
// caller's goroutine, so keep it short.
func OnQuery(fn func(Query)) Option {
	return func(c *config) { c.onQuery = fn }
}

// ReadTimestampsIn reads the columns of Postgres that have no time zone, "timestamp", as
// the clock of loc. The database keeps only what the clock showed, and the driver
// calls that UTC, so 08:30 written in Bangkok comes back as 15:30 there:
//
//	bangkok, err := time.LoadLocation("Asia/Bangkok")
//	db, err := orm.Open(ctx, "pgx", dsn, orm.Postgres, orm.ReadTimestampsIn(bangkok))
//
// It is for a database that has such columns already; a "timestamptz" keeps the
// moment and needs nothing. Only reading changes: a value is written by its own clock,
// so give a time.Time from elsewhere as t.In(loc). CreatedAt and UpdatedAt are.
//
// It is an error on the other databases: MySQL and MariaDB take loc=... in the DSN.
func ReadTimestampsIn(loc *time.Location) Option {
	return func(c *config) { c.wall, c.wallSet = loc, true }
}

// DB runs statements on a database or inside a transaction. It is safe for
// concurrent use when its Querier is (a *sql.DB is; a transaction is not).
type DB struct {
	q       Querier
	dialect Dialect
	cfg     *config
	inTx    bool
	depth   int
	// ended is shared by a transaction and the savepoints in it.
	ended *endedTx
	stmts *statements
	batch *batch
	// named is the model of the table that Table.Table picked, for one call.
	named *model
	// on is the condition of its last join.
	on *joinOn
	// filled is shared like ended, and nil outside Tx.
	filled *filledFields
}

// New returns a DB over q, usually a *sql.DB you opened, for the dialect d. Open
// does both.
func New(q Querier, d Dialect, opts ...Option) *DB {
	if d.kind == 0 {
		panic("orm: New needs orm.Postgres, orm.MySQL, orm.MariaDB, orm.SQLite or orm.D1")
	}
	if q == nil {
		panic("orm: New needs a database")
	}
	cfg, err := configOf(d, opts)
	if err != nil {
		panic(err.Error())
	}
	if cfg.pool != nil {
		panic("orm: the option Pool is only for Open; New takes a pool that is yours, so set it on the *sql.DB")
	}
	return newRoot(q, d, cfg)
}

// configOf applies the options and checks what can be known before there is a database.
func configOf(d Dialect, opts []Option) (*config, error) {
	cfg := &config{}
	for _, o := range opts {
		o(cfg)
	}
	if cfg.batch != nil && !d.d1 {
		return nil, errors.New("orm: the option D1Batch is only for orm.D1")
	}
	if cfg.wallSet {
		switch {
		case cfg.wall == nil:
			return nil, errors.New("orm: ReadTimestampsIn needs a time zone, and it is nil")
		case d.kind == kindMySQL:
			return nil, fmt.Errorf("orm: ReadTimestampsIn is only for orm.Postgres; the driver of %s takes loc=... in the DSN", d)
		case d.kind != kindPostgres:
			return nil, fmt.Errorf("orm: ReadTimestampsIn is only for orm.Postgres; a time of %s without a zone is UTC", d)
		}
	}
	if cfg.pool != nil {
		if err := cfg.pool.check(); err != nil {
			return nil, err
		}
	}
	if cfg.cacheStatements {
		if err := checkStatementCache(d, cfg.statementLimit); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

func newRoot(q Querier, d Dialect, cfg *config) *DB {
	_, canBegin := q.(beginner)
	db := newDB(q, d, cfg, !canBegin)
	if cfg.cacheStatements {
		db.stmts = newStatements(q, cfg.statementLimit)
	}
	return db
}

func newDB(q Querier, d Dialect, cfg *config, inTx bool) *DB {
	if !inTx {
		return &DB{q: q, dialect: d, cfg: cfg}
	}
	t := &struct {
		db    DB
		ended endedTx
	}{}
	t.db = DB{q: q, dialect: d, cfg: cfg, inTx: true, ended: &t.ended}
	return &t.db
}

// With returns a DB with the same dialect and options that runs on q instead,
// such as a *sql.Tx or *sqlx.Tx begun elsewhere. A Querier that cannot begin
// a transaction is taken to be one, so Tx on the result uses savepoints.
func (db *DB) With(q Querier) *DB {
	if q == nil {
		panic("orm: With needs a database")
	}
	_, canBegin := q.(beginner)
	other := newDB(q, db.dialect, db.cfg, !canBegin)
	if sqlDB, ok := q.(*sql.DB); ok && db.stmts != nil && sqlDB == db.stmts.db {
		other.stmts = db.stmts
	}
	if db.batch != nil && db.batch.must != nil {
		other.batch = &batch{must: db.batch.must}
	}
	return other
}

// Querier returns what db runs statements on, to hand to other code.
func (db *DB) Querier() Querier { return db.q }

// Dialect returns the dialect given to Open or New.
func (db *DB) Dialect() Dialect { return db.dialect }

// Exec runs a statement that returns no rows. The statement must be a
// constant; see Unsafe for the rest. BEGIN, COMMIT and ROLLBACK are errors, as
// Tx does that, and so is a statement that commits by itself in a transaction on
// MySQL or MariaDB, such as CREATE TABLE.
func (db *DB) Exec(ctx context.Context, query constSQL, args ...any) (sql.Result, error) {
	if err := checkFilters(string(query), args, true); err != nil {
		return nil, err
	}
	if err := db.readOnlyErr(string(query)); err != nil {
		return nil, err
	}
	if err := db.checkStatement(string(query)); err != nil {
		return nil, err
	}
	q, values, err := bindIn(db.dialect, string(query), args, db.inTx)
	if err != nil {
		return nil, err
	}
	return db.run(ctx, q, values)
}

// Rows runs a query, a constant or Unsafe, and returns the rows to read one by
// one. Close them. A SELECT that locks rows, as FOR UPDATE does, is an error
// outside a transaction.
func (db *DB) Rows(ctx context.Context, query constSQL, args ...any) (*sql.Rows, error) {
	if err := checkFilters(string(query), args, false); err != nil {
		return nil, err
	}
	q, values, err := bindIn(db.dialect, string(query), args, db.inTx)
	if err != nil {
		return nil, err
	}
	return db.query(ctx, q, values)
}

func (db *DB) run(ctx context.Context, q string, values []any) (sql.Result, error) {
	if db.batch == nil {
		db.countRepeat(ctx, q)
	}
	return db.send(ctx, q, values)
}

// send runs a statement that OnRepeat does not count: one of a set that was
// split, or a savepoint.
func (db *DB) send(ctx context.Context, q string, values []any) (sql.Result, error) {
	if err := db.endedErr(); err != nil {
		return nil, err
	}
	if err := db.readOnlyErr(q); err != nil {
		return nil, err
	}
	values, err := db.driverValues(values)
	if err != nil {
		return nil, err
	}
	if db.batch != nil {
		return db.batch.add(q, values)
	}
	start := db.now()
	res, err := db.execContext(ctx, q, values)
	db.report(q, len(values), start, err)
	return res, db.failed(err)
}

func (db *DB) query(ctx context.Context, q string, values []any) (*sql.Rows, error) {
	if db.batch != nil {
		return nil, cmp.Or(db.batch.usable(), errBatchRead)
	}
	if err := db.endedErr(); err != nil {
		return nil, err
	}
	if err := db.readOnlyErr(q); err != nil {
		return nil, err
	}
	db.countRepeat(ctx, q)
	values, err := db.driverValues(values)
	if err != nil {
		return nil, err
	}
	start := db.now()
	rows, err := db.queryContext(ctx, q, values)
	db.report(q, len(values), start, err)
	return rows, db.failed(err)
}

func (db *DB) now() time.Time {
	if db.cfg.onQuery == nil {
		return time.Time{}
	}
	return time.Now()
}

func (db *DB) report(q string, n int, start time.Time, err error) {
	if db.cfg.onQuery != nil {
		db.cfg.onQuery(Query{SQL: q, Args: n, Duration: time.Since(start), Err: err})
	}
}

// Tx runs fn in a transaction: committed when fn returns nil, rolled back when
// it returns an error or panics (the panic goes on after the rollback). Inside
// a transaction, Tx uses a savepoint, so an inner failure undoes only its own
// work. After a deadlock on MySQL or MariaDB, which ends the whole transaction,
// nothing more runs in it and Tx returns ErrRetry whatever fn returns, unless fn
// returns an error itself.
func (db *DB) Tx(ctx context.Context, fn func(tx *DB) error) error {
	return db.TxOptions(ctx, nil, fn)
}

// TxOptions is Tx with isolation level or read-only options. Options cannot be
// changed inside a transaction. SQLite drivers ignore ReadOnly, so there it is
// checked as the option ReadOnly does.
func (db *DB) TxOptions(ctx context.Context, opts *sql.TxOptions, fn func(tx *DB) error) error {
	if db.dialect.d1 {
		return errD1Tx
	}
	if db.batch != nil {
		return errMust
	}
	if db.inTx {
		if opts != nil {
			return errors.New("orm: transaction options cannot change inside a transaction")
		}
		return db.savepoint(ctx, fn)
	}
	if db.cfg.readOnly {
		ro := sql.TxOptions{ReadOnly: true}
		if opts != nil {
			ro.Isolation = opts.Isolation
		}
		opts = &ro
	}
	b := db.q.(beginner)
	sqlTx, err := b.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	cfg := db.cfg
	if db.dialect.kind == kindSQLite && opts != nil && opts.ReadOnly && !cfg.readOnly {
		own := *cfg
		own.readOnly = true
		cfg = &own
	}
	tx := newDB(sqlTx, db.dialect, cfg, true)
	tx.stmts = db.stmts
	tx.filled = &filledFields{}
	committed := false
	defer func() {
		if !committed {
			tx.filled.undo(0)
		}
	}()
	done := false
	defer func() {
		if !done {
			_ = sqlTx.Rollback()
		}
	}()
	if err := fn(tx); err != nil {
		done = true
		err = whyDone(ctx, err)
		if rbErr := sqlTx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) && tx.endedErr() == nil {
			return errors.Join(err, rbErr)
		}
		return err
	}
	if err := tx.endedErr(); err != nil {
		return err
	}
	done = true
	err = whyDone(ctx, dbErr(sqlTx.Commit()))
	committed = err == nil
	return err
}

// whyDone adds the error of ctx to that of a transaction it ended. database/sql rolls
// back by itself then, and a statement after that says only that there is none.
func whyDone(ctx context.Context, err error) error {
	if cause := ctx.Err(); cause != nil && errors.Is(err, sql.ErrTxDone) && !errors.Is(err, cause) {
		return fmt.Errorf("%w: %w", cause, err)
	}
	return err
}

func (db *DB) savepoint(ctx context.Context, fn func(tx *DB) error) error {
	name := fmt.Sprintf("goichi_orm_%d", db.depth+1)
	if _, err := db.send(ctx, "SAVEPOINT "+name, nil); err != nil {
		return err
	}
	inner := &DB{q: db.q, dialect: db.dialect, cfg: db.cfg, inTx: true, depth: db.depth + 1, ended: db.ended, stmts: db.stmts, filled: db.filled}
	if inner.filled == nil {
		inner.filled = &filledFields{}
	}
	before, kept := inner.filled.len(), false
	defer func() {
		if !kept {
			inner.filled.undo(before)
		}
	}()
	done := false
	defer func() {
		if !done {
			_, _ = db.q.ExecContext(context.WithoutCancel(ctx), "ROLLBACK TO SAVEPOINT "+name)
		}
	}()
	if err := fn(inner); err != nil {
		done = true
		if db.endedErr() != nil {
			return err
		}
		if _, rbErr := db.send(context.WithoutCancel(ctx), "ROLLBACK TO SAVEPOINT "+name, nil); rbErr != nil {
			return errors.Join(err, rbErr)
		}
		return err
	}
	done = true
	if err := db.endedErr(); err != nil {
		return err
	}
	if _, err := db.send(ctx, "RELEASE SAVEPOINT "+name, nil); err != nil {
		_, rbErr := db.send(context.WithoutCancel(ctx), "ROLLBACK TO SAVEPOINT "+name, nil)
		return errors.Join(err, rbErr)
	}
	kept = true
	return nil
}
