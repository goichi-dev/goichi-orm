# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[semantic versioning](https://semver.org/spec/v2.0.0.html). On `v0.x` the minor
version is bumped for breaking changes.

## [Unreleased]

### Added

- `orm.New(db, orm.Postgres | orm.MySQL)` over any `database/sql` querier,
  `*sqlx.DB` included; `With` runs on a transaction begun elsewhere.
- Placeholders: `?` (numbered for Postgres), `$1` on Postgres, `@name` with
  `map[string]any` or `sql.Named`, `IN (?)` lists, `orm.Array`, `??` for a
  literal `?`. Strings, quoted names, comments and dollar quotes are skipped
  by each dialect's rules; count and style mistakes are errors before
  anything is sent.
- `Select[T]` and `Get[T]` into structs (by `db` tag, GORM `column` tag or
  snake_case name), struct pointers or single columns. Unmatched columns are
  errors.
- `Exec`, `Rows`, `Tx` and `TxOptions` with savepoints for nested calls and
  rollback on error or panic.
- `OnQuery` hook with the statement, value count, duration and error, never
  the values.
- `Insert`, `InsertAll`, `Update`, `UpdateWhere`, `Delete` and `DeleteWhere`
  for structs with a `TableName` method. Zero values are written (tag
  `db:",default"` to use the column default), `Update` writes only the listed
  columns, a zero key part is an error, `UpdateWhere` / `DeleteWhere` refuse an
  empty condition and check column names, `InsertAll` splits at 65,535 values
  inside one transaction, and `CreatedAt` / `UpdatedAt` are stamped as in GORM.
- `Upsert` / `UpsertAll` with `OnConflict(columns...)` or `OnConflictIndex(name)`
  and `DoUpdate`, `DoUpdateAll` or `DoNothing`. The conflict key must be exactly
  the primary key or a declared unique key (tags `db:"col,unique[=name]"`, GORM
  `unique` / `uniqueIndex`, or `Indexes()` with `orm.UniqueIndex`, `orm.Lower`,
  `orm.Upper` and partial `Where`), checked before SQL is sent; duplicate keys
  within a batch, an auto-numbered key as the target, and on MySQL/MariaDB a
  second unique key the rows could hit or a partial index are errors.
- `orm.MariaDB` is its own dialect value (MariaDB upserts with `VALUES()`).
- `orm.Check(ctx, db, models...)` compares structs with their tables at startup
  or in CI: missing tables and columns, column types a field cannot hold,
  NULL-able columns read into fields that cannot be NULL, unwritten NOT NULL
  columns without a default, the primary key and its default, declared unique
  keys (on Postgres through `EXPLAIN INSERT ... ON CONFLICT`), and on
  MySQL/MariaDB unique indexes the struct does not declare.
