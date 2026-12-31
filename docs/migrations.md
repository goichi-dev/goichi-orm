# Tables and migrations

[goichi-orm](../README.md)

- [Checking structs against the database](#checking-structs-against-the-database)
- [Migrations](#migrations)
  - [Drafting a migration from structs](#drafting-a-migration-from-structs)
  - [AutoMigrate](#automigrate)

## Checking structs against the database

```go
if err := orm.Check(ctx, db, Patient{}, OPDVisit{}, Login{}); err != nil {
	log.Fatal(err) // one line per problem
}
```

Run it at startup or in CI. It reports:

- a missing table or column;
- a column type the field cannot hold (`int` from `text`, `int16` from
  `integer`, `time.Time` from a non-date column, `bool` from `integer`);
- a column that can be NULL read into a field that cannot be (`string`,
  `int`, `time.Time`): use `*T` or `sql.Null[T]`;
- a NOT NULL column without a default that the struct has no field for, so
  every `Insert` fails;
- a primary key that differs from the struct's, and a database-numbered key
  (`ID int64`) whose column has no identity, serial or AUTO_INCREMENT;
- a unique key declared in the struct that the table does not have. On
  Postgres and SQLite each one is checked with `EXPLAIN INSERT ... ON CONFLICT`, the
  index inference a real upsert gets, so `LOWER(...)` and partial indexes
  are checked exactly; EXPLAIN without ANALYZE runs nothing but needs the
  INSERT privilege on the table;
- on MySQL and MariaDB, a unique index of the table that the struct does not
  declare, since any unique key starts an upsert's update there;
- an index declared in the struct that no index of the table covers: the same
  columns in the same order and direction, and the same type, under any name,
  so the `idx_...` names GORM gave count. One with an expression or a condition is found
  [by its name](models.md#indexes-that-a-tag-cannot-say);
- a foreign key declared in the struct that is missing or has another
  `ON DELETE`;
- a column tagged `oneof` or `enum` that the database does not hold to the same
  values;
- on MySQL and MariaDB, a column that [takes the current time by
  itself](models.md#other-column-types-for-a-moment): one with `ON UPDATE CURRENT_TIMESTAMP`
  that is not `UpdatedAt` (tag the field `readonly` if it is meant), or a `TIMESTAMP NOT NULL`
  that stores it for a nil;
- on MySQL and MariaDB, an `sql_mode` that is not strict: text that is too long is
  cut and a number that does not fit is changed, without an error;
- on MySQL and MariaDB, a text column that is not `utf8mb4`: `utf8mb3` has no
  emoji and `latin1` no Thai;
- on MySQL and MariaDB, a primary or unique key over a text column whose
  collation ignores accents and Thai tone marks, which the servers' default
  collations (`utf8mb4_0900_ai_ci`, `utf8mb4_general_ci`) do. There
  `ไก่` and `ไก้`, or `e` and `é`, are one value: the second row fails as a
  duplicate, a read by key can return the other row, and an upsert updates
  it. Each collation is asked with those two pairs, not judged by its name.
  A collation that only ignores case, such as `utf8mb4_0900_as_ci`, passes;
- on SQLite, a table that is not `STRICT`, and foreign keys that the connection does
  not check.

It reads only the catalog otherwise, and inside a transaction it uses
savepoints, so a failed EXPLAIN does not end the transaction.

## Migrations

Versioned SQL files, applied in order, each once:

```
migrations/
  0001_create_patients.sql
  0002_add_phone.sql
  0003_index_hosp.sql
```

```go
//go:embed migrations/*.sql
var files embed.FS

migrations, _ := fs.Sub(files, "migrations")
applied, err := orm.Migrate(ctx, db, migrations)
```

- A file name is a version (up to 18 digits, so `20261215103000` works too),
  an underscore and a name. `.up.sql` is read as `.sql` and `.down.sql` is
  skipped, so a golang-migrate folder can be used. Down migrations never run:
  undo with a new migration.
- Applied versions are recorded in `goichi_orm_migrations` (change it with
  `orm.MigrationsTable`), with a checksum of each file. Line endings and a
  byte order mark do not count, so a checkout on Windows does not look changed.
- Nothing runs until every check passes: a file changed or deleted after it
  was applied, a migration left dirty, two files with one version, or a new
  file older than the newest applied one (`orm.AllowOutOfOrder()` allows it,
  for merged branches).
- Instances that start at the same time take turns on a database lock
  (an advisory lock on Postgres, `GET_LOCK` on MySQL and MariaDB, `BEGIN IMMEDIATE` on SQLite), so each
  migration runs once. `db` must be a database, not a transaction. A deadline in `ctx` limits
  the wait. It works [behind PgBouncer](running.md#behind-pgbouncer) too.
- SQL runs as written: `?` is not a placeholder here, so jsonb operators work.
- The files of one run share a connection. It is closed afterwards, so a `SET` never reaches
  your app's queries. On Postgres a `SET` lasts to the end of its file, on the others for the
  next ones too: write it in every file that needs it.

**Postgres** and [**SQLite**](sqlite.md#sqlite) run each file in one transaction together with its record: a
failure leaves nothing of it behind. Statements that cannot run in a
transaction, such as `CREATE INDEX CONCURRENTLY`, go in a file that starts
with `-- orm:no-transaction`. On Postgres `Migrate` needs a second connection for one, which holds the lock: a `*sql.Conn`
or a pool with a `MaxOpen` of 1 is an error. `BEGIN` or `COMMIT` in an ordinary file is an
error.

**MySQL and MariaDB** commit most DDL as they go, so each file runs statement
by statement (the driver needs no `multiStatements`), split at `;` outside
strings and comments. `DELIMITER //` lines work as in the `mysql` client, for
triggers and procedures. A no-transaction file on Postgres runs the same way.

Such a file is recorded as dirty before its first statement and marked done
after its last. When a statement fails, the error says which one, the row
stays dirty, and `Migrate` refuses to run until it is fixed by hand:

```sql
-- finished the rest by hand:
UPDATE goichi_orm_migrations SET dirty = false WHERE version = 3;
-- or undid what had run and want the file to run again:
DELETE FROM goichi_orm_migrations WHERE version = 3;
```

`orm.MigrationStatus(ctx, db, migrations)` lists every migration with
`Applied`, `AppliedAt`, `Dirty`, `Changed` and `Missing`, without changing
anything, for a health check or CI.

### Drafting a migration from structs

```go
draft, err := orm.Draft(ctx, db, Patient{}, OPDVisit{}, Login{})
// review it, then save it as the next file, e.g. migrations/0004_visits.sql
```

`Draft` compares the structs with the database, as `Check` does, and writes
only what can be added: `CREATE TABLE` for a missing table (with its primary
key, declared unique keys and indexes), `ADD COLUMN` for a missing column,
and `CREATE UNIQUE INDEX` or `CREATE INDEX` for a declared one the table lacks. It never
drops, renames or changes what exists. Everything else `Check` would report,
a column type it cannot choose and an index name already used for something
else come out as `-- TODO` comments for you to settle by hand. A `-- NOTE` is
something to know that `AutoMigrate` does not stop at, such as a
[comment](models.md#comments-of-columns) that differs. It returns "" when there is nothing to write.

| Go field | Postgres | MySQL / MariaDB |
|---|---|---|
| `string` | `TEXT` | `VARCHAR(255)` |
| `string` with `orm:"size=100"` | `VARCHAR(100)` | `VARCHAR(100)` |
| `int64`, `int` | `BIGINT` | `BIGINT` |
| `int32`, `int16` | `INTEGER`, `SMALLINT` | `INT`, `SMALLINT` |
| `uint32`, `uint64` | `NUMERIC(10,0)`, `NUMERIC(20,0)` | `INT UNSIGNED`, `BIGINT UNSIGNED` |
| `float64`, `float32` | `DOUBLE PRECISION`, `REAL` | `DOUBLE`, `FLOAT` |
| `bool` | `BOOLEAN` | `BOOLEAN` |
| `time.Time` ([more](models.md#dates-and-times)) | `TIMESTAMPTZ` | `DATETIME(6)` |
| `orm.Date`, `orm.TimeOfDay` | `DATE`, `TIME(6)` | `DATE`, `TIME(6)` |
| `uuid.UUID` | `UUID` | `CHAR(36)` |
| `orm.JSON[T]` | `JSONB` | `JSON` |
| `[]byte` | `BYTEA` | `LONGBLOB` |
| integer primary key | `GENERATED BY DEFAULT AS IDENTITY` | `AUTO_INCREMENT` |

`*T`, the `sql.Null` types and a field tagged `nullable` or `nullzero` are NULL-able, every other field NOT NULL. The types of SQLite are in [its section](sqlite.md#sqlite). The
tag options `type`, `size`, `notnull` and `default` change that, so another
type is `orm:"type=jsonb"`. A NOT NULL column added to an existing table gets
a `DEFAULT` of its zero value (`0`, `''`, `FALSE`) so the rows already there
can take it; a `time.Time` or `[]byte` one gets a TODO instead.

On MySQL and MariaDB a new table is `CHARACTER SET utf8mb4` with a
collation that compares text exactly, as Postgres does: `utf8mb4_0900_bin` on
MySQL, `utf8mb4_nopad_bin` on MariaDB. `ไก่` and `ไก้` stay two values, which
the servers' defaults make one, and so do `1` and `๑`, or a word with and
without a zero width space, which even the accent-sensitive collations make one.
MariaDB before 11.6 would make the table `latin1`, which holds no Thai.
A plain `ORDER BY` then sorts by character code, `A B a b`; for Thai see
[Thai order](search.md#thai-order). A table that exists keeps its collation: `Check`
reports one a key cannot trust.

### AutoMigrate

```go
if err := orm.AutoMigrate(ctx, db, Patient{}, OPDVisit{}); err != nil {
	log.Fatal(err)
}
plan, err := orm.AutoMigratePlan(ctx, db, Patient{}, OPDVisit{}) // what it would run
```

`AutoMigrate` runs what `Draft` writes, and only when the draft has no
`-- TODO`: otherwise it returns them as the error and runs nothing. So it
creates tables, adds columns, unique keys and indexes, and never drops, renames or
changes a type, NULL-ability or a primary key. It takes the lock that
`Migrate` takes with the default table. On Postgres and SQLite the whole run is one
transaction; on MySQL and MariaDB a run that fails midway is completed by the
next, because each run drafts from what the database has. Two models for one
table are refused.

Use it for development and tests; for databases that matter, keep migration
files (`Draft` writes them for you) so every change is reviewed and recorded.
