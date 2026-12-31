# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[semantic versioning](https://semver.org/spec/v2.0.0.html). On `v0.x` the minor
version is bumped for breaking changes.

## [Unreleased]

## [0.16.0] - 2026-12-31

### Added

- `ColumnComments` gives the API reference of goichi the `comment=` of the columns, so a field is described once. See
  [Comments in an API reference](docs/models.md#comments-in-an-api-reference).

### Changed

- `AutoMigrate` also writes the comments of columns that were there before on MySQL and MariaDB; until now only `Draft` had the
  statement, in a note. It repeats the definitions the server itself shows and asks for `ALGORITHM=INSTANT`, so the server refuses
  what would touch a row. A table in use for more than 2 seconds keeps its columns without the comments until the next run, and the app starts.

### Fixed

- On MySQL and MariaDB the statement `Draft` wrote for the comments of old columns would have changed a default that holds a backslash,
  when run with the sql_mode `NO_BACKSLASH_ESCAPES`. Such a column is now left to you.
- MySQL and MariaDB keep an emoji in a column comment as `?` without a word. A `comment=` with one is now a TODO for a new column and a
  NOTE for an old one.

## [0.15.0] - 2026-12-31

### Added

- `comment=` also reaches a column that was there before it: on Postgres `AutoMigrate` and `Draft` write the comment where the database
  has none, on MySQL and MariaDB `Draft` writes the statement in a `-- NOTE`. A comment the database has already is never replaced. See
  [Comments of columns](docs/models.md#comments-of-columns).

### Changed

- `Draft` returns its notes also when there is nothing else to write. It did not before, so a check that the draft is empty can now show one.

### Fixed

- A carriage return in a name or text out of the database could end the `--` comment of a TODO or NOTE in a draft on Postgres.
- `Limit`, `First`, `Page` and `SelectPage` of a query with joins sorted by the primary key of every joined table too, also where the
  join had settled the row. The order was right and cost the database time: a list of 2,200 rows with 14 `LeftJoin`s took Postgres
  46 ms where 40 do. A table is left out of the order when every column of its primary key equals a column of a table before it
  in `on` or, on Postgres, one value. The rows and their order stay the same. On MySQL, MariaDB, SQLite and D1 this is for keys of
  integers only, as two texts can be equal there and not the same.

## [0.14.0] - 2026-12-31

### Added

- `_ struct{}` with the tag `orm:"nullable"` makes every column of a struct NULL-able, for a table that is older than its program.
  `notnull` is for the columns that never are. A field without a tag stays NOT NULL otherwise. See
  [Columns that can be NULL](docs/models.md#columns-that-can-be-null).

## [0.13.0] - 2026-12-31

### Changed

- **Breaking:** names that said too little are changed. Each does what it did, and the old ones do not compile:

  | Before | Now |
  |---|---|
  | `Null`, `NotNull` | `IsNull`, `IsNotNull` |
  | `Filter.Add`, `Filter.AddIf` | `Filter.Where`, `Filter.WhereIf`, as on `From` |
  | `ContainsFold`, `StartsWithFold` | `ContainsIgnoreCase`, `StartsWithIgnoreCase` |
  | `q.On(tx)` | `q.WithDB(tx)` |
  | `q.Table(name, ...)` | `q.UseTable(name, ...)` |
  | `Keyset` | `CursorPage` |
  | `MustChange` | `RequireChange` |
- **Breaking:** tag options may be written in any case, so `orm:"Unique"` is a unique index. It was a column called `Unique`
  without a word. A column with such a name goes in the `db` tag: `db:"Unique"`.
- **Breaking:** the tag option `nullread` is called `nullable`, which is what one looks for on a column that can be NULL. It does the
  same: replace the word. The old one is an error that says so. A column of the name `nullable` is named in the `db` tag now. See
  [Columns that can be NULL](docs/models.md#columns-that-can-be-null).

## [0.12.0] - 2026-12-30

### Added

- `orm:"nullread"` reads NULL as `""`, 0 or an unset time and writes these values as they are, which is what GORM does. `nullzero` writes
  them as NULL, and a report that asks for `active = false` would no longer find the row. See
  [NULL as the zero value](docs/models.md#null-as-the-zero-value).
- `orm.ReadTimestampsIn(loc)` reads the `timestamp` columns of Postgres, which have no time zone, as the clock of `loc`. The driver
  calls them UTC, 7 hours off for a database written in Bangkok. See
  [Other column types for a moment](docs/models.md#other-column-types-for-a-moment).
- `orm.OrZero(q.First(ctx))` is for a row that may be missing: `ErrNoRows` becomes the zero value, other errors stay.
- `Get` takes a `Limit(1)`, for the first of several rows. It was an error.
- `Filter.AddIf(ok, condition, args...)`, an `Add` that is left out when `ok` is false.

### Changed

- `Insert` reads back what the database filled in for `omitzero` columns with a `default=`, and for an unset time with one, on all
  databases but MySQL. The struct kept the zero value before. It takes the right to `SELECT` these columns, as reading the key does.

### Fixed

- `Insert` of a row that breaks a `DEFERRABLE INITIALLY DEFERRED` constraint of Postgres returned an error that was not `ErrForeignKey` or
  `ErrDuplicate`, and left the number of a row that was not stored in the struct.

## [0.11.0] - 2026-12-30

### Added

- `orm:"nullzero"` makes NULL and the zero value of a field the same: NULL is read as `""`, 0 or an unset time, and that is written as NULL.
  A column that can be NULL no longer needs a pointer. Comparing such a column with its zero value, paging by it and a `NOT NULL` column
  are errors. See [NULL as the zero value](docs/models.md#null-as-the-zero-value).
- `Search` looks for one text in several columns: `q.Search(input, "name", "hn")`. It does not tell `a` from `A`, a `%` in the text matches
  itself, and an empty text is no condition, except for `Update` and `Delete`, which refuse it. See [A search box](docs/search.md#a-search-box).
- `SelectPage` reads a page of any columns, groups or a join into another struct, with the number of all rows:
  `rows, total, err := q.SelectPage[Row](ctx, page, 20, "p.name, w.name AS ward")`. See
  [Pages of other columns](docs/from.md#pages-of-other-columns).

### Changed

- `Page` and `ListPage` do not ask for the total when the page says it, as the last one does when it is not full. A list that
  fits on one page is one query instead of two.

### Removed

- `Into` and `IntoOne`, which have been called `Select` and `Get` since v0.10.0.

## [0.10.0] - 2026-12-30

### Added

- `Join`, `LeftJoin`, `RightJoin` and `CrossJoin` after `From`, and `As` to name its table:
  `db.From[Patient]().As("p").Join[Admission]("a", "a.patient_id = p.id").Select[Row](ctx, "p.hn, a.ward")`. A misspelt column, a
  join without a condition and a NULL that the result cannot hold are errors before anything is sent. See
  [Several tables](docs/from.md#several-tables).
- `FirstPer` keeps one row of each group, the first by `OrderBy`: `db.From[Admission]().FirstPer("patient_id").OrderBy("day DESC").All(ctx)`
  reads the last admission of each patient, on every database, with joins too. See
  [One row of each group](docs/from.md#one-row-of-each-group).
- `GroupBy` after `From` takes a name that `Select` gives with `AS`: `q.GroupBy("month").Select[Row](ctx, "EXTRACT(MONTH FROM day) AS month,
  COUNT(*) AS n")`. Before, such a query had to be written whole.
- `WhereIf` leaves a condition out when its first argument is false: `q.WhereIf(name != "", "name = ?", name)`.

### Changed

- An expression in `OrderBy` or `GroupBy` after `From` is refused with what to write for it, `OrderExpr` or a name given with `AS`, and not as a
  misspelt column.

### Fixed

- When the context of `Tx`, `Migrate` or `AutoMigrate` ended between two statements, the error was only `sql.ErrTxDone`, "transaction has already
  been committed or rolled back". It is `context.DeadlineExceeded` or `context.Canceled` as well now.

### Deprecated

- `Into` and `IntoOne` after `From` are now `Select` and `Get`, as in `db.Select` and `db.Get`: `q.Select[Row](ctx, "hosp, COUNT(*) AS n")`.
  The old names still work in this version. v0.11.0 removes them.

## [0.9.0] - 2026-12-29

### Added

- PgBouncer 1.21 or later in transaction mode is supported and tested: see [Behind PgBouncer](docs/running.md#behind-pgbouncer) for what the
  driver needs.
- `InsertValues` writes a row from a map, in which `orm.Expr` computes a value: `db.InsertValues[Visit](ctx, map[string]any{"seen_at":
  orm.Expr("NOW()")})`.
- `Insert` and `InsertValues` after `From` and `Table` write to the table that was picked.
- `OrderExpr` sorts by an expression with values: `q.OrderExpr("id = ?", otherID).OrderBy("name")`.
- Indexes that are not unique can have a condition, an expression and an operator class: `NewIndex`, `Using`, `SQL` and `Ops` in an
  [`Indexes()`](docs/models.md#indexes-that-a-tag-cannot-say) method. Before, only unique ones on columns, `LOWER` and `UPPER` could be declared.
- `Upsert` gives an empty UUID key a new one, as `Insert` does, when the conflict key is another one.

### Changed

- `Upsert` reads the primary key of the row back into the struct when the conflict key is another one. Before, a struct with a UUID
  key kept the one it was sent with, which no row had after a conflict, and a numbered key stayed 0. `DoNothing` runs a second query
  for it. `UpsertAll` is as before.
- Such an `Upsert` in a `Batch` on D1 is an error, as a batch cannot read. Use `UpsertAll`.
- On Postgres a `SET` in a migration lasts to the end of its file, not for the files after it. Those already depended on
  which files ran together. MySQL, MariaDB and SQLite are as before.
- On Postgres a migration with `-- orm:no-transaction` needs a second connection, which holds the lock. With a `*sql.Conn` or a pool
  of one it is an error.

### Fixed

- `Migrate` and `AutoMigrate` could wait for ever behind PgBouncer in transaction mode: their lock was taken on one connection of the
  server and given back on another, where it stayed.
- Instances that started together could end in a deadlock (40P01) while one of them ran `CREATE INDEX CONCURRENTLY` from a
  migration, with or without PgBouncer.

## [0.8.1] - 2026-12-29

### Security

- A list of a type made from `uint8`, such as `[]Status` with `type Status uint8`, went to `IN (?)` and `NOT IN (?)` as one value:
  `DELETE ... WHERE status NOT IN (?)` deleted every row, without an error. It is a list now. `[]uint8` itself is `[]byte` to Go
  and stays one value.
- Reading into `sql.RawBytes` is an error. Its memory belongs to the driver, which writes the next row, or the row of another
  request, over it: use `[]byte`.
- `Open` still showed parts of a password with many signs in it when a connection string is written wrong.
- `ReadOnly` let `INTO` pass right after a number or a dollar quote, as in `SELECT $$a$$INTO t`.
- With `ReadOnly`, statements with long lists stayed in memory, up to 64 MB of them.

### Fixed

- `Gt`, `Gte`, `Lt` and `Lte` with NaN are `ErrValue`: Postgres puts it above every number, so `Lt` found every row.
- A search longer than SQLite or D1 takes is `ErrValue`, the client's mistake. D1 takes 50 bytes.

## [0.8.0] - 2026-12-27

### Added

- `db.Tables`, `db.Views` and `db.TablesAndViews` list what is in the database, `db.Columns` and `db.Indexes` what a table has, and
  `db.CreateSQL` the statement that makes it, the same on every database and without SQL of your own. A table that is not there is
  `orm.ErrNoTable`.
- `db.FindColumns(ctx, "hn", "pid")` finds every table with a column of that name, and `db.ChangeValue` writes a new value over an old one in it.

## [0.7.0] - 2026-12-27

### Added

- `orm.Open` connects in one call, with `db.Close` and the option `orm.Pool` for the connection pool. Its error does not hold the password,
  which `lib/pq`, pgx and the MySQL driver can print for a connection string they cannot read.
- `orm.ErrNoRows`, which is `sql.ErrNoRows` itself, so a program needs no import for it.
- `db.From[T]()` with `Where`, `OrderBy`, `SortBy`, `Limit`, `All`, `First`, `One`, `Page`, `Count`, `Exists`, `Each`, `Update` and
  `Delete`. `Limit` adds the primary key to the order, so no page repeats a row.
- `Into` and `IntoOne` read other columns and totals, with `GroupBy`, `Group` and `Having`. A column that has many values in a group is an
  error, where MariaDB and SQLite answer with any one of them.
- `ForUpdate`, `ForShare`, `SkipLocked` and `NoWait` lock the rows a query reads; outside a transaction they are an error.
- `orm.ErrValue`: a value the database does not take, for a 400 or 422 on every database. `Constraint` names the `CHECK`.
- `db.Batch` on Cloudflare D1: several writes in one request, all or none, with the option `D1Batch` and the package `d1js`.
  `MustChange` and `ErrUnchanged` are for a statement that has to change a row.
- `db.Insert`, `db.Find[T]`, `db.Select[T]` and the like as methods; the functions stay.
- `cmd/ormvet` reports a step of a query whose result is thrown away.
- `ContainsFold` and `StartsWithFold` search without telling `Fever` from `fever`, which `Contains` does on Postgres and in the tables `Draft` makes on
  MySQL and MariaDB. On SQLite and D1 a search with more than 48 different letters other than a to z is `ErrValue`; Thai letters do not count.
- `index=name:trgm` declares a trigram index for a search inside a text. It is made where Postgres has the extension `pg_trgm` and left out without an
  error elsewhere.
- `db.From[T]().Table(name, "lab_orders", "xray_orders")` runs a query on another table with the columns of `T`. The name may come from a variable; one
  that is not in the list is `ErrTable`, and nothing runs. `Insert`, `Upsert` and the `Update` and `Delete` of one struct still write to `TableName`.

### Changed

- **Breaking:** GORM's struct tags are not read; a field with both tags goes by its `orm` tag, so one struct can serve both while a program moves.
- `CreatedAt` and `UpdatedAt` are set by themselves when they are a `*time.Time` or a `sql.NullTime` too, and a `time.Time` that was never
  set takes the default of its column. They were stored as NULL and as the year 1.
- The error for a NULL read into a field that cannot hold one says what to do about it, and so does the one for a time that MySQL or MariaDB gives as text.
- `Check` reports a column that takes the current time by itself on MySQL and MariaDB: one with `ON UPDATE CURRENT_TIMESTAMP`, and a
  `TIMESTAMP NOT NULL` for a field that can be nil.
- The README is short, and its sections are pages in `docs`.

### Fixed

- On MariaDB before 10.10 a column that `Draft` or `AutoMigrate` made for `type=timestamp` stored the current time for a nil, and changed
  with every update of its row.
- `Get[*time.Time]`, `Select[*orm.Date]` and the like give nil for a NULL.
- `Where("phone = ?", nil)`, of a `Filter` or a query, is an error, as `Eq` with a nil is.
- On SQLite and D1 `Contains` and `StartsWith` of text that is not UTF-8 are `ErrValue`. They found rows with other text.

## [0.6.1] - 2026-12-26

### Changed

- A DB with `orm.ReadOnly()` reads the text of a statement once and remembers that it only reads. It read
  it again on every call: about 1 us and 12 allocations for a query of 240 characters.
- Every query with values costs less in this package: 30 to 45% of its own time before the driver.

## [0.6.0] - 2026-12-26

### Security

- A `Tx` that is rolled back puts back the versions (`orm:"version"`) that `Update` raised in the
  structs. In every version up to v0.5.0 the struct kept the raised one, which was also the version
  the next writer gave the row, so an `Update` tried again with the same struct replaced that
  writer's change without `ErrStale`. Code that reads the row again before every attempt is not
  affected; on an older version, do that.

### Added

- `orm.CacheStatements(n)` keeps up to n statements prepared on MySQL and MariaDB, so
  one that comes again takes one round trip instead of two.
- `orm.D1`: SQLite at Cloudflare. `InsertAll` and `UpsertAll` write all rows or none without
  a transaction, and what D1 would change without an error is refused.
- `orm.SQLite`: everything but `CacheStatements` and `Sort().Thai` on SQLite, with `STRICT` tables and
  times kept as UTC text. `Migrate` can make a table anew without deleting the rows
  that point at it.

### Changed

- A program that calls none of `Check`, `Draft` and `AutoMigrate` is linked without `regexp`:
  98 KB less in a gzipped Worker, and less work when it starts.

### Fixed

- `TxRetry` can repeat an `Update` whose struct was read outside the function: it got `ErrStale`
  from its own first attempt. The key that `Insert` read back is 0 again after a rollback:
  SQLite gives it to the next row.
- `??` in the `Where` of an `Index` reaches the database as the operator `?` from `Upsert`,
  `Draft` and `AutoMigrate` too, not only from `Check`. A placeholder there is an error.
- `List` and `ListPage` with the `After` of a `Keyset` and another order than its `Order`
  is an error. The pages left rows out.
- A `Filter` condition whose parentheses do not match, such as `a = ?) OR (1 = 1`, is an
  error. It left its own parentheses, and the conditions next to it did not hold.
- `Check` works on a DB with `orm.ReadOnly()`; a declared unique key was `ErrReadOnly`.
- `Check` no longer takes `CHECK (s IN (...) OR 1)`, `= 0` or `IS NOT NULL` after the
  list for the values of `oneof=`.

## [0.5.0] - 2026-12-22

### Added

- Reading a table without writing SQL: `orm.List`, `orm.ListPage` (a page and the
  total), `orm.One`, `orm.FindAll`, `orm.Count` and `orm.Exists`, with Filters.
- `Filter` has `Eq`, `NotEq`, `Gt`, `Gte`, `Lt`, `Lte`, `In`, `NotIn`, `Null`,
  `NotNull`, `Contains` and `StartsWith`; `orm.Where` is a Filter of one condition.
  A nil value is an error, and so is one of another kind than the column's field.
- `orm.GroupBy` takes the columns a client picks for a report, from a list you
  allow, for the `SELECT` and the `GROUP BY`; its `Sort` allows the picked columns
  and the totals. Anything else is `orm.ErrGroup`.

### Changed

- A `Sort` in the list of a `SELECT` is an error; it belongs after `ORDER BY`.

### Fixed

- `Find` with a text for an `orm.Date` or `orm.TimeOfDay` key takes only a whole
  date or time: MySQL and MariaDB read `2026-01-01abc` as the first of January.

## [0.4.0] - 2026-12-22

### Added

- `orm:"oneof=waiting done"` keeps a string or integer column to a list of
  values with a `CHECK`, and `orm:"enum=opd ipd"` with the database's own
  `ENUM`. `Draft` and `AutoMigrate` write them, `Check` reports a list that is
  not the struct's.
- `orm:"references=wards.id,ondelete=setnull"` declares a foreign key, of several
  columns with `references=name:table.column`. `Draft` and `AutoMigrate` add it,
  `Check` reports one that is missing or has another `ON DELETE`.
- `orm:"check=days >= 0"` and GORM's `check:` put a condition of your own on the
  table. `Check` now reports a GORM `check:` the table lacks.
- `Draft` and `AutoMigrate` add the values a Postgres `enum` lacks.
- `orm.Keyset` reads a sorted list page by page after the last row and not by
  `OFFSET`, with `Thai`, descending columns and NULL. A cursor it did not make for
  that order is `orm.ErrCursor`.

### Fixed

- `Sort(...).Thai` on MariaDB could put `a` and `A` in another order with a
  `LIMIT` than without, so pages read with `OFFSET` repeated rows and left others
  out. It now sorts by a collation the server orders alike in both; words equal in
  it follow in the order of their characters.

## [0.3.2] - 2026-12-22

### Added

- `orm:"comment=..."` and GORM's `comment:` give a column its comment when
  `Draft` or `AutoMigrate` creates it. Comments of existing columns are neither
  compared nor changed.

## [0.3.1] - 2026-12-22

### Added

- `orm.Sort` reads `name desc` and `name asc`, in any case, next to `-name`.
  A `-` together with a word is `ErrSort`.

## [0.3.0] - 2026-12-22

### Added

- The columns of an index can be put in order and sorted down:
  `orm:"index=visits_list_idx:2"` puts the column second, the columns without
  a position fill the places left in field order, and `:desc` sorts it
  descending; `unique=` takes both too, and `orm.Col("day").Desc()` in
  `Indexes()`. GORM's `sort:desc` is read as well. `Draft` and `AutoMigrate`
  write the order and direction, and `Check` compares the direction of an
  index with the database's.
- Index types in the `orm` tag: `index=notes_tags_idx:gin`. Postgres takes
  `btree`, `hash`, `gin`, `gist`, `spgist`, `brin` and the extension types
  `bloom`, `hnsw`, `ivfflat`, `rum`; MySQL and MariaDB take `btree`,
  `fulltext` and `spatial`, written as `CREATE FULLTEXT INDEX` and
  `CREATE SPATIAL INDEX`. An index can list several, `:gist:spatial`, and each
  database takes the first it has; with none of them, `Draft` leaves a TODO
  and `Check` looks the index up by name. GORM's `class:FULLTEXT` and
  `class:SPATIAL` are read too. `Check` compares the type of an index with the
  database's on every database, no longer on Postgres only.
- Index type `ngram`: on MySQL a fulltext index `WITH PARSER ngram`, which
  finds a Thai word inside a sentence; a plain fulltext index splits only at
  spaces. MariaDB has no ngram parser: list `fulltext` after it.
- `Check` on MySQL and MariaDB reports a text column that is not `utf8mb4`,
  and a primary or unique key over a text column whose collation ignores
  accents and Thai tone marks, as the servers' defaults do: there `ไก่` and
  `ไก้` are one value, so a read by key can return the other row and an
  upsert update it. Each collation is asked, not judged by its name.
- `orm.Sort(input, "name", "code").Thai("name")` sorts a text column as a
  Thai dictionary does on every database, `เชียงราย` between `ชุมพร` and
  `ไทย`. No utf8mb4 collation of MySQL does, and Postgres only in some
  locales.

### Changed

- `Draft` and `AutoMigrate` create MySQL and MariaDB tables as
  `CHARACTER SET utf8mb4` with a collation that compares text exactly
  (`utf8mb4_0900_bin` on MySQL, `utf8mb4_nopad_bin` on MariaDB), as Postgres
  does. They were made in the server's default, which ignores accents and Thai
  tone marks, or is `latin1` on MariaDB before 11.6. A plain `ORDER BY` on
  such a table sorts by character code; use `Thai` for Thai text.
  A btree key MySQL would refuse, past InnoDB's 3072 bytes or over a `TEXT`
  column without a prefix length, is a TODO instead of a failed statement.
  `AutoMigrate` now stops on an existing table whose keys `Check` reports.
- Every query allocates once less: checking an error for a transaction the
  server rolled back no longer allocates when there is no error. A query whose
  `?` values are all single values, not lists, `Filter` or `Sort`, reuses the
  text it was first sent with instead of building it again: one more
  allocation less, and a read by primary key now allocates as much as with
  sqlx.
- `Update` and `Delete` size the SQL they write before writing it instead of
  growing it as they go: an `Update` of two columns allocates 10 times
  instead of 13.
- A list expanded into `IN (?)` grows the arguments and the SQL once for its
  length instead of doubling them as it goes: a list of ten allocates three
  times less.

## [0.2.1] - 2026-12-22

### Fixed

- On MySQL and MariaDB the text of a `/*! ... */` or `/*M! ... */` comment is
  read as SQL, as the server runs it: `Exec` refuses a `COMMIT` or a `CREATE`
  hidden in one inside `Tx`, a `FOR UPDATE` in one outside a transaction is an
  error, and a `?` in one is a placeholder.
- Reads into a struct allocate 96 bytes less per query than in v0.2.0, as in
  v0.1.0: the state of map and JSON reads moved out of the scanner every query
  makes. Every value of an insert or update is converted inline again.

## [0.2.0] - 2026-12-21

### Added

- Indexes that are not unique: tag option `index` / `index=name`, and GORM's
  `index` with `priority`, `unique` and `type` (`USING gin` on Postgres).
  `Draft` and `AutoMigrate` create a missing one; `Check` reports one no index
  of the table covers (same columns, order and method, under any name). An index
  with GORM's `where` or `expression` is looked up by name and left to you.
- A field of any type kept as JSON: tag option `json`, or GORM's
  `serializer:json`, read as GORM models write it. Written as JSON text by every
  write and by `UpdateWhere`; `Draft` gives it `JSONB` / `JSON`; `Check` wants a
  JSON or text column. NULL is nil for a pointer, map, slice or interface and an
  error otherwise.
- `orm.Expr(sql, args...)`: a value of `UpdateWhere`'s set that the database
  computes, as `gorm.Expr` is (`stock - ?`, `NOW()`, `TO_BASE64(?)`). The SQL is a
  constant and the values are parameters; anywhere else it is an error.
- `Select`, `Get` and `Each` read rows into `map[string]any`: NULL is nil,
  text is a string on every driver, binary columns stay `[]byte`, and a column
  returned twice is an error.
- `orm.ReadOnly()`: a DB that refuses every write before it is sent
  (`ErrReadOnly`), `Migrate` and `AutoMigrate` included, and begins read-only
  transactions.

### Changed

- GORM's `uniqueIndex` reads `priority`, as `index` does, so a composite key
  has GORM's column order; with `sort`, `length` or another option it is looked
  up by name instead of being taken as a plain unique key.
- `Check` and `AutoMigrate` now read GORM's `index` tags, which they ignored:
  a model with `gorm:"index"` on a table that lacks the index gets a problem from
  `Check`, and `AutoMigrate` creates the index.
- A GORM `serializer` other than `json` is an error: the field was read and
  written as it is, which fails or stores something else.

## [0.1.0] - 2026-12-20

### Added

- `orm.New(db, orm.Postgres | orm.MySQL)` over any `database/sql` querier,
  `*sqlx.DB` included; `With` runs on a transaction begun elsewhere.
- Placeholders: `?` (numbered for Postgres), `$1` on Postgres, `@name` with
  `map[string]any` or `sql.Named`, `IN (?)` lists, `orm.Array`, `??` for a
  literal `?`. Strings, quoted names, comments and dollar quotes are skipped
  by each dialect's rules; count and style mistakes, and a list where one
  value belongs, are errors before anything is sent.
- SQL text must be a constant everywhere it is taken (`Select`, `Get`, `Exec`,
  `Rows`, `UpdateWhere`, `DeleteWhere`, `Filter.Add`, `Sort`, `Index.Where`),
  so a query built from a request does not compile. `orm.Unsafe(text)` is the
  way through for text made at run time.
- `orm.Filter` for a `WHERE` whose conditions depend on the request and
  `orm.Sort(input, columns...)` for an `ORDER BY` the client picks, both
  passed as the value of a placeholder. Their SQL text must be constant, or
  it does not compile; columns not listed are `ErrSort`; an empty `Filter` in
  a statement that changes rows is `ErrNoCondition`; a `Filter` or `Sort` in
  the wrong place, and a plain value after `ORDER BY ?` or `GROUP BY ?`, are
  errors.
- `Select[T]` and `Get[T]` into structs (by tag or snake_case name), struct pointers or single columns. Unmatched columns are
  errors.
- `Exec`, `Rows`, `Tx` and `TxOptions` with savepoints for nested calls and
  rollback on error or panic.
- `OnQuery` hook with the statement, value count, duration and error, never
  the values.
- `orm.Date` and `orm.TimeOfDay` for `DATE` and `TIME` columns: no zone that
  could move a birth date to the day before, `"2026-12-16"` and `"08:30"` in
  JSON, and an error for a day or time that does not exist or was never set.
- `orm.Find` by primary key, `orm.Each` to range over a large result, and
  `orm.JSON[T]` columns. `orm.Get` finding more than one row is `ErrManyRows`.
- `orm:"version"`: `Update` and `Delete` of a row that changed since it was read
  are `ErrStale` instead of a lost update. Versions start at 1, so one the client
  did not send is `ErrStale` as well.
- `orm.EscapeLike` for text from a request in a `LIKE`.
- `orm.Related` and `orm.RelatedOne` read the rows that belong to a list with one
  query and group them by key.
- `orm.ErrDuplicate`, `orm.ErrForeignKey` and `orm.ErrRetry` on every database
  without importing its driver, `orm.Constraint` for the index that refused a
  row, and `DB.TxRetry` to run a transaction again after a deadlock.
- A transaction that MySQL or MariaDB rolled back because of a deadlock runs
  nothing more, and `Tx` returns the error even when the function ignored it:
  what followed would have been committed without what came before.
- Errors before anything is sent: a `SELECT ... FOR UPDATE` outside a transaction,
  a statement that commits the transaction it is in on MySQL and MariaDB (such as
  `CREATE TABLE`), and `BEGIN`, `COMMIT` or `ROLLBACK` given to `Exec`.
- `orm.OnRepeat` and `orm.WatchRepeats` report a statement run in a loop (N+1).
- Go's own `uuid.UUID` (Go 1.27) on every driver: `UUID` on Postgres, `CHAR(36)`
  on MySQL and MariaDB. Insert gives an empty UUID primary key a version 7
  value, and a UUID never set is an error to write.
- `orm.Model` to embed: `ID`, `CreatedAt`, `UpdatedAt`, `CreatedBy` and
  `UpdatedBy`, without a `DeletedAt`.
- `orm.WithUser(ctx, user)` says who makes the changes: it is written to
  `CreatedBy` and `UpdatedBy` over what the struct holds.
- The `orm` tag: `orm:"name,pk,unique,omitzero,readonly,type=...,size=...,
  notnull,default=..."`, with the name optional and unknown options refused.
  The `db` tag takes the same form and GORM's tag is read as well.
- `Insert`, `InsertAll`, `Update`, `UpdateWhere`, `Delete` and `DeleteWhere`
  for structs with a `TableName` method. Zero values are written (tag
  `orm:"omitzero"` to use the column default), `Update` writes only the listed
  columns, a zero key part is an error, `UpdateWhere` / `DeleteWhere` refuse an
  empty condition and check column names, `InsertAll` splits at 65,535 values
  inside one transaction, and `CreatedAt` / `UpdatedAt` are stamped as in GORM.
- `Upsert` / `UpsertAll` with `OnConflict(columns...)` or `OnConflictIndex(name)`
  and `DoUpdate`, `DoUpdateAll` or `DoNothing`. The conflict key must be exactly
  the primary key or a declared unique key (tags `orm:"unique[=name]"`, GORM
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
  MySQL/MariaDB unique indexes the struct does not declare and an `sql_mode` that
  is not strict.
- `orm.Migrate(ctx, db, fsys)` applies versioned SQL files (`0001_name.sql`,
  `embed.FS` or any `fs.FS`) in order, each once, recorded with checksums in
  `goichi_orm_migrations` (`orm.MigrationsTable` to rename). Every check runs
  before anything is applied: changed, deleted or dirty migrations, duplicate
  versions, and files older than the newest applied one
  (`orm.AllowOutOfOrder`). A database lock (`pg_advisory_lock`, `GET_LOCK`)
  makes instances take turns. Postgres runs each file in one transaction
  with its record (`-- orm:no-transaction` for `CREATE INDEX CONCURRENTLY`);
  MySQL and MariaDB run statement by statement with `DELIMITER` support, and
  a failure leaves the row dirty, which blocks further runs until fixed by
  hand. `orm.MigrationStatus` and `orm.ReadMigrations` list them.
- `orm.Draft(ctx, db, models...)` writes the SQL of a new migration from
  structs: `CREATE TABLE`, `ADD COLUMN` (NOT NULL columns get a zero
  `DEFAULT`) and `CREATE UNIQUE INDEX` (with `LOWER`/`UPPER` and partial
  indexes), types from Go types or the GORM tags `type`, `size`, `not null`
  and `default`. It never drops or changes what exists; every other
  difference, an unknown type and an index name already in use become
  `-- TODO` comments.
- `orm.AutoMigrate(ctx, db, models...)` runs what `Draft` writes, only when
  it has no TODO (otherwise the TODOs are the error and nothing runs), under
  the `Migrate` lock, in one transaction on Postgres. `orm.AutoMigratePlan`
  returns the statements without running them. `Draft` and `AutoMigrate`
  refuse two models for one table.
