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
