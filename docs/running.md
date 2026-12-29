# Running it

[goichi-orm](../README.md)

- [Connections](#connections)
- [Transactions](#transactions)
- [A DB that only reads](#a-db-that-only-reads)
- [Errors you can act on](#errors-you-can-act-on)
- [With sqlx or your own transactions](#with-sqlx-or-your-own-transactions)
- [Fewer round trips on MySQL and MariaDB](#fewer-round-trips-on-mysql-and-mariadb)
- [Seeing the SQL](#seeing-the-sql)
- [Finding queries in a loop](#finding-queries-in-a-loop)

## Connections

`Open` makes the pool, asks the server once, and closes the pool again when there is no answer:

```go
import _ "github.com/jackc/pgx/v5/stdlib" // the driver, "pgx"

db, err := orm.Open(ctx, "pgx", dsn, orm.Postgres,
	orm.Pool(orm.PoolConfig{
		MaxOpen:     25,               // without it there is no limit
		MaxIdle:     10,               // kept open for the next query; 2 without it
		MaxIdleTime: 5 * time.Minute,  // closed after this long unused
		MaxLifetime: 30 * time.Minute, // closed at this age
	}),
)
if err != nil {
	return err
}
defer db.Close()
```

- The numbers are a start to measure from. What the server sees is `MaxOpen` times the
  copies of the program, times the databases each one opens.
- On MySQL and MariaDB keep `MaxLifetime` under the server's `wait_timeout`.
- `ctx` limits only the first answer. Without a deadline a server that says nothing is waited
  for as long as the driver does.
- The error does not hold the password. Some drivers print the whole connection string when they cannot
  read it; their text is then left out, and the error says what to look at.
- The pool is a `*sql.DB`, `db.Querier().(*sql.DB)`, with its `Stats`.
- With a `*sql.DB` you have already, `orm.New(sqlDB, orm.Postgres)` works on it. Its settings
  and its `Close` stay yours: `Pool` given to `New` panics, and `db.Close()` is an error.
- A `Tx` holds one connection until it ends. A query on `db` inside it needs another one, and
  with the pool used up both wait for ever: use `tx`.
- For a limit on one query pass a `context.WithTimeout`.

### Behind PgBouncer

With `pool_mode = session` nothing changes. With `transaction` every statement outside a `Tx` may run on
another connection of the server. **PgBouncer 1.21 (October 2023) or later is supported**: CI runs 1.21.0 and 1.26.2.
Run 1.26.2 or later, which fixes holes that need no password, and one that mixes connections in transaction mode
([changelog](https://www.pgbouncer.org/changelog.html)). The driver needs to know too:

| driver | PgBouncer | add to the connection string |
|---|---|---|
| pgx | `max_prepared_statements` above 0, as it is by default since 1.24 | nothing |
| pgx | `max_prepared_statements = 0`, the default before 1.24 | `default_query_exec_mode=cache_describe` |
| lib/pq | any | `binary_parameters=yes` |

- **lib/pq without `binary_parameters=yes` can run the statement of another client.** It prepares and runs in two steps,
  and in between the connection goes to somebody else. Most of the time that is an error (`bind message supplies 1 parameters, but
  prepared statement "" requires 2`), but not when both have the same parameters.
- pgx without `cache_describe` answers `prepared statement "stmtcache_..." already exists` (42P05) or `does not exist` (26000).
- **Do not take `simple_protocol` or `exec` instead.** In both, pgx sends a `time.Time` as UTC, so 08:30 in Bangkok goes
  into a `timestamp` column as 01:30, and a time before 07:00 into a `date` column as the day before, without an error.
  A `timestamptz` column is right in every mode.
- `Tx`, savepoints, `ForUpdate`, `Upsert`, `Migrate` and `AutoMigrate` work, and instances take turns as without PgBouncer.
- What belongs to a session does not last from one statement to the next: `SET`, `LISTEN`, temporary tables and
  `pg_advisory_lock`. In a `Tx` use `SET LOCAL` and `pg_advisory_xact_lock`. A `SET` outside one stays on a connection that
  others use.
- In a migration that starts with `-- orm:no-transaction` leave `SET` out for the same reason.
- `MaxOpen` limits connections to PgBouncer, `default_pool_size` those to the database. A `Tx` keeps one of each until it ends.

### More than one instance

In Kubernetes with an autoscaler, or behind a load balancer, everything the program starts by itself runs in
every instance: timers, workers and jobs too. `Migrate` and `AutoMigrate` take turns by themselves. For a job that must run once, let the
database decide:

```go
err := db.Tx(ctx, func(tx *orm.DB) error {
	mine, err := orm.Get[bool](ctx, tx, "SELECT pg_try_advisory_xact_lock(?)", nightlyReport)
	if err != nil || !mine {
		return err
	}
	return runNightlyReport(ctx, tx)
})
```

`nightlyReport` is an `int64` of your own for this job. The lock keeps two from running at the same time, not one
after the other, so store that the job is done for today as well. For a queue of rows use [`ForUpdate` with `SkipLocked`](from.md#locking-rows).

## Transactions

`db.Tx(ctx, fn)` commits when `fn` returns nil and rolls back when it returns
an error or panics (the panic continues after the rollback). `Tx` inside a
transaction uses a savepoint, so an inner failure undoes only its own part.
`TxOptions` takes `*sql.TxOptions` for isolation level or read-only.

Three mistakes that databases let pass are errors before anything is sent:

- `SELECT ... FOR UPDATE` (or `FOR SHARE`) outside a transaction: its locks end
  with it, so they protect nothing. Often it is `db` where `tx` was meant.
  [`ForUpdate`](from.md#locking-rows) needs no SQL.
- `CREATE TABLE`, `TRUNCATE` and the other statements that commit the transaction
  they are in on MySQL and MariaDB, inside `Tx`: what came before them could not be
  rolled back any more. On Postgres they are part of the transaction.
- `BEGIN`, `COMMIT` and `ROLLBACK` given to `Exec`.

## A DB that only reads

A reporting service, or a handle on a replica, takes `orm.ReadOnly()`:

```go
reports, err := orm.Open(ctx, "pgx", dsn, orm.Postgres,
	orm.ReadOnly(),
)
```

Every write of this package, `Migrate`, `AutoMigrate` and any statement that
does not start with `SELECT`, `WITH`, `SHOW`, `EXPLAIN`, `VALUES`, `TABLE` or
`DESCRIBE` is `orm.ErrReadOnly` before it is sent. So is a statement with
`INSERT`, `UPDATE`, `DELETE`, `MERGE` or `INTO` outside strings and quoted names
(`WITH d AS (DELETE ...)`, `SELECT ... INTO`), `EXPLAIN ANALYZE`, a `SELECT`
that locks rows, two statements in one, and on MySQL and MariaDB a `/*! ... */`
comment, whose text they run. `Check` and `AutoMigratePlan` still
work. `Tx` begins read-only transactions, so the database refuses a write as
well; a transaction begun elsewhere and given to `With` is as read-only as
whoever began it.

It reads the SQL text, and reads strings as the server does by default
(backslash escapes on MySQL, none on Postgres): a function that writes, called
from a `SELECT`, is not
seen. Connect it as a database user that can only read too.

## Errors you can act on

The same on every database, without importing its driver:

```go
err := orm.Insert(ctx, db, &p)
switch {
case errors.Is(err, orm.ErrDuplicate) && orm.Constraint(err) == "patients_cid_idx":
	// 409: this citizen ID is registered already
case errors.Is(err, orm.ErrForeignKey):
	// it points at a row that does not exist, or others point at it
case errors.Is(err, orm.ErrValue):
	// 400 or 422: the database does not take a value
}
```

`ErrValue` is text that is too long, not UTF-8, or not a date or UUID where one is wanted, a
number out of range, a NULL where there can be none, or a row that breaks a `CHECK`, whose
name `Constraint` gives. Conditions count too: on Postgres a search for text with a zero byte
is one. It does not say whose fault it is, as a wrong cast in your own SQL gives the same error, so
log it. Do not send its text to the client: it can hold the names of columns, and values.

`ErrRetry` is a transaction the database ended because of a deadlock or a
serialization failure. It succeeds when run again from its start, which
`TxRetry` does after a short wait:

```go
err := db.TxRetry(ctx, 3, func(tx *orm.DB) error { ... }) // up to 3 times
```

A deadlock on MySQL and MariaDB rolls the whole transaction back, and every
statement after it would be committed on its own. So nothing more runs in that
transaction, and `Tx` returns `ErrRetry` even when `fn` ignored the error.

`fn` starts over each time, so read the rows it updates inside it, and send the
e-mail after `TxRetry`. The
driver's error is still there for `errors.As`, with its own text.

## With sqlx or your own transactions

`orm.New` takes anything with `QueryContext` and `ExecContext`, so `*sqlx.DB`
works as is, and `db.With(tx)` runs on a `*sql.Tx` or `*sqlx.Tx` begun
elsewhere. Both libraries then work inside the same transaction; `Tx` on such
a DB uses savepoints. goichi-orm does not import sqlx.

## Fewer round trips on MySQL and MariaDB

```go
db, err := orm.Open(ctx, "mysql", dsn, orm.MySQL,
	orm.CacheStatements(100),
)
```

Every statement with values takes two round trips there, one to prepare it and one
to run it. With `CacheStatements` the statements that come again stay prepared, and
take one. Values are still sent apart from the SQL, unlike with the driver's
`interpolateParams=true`, which writes them into it. On Postgres pgx keeps statements
itself, and SQLite has no round trip to save, so there it is an error of `Open` and `New` panics. `New` also panics
without a `*sql.DB`: of a `*sqlx.DB` give the `DB` field.

- **Mind the server's limit.** Each connection prepares its own, so the server holds
  up to `CacheStatements` times the open connections, added up over every pool of
  every process. Keep that well under `max_prepared_stmt_count`, 16382 by default:
  at the limit the server refuses statements of every client. goichi-orm gives up its
  own when it meets that error, which does not help the others in time.
- A statement is prepared when it comes a second time, so a list `IN (?)` of a new
  length each time, or a report built once, takes no place.
- A statement is kept for each combination of the kinds of its values. NULL is one, and so
  is a text of digits: MySQL settles what a parameter is at the first run, and would read
  a text after a number as 0 without an error. An `INSERT` with many columns that may be
  NULL takes more places.
- Give a value of the column's type. MySQL can answer a number compared with a `DATETIME`
  column, or `''` with a number, otherwise at the second run than at the first.
- Do not add `interpolateParams=true`: it already saves the round trip, and a column read into a
  `map[string]any` could then change its type from one query to the next.
- In a transaction only statements already prepared outside one are used, as preparing
  one there would wait for a second connection.
- A statement keeps the database and `sql_mode` its connection had when it was
  prepared: do not use it with `USE` or `SET sql_mode` on connections of the pool.

## Seeing the SQL

`orm.OnQuery(fn)` gets every statement as sent (with placeholders), the number
of values, the duration and the error. The values themselves are never passed.
The error is the driver's, and a database can quote a value in it (MySQL:
`Duplicate entry 'x' for key`), so do not log `q.Err` where personal data may
not go.

## Finding queries in a loop

```go
db := orm.New(sqlDB, orm.Postgres, orm.OnRepeat(10, func(r orm.Repeat) {
	log.Printf("ran %d times in one request: %s", r.Count, r.SQL)
}))

ctx = orm.WatchRepeats(ctx) // once per request, in a middleware
```

One query for a list and then one more for each of its rows is the usual reason
for a slow page (N+1). `OnRepeat` reports a statement when it runs for the
tenth time in one request, once. [`Related`](queries.md#rows-that-belong-to-a-list) or
`InsertAll` does it in one.
