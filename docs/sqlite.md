# SQLite and Cloudflare D1

[goichi-orm](../README.md)

- [SQLite](#sqlite)
  - [SQL on SQLite](#sql-on-sqlite)
- [Cloudflare D1](#cloudflare-d1)
- [Several writes or none on D1](#several-writes-or-none-on-d1)

## SQLite

```go
import _ "modernc.org/sqlite" // no cgo

dsn := "file:app.db" +
	"?_pragma=foreign_keys(1)" +
	"&_pragma=busy_timeout(5000)" +
	"&_pragma=journal_mode(WAL)"

db, err := orm.Open(ctx, "sqlite", dsn, orm.SQLite)
if err != nil {
	return err
}
defer db.Close()
```

Everything works as on the other databases but [`CacheStatements`](running.md#fewer-round-trips-on-mysql-and-mariadb),
which has no round trip to save, and what this list says.

- **Turn on `foreign_keys` in the DSN.** SQLite does not check foreign keys without it.
  `Check` reports it when a table has any.
- **`:memory:` is a database for each connection.** A table made on one is missing on the next:
  give `orm.Pool(orm.PoolConfig{MaxOpen: 1})`, or use a file.
- **Make tables `STRICT`** (SQLite 3.37), as `Draft` and `AutoMigrate` do. Without it a
  text goes into an `INTEGER` column as it is, and `Check` reports the table.
- A time is written as text in UTC with six decimals, `2026-12-23 03:00:00.000000`,
  so that it sorts and compares in the order of time, and next to a
  `CURRENT_TIMESTAMP`. Use a `TEXT` column, and write every time through goichi-orm:
  a driver on its own may write another form, which sorts wrong. A text without a
  zone is read as UTC. A year outside 0 to 9999 is an error.
- NaN is an error, since SQLite would store NULL.
- `LIKE ?` needs `ESCAPE '\'`, because SQLite has no escape character until one is
  named and [`EscapeLike`](search.md#search-and-sort-from-a-request) would find nothing. A
  query without it is an error. `Contains` and `StartsWith` write it for you.
- `:name`, `$name`, `#name`, `?1` and `??` are errors. SQLite takes the first four for
  placeholders, and one without a value can be NULL without a word.
- `Sort().Thai` is an error: SQLite has no Thai order.
- SQLite can roll a whole transaction back by itself, for a full disk, a cancelled
  write or `ON CONFLICT ROLLBACK`, and would then commit each later statement on its
  own. goichi-orm notices: nothing more runs in that `Tx`, and it returns an error.
- A locked database is `ErrRetry`. A transaction that reads first and then writes can
  meet it whatever `busy_timeout` is, so run it with `TxRetry`.
- The drivers ignore `sql.TxOptions{ReadOnly: true}`; `TxOptions` checks the
  statements itself, as [`ReadOnly`](running.md#a-db-that-only-reads) does.
- `InsertAll` starts another `INSERT`, in the same transaction, where the rows leave
  different columns to their default: SQLite has no `DEFAULT` in `VALUES`.
- `Draft` makes every integer and `bool` an `INTEGER`, floats `REAL`, `[]byte` a `BLOB` and
  the rest `TEXT`. A `type=` for another database becomes the one of these that keeps
  its values; `numeric(10,2)` has none, as SQLite would keep it as a float, so it is a
  TODO: store the smallest unit in an `INTEGER`. `size=` is not enforced and `comment=`
  not written. `enum` is a `CHECK`, as `oneof` is, and sorts as text.
- A numbered key is `AUTOINCREMENT`. Without it SQLite gives the id of the last row,
  once deleted, to the next one, and an old link shows somebody else's data.
- SQLite cannot add a `CHECK` or a foreign key to a table that exists. `Draft` writes
  them with a new table and with a new column (a key when the column can be NULL), and
  leaves a TODO for the others.
- `Migrate` runs each file in one transaction with its record, holding the write lock
  from the start. **`foreign_keys` is off while a file runs**, so that a table can be made
  anew: with it on, `DROP TABLE` deletes the rows that point at the table by `ON DELETE
  CASCADE`, and SQLite ignores `PRAGMA foreign_keys = OFF` inside a transaction. The keys
  are checked before the commit: a file that leaves new rows pointing at nothing is
  `ErrForeignKey` and rolled back. So `ON DELETE` does not run in a migration; delete
  the rows on both sides there. Make the new table under another name, copy, drop the old
  one and rename the new one, in that order: renaming the old one first takes the keys
  that point at it along.
- `VACUUM` and `PRAGMA journal_mode` go in a file that starts with
  `-- orm:no-transaction`. Instances do not wait for each other during such a file:
  another one that starts meanwhile finds it dirty and stops with an error.
- `Constraint` gives the columns, such as `users.email`, and `""` for a foreign key.

### SQL on SQLite

| | SQLite |
|---|---|
| a value added to a text | `hn \|\| ?` |
| a part of a text, the last two characters | `SUBSTR(hn, ?, ?)`, `SUBSTR(hn, -2)` |
| length in characters | `LENGTH(name)` |
| where a text is in another | `INSTR(name, ?)` |
| zeros in front, `1,234,567.50` | `PRINTF('%03d', n)`, `PRINTF('%,.2f', n)` |
| `7 / 2` | 3; `7 / 2.0` is 3.5, and `7 / 0` is NULL without an error |
| the larger of two | `MAX(a, b)` |
| count on a condition | `COUNT(*) FILTER (WHERE ...)` |
| many values in one text | `GROUP_CONCAT(name, ', ' ORDER BY name)`; with `DISTINCT` it takes no separator |
| many values as JSON | `JSON_GROUP_ARRAY(name ORDER BY name)` |
| a value in JSON | `doc ->> 'a'` |
| now in Bangkok, its day | `DATETIME('now', '+7 hours')`, `DATE('now', '+7 hours')` |
| `at` in Bangkok, as text | `STRFTIME('%Y-%m-%d %H:%M', at, '+7 hours')` |
| its day | `DATE(at, '+7 hours')` |
| month of a date | `STRFTIME('%Y-%m', day)` |
| first and last day of the month | `DATE(d, 'start of month')`, `DATE(d, 'start of month', '+1 month', '-1 day')` |
| days later | `DATE(day, ? \|\| ' days')` |
| days between | `CAST(JULIANDAY(a) - JULIANDAY(b) AS INTEGER)`, for two days |
| minutes between | `(UNIXEPOCH(b) - UNIXEPOCH(a)) / 60` |
| age in years | `CAST(STRFTIME('%Y%m%d', ?) - STRFTIME('%Y%m%d', born) AS INTEGER) / 10000` |
| weekday, Monday 1; ISO week with its year | `STRFTIME('%u', d)`; `STRFTIME('%G%V', d)` |

- A search takes 50,000 bytes on SQLite and 50 on D1, some 16 Thai letters with the `%` around
  them. A longer one is `ErrValue`.
- `Contains`, `StartsWith` and `LIKE` do not tell `a` from `A`, but only for these 26
  letters: `é` does not find `É`, but with `ContainsIgnoreCase` it does. `Eq` and `=` do tell them apart.
- **Do not compare a time with `DATETIME(...)`.** That text has no decimals, so
  `at <= DATETIME(?)` misses the row of that very second. Pass a `time.Time`.
- A date that is none moves on without an error: `DATE('2026-02-31')` and a month after
  31 January are 3 March. A text it cannot read, such as `22/12/2026`, is NULL.
- `ORDER BY` after a `UNION` finds a column by its name after `AS`: write `l.id AS id`, not `l.id`.
- NULL sorts first, as on MySQL. There is no `FOR UPDATE` (`ForUpdate` is an error), `DISTINCT ON`, `ILIKE` or
  `ROLLUP`, and `REGEXP` only if the driver brings it.
- Full-text search is an FTS5 table, made by hand in a migration:
  `CREATE VIRTUAL TABLE notes_fts USING fts5(body)`, then `WHERE notes_fts MATCH ?
  ORDER BY rank` with `fever cough`, `fever OR cough`, `"high fever"` or `fev*`. What a
  person typed can be a syntax error there too, and it does not find a Thai word inside a
  text without spaces: use `Contains`.

## Cloudflare D1

```go
import _ "github.com/syumai/workers-go/cloudflare/d1"

db, err := orm.Open(ctx, "d1", "DB", orm.D1) // DB is the binding's name
```

D1 is SQLite, so [the section above](#sqlite) holds, with these differences:

- **No transactions.** `Tx`, `TxOptions`, `TxRetry`, `AutoMigrate`, `Migrate` and
  `MigrationStatus` are errors, and [`Batch`](#several-writes-or-none-on-d1) takes the place
  of `Tx`. One statement is all or nothing by itself, and `InsertAll` and `UpsertAll` always
  send one: rows with more than 100 values go as one JSON text, up to 2,000,000 bytes. Rows that differ in which
  columns they leave to the `DEFAULT` (`omitzero`, or an unset time) need two calls.
- **100 values a statement.** `Related` asks in several queries. For a longer list
  write `IN (SELECT value FROM json_each(?))` and give `orm.NewJSON(ids)`.
- **Numbers pass through JavaScript.** An integer above 2^53 would lose its last digits, so
  it is an error both when sent and when read: keep such an id as text, or read it with
  `CAST(id AS TEXT)`. Infinity, and text that is not UTF-8, are errors too, and so
  is reading a float of 2^63 or more.
- An integer value arrives as a float. In an `INTEGER` column that is the same number, but
  `? || ''` gives `5.0`, `? / 2` is not whole, and an `int` never equals a `TEXT` column:
  give a string for that, or write `CAST(? AS INTEGER)`.
- `Check` and `Draft` work. Save what `Draft` writes as a file for `wrangler d1 migrations`.

### Several writes or none on D1

```go
import (
	"github.com/goichi-dev/goichi-orm/d1js"
	"github.com/syumai/workers-go/cloudflare"
)

db, err := orm.Open(ctx, "d1", "DB", orm.D1,
	orm.D1Batch(d1js.Batch(cloudflare.GetBinding("DB"))),
)
if err != nil {
	return err
}

err = db.Batch(ctx, func(b *orm.DB) error {
	if err := b.Insert(ctx, &order); err != nil { // order.ID is a UUID
		return err
	}
	if err := b.InsertAll(ctx, lines); err != nil {
		return err
	}
	_, err := b.RequireChange().From[Stock]().Eq("code", code).Gte("left", n).
		Update(ctx, map[string]any{"left": orm.Expr("`left` - ?", n)})
	return err
})
if errors.Is(err, orm.ErrUnchanged) {
	// not enough left: no order and no lines were written
}
```

The statements are kept while the function runs and go to D1 together, in one request, when
it returns nil. An error or a panic in it sends nothing, and a statement D1 refuses undoes
all of them. So:

- **It only writes.** Read before `Batch`; a read inside is an error.
- `Insert` needs the key: one that the database numbers would not be known yet, and is an
  error. Use a UUID key.
- `Update` and `Delete` of one row must find it, or `Batch` returns `ErrStale` (with a
  `version`) or `ErrUnchanged`, and nothing is written.
- `Update` and `Delete` of a `From`, and `Exec`, return 0, as the number is not known yet. Through
  `b.RequireChange()` a statement that changes no row undoes the batch.
- `OnQuery` gets the batch as one entry, with the statements joined by `;`.
