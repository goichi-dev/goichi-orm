# goichi-orm

[![CI](https://github.com/goichi-dev/goichi-orm/actions/workflows/ci.yml/badge.svg)](https://github.com/goichi-dev/goichi-orm/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/goichi-dev/goichi-orm.svg)](https://pkg.go.dev/github.com/goichi-dev/goichi-orm)

SQL for Postgres, MySQL/MariaDB, SQLite and Cloudflare D1 with the placeholders you already know,
results scanned into typed structs, transactions that cannot be left open, and
SQL built from a request refused by the compiler.
Part of [goichi](https://github.com/goichi-dev/goichi), usable on its own.

> The API may change in any `v0.x` release; the [changelog](CHANGELOG.md) says how.
> Benchmarks against GORM, sqlx, bun, ent and pgx are in
> [goichi-bench](https://github.com/goichi-dev/goichi-bench#goichi-orm-against-gorm-bun-ent-sqlx-and-pgx).

```bash
go get github.com/goichi-dev/goichi-orm
```

Go 1.27 or later. The module has no dependencies. It runs on `database/sql`, so you choose the
driver: pgx's `stdlib`, `lib/pq`, `go-sql-driver/mysql` or `modernc.org/sqlite`.

## Supported databases

Every change is tested on these servers:

| database | oldest | also | newest |
|---|---|---|---|
| Postgres | 14 | 17 | 18 |
| MySQL | 8.0 | 8.4 | 9 |
| MariaDB | 10.11 | 11.4 | 11.8 |

MySQL needs 8.0.19 or later: `Check` and `AutoMigrate` read the `EXPRESSION`
column of `information_schema.STATISTICS` (8.0.13), and `Upsert` writes the
row alias `AS goichi_new` (8.0.19). MySQL 5.7 is not supported. Older Postgres and
MariaDB servers are not tested.

SQLite is tested with `modernc.org/sqlite` (SQLite 3.54) only; `Draft` and `Check` need
SQLite 3.37. See [SQLite](docs/sqlite.md#sqlite). [D1](docs/sqlite.md#cloudflare-d1) is tested on a driver that keeps its
rules, and in a Worker on the D1 of `wrangler dev`.

## Without writing SQL

One table at a time needs no SQL:

```go
import (
	orm "github.com/goichi-dev/goichi-orm"
	_ "github.com/jackc/pgx/v5/stdlib"
)

db, err := orm.Open(ctx, "pgx", dsn, orm.Postgres,
	orm.Pool(orm.PoolConfig{
		MaxOpen: 25,
		MaxIdle: 10,
	}),
)
if err != nil {
	return err // no answer from the server, a wrong password
}
defer db.Close()

type Patient struct {
	ID    int64
	Name  string
	Hosp  string
	Phone *string
	Born  orm.Date
}

func (Patient) TableName() string { return "patients" }

// write
p := Patient{Name: "สมชาย", Hosp: "10001", Born: orm.NewDate(1990, time.May, 4)}
err = db.Insert(ctx, &p)                   // p.ID is set
err = db.InsertAll(ctx, patients)          // a slice, in one transaction
p.Name = "สมชาย ใจดี"
_, err = db.Update(ctx, &p, "name")        // this column only
_, err = db.Delete(ctx, &p)

// read by key
p, err = db.Find[Patient](ctx, 7)          // orm.ErrNoRows when there is none

// read by condition
q := db.From[Patient]().Where("hosp = ?", "10001").IsNotNull("phone")
if name := r.URL.Query().Get("name"); name != "" {
	q = q.Contains("name", name)
}
list, err := q.OrderBy("id DESC").Limit(20).All(ctx)      // the newest 20
page, total, err := q.OrderBy("name").Page(ctx, 3, 20)    // page 3 of 20 rows, and how many in all
n, err := q.Count(ctx)
found, err := q.Exists(ctx)
first, err := q.OrderBy("born").First(ctx)
one, err := db.From[Patient]().Eq("phone", phone).One(ctx) // two rows are orm.ErrManyRows

// change or remove many
_, err = q.Update(ctx, map[string]any{"hosp": "10002"})
_, err = q.Delete(ctx)
```

| Condition | SQL |
|---|---|
| `Where` | any condition, an `OR` included: `Where("hosp = ? OR ward = ?", a, b)` |
| `Eq` `NotEq` `Gt` `Gte` `Lt` `Lte` | `=` `<>` `>` `>=` `<` `<=` |
| `In` `NotIn` | `IN (...)` `NOT IN (...)`, from a slice; an empty one is `ErrEmptyList` |
| `IsNull` `IsNotNull` | `IS NULL` `IS NOT NULL` |
| `Contains` `StartsWith` | `LIKE '%x%'` `LIKE 'x%'`; a `%` or `_` in the text matches itself |
| `Search` | the text in one of several columns; see [A search box](docs/search.md#a-search-box) |
| `ContainsIgnoreCase` `StartsWithIgnoreCase` | the same, and `fever` finds `Fever` on every database; see [Search inside a text](docs/search.md#search-inside-a-text) |

**Write `q = q.Where(...)`.** Every step returns a new query and leaves the old one as it
was, so `q.Where(...)` on a line of its own adds nothing. `go tool ormvet ./...` finds
those; put it in your CI. The rest is in [Without writing SQL](docs/from.md), and
[Moving from GORM](docs/moving-from-gorm.md) has each GORM call next to the one here.

## With SQL

```go
import orm "github.com/goichi-dev/goichi-orm"

type Patient struct {
	ID       int64
	Name     string
	Hospcode string `orm:"hosp"`
	Phone    sql.NullString
}

db, err := orm.Open(ctx, "pgx", dsn, orm.Postgres,
	orm.OnQuery(func(q orm.Query) {
		fmt.Printf("sql: %s (%d values)\n", q.SQL, q.Args)
	}),
)
if err != nil {
	return err
}
defer db.Close()

err = db.Tx(ctx, func(tx *orm.DB) error {
	_, err := tx.Exec(ctx, "INSERT INTO patients (id, name, hosp, phone) VALUES (?, ?, ?, ?), (?, ?, ?, ?)",
		1, "สมชาย ใจดี", "10001", "0812345678",
		2, "Mary", "10002", nil)
	return err
})

patients, err := orm.Select[Patient](ctx, db,
	"SELECT id, name, hosp, phone FROM patients WHERE hosp IN (?) ORDER BY id", []string{"10001", "10002"})

n, err := orm.Get[int64](ctx, db,
	"SELECT COUNT(*) FROM patients WHERE hosp = @hosp", sql.Named("hosp", "10001"))

_, err = orm.Get[Patient](ctx, db, "SELECT id, name FROM patients WHERE id = ?", 99) // orm.ErrNoRows
```

Output (the whole program is [`itest/example/main.go`](itest/example/main.go)):

```
sql: INSERT INTO patients (id, name, hosp, phone) VALUES ($1, $2, $3, $4), ($5, $6, $7, $8) (8 values)
sql: SELECT id, name, hosp, phone FROM patients WHERE hosp IN ($1, $2) ORDER BY id (2 values)
1 สมชาย ใจดี 10001 phone=true
2 Mary 10002 phone=false
sql: SELECT COUNT(*) FROM patients WHERE hosp = $1 (1 values)
in 10001: 1
sql: SELECT id, name FROM patients WHERE id = $1 (1 values)
missing: true
```

`orm.MySQL` and `orm.MariaDB` read SQL the same way and differ in the upsert
syntax. `orm.Postgres` and `orm.SQLite` read quotes and comments by their own rules.

## What it promises

- **SQL injection does not compile.** Text that reaches the database is a constant; values go
  in placeholders. `orm.Unsafe` is the one way around it, and easy to search for.
  [More](docs/queries.md#sql-injection-does-not-compile)
- **Nothing goes wrong in silence.** A column without a field, a NULL that does not fit, a
  second row where one was asked for, an update without a condition: each is an error.
- **A transaction cannot be left open.** `db.Tx` commits, or rolls back on an error or a panic.
  [More](docs/running.md#transactions)
- **No dependencies.** The driver is yours, and sqlx or plain `database/sql` can share the same
  connection and transaction: `orm.New` takes a `*sql.DB` you have.

## Documentation

| Page | What is in it |
|---|---|
| [Without writing SQL](docs/from.md) | `db.From[T]()` step by step: conditions, joins, orders, pages, totals, row locks, and changing many rows. |
| [Moving from GORM](docs/moving-from-gorm.md) | Each GORM tag and call next to the one here, and what works otherwise. |
| [Queries in SQL](docs/queries.md) | Placeholders, why an injection does not compile, reading into structs and maps, rows that belong to a list. |
| [Search, sort and pages](docs/search.md) | Forms with empty fields, orders the client picks, Thai order, `CursorPage` pages, full-text search. |
| [Reports](docs/reports.md) | Totals, duplicates, groups the client picks, and the functions that differ between databases. |
| [Models](docs/models.md) | Tags, indexes, fixed values, foreign keys, JSON, UUID, dates and times. |
| [Writing rows](docs/writing.md) | Insert, update, delete, upsert, who changed a row, and two people editing one. |
| [Tables and migrations](docs/migrations.md) | Checking structs against the database, SQL files, drafting them, `AutoMigrate`. |
| [Running it](docs/running.md) | Connections, PgBouncer 1.21 or later, transactions, a handle that only reads, errors, sqlx, prepared statements, logging, queries in a loop. |
| [What is in the database](docs/catalog.md) | Listing tables, views, columns and indexes, and changing one value in every table that has it. |
| [SQLite and Cloudflare D1](docs/sqlite.md) | The DSN, what is different, and the SQL SQLite writes otherwise. |

The functions one by one are on [pkg.go.dev](https://pkg.go.dev/github.com/goichi-dev/goichi-orm).

## Testing

```bash
go test ./...                       # unit tests and the placeholder fuzz seeds
go test -fuzz FuzzBind -fuzztime 1m # fuzz the placeholder reader
go test -fuzz FuzzSplitSQL -fuzztime 1m # fuzz the migration statement splitter
cd itest && go test ./...           # SQLite, and real databases, skipped without:
#   GOICHI_ORM_POSTGRES="postgres://user:pass@localhost:5432/db?sslmode=disable"
#   GOICHI_ORM_MYSQL="user:pass@tcp(localhost:3306)/db?parseTime=true&loc=UTC"
#   GOICHI_ORM_MARIADB="user:pass@tcp(localhost:3307)/db?parseTime=true&loc=UTC"
```

The integration tests live in their own module, `itest`, so the drivers and
sqlx never reach the dependencies of goichi-orm itself.

## License

MIT, see [LICENSE](LICENSE).
