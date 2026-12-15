# goichi-orm

[![CI](https://github.com/goichi-dev/goichi-orm/actions/workflows/ci.yml/badge.svg)](https://github.com/goichi-dev/goichi-orm/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/goichi-dev/goichi-orm.svg)](https://pkg.go.dev/github.com/goichi-dev/goichi-orm)

SQL for Postgres and MySQL/MariaDB with the placeholders you already know,
results scanned into typed structs, and transactions that cannot be left open.
Part of [goichi](https://github.com/goichi-dev/goichi), usable on its own.

> **Early work.** This first part is the SQL core: placeholders, `Select`,
> `Get`, `Exec` and transactions. Insert/update/upsert helpers, the checks
> against your real schema, and migrations come next (see [Planned](#planned)).
> The API may change in any `v0.x` release.

```bash
go get github.com/goichi-dev/goichi-orm
```

The module has no dependencies. It runs on `database/sql`, so you choose the
driver: pgx's `stdlib`, `lib/pq` or `go-sql-driver/mysql`.

## Example

```go
import orm "github.com/goichi-dev/goichi-orm"

type Patient struct {
	ID       int64
	Name     string
	Hospcode string `db:"hosp"`
	Phone    sql.NullString
}

db := orm.New(sqlDB, orm.Postgres, orm.OnQuery(func(q orm.Query) {
	fmt.Printf("sql: %s (%d values)\n", q.SQL, q.Args)
}))

err = db.Tx(ctx, func(tx *orm.DB) error {
	_, err := tx.Exec(ctx, "INSERT INTO patients (id, name, hosp, phone) VALUES (?, ?, ?, ?), (?, ?, ?, ?)",
		1, "สมชาย ใจดี", "10001", "0812345678",
		2, "Mary", "10002", nil)
	return err
})

patients, err := orm.Select[Patient](ctx, db,
	"SELECT id, name, hosp, phone FROM patients WHERE hosp IN (?) ORDER BY id", []string{"10001", "10002"})

n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM patients WHERE hosp = @hosp", sql.Named("hosp", "10001"))

_, err = orm.Get[Patient](ctx, db, "SELECT id, name FROM patients WHERE id = ?", 99) // sql.ErrNoRows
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

## Placeholders

| You write | Postgres gets | MySQL gets |
|---|---|---|
| `a = ? AND b = ?` | `a = $1 AND b = $2` | unchanged |
| `id IN (?)` with `[]int{1, 2, 3}` | `id IN ($1, $2, $3)` | `id IN (?, ?, ?)` |
| `id = ANY(?)` with `orm.Array(ids)` | `id = ANY($1)`, one array value | |
| `a = @id OR b = @id` with `map[string]any` or `sql.Named` | `a = $1 OR b = $1` | `a = ? OR b = ?` |
| `a = $1` (Postgres) | unchanged | |
| `data ?? 'key'`, `??\|`, `??&` | `data ? 'key'` (jsonb operators) | `?` |

- `?` inside strings, quoted names, comments and Postgres dollar quotes is
  left alone; the reader follows each database's rules (`E'..'` and `$tag$`
  on Postgres, backslash escapes, backticks and `#` comments on MySQL).
  A test sends random queries to real Postgres, MySQL and MariaDB servers
  and checks that every value lands where goichi-orm saw a placeholder.
- Errors before anything is sent: a count of values that does not match the
  placeholders, `?` mixed with `$1` or `@name`, a named value missing or
  unused, an empty list for `IN (?)` (`ErrEmptyList`; `IN ()` is not SQL and
  `NOT IN (NULL)` would match nothing).
- `@name` is read only when named values are given, and never in `<@`, `@>`
  or `@@`.
- Error messages never contain the values.

## Reading rows

`Select[T]` returns every row, `Get[T]` the first (`sql.ErrNoRows` when there
is none). `T` is a struct, a pointer to one, or one column's type (`int64`,
`string`, `time.Time`, `sql.NullString`, any `sql.Scanner`).

- Columns go to fields by `db:"name"` tag, then GORM's `gorm:"column:name"`,
  then the field name in snake_case as GORM names it (`UserID` -> `user_id`),
  so GORM models work unchanged. Embedded structs are flattened; `db:"-"`
  and `gorm:"-"` skip a field.
- A column with no field is an error, not dropped. NULL into a non-nullable
  field is an error from `database/sql`, not a zero value.
- No rows from `Select` is an empty slice, never nil.

`db.Rows` returns `*sql.Rows` to read one by one; `db.Exec` runs anything else.

## Transactions

`db.Tx(ctx, fn)` commits when `fn` returns nil and rolls back when it returns
an error or panics (the panic continues after the rollback). `Tx` inside a
transaction uses a savepoint, so an inner failure undoes only its own part.
`TxOptions` takes `*sql.TxOptions` for isolation level or read-only.

## With sqlx or your own transactions

`orm.New` takes anything with `QueryContext` and `ExecContext`, so `*sqlx.DB`
works as is, and `db.With(tx)` runs on a `*sql.Tx` or `*sqlx.Tx` begun
elsewhere. Both libraries then work inside the same transaction; `Tx` on such
a DB uses savepoints. goichi-orm does not import sqlx.

## Seeing the SQL

`orm.OnQuery(fn)` gets every statement as sent (with placeholders), the number
of values, the duration and the error. The values themselves are never passed,
so logs cannot leak personal data through it.

## Planned

In this order, each with tests against Postgres, MySQL and MariaDB:

1. `Insert`, `Update`, `Delete` and `Upsert` from structs. Update and Delete
   without a condition refuse to run unless asked explicitly; zero values are
   written, never skipped silently.
2. Upsert targets checked against the primary key and unique indexes declared
   in the struct before any SQL is sent, including unique indexes on
   expressions such as `LOWER(email)`.
3. A check of structs against the real schema, for startup or CI.
4. Migrations.
5. Benchmarks against GORM and sqlx in
   [goichi-bench](https://github.com/goichi-dev/goichi-bench).

## Testing

```bash
go test ./...                       # unit tests and the placeholder fuzz seeds
go test -fuzz FuzzBind -fuzztime 1m # fuzz the placeholder reader
cd itest && go test ./...           # against real databases, skipped without:
#   GOICHI_ORM_POSTGRES="postgres://user:pass@localhost:5432/db?sslmode=disable"
#   GOICHI_ORM_MYSQL="user:pass@tcp(localhost:3306)/db?parseTime=true&loc=UTC"
#   GOICHI_ORM_MARIADB="user:pass@tcp(localhost:3307)/db?parseTime=true&loc=UTC"
```

The integration tests live in their own module, `itest`, so the drivers and
sqlx never reach the dependencies of goichi-orm itself.

## License

MIT, see [LICENSE](LICENSE).
