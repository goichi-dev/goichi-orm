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
`AS new` row alias (8.0.19). MySQL 5.7 is not supported. Older Postgres and
MariaDB servers are not tested.

SQLite is tested with `modernc.org/sqlite` (SQLite 3.54) only; `Draft` and `Check` need
SQLite 3.37. See [SQLite](#sqlite). [D1](#cloudflare-d1) is tested on a driver that keeps its
rules, and was run by hand on D1 in `wrangler dev`.

## Example

```go
import orm "github.com/goichi-dev/goichi-orm"

type Patient struct {
	ID       int64
	Name     string
	Hospcode string `orm:"hosp"`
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

`orm.Postgres`, `orm.MySQL` and `orm.MariaDB` read SQL the same way except
for the upsert syntax.

## Without writing SQL

One table at a time needs no SQL:

```go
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
err := db.Insert(ctx, &p)                  // p.ID is set
err = db.InsertAll(ctx, patients)          // a slice, in one transaction
p.Name = "สมชาย ใจดี"
_, err = db.Update(ctx, &p, "name")        // this column only
_, err = db.Delete(ctx, &p)

// read by key
p, err = db.Find[Patient](ctx, 7)          // sql.ErrNoRows when there is none

// read by condition
q := db.From[Patient]().Where("hosp = ?", "10001").NotNull("phone")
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
| `Null` `NotNull` | `IS NULL` `IS NOT NULL` |
| `Contains` `StartsWith` | `LIKE '%x%'` `LIKE 'x%'`; a `%` or `_` in the text matches itself |

- **Write `q = q.Where(...)`.** Every step returns a new query and leaves the old
  one as it was, so one `q` serves the list, its count and the next search without their
  conditions mixing. `q.Where(...)` on a line of its own adds nothing, and
  a `q.Delete(ctx)` after it removes more rows than meant. Neither the compiler nor
  `go vet` reports that, so run `ormvet`, which does, in your CI:

  ```sh
  go get -tool github.com/goichi-dev/goichi-orm/cmd/ormvet   # once
  go tool ormvet ./...
  ```
- All conditions must be met. Without any, `All` reads the whole table, while `One`,
  `Update` and `Delete` are `ErrNoCondition`; `Where("1 = 1")` says every row.
- `Limit` or `Offset` before `Count`, `Exists`, `One`, `Page`, `Update` or `Delete` is an
  error, since they work on every row that meets the conditions.
- `First`, `Page` and `Limit` add the primary key to the order, or sort by it when there is
  no `OrderBy`. Rows alike in the order would otherwise change places between two pages, and
  one be shown twice and another never.
- `OrderBy` takes a constant. For an order the client picks give a list it may pick from:
  `q.SortBy(input, "name", "created_at")` takes `name`, `-created_at` and nothing else; see
  [Search and sort from a request](#search-and-sort-from-a-request).
- `Contains` and `StartsWith` with an empty text are an error: every row has it.
- A nil value in `Eq` and the like is an error, since nothing equals NULL. So is a value of
  another kind than the field, such as `"12abc"` for an `int64`, which MySQL reads as 12.
- `NotEq` and `NotIn` leave out the rows with NULL in that column, as SQL does.
- `Page` counts from page 1 and runs two queries. For a list that is only scrolled
  [`Keyset`](#page-by-page) is faster: `q.Sort(p.Order()).Filter(p.After()).Limit(20)`,
  without an `OrderBy` before it.
- In a transaction start from `tx`: `tx.From[Patient]()`, or `q.On(tx)` for a query there
  is already. A `q` started from `db` runs outside the transaction and is not rolled back.
- To read a few columns only, make a struct with those and the same `TableName`.

Each of these is also a function that takes the DB, which is how the rest of this page
writes them: `db.Find[Patient](ctx, 7)` is `orm.Find[Patient](ctx, db, 7)`. The conditions
alone are an [`orm.Filter`](#search-and-sort-from-a-request), which also goes into SQL of
your own, and into a query with `q.Filter(f)`.

A `JOIN`, a `GROUP BY` or a report is written in SQL and read into a struct with
[`Select`](#reading-rows); there is no builder for those.

### Moving from GORM

GORM's struct tags are [read as they are](#tags), so a model only needs its `TableName`.

| GORM | goichi-orm |
|---|---|
| `db.WithContext(ctx).First(&p, 7)` | `p, err := db.Find[Patient](ctx, 7)` |
| `db.Where("hosp = ?", h).Find(&list)` | `list, err := db.From[Patient]().Where("hosp = ?", h).All(ctx)` |
| `.Where(...).First(&p)` | `p, err := db.From[Patient]().Where(...).First(ctx)` |
| `.Order("id DESC").Limit(20).Offset(40)` | `.OrderBy("id DESC").Limit(20).Offset(40)`, or `.Page(ctx, 3, 20)` |
| `db.Model(&Patient{}).Where(...).Count(&n)` | `n, err := db.From[Patient]().Where(...).Count(ctx)` |
| `db.Create(&p)` | `db.Insert(ctx, &p)` |
| `db.CreateInBatches(rows, 100)` | `db.InsertAll(ctx, rows)` |
| `db.Save(&p)` | `db.Update(ctx, &p, orm.All)`; it does not insert a row that is missing |
| `db.Model(&p).Select("name").Updates(p)` | `db.Update(ctx, &p, "name")` |
| `db.Model(&Patient{}).Where(...).Updates(map[string]any{...})` | `db.From[Patient]().Where(...).Update(ctx, map[string]any{...})` |
| `gorm.Expr("stock - ?", n)` | `orm.Expr("stock - ?", n)` |
| `db.Where(...).Delete(&Patient{})` | `db.From[Patient]().Where(...).Delete(ctx)` |
| `db.Clauses(clause.OnConflict{...}).Create(&p)` | `db.Upsert(ctx, &p, orm.OnConflict("code").DoUpdate("name"))` |
| `db.Raw(sql, args...).Scan(&rows)` | `rows, err := db.Select[Row](ctx, sql, args...)` |
| `db.Exec(sql, args...)` | `db.Exec(ctx, sql, args...)` |
| `db.Preload("Orders")` | [`orm.Related`](#rows-that-belong-to-a-list) |
| `db.Transaction(func(tx *gorm.DB) error {...})` | `db.Tx(ctx, func(tx *orm.DB) error {...})` |
| `gorm.ErrRecordNotFound` | `sql.ErrNoRows` |
| `sqlDB, _ := db.DB()`, then `sqlDB.SetMaxOpenConns(25)` | the same on the `*sql.DB` given to `orm.New`; see [Connections](#connections) |

What works otherwise than in GORM:

- The result is what the call returns, with its error next to it: there is no `.Error` to
  forget.
- `Insert` writes a `0`, a `false` and an empty text; GORM leaves them to the column's default.
- `Delete` removes the row; there is no soft delete. A struct with a `gorm.DeletedAt` is an
  error in `From`, `db.Find` and `db.Delete`: make the field a `*time.Time`, read with
  `Null("deleted_at")` and set it with `Update`.
- A query with a condition or an order built by joining strings does not compile.
- `q.Where(...)` does not change `q`: write `q = q.Where(...)`, and let `go tool ormvet ./...`
  find where it was forgotten.
- There are no hooks and no associations that are saved along.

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
  A test sends random queries to real Postgres, MySQL and MariaDB servers and to SQLite
  and checks that every value lands where goichi-orm saw a placeholder.
- Errors before anything is sent: a count of values that does not match the
  placeholders, `?` mixed with `$1` or `@name`, a named value missing or
  unused, an empty list for `IN (?)` (`ErrEmptyList`; `IN ()` is not SQL and
  `NOT IN (NULL)` would match nothing), and a list where one value belongs
  (`a = ?`, `LIMIT ?`), which would work until the list has two.
- The reader takes the servers' default settings: with `NO_BACKSLASH_ESCAPES`
  in MySQL's `sql_mode`, or `standard_conforming_strings` off in Postgres, keep
  backslashes out of string literals in the SQL text and pass them as values.
- `@name` is read only when named values are given, and never in `<@`, `@>`
  or `@@`.
- Error messages of this package never contain the values; those of the database
  and of `database/sql` can.

## SQL injection does not compile

Every parameter that takes SQL text (`Select`, `Get`, `Exec`, `Rows`,
`UpdateWhere`, `DeleteWhere`, `Filter.Add`, the columns of `Sort` and
`Where` of an index) accepts only a constant:

```go
orm.Get[User](ctx, db, "SELECT * FROM users WHERE name = ?", name)         // fine
orm.Get[User](ctx, db, "SELECT * FROM users WHERE name = '"+name+"'")      // does not compile
orm.Get[User](ctx, db, fmt.Sprintf("SELECT * FROM users ORDER BY %s", by)) // does not compile
```

- The compiler says `cannot use ... as orm.constSQL value`. Put the query in
  a `const` (not a `var`), pass what varies as a value, and use
  [`Filter` and `Sort`](#search-and-sort-from-a-request) for optional
  conditions and orders.
- `orm.Unsafe(text)` is for text that is really made at run time: a query
  read from a file, a query builder's output, a table name from your own
  configuration. Searching a code base for `orm.Unsafe` finds every place
  where an injection could be.

## Search and sort from a request

A search form where every field may be empty, and a sort order the client
picks, without joining strings:

```go
var f orm.Filter
f.Add("hosp = ?", hosp)
if name != "" {
	f.Add("name LIKE ?", orm.EscapeLike(name)+"%")
}
patients, err := orm.Select[Patient](ctx, db,
	"SELECT id, name, hosp, phone FROM patients WHERE ? ORDER BY ? LIMIT ?",
	f, orm.Sort(r.URL.Query().Get("sort"), "name", "created_at"), 20)
if errors.Is(err, orm.ErrSort) {
	// 400: the client asked for a column that is not listed
}
```

- `EscapeLike` makes the `%` and `_` a client types match only themselves.
  Without it a search for `%` finds every row.
- `Sort` reads `name`, `name asc`, `created_at desc` or `-created_at`
  (descending too), and several with a comma. Only
  the listed columns are allowed, each once. Empty input sorts by the first
  one; `cmp.Or(input, "-created_at")` sets another default.
- `Sort(...).Thai("name")` sorts that column as a Thai dictionary does, on
  every database; see [Thai order](#thai-order).
- Conditions are joined with `AND`, each in its own parentheses, so one may
  hold an `OR`. A copy of a `Filter` can be added to without changing the
  original.
- A `Filter` with nothing added matches every row in a `SELECT`. In
  `UpdateWhere`, `DeleteWhere`, `Exec` and any query with the word `UPDATE`,
  `DELETE`, `INSERT` or `MERGE` (`SELECT ... FOR UPDATE` included) it is `ErrNoCondition`, so an
  empty form cannot change the whole table.
- A `Filter` or `Sort` in the wrong place is an error, and so is a plain
  value after `ORDER BY`, which databases accept without sorting.

### Thai order

`เ แ โ ใ ไ` are written before their consonant but sort after it: `เชียงราย`
belongs between `ชุมพร` and `ไทย`. A plain `ORDER BY name` often puts it after
`ฮ`: no utf8mb4 collation of MySQL sorts Thai, and on Postgres it depends
on the locale the database was made with. Name the column in `Thai`:

```go
provinces, err := orm.Select[Province](ctx, db, "SELECT * FROM provinces ORDER BY ?",
	orm.Sort(input, "name", "code").Thai("name"))
```

| Database | How it sorts |
|---|---|
| Postgres | `COLLATE "und-x-icu"` (a server built with ICU, as the official images are) |
| MariaDB 10.10 or later | `utf8mb4_uca1400_nopad_ai_ci` |
| MySQL | converted to `tis620` for the comparison only; the rows keep their text |

- Use it on text columns. MySQL and MariaDB would sort a number as text.
- On MySQL Thai digits sort after `ฮ`, and characters `tis620` does not have,
  such as `é`, `日` and emoji, sort together among the punctuation.
- A plain index on the column does not help this order, so a large table needs
  a `WHERE` that narrows it first.
- With `SELECT DISTINCT` databases refuse to sort by an expression that is not
  selected: put the `DISTINCT` in a subquery.

### Page by page

`OFFSET 20000` reads and throws away 20,000 rows, and a row written meanwhile
moves the others, so one shows twice or never. `Keyset` continues after the last
row of the page before:

```go
p := orm.Keyset[Patient](orm.Sort(q.Get("sort"), "name", "created_at"), q.Get("after"))
rows, err := orm.Select[Patient](ctx, db,
	"SELECT * FROM patients WHERE hosp = ? AND ? ORDER BY ? LIMIT ?",
	hosp, p.After(), p.Order(), 20)
if errors.Is(err, orm.ErrSort) || errors.Is(err, orm.ErrCursor) {
	// 400
}
next, err := p.Next(rows, 20) // for ?after=, "" after the last page
```

- Rows that sort alike are told apart by the primary key of the struct, added at
  the end of the order. For a join, or a struct without a table, name columns
  that are unique together: `orm.Keyset[Row](sort, after, "p.id")`. Columns
  that are not unique would lose rows.
- `Thai`, `desc`, several columns and NULL work, on every database.
- Use `p.Order()` and not the `Sort`, and keep the rest of the `WHERE` the same
  from page to page. It goes forward only, with no page numbers.
- A cursor is text the client can read and change: it holds the sort values of the
  last row. Its values are checked against the types of the fields and are only
  ever parameters, and it opens nothing: `hosp = ?` above is still what decides
  whose rows are seen. Another sort order, or a cursor cut short, is `ErrCursor`.
- Sort by columns of the table, not by an alias of another expression: a `WHERE`
  does not see aliases. A column that can be NULL needs a field that can (`*T`,
  `sql.Null[T]`), or its NULL rows are left out; `orm.Check` reports one.
- Text, integers, `bool`, times and UUIDs can be sorted by. A float is an error,
  as is a field tagged `enum` on MySQL and MariaDB, which sort it by position and
  compare it as text. An `ENUM` column whose field has no such tag cannot be seen
  from here and would lose rows: tag it.
- An index on the sort columns and the key, `(hosp, name, id)`, is what makes it
  fast.

## Reading rows

```go
patient, err := orm.Find[Patient](ctx, db, 7)  // by primary key, no SQL
patient, err = orm.Get[Patient](ctx, db, "SELECT * FROM patients WHERE cid = ?", cid)
patients, err := orm.Select[Patient](ctx, db, "SELECT * FROM patients WHERE hosp = ?", hosp)

for p, err := range orm.Each[Patient](ctx, db, "SELECT * FROM patients") { // one at a time
	if err != nil {
		return err
	}
}
```

- `Find` and `Get` return `sql.ErrNoRows` when there is none.
- `Get` is for one row: more than one is `ErrManyRows`, not the one that
  happened to come first. To take the first, write `ORDER BY ... LIMIT 1`.
- `Find` refuses a key of another kind than the field. MySQL reads `'12abc'` as
  12, so a string from a URL would find row 12. A composite key takes its
  values in the order of the fields.
- `Each` never holds the whole result and closes its rows however the loop
  ends. It keeps a connection while it runs, so inside a transaction run
  nothing else until it ends.

`T` is a struct, a pointer to one, or one column's type (`int64`,
`string`, `time.Time`, `sql.NullString`, any `sql.Scanner`).

- Columns go to fields by the name in the [tag](#tags), or else the field name
  in snake_case (`UserID` -> `user_id`). `orm:"-"` skips a field. Embedded
  structs are flattened.
- A column with no field is an error, not dropped. So is one returned twice, as
  `SELECT *` of a JOIN does with `id`: list the columns, or use `AS`.
- NULL into a non-nullable field is an error from `database/sql`, not a zero
  value.
- No rows from `Select` is an empty slice, never nil.

`T` may also be `map[string]any`, for a query whose columns are not known in
advance, keyed by the column names as the database returns them:

```go
rows, err := orm.Select[map[string]any](ctx, db, "SELECT hospcode, nhso_token FROM l_confighcode")
```

- NULL is `nil`. Text is a `string`, also on MySQL, whose driver returns bytes
  that sqlx's `MapScan` hands over as they are; only binary columns (`BYTEA`,
  `BLOB`, `BINARY`) stay `[]byte`.
- Numbers are what the driver returns: `int64`, `float64` (`float32` for a
  MySQL `FLOAT`), and `DECIMAL` / `NUMERIC`, or a `BIGINT UNSIGNED` above the
  `int64` range, as a string, so no digit is lost. `BOOLEAN` is a `bool` on
  Postgres and `int64` 0 or 1 on MySQL and MariaDB, where it is `TINYINT(1)`, and on SQLite.
  Dates are `time.Time`, on MySQL when the DSN has `parseTime=true` (a string
  otherwise); on SQLite they are the text that is stored. JSON is its text.
- A column returned twice is an error, as for a struct, where sqlx and GORM
  keep the last one. So is a column with no name (MySQL's `SELECT ''`).

`db.Rows` returns `*sql.Rows` to read one by one; `db.Exec` runs anything else.

### Totals and duplicates

Write the SQL, and read it into a struct of the columns it returns. A `Filter` goes after `HAVING` as it does
after `WHERE`:

```go
type HospTotal struct {
	Hosp     string
	Visits   int64
	Patients int64
}

var where, having orm.Filter
where.Add("day >= ?", from)
having.Add("COUNT(*) >= ?", 10)

totals, err := orm.Select[HospTotal](ctx, db, `
	SELECT hosp, COUNT(*) AS visits, COUNT(DISTINCT hn) AS patients
	FROM visits WHERE ? GROUP BY hosp HAVING ? ORDER BY ? LIMIT ?`,
	where, having, orm.Sort(q.Get("sort"), "visits", "hosp"), 20)

hns, err := orm.Select[string](ctx, db, "SELECT DISTINCT hn FROM visits WHERE ? ORDER BY hn", where)
```

The last visit of each patient, on every database, and the shorter form only
Postgres has:

```go
visits, err := orm.Select[Visit](ctx, db, `
	SELECT id, hn, day FROM (
		SELECT v.*, ROW_NUMBER() OVER (PARTITION BY hn ORDER BY day DESC, id DESC) AS nth
		FROM visits v WHERE ?
	) x WHERE nth = 1`, where)

visits, err = orm.Select[Visit](ctx, db,
	"SELECT DISTINCT ON (hn) id, hn, day FROM visits WHERE ? ORDER BY hn, day DESC, id DESC", where)
```

Many values in one text is `GROUP_CONCAT` on MySQL and MariaDB and `STRING_AGG`
on Postgres ([SQLite](#sql-on-sqlite)). As JSON they come back as a list, also when a value holds a comma:

```go
type HospNames struct {
	Hosp  string
	Names string
}

// MySQL, MariaDB
rows, err := orm.Select[HospNames](ctx, db, `
	SELECT hosp, GROUP_CONCAT(DISTINCT name ORDER BY name SEPARATOR ', ') AS names
	FROM visits WHERE ? GROUP BY hosp`, where)

// Postgres
rows, err = orm.Select[HospNames](ctx, db, `
	SELECT hosp, STRING_AGG(DISTINCT name, ', ' ORDER BY name) AS names
	FROM visits WHERE ? GROUP BY hosp`, where)

type HospList struct {
	Hosp  string
	Names orm.JSON[[]string]
}

// JSON_ARRAYAGG on MySQL and MariaDB 10.5, JSON_AGG on Postgres, JSON_GROUP_ARRAY on SQLite
lists, err := orm.Select[HospList](ctx, db,
	"SELECT hosp, JSON_ARRAYAGG(name) AS names FROM visits WHERE ? GROUP BY hosp", where)
```

- **`GROUP_CONCAT` cuts its text at `group_concat_max_len` without an error**: 1024
  bytes on MySQL unless the server says otherwise, about 340 Thai letters, and
  1 MB on MariaDB, which cuts the list of `JSON_ARRAYAGG` at it too. Raise it for
  every connection in the DSN: `?group_concat_max_len=1000000`.
- Subtotals are `GROUP BY ROLLUP (hosp, ward)` on Postgres and `GROUP BY hosp, ward
  WITH ROLLUP` on MySQL and MariaDB; SQLite has none. The rows that hold them have NULL in the
  columns they sum over: read those into a `*string`.
- Give every total a name with `AS`, the one its field has.
- `SUM`, `MIN`, `MAX` and `AVG` of no rows are NULL, an error in an `int64`: write
  `COALESCE(SUM(price), 0)`, or read it into a pointer.
- `GROUP BY ?` with a plain value is an error: it would not group.

#### Columns the client picks

`GroupBy` is to `GROUP BY` what `Sort` is to `ORDER BY`: only the listed columns
are allowed, each once, and an empty input takes the first.

```go
type Total struct {
	Hosp, Ward, Doctor *string // nil when not picked
	Visits             int64
}

by := orm.GroupBy(q.Get("by"), "hosp", "ward", "doctor") // ?by=ward,doctor
totals, err := orm.Select[Total](ctx, db, `
	SELECT @by, COUNT(*) AS visits
	FROM visits
	WHERE @where
	GROUP BY @by
	ORDER BY @sort`,
	map[string]any{"by": by, "where": where, "sort": by.Sort(q.Get("sort"), "visits")})
if errors.Is(err, orm.ErrGroup) || errors.Is(err, orm.ErrSort) {
	// 400
}
```

- The listed columns are the choices, not what is always read: `?by=ward` runs
  `SELECT ward, COUNT(*) ... GROUP BY ward`, and `hosp` is not in it.
- `by.Sort` allows the columns that were picked and the totals you name. A sort
  by one that was not picked is `ErrSort`: it has no one value in a group.
- The same `by` goes in the `SELECT` and after `GROUP BY`. Without the second it is
  an error, where MariaDB would answer with the value of any one row. This looks
  for the `GROUP BY` anywhere in the text, so with a subquery or a `UNION` check
  yourself that each `SELECT` with a total has its own.
- To group by a month, name it in a subquery: `FROM (SELECT v.*, TO_CHAR(day,
  'YYYY-MM') AS month FROM visits v) x`, and list `"month"`.

### Functions

Every function of the database works, in the `SELECT`, in a condition of a
`Filter` and in `GROUP BY`. Most are the same everywhere: `COALESCE`, `NULLIF`,
`CASE`, `CONCAT`, `REPLACE`, `TRIM`, `LOWER`, `LPAD`, `LEFT`, `RIGHT`, `ROUND`,
`EXTRACT`, `RANK`, `LAG`. These differ, and SQLite, which has no `LPAD`, `LEFT`, `RIGHT` or
`EXTRACT`, has [a table of its own](#sql-on-sqlite):

| | Postgres | MySQL, MariaDB |
|---|---|---|
| a part of a text, from `?` | `SUBSTRING(hn, ?::int, ?::int)`; without the types it is an error | `SUBSTRING(hn, ?, ?)` |
| a value added to a text | `hn \|\| ?` | `CONCAT(hn, ?)` |
| another value for NULL | `COALESCE(name, ?)` | `COALESCE(name, ?)` or `IFNULL(name, ?)` |
| where a text is in another | `STRPOS(name, ?)` | `INSTR(name, ?)` |
| the second part of `a/b/c` | `SPLIT_PART(s, '/', 2)` | `SUBSTRING_INDEX(SUBSTRING_INDEX(s, '/', 2), '/', -1)` |
| a pattern | `hn ~ ?` | `hn REGEXP ?` |
| one of two values | `CASE WHEN ... THEN a ELSE b END` | the same, or `IF(..., a, b)` |
| count on a condition | `COUNT(*) FILTER (WHERE ...)` | `COUNT(IF(..., 1, NULL))` |
| `1,234,567.50` | `TO_CHAR(n, 'FM9,999,990.00')` | `FORMAT(n, 2)` |
| a value in JSON | `doc ->> 'a'` | `JSON_UNQUOTE(JSON_EXTRACT(doc, '$.a'))` |
| SHA-256 in hex | `ENCODE(SHA256(CONVERT_TO(s, 'UTF8')), 'hex')` | `SHA2(s, 256)`; the newest MySQL 9 has no `MD5` |
| length in characters | `CHAR_LENGTH(name)` or `LENGTH(name)` | `CHAR_LENGTH(name)`; `LENGTH` counts bytes, 3 for a Thai letter |
| `7 / 2` | 3 | 3.5 |
| month of a date | `TO_CHAR(day, 'YYYY-MM')` | `DATE_FORMAT(day, '%Y-%m')` |
| days later | `day + ?::int` | `day + INTERVAL ? DAY` |
| days between | `a - b` | `DATEDIFF(a, b)` |
| age in years | `EXTRACT(YEAR FROM AGE(born))` | `TIMESTAMPDIFF(YEAR, born, CURDATE())` |

- `LEFT` and `SUBSTRING` count a Thai vowel or tone mark as a character of its
  own, so a cut can leave a letter without its mark.
- `WHERE LEFT(hn, 2) = ?` cannot use an index on `hn`; `hn LIKE '69%'` can.

### Full-text search

On SQLite it is an FTS5 table; see [SQL on SQLite](#sql-on-sqlite).

| Rows with | Postgres | MySQL, MariaDB |
|---|---|---|
| any of the words | `TO_TSVECTOR('simple', body) @@ WEBSEARCH_TO_TSQUERY('simple', ?)` with `fever or cough` | `MATCH(body) AGAINST (?)` with `fever cough` |
| every word | the same with `fever cough` | `MATCH(body) AGAINST (? IN BOOLEAN MODE)` with `+fever +cough` |
| a phrase | the same with `"high fever"` | `IN BOOLEAN MODE` with `"high fever"` |
| one word and not another | the same with `fever -cough` | `IN BOOLEAN MODE` with `+fever -cough` |
| the start of a word | `... @@ TO_TSQUERY('simple', ?)` with `fev:*` | `IN BOOLEAN MODE` with `fev*` |
| best match first | `ORDER BY TS_RANK(TO_TSVECTOR('simple', body), WEBSEARCH_TO_TSQUERY('simple', ?)) DESC` | `ORDER BY MATCH(body) AGAINST (?) DESC` |
| the index | `CREATE INDEX ... USING gin (TO_TSVECTOR('simple', body))` | `index=notes_body_idx:fulltext` in the [tag](#tags); required |

**Text a person typed is not a query.** `(fever` or `fever +` is a syntax error in
`TO_TSQUERY` and in `BOOLEAN MODE`, and a lone `*` is one in every `AGAINST`. Take the
words out of it and give each its own condition, which finds rows with all of them:

```go
words := strings.FieldsFunc(typed, func(r rune) bool {
	return !unicode.In(r, unicode.L, unicode.M, unicode.N)
})
var where orm.Filter
for _, w := range words {
	where.Add("MATCH(body) AGAINST (?)", w)
}
```

- **On MySQL and MariaDB the search is as strict as the column's collation**, and the one
  `Draft` gives a table tells `Fever` from `fever`: a search for `fever` misses it
  without an error. Give the column its own,
  `orm:"type=text COLLATE utf8mb4_unicode_ci,index=notes_body_idx:fulltext"`.
- **Thai has no spaces between words**, so none of these finds `ไก่ทอด` in
  `ร้านไก่ทอด`. Use `ngram` on MySQL, or `body LIKE ?` with `orm.EscapeLike` anywhere;
  on Postgres `CREATE INDEX ... USING gin (body gin_trgm_ops)` of the `pg_trgm`
  extension serves that `LIKE`.
- MySQL and MariaDB leave out common words such as `for`, and words shorter than
  three letters, so a condition on one finds nothing. `'simple'` on Postgres
  keeps every word.
- On MySQL and MariaDB a transaction does not find the rows it has just written.

### Rows that belong to a list

A page of visits with the orders and the patient of each is three queries, not
one for every row:

```go
visits, err := orm.Select[Visit](ctx, db, "SELECT * FROM visits WHERE day = ?", day)

orders, err := orm.Related(ctx, db, visits,
	func(v Visit) int64 { return v.ID },      // key in the list
	func(o Order) int64 { return o.VisitID }, // the same key in the rows read now
	"SELECT * FROM orders WHERE visit_id IN (?) ORDER BY id")

patients, err := orm.RelatedOne(ctx, db, visits,
	func(v Visit) int64 { return v.PatientID },
	func(p Patient) int64 { return p.ID },
	"SELECT * FROM patients WHERE id IN (?)")

for _, v := range visits {
	show(v, orders[v.ID], patients[v.PatientID])
}
```

The query is yours, so it can join, filter and sort; values for other
placeholders come after it, and the keys take the last `?`. An empty list runs
no query. `RelatedOne` refuses two rows for one key. A row whose key is not in
the list is an error too: it means the key functions do not match, or MySQL
found `ABC` for `abc`.

## Tags

```go
type Drug struct {
	ID    uuid.UUID `orm:"pk"`
	Code  string    `orm:"size=20,unique"`
	Name  string    `orm:"drug_name"` // the column's name comes first
	Price float64   `orm:"type=numeric(10,2),default=0"`
	Notes string    `orm:"-"` // not a column
}
```

A field needs no tag when its column is the name in snake_case.

| Option | Meaning |
|---|---|
| `pk` | part of the primary key |
| `unique`, `unique=name` | a unique index; the same name on several fields is one index |
| `index`, `index=name` | an index that is not unique, named as `unique` is; for `Check`, `Draft` and `AutoMigrate` |
| `index=name:2:desc:gin` | after the name, in any order: the column's position in the index, `asc` or `desc`, and index types; `unique=` takes the position and direction |
| `omitzero` | on insert, leave a zero value to the column's `DEFAULT` |
| `readonly` | read, never written |
| `version` | an integer that stops [lost updates](#two-people-editing-one-row) |
| `json` | the field is kept as [JSON](#json) |
| `type=...`, `size=...`, `notnull`, `default=...` | for `Draft` and `AutoMigrate` |
| `comment=...` | the column's comment, for `Draft` and `AutoMigrate`; `comment='a, b'` when it holds a comma, with a `'` in it written `''`. Written with a new column only: a comment changed later is left to a migration of yours |
| `oneof=a b c` | the only values the column takes, kept by a [`CHECK`](#columns-with-fixed-values) |
| `enum=a b c` | the same as a native [`ENUM`](#columns-with-fixed-values) of the database |
| `check=condition` | a `CHECK` of your own on the table, as in `check=days >= 0`; the condition is SQL and names the column |
| `references=table.column`, `ondelete=...` | a [foreign key](#foreign-keys) |

- An option that does not exist is an error, so `primary` for `pk` cannot pass
  unseen. Commas inside `( )` and `' '` belong to the value.
- `default=0` is only the column's `DEFAULT`: a zero in the struct is still
  written as zero, where GORM would put the default over a `false`.
- A column called `pk`, `unique` or like another option is named in the `db`
  tag: `db:"default"`.
- A `db` tag (sqlx) takes the same form, and is added to the `orm` one.
  GORM's `column`, `type`, `size`, `not null`, `default`, `primaryKey`,
  `comment`, `unique`, `uniqueIndex`, `index`, `serializer:json`, `->` and `-` are read too, so GORM models work
  unchanged. Where they disagree `orm` wins, then `db`.
- An index without a name is `<table>_<columns>_idx`. The columns of an index
  named on several fields come in field order. A column given a position,
  `index=name:1`, goes there, and the others fill the places left in field
  order; two columns at one position, or a position past the last column, is
  an error. GORM's `priority` orders the columns too.

  ```go
  type Visit struct {
  	Hospcode  string    `orm:"index=visits_list_idx:2"`
  	VisitDate time.Time `orm:"index=visits_list_idx:1:desc"`
  	Clinic    string    `orm:"index=visits_list_idx"`     // third
  }
  // CREATE INDEX visits_list_idx ON visits (visit_date DESC, hospcode, clinic)
  ```

- `desc` sorts a column the other way, for a query that orders one column up
  and another down. Only a btree index has an order, so `desc` with another
  type is an error.
- An index type is the method of the index. The databases do not have the
  same ones, so an index can list several and each database takes the first
  it has:

  | Type | Postgres | MySQL, MariaDB |
  |---|---|---|
  | `btree` | yes (the default) | yes (the default) |
  | `hash` | yes | no: InnoDB makes it a btree without a word (MEMORY and NDB tables have it; write it by hand) |
  | `gin`, `gist`, `spgist`, `brin` | yes | no |
  | `bloom`, `hnsw`, `ivfflat`, `rum` | with the extension | no |
  | `fulltext`, `spatial` | no: `gin` on `to_tsvector(...)`, `gist` | yes |
  | `ngram` | no | MySQL: a fulltext index `WITH PARSER ngram`; MariaDB has none |

  ```go
  Tags string `orm:"type=jsonb,index=notes_tags_idx:gin"`         // USING gin
  Body string `orm:"type=text,index=notes_body_idx:fulltext"`      // CREATE FULLTEXT INDEX
  Area string `orm:"index=places_area_idx:gist:spatial"`           // gist on Postgres, SPATIAL on MySQL
  Code string `orm:"index=items_code_idx:hash:btree"`              // hash on Postgres, btree on MySQL
  ```

  MySQL splits these in two: `FULLTEXT` and `SPATIAL` are kinds of index,
  written before `INDEX`, and `BTREE` and `HASH` methods, written in `USING`.
  A fulltext or spatial index takes no `USING`, so one list says both.

  A plain fulltext index splits text at spaces, and Thai has none between
  words, so `ร้านไก่ทอด` is one word to it. `ngram` cuts text into pieces of
  two characters instead, so a search for `ไก่ทอด` finds it. MariaDB has no
  ngram parser: `index=shops_body_idx:ngram:fulltext` gives MySQL ngram and
  MariaDB a plain fulltext index.

  A type the database has none of is never dropped quietly: `Draft` leaves a
  TODO and `Check` looks for the index by name. A type outside the table is
  an error, so a typo cannot pass; GORM's `type:` takes any name, and GORM's
  `class:FULLTEXT` / `class:SPATIAL` are read as `fulltext` / `spatial`.
  The columns of an index share its type, so one field naming it is enough.
- On MySQL and MariaDB a key is measured in bytes, 4 a character in utf8mb4,
  and InnoDB takes at most 3072, so four `VARCHAR(255)` columns are too many
  for one index; a `TEXT`, `BLOB` or `JSON` column takes a prefix length to be
  indexed at all. `Draft` leaves a TODO for both instead of a statement the
  server refuses (fulltext and spatial indexes are not measured).
- GORM's `index:name,unique` is a unique key and `sort:desc` is `desc`. An
  index with GORM's `where`, `expression`, `length` or another `class` is not
  written for you: `Check` looks for it by name (GORM's `idx_<table>_<column>`
  when it has none), and `Draft` leaves a TODO to write it by hand.
- An index that a unique key or the primary key already gives, the same
  columns in the same order and direction, is not made twice.

### Columns with fixed values

```go
type Visit struct {
	ID     int64
	Status string `orm:"size=20,oneof=waiting called done"`
	Level  int    `orm:"oneof=1 2 3"`
	Kind   string `orm:"enum=opd ipd"`
}
```

`oneof` takes the same list as `validate:"oneof=..."`: values separated by
spaces, one with a space or a comma in quotes (`oneof='in progress' done`), a
`'` in it written `''`. `Draft` and `AutoMigrate` write it as a constraint named
`<table>_<column>_check`; `enum` uses the database's own type:

| | Postgres | MySQL, MariaDB |
|---|---|---|
| `oneof`, on a string or an integer | `VARCHAR(20)` + `CHECK (status IN (...))` | the same |
| `enum`, on a string | `CREATE TYPE visits_kind_enum AS ENUM (...)`; `type=name` names it, and columns that give the same name share it | `ENUM(...)` |

- Prefer `oneof`. Its column is plain text, sorts as text, and its list is
  changed by replacing one constraint. An `enum` sorts in the order its values
  were declared, and Postgres can add a value to one but not remove it.
- The database refuses any other value. NULL passes, so a `*string` may be nil.
  The zero value of a field is refused too unless it is in the list.
- `Check` reports a column whose list is not the struct's, in any order of the
  values, and `Draft` leaves a TODO for it: a list that changed is a migration
  of yours. Only an `enum` on Postgres that lacks values is given them
  (`ALTER TYPE ... ADD VALUE`). A missing `CHECK` is added, which fails if a row breaks it.
- On MySQL and MariaDB values are compared by the column's collation, so one
  that ignores case also takes `WAITING`. MariaDB and MySQL keep the `CHECK`
  since 10.2 and 8.0.16.
- `check=` takes any condition. Databases print one in words of their own, so
  `Check` looks for it by name, `<table>_<column>_check`, and not by what it
  says. GORM's `check:name,condition` and its `chk_<table>_<column>` are read.
- A NOT NULL column with a list, added to an existing table, needs a `default=`
  or the zero value in its list.

### Foreign keys

```go
type Order struct {
	ID        int64
	Ward      *int64 `orm:"references=wards.id,ondelete=setnull"`
	CreatedBy string `orm:"size=20,references=users.id"`

	// one key of two columns: the same name before a colon
	Hospcode string `orm:"size=5,references=orders_visit_fk:visits.hospcode"`
	VisitSeq int64  `orm:"references=orders_visit_fk:visits.seq,ondelete=cascade"`
}
```

- `ondelete` is `cascade`, `setnull` or `restrict`; `setnull` empties every column
  of the key, so all of them must take NULL; without it a row that is
  still pointed at cannot be deleted. `ErrForeignKey` is the error of both sides.
- `Draft` and `AutoMigrate` add the keys after every table and index, so the
  order of the models does not matter and a table may point at itself. Adding one
  to a table with rows fails if a row points at nothing. Without a name it is
  `<table>_<column>_fkey`.
- `Check` finds a key by its columns, under any name, and reports one that is
  missing or has another `ON DELETE`. Keys the struct does not declare are left
  alone.
- Postgres does not index the column that points, and deleting from the table it
  points at then reads this whole table: give it an `index`. MySQL and MariaDB make
  that index themselves.

## Writing rows

```go
type Visit struct {
	Hospcode  string `orm:"pk"`
	Seq       int64  `orm:"pk"`
	Status    string `orm:"omitzero"` // zero -> the column's DEFAULT
	Note      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Visit) TableName() string { return "m_visit" }

err := orm.Insert(ctx, db, &v)                       // one row
err = orm.InsertAll(ctx, db, visits)                 // many, in one transaction
n, err := orm.Update(ctx, db, &v, "status", "note")  // only these columns, by primary key
n, err = orm.Update(ctx, db, &v, orm.All)            // every column but the key and CreatedAt
n, err = orm.UpdateWhere[Visit](ctx, db, map[string]any{"status": "closed"}, "hospcode = ? AND seq < ?", "10001", 100)
n, err = orm.Delete(ctx, db, &v)
n, err = orm.DeleteWhere[Visit](ctx, db, "hospcode = ?", "10001")
```

- The table comes from a `TableName() string` method, which is required:
  nothing is guessed. The primary key is the fields tagged `orm:"pk"`, or else
  the field `ID`; composite keys work.
- **Zero values are written.** `0`, `false` and `""` go to the database as
  they are, where GORM would skip them and leave the column's default. To
  get the default for a zero value, tag the field `orm:"omitzero"`.
  `orm:"readonly"` is never written.
- A single integer key that is zero is numbered by the database, and `Insert`
  sets it in the struct (`RETURNING` on Postgres and SQLite, `LastInsertId` on MySQL).
  `InsertAll` does not read the new keys back. An empty [UUID](#uuid) key is
  made by `Insert` and `InsertAll` before they write.
- A zero `CreatedAt` / `UpdatedAt` (`time.Time`) is set to `time.Now()` on
  insert, and `UpdatedAt` on every update, as in GORM. Which column type to
  give them: [Dates and times](#dates-and-times).
- `Update` writes only the columns you list (or `orm.All`), so a field the
  caller did not mean to change cannot be written by accident. An empty key
  part is an error, never `WHERE id = 0`.
- `UpdateWhere` and `DeleteWhere` refuse an empty condition (`ErrNoCondition`);
  to mean every row, write it: `"1 = 1"`. The keys of `UpdateWhere`'s map
  are checked against the struct's columns before any SQL is built, and cannot
  be the primary key. Do not copy the names of a request into it: the client
  would choose which columns to change.
- A value of `UpdateWhere` that the database computes is `orm.Expr`, GORM's
  `gorm.Expr`: `map[string]any{"stock": orm.Expr("stock - ?", n), "seen_at":
  orm.Expr("NOW()")}`. Its SQL is a constant like every query, and its
  values are parameters. It is written in parentheses, and a comment or a
  semicolon in it is an error: `-- note` would hide the `WHERE` after it and
  change every row. Used anywhere else it is an error.
- `InsertAll` splits rows so that no statement has more than 65,535 values,
  and runs the statements in one transaction (a savepoint inside one), so a
  failure leaves no rows behind.
- Table and column names are quoted (`"order"`, `` `order` ``).

### Through another table

The rows to change and the new values can come from another table. In this form
the statement is the same on every database:

```go
var where orm.Filter
where.Add("o.hosp = ?", hosp)

_, err := db.Exec(ctx, `
	UPDATE orders o SET price = (SELECT p.price FROM prices p WHERE p.code = o.code)
	WHERE o.code IN (SELECT code FROM prices) AND ?`, where)

_, err = db.Exec(ctx, "DELETE FROM orders WHERE hosp = ? AND code NOT IN (SELECT code FROM prices)", hosp)
```

- Two prices for one order are an error here. The joined forms take one of them
  without a word: `UPDATE orders o SET price = p.price FROM prices p WHERE ...`
  on Postgres, `UPDATE orders o JOIN prices p ON ... SET o.price = p.price` on
  MySQL and MariaDB.
- Without the second line every order that has no price gets NULL.
- `NOT IN` finds nothing when the list holds a NULL: add `WHERE code IS NOT NULL`
  to a subquery whose column can be NULL.
- An empty `Filter` is `ErrNoCondition` in these too.

## orm.Model and who changed a row

```go
type Patient struct {
	orm.Model // ID, CreatedAt, UpdatedAt, CreatedBy, UpdatedBy
	Name string
}

ctx = orm.WithUser(ctx, user.ID) // once, where the request is authenticated
err := orm.Insert(ctx, db, &p)                   // created_by and updated_by
n, err := orm.Update(ctx, db, &p, "name")        // updated_by
```

- With `WithUser`, `Insert`, `InsertAll`, `Upsert`, `Update` and `UpdateWhere`
  write the user over whatever the struct holds, so `"created_by": "admin"` in
  a request body changes nothing. An empty user is an error.
- Without it the fields are ordinary ones, written as they are. Give
  background jobs a user too (`"nightly-import"`), or the row keeps the name
  of whoever changed it before.
- It works in any struct with fields `CreatedBy` and `UpdatedBy` that hold
  text, an integer or a UUID. In `orm.Model` they are `*string`; a database
  with `uuid` columns takes them as well.
- `orm.Model` has no `DeletedAt`: `Delete` deletes. For another key, write the
  fields out instead of embedding it.

## Two people editing one row

Two people open the same record, both save, and the first one's work is gone
without a trace. A version stops that:

```go
type Visit struct {
	ID      int64
	Note    string
	Version int64 `orm:"version"`
}

v, err := orm.Find[Visit](ctx, db, 7)
v.Note = "..."
n, err := orm.Update(ctx, db, &v, "note") // ... SET version = version + 1 WHERE id = 7 AND version = 3
if errors.Is(err, orm.ErrStale) {
	// 409: someone saved, or deleted it, after v was read
}
```

- `Update` and `Delete` check the version. `Update` raises it in the row and in
  the struct; when its transaction is then rolled back, read the row again.
- Versions start at 1. A client that forgot to send one leaves 0 in the struct,
  which is `ErrStale` too. Adding the column by hand to a table with rows, give
  it `DEFAULT 1`, as `Draft` does.
- `UpdateWhere` and `Upsert` raise it without checking, so whoever read the row
  before them gets `ErrStale`. None of them can be told to write it.
- Send the version to the client with the record and back with the change. One
  read again just before the update protects nothing.

## JSON

```go
type Visit struct {
	ID     int64
	Vitals orm.JSON[Vitals]          // JSONB on Postgres, JSON on MySQL and MariaDB, TEXT on SQLite
	Extra  *orm.JSON[map[string]any] // NULL-able
}

v := Visit{Vitals: orm.NewJSON(Vitals{Pulse: 72})}
pulse := v.Vitals.V.Pulse
```

In the JSON of an API the field is the value alone. JSON that does not fit the
type is an error that names the field and not what was in it.

A field of any type can be kept as JSON with the tag option `json`, or GORM's
`serializer:json`, so GORM models need no change:

```go
type Visit struct {
	ID     int64
	Tags   []string `orm:"json"`
	Vitals Vitals   `gorm:"serializer:json"`
	Extra  *Vitals  `orm:"json"` // NULL-able
}
```

It is written as JSON text wherever the struct is written (`Insert`, `Update`,
`Upsert`) and in `UpdateWhere`, which takes a value of the field's type, not
JSON text (anything else is an error, so it is not encoded twice). NULL
reads as nil into a pointer, map, slice or interface, and is an error for any
other type. A key or a version cannot be one, and another GORM serializer
(`gob`, `unixtime`) is an error.

### JSON in a query

| | Postgres (`JSONB`) | MySQL, MariaDB |
|---|---|---|
| holds these values | `doc @> ?` with `{"ward":"er"}` | `JSON_CONTAINS(doc, ?)` |
| has a key | `doc ?? 'ward'` | `JSON_CONTAINS_PATH(doc, 'one', '$.ward')` |
| a list in it holds a text | `doc -> 'tags' ?? ?` | `JSON_CONTAINS(doc, JSON_QUOTE(?), '$.tags')` |
| a value, as text | `doc ->> 'ward' = ?` | `JSON_UNQUOTE(JSON_EXTRACT(doc, '$.ward')) = ?` |
| a number | `(doc ->> 'age')::int > ?` | `CAST(JSON_UNQUOTE(JSON_EXTRACT(doc, '$.age')) AS SIGNED) > ?` |
| set one value | `JSONB_SET(doc, '{ward}', TO_JSONB(?::text))` | `JSON_SET(doc, '$.ward', ?)` |
| remove a key | `doc - 'ward'` | `JSON_REMOVE(doc, '$.ward')` |

- The `?` of Postgres is written `??`, or it would be a placeholder.
- **`JSONB_SET` with a NULL value makes the whole document NULL**, and a column that
  takes NULL loses it: `COALESCE(TO_JSONB(?::text), 'null')`.
- Compare a number as a number: as text `'9'` is more than `'18'`.

## UUID

```go
type Order struct {
	ID       uuid.UUID `orm:"pk"`
	Customer uuid.UUID
	Coupon   *uuid.UUID // NULL-able
}

o := Order{Customer: id}
err := orm.Insert(ctx, db, &o)   // o.ID is set, without a round trip
id, err := uuid.Parse("0198c5a2-7b1e-7c3d-9f10-2a4b6c8d0e1f")
```

- This is Go's own package, `import "uuid"`, so other libraries take the same
  values. It works on every driver, also one that does not know it yet.
- Keys made by `Insert` are `uuid.NewV7()`: they start with the time, so new rows
  go to the end of the index. They also show when they were made, so they are
  not for secrets.
- `Draft` makes it `UUID` on Postgres, `CHAR(36)` on MySQL and MariaDB and `TEXT` on SQLite.
- A UUID never set is an error to write or search with, not `00000000-...`.
- A `string` field tagged `orm:"pk,type=uuid"` (or `gorm:"type:uuid"`) gets a
  key from `Insert` too. So does a `UUID` type of another package that reads
  and writes itself (`sql.Scanner`, `driver.Valuer`), as `google/uuid` does.

## Dates and times

Use the type that says what the column means:

| The column holds | Go type | Postgres | MySQL / MariaDB | JSON |
|---|---|---|---|---|
| a moment: created, paid, admitted | `time.Time` | `TIMESTAMPTZ` | `DATETIME(6)` | `"2026-12-16T08:30:00+07:00"` |
| a day: birth date, due date | `orm.Date` | `DATE` | `DATE` | `"2026-12-16"` |
| a time on the clock: opening hour, slot | `orm.TimeOfDay` | `TIME(6)` | `TIME(6)` | `"08:30"` |

```go
type Appointment struct {
	orm.Model            // ID, CreatedAt, UpdatedAt, CreatedBy, UpdatedBy
	Born  orm.Date
	Day   orm.Date
	Start orm.TimeOfDay
	End   *orm.TimeOfDay // NULL-able
}

a := Appointment{Born: orm.NewDate(1990, time.February, 28), Day: orm.DateOf(time.Now().In(bangkok)), Start: orm.NewTimeOfDay(8, 30, 0)}
at := a.Day.At(a.Start, bangkok) // the moment, as a time.Time
```

**Do not keep a birth date in a `time.Time`.** The MySQL driver moves it to
the zone of `loc` first, so half past midnight on the 16th in Bangkok is
written to a `DATE` as the 15th, without an error. A `Date` has no zone to
move. A day that does not exist (30 February, or one never set) is an error,
not another day.

### Other column types for a moment

A type in a tag is used as written by `Draft` and `AutoMigrate`:

```go
LocalAt  time.Time `orm:"type=timestamp(6)"`
SignedAt time.Time `orm:"type=timestamptz(0)"` // Postgres, whole seconds
```

What each gives back for 08:30:15.123456 in Bangkok (+07:00):

| Column | Read back as |
|---|---|
| Postgres `timestamptz` | the same moment |
| Postgres `timestamp` | **08:30:15.123456 UTC, 7 hours off**: it keeps the wall clock only |
| MySQL `DATETIME(6)` | the same moment, if every program uses the same `loc` |
| MySQL `DATETIME` | the same, rounded to the second |
| MySQL `TIMESTAMP(6)` | the same moment, if `loc` is the session's `time_zone` |

- MySQL and MariaDB need `parseTime=true` in the DSN, or a `time.Time` cannot
  be read. Set `loc=UTC` too, in every program that uses the database: a
  `DATETIME` has no zone, so one written with `loc=UTC` and read with
  `loc=Asia%2FBangkok` is 7 hours off.
- Show a time with `t.In(loc)` and compare with `t.Equal(u)`, not `==`: the
  moment comes back, the zone it was written in does not.
- Databases keep microseconds and Go nanoseconds. Use
  `t.Truncate(time.Microsecond)` before comparing with a value read back.
- Postgres `timetz` and `interval` are read into a `string`.

### Dates in a query

The rows of one day in Bangkok, in a way that can use an index on `created_at`
and gives the same rows whatever the zone of the server:

```go
bangkok := time.FixedZone("+07", 7*60*60)
day := orm.DateOf(time.Now().In(bangkok))
visits, err := orm.Select[Visit](ctx, db,
	"SELECT * FROM visits WHERE created_at >= ? AND created_at < ?",
	day.At(orm.TimeOfDay{}, bangkok), day.AddDays(1).At(orm.TimeOfDay{}, bangkok))
```

- **`CURRENT_DATE` is the day of the session's zone.** On a server in UTC it is
  still yesterday in Bangkok until 07:00. Pass the day from Go, as above.
- `BETWEEN '2026-12-01' AND '2026-12-31'` on a moment ends at midnight as the 31st
  begins, and leaves that day out. Use `>=` the first day and `<` the day after
  the last.

For `at`, a `TIMESTAMPTZ` on Postgres and a `DATETIME` written with `loc=UTC` on
MySQL and MariaDB (SQLite is [further down](#sql-on-sqlite)):

| | Postgres | MySQL, MariaDB |
|---|---|---|
| in Bangkok | `at AT TIME ZONE 'Asia/Bangkok'` | `CONVERT_TZ(at, '+00:00', '+07:00')` |
| as text | `TO_CHAR(..., 'YYYY-MM-DD HH24:MI')` | `DATE_FORMAT(..., '%Y-%m-%d %H:%i')` |
| its day | `(...)::date` | `DATE(...)` |
| first day of the month | `DATE_TRUNC('month', ...)` | `DATE_FORMAT(..., '%Y-%m-01')` |
| last day of the month | `DATE_TRUNC('month', d) + INTERVAL '1 month - 1 day'` | `LAST_DAY(d)` |
| a day from `22/12/2026` | `TO_DATE(?, 'DD/MM/YYYY')` | `STR_TO_DATE(?, '%d/%m/%Y')` |
| minutes later | `at + MAKE_INTERVAL(mins => ?::int)` | `at + INTERVAL ? MINUTE` |
| minutes between | `EXTRACT(EPOCH FROM b - a) / 60` | `TIMESTAMPDIFF(MINUTE, a, b)` |
| weekday, Monday 1 | `EXTRACT(ISODOW FROM d)` | `WEEKDAY(d) + 1` |
| weekday, Sunday 1 | `EXTRACT(DOW FROM d) + 1` | `DAYOFWEEK(d)` |
| day of the month, of the year | `EXTRACT(DAY FROM d)`, `EXTRACT(DOY FROM d)` | `DAYOFMONTH(d)`, `DAYOFYEAR(d)` |
| year, month, hour | `EXTRACT(YEAR FROM d)` | the same, or `YEAR(d)` |
| ISO week | `EXTRACT(WEEK FROM d)` | `WEEKOFYEAR(d)` |
| ISO week with its year, to group by | `TO_CHAR(d, 'IYYYIW')` | `YEARWEEK(d, 3)` |

- Group by the day in Bangkok, not by `DATE(at)`, which puts a visit before 07:00
  on the day before.
- `CONVERT_TZ` with a zone the server does not know is NULL, not an error, and a
  server without time zone tables knows no names: write `'+07:00'`.
- `CURRENT_TIMESTAMP` and `CURRENT_DATE` exist on every database, `NOW()` on all but SQLite. **On MySQL
  and MariaDB `NOW()` is the clock of the session's zone**: on a server set to Bangkok
  and read with `loc=UTC` it is 7 hours off, without an error. Put the zone in the
  DSN next to `loc=UTC`, `&time_zone=%27%2B00%3A00%27`, or pass `time.Now()`.
- 1 January 2027 is in week 53 of 2026: group weeks by the ISO week with its year.
- A month after 31 January is the last day of February; on [SQLite](#sql-on-sqlite) it is 3 March.
- A year of the Buddhist era is `EXTRACT(YEAR FROM d) + 543`.

## Upsert

```go
type OPDVisit struct {
	ID       int64
	Hospcode string `orm:"unique=opd_hospcode_vn_idx"`
	VN       string `orm:"unique=opd_hospcode_vn_idx"`
	Note     string
}

func (OPDVisit) TableName() string { return "opd" }

err := orm.Upsert(ctx, db, &v, orm.OnConflict("hospcode", "vn").DoUpdate("note"))
err = orm.UpsertAll(ctx, db, visits, orm.OnConflict("hospcode", "vn").DoNothing())
err = orm.UpsertAll(ctx, db, rows, orm.OnConflict().DoUpdateAll()) // primary key
```

The conflict key and what to do are both required, and the key is checked
before any SQL is sent. In GORM a conflict column that is not unique only
shows up when the statement runs: Postgres fails with 42P10, and MySQL
silently inserts a duplicate row.

- `OnConflict(columns...)` must be **exactly** the primary key or a unique
  key declared in the struct, in any order; otherwise the error lists the
  keys that exist. No columns means the primary key, which is an error when
  the database numbers it (every row would be inserted).
- Declare unique keys with `orm:"unique"`, `orm:"unique=name"` for a
  multi-column one, GORM's `unique` / `uniqueIndex[:name]`, or an
  `Indexes() []orm.Index` method for what tags cannot say:

  ```go
  func (Login) Indexes() []orm.Index {
  	return []orm.Index{
  		orm.UniqueIndex("logins_email_idx", orm.Lower("email")),               // LOWER(email)
  		orm.UniqueIndex("tickets_code_idx", orm.Col("code")).Where("active"), // partial (Postgres)
  		orm.UniqueIndex("shifts_day_idx", orm.Col("ward"), orm.Col("day").Desc()),
  	}
  }
  ```

  and target those with `OnConflictIndex("logins_email_idx")`. Search with
  the same expression (`WHERE lower(email) = lower(?)`) so the index is used.
  A GORM `uniqueIndex` with `where:` or `expression:` must be redeclared in
  `Indexes()` to be a target.
- `DoUpdate(columns...)` writes only those columns; `DoUpdateAll()` all but
  the key, the conflict columns, `CreatedAt`, `CreatedBy` and read-only ones;
  `UpdatedAt` is written in both. `DoNothing()` keeps the existing row.
- Two rows of one `UpsertAll` with the same conflict key are an error on
  every database (Postgres would fail, MySQL would keep the last).
- MySQL and MariaDB cannot name the conflict key: any unique key starts the
  update. So a struct that has another unique key the rows could hit (the
  primary key counts unless the database numbers it for these rows) is an
  error there, and partial indexes, which they do not have, too. MySQL
  8.0.19 or later is needed (`AS new` row alias); MariaDB uses `VALUES()`.
- Rows are split and run in one transaction like `InsertAll`; new keys are
  not read back.
- The text of `Where(...)` goes into the SQL as written and is read with the
  placeholder rules, so a literal `?` (a JSONB operator) is written `??`.
- A unique key declared in the struct but missing in the table is found by
  [`orm.Check`](#checking-structs-against-the-database), not by `Upsert`.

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
  so the `idx_...` names GORM gave count; an index with GORM's `where` or
  `expression` is looked up by name;
- a foreign key declared in the struct that is missing or has another
  `ON DELETE`;
- a column tagged `oneof` or `enum` that the database does not hold to the same
  values;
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
  (`pg_advisory_lock`, `GET_LOCK` on MySQL and MariaDB, `BEGIN IMMEDIATE` on SQLite), so each
  migration runs once. `db` must be a database, not a transaction.
- SQL runs as written: `?` is not a placeholder here, so jsonb operators work.
- The files of one run share a connection, so a `SET` in one lasts for the next
  ones. It is closed afterwards and never reaches your app's queries.

**Postgres** and [**SQLite**](#sqlite) run each file in one transaction together with its record: a
failure leaves nothing of it behind. Statements that cannot run in a
transaction, such as `CREATE INDEX CONCURRENTLY`, go in a file that starts
with `-- orm:no-transaction`. `BEGIN` or `COMMIT` in an ordinary file is an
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
else come out as `-- TODO` comments for you to settle by hand. It returns ""
when there is nothing to write.

| Go field | Postgres | MySQL / MariaDB |
|---|---|---|
| `string` | `TEXT` | `VARCHAR(255)` |
| `string` with `orm:"size=100"` | `VARCHAR(100)` | `VARCHAR(100)` |
| `int64`, `int` | `BIGINT` | `BIGINT` |
| `int32`, `int16` | `INTEGER`, `SMALLINT` | `INT`, `SMALLINT` |
| `uint32`, `uint64` | `NUMERIC(10,0)`, `NUMERIC(20,0)` | `INT UNSIGNED`, `BIGINT UNSIGNED` |
| `float64`, `float32` | `DOUBLE PRECISION`, `REAL` | `DOUBLE`, `FLOAT` |
| `bool` | `BOOLEAN` | `BOOLEAN` |
| `time.Time` ([more](#dates-and-times)) | `TIMESTAMPTZ` | `DATETIME(6)` |
| `orm.Date`, `orm.TimeOfDay` | `DATE`, `TIME(6)` | `DATE`, `TIME(6)` |
| `uuid.UUID` | `UUID` | `CHAR(36)` |
| `orm.JSON[T]` | `JSONB` | `JSON` |
| `[]byte` | `BYTEA` | `LONGBLOB` |
| integer primary key | `GENERATED BY DEFAULT AS IDENTITY` | `AUTO_INCREMENT` |

`*T` and the `sql.Null` types are NULL-able, every other field NOT NULL. The types of SQLite are in [its section](#sqlite). The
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
[Thai order](#thai-order). A table that exists keeps its collation: `Check`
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

## Connections

The pool is `database/sql`'s, so its settings are too. Set them on the `*sql.DB` before or
after `orm.New`:

```go
sqlDB, err := sql.Open("pgx", dsn)
sqlDB.SetMaxOpenConns(25)                  // without it there is no limit
sqlDB.SetMaxIdleConns(10)                  // kept open for the next query; 2 without it
sqlDB.SetConnMaxIdleTime(5 * time.Minute)  // closed after this long unused
sqlDB.SetConnMaxLifetime(30 * time.Minute) // closed at this age
db := orm.New(sqlDB, orm.Postgres)
```

- The numbers are a start to measure from. What the server sees is `SetMaxOpenConns` times the
  copies of the program, times the databases each one opens.
- On MySQL and MariaDB keep `SetConnMaxLifetime` under the server's `wait_timeout`.
- A `Tx` holds one connection until it ends. A query on `db` inside it needs another one, and
  with the pool used up both wait for ever: use `tx`.
- For a limit on one query pass a `context.WithTimeout`.

## Transactions

`db.Tx(ctx, fn)` commits when `fn` returns nil and rolls back when it returns
an error or panics (the panic continues after the rollback). `Tx` inside a
transaction uses a savepoint, so an inner failure undoes only its own part.
`TxOptions` takes `*sql.TxOptions` for isolation level or read-only.

Three mistakes that databases let pass are errors before anything is sent:

- `SELECT ... FOR UPDATE` (or `FOR SHARE`) outside a transaction: its locks end
  with it, so they protect nothing. Often it is `db` where `tx` was meant.
- `CREATE TABLE`, `TRUNCATE` and the other statements that commit the transaction
  they are in on MySQL and MariaDB, inside `Tx`: what came before them could not be
  rolled back any more. On Postgres they are part of the transaction.
- `BEGIN`, `COMMIT` and `ROLLBACK` given to `Exec`.

## A DB that only reads

A reporting service, or a handle on a replica, takes `orm.ReadOnly()`:

```go
reports := orm.New(sqlDB, orm.Postgres, orm.ReadOnly())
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
}
```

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
db := orm.New(sqlDB, orm.MySQL, orm.CacheStatements(100))
```

Every statement with values takes two round trips there, one to prepare it and one
to run it. With `CacheStatements` the statements that come again stay prepared, and
take one. Values are still sent apart from the SQL, unlike with the driver's
`interpolateParams=true`, which writes them into it. On Postgres pgx keeps statements
itself, so `New` panics there.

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

## SQLite

```go
import _ "modernc.org/sqlite" // no cgo

sqlDB, err := sql.Open("sqlite", "file:app.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
db := orm.New(sqlDB, orm.SQLite)
```

Everything works as on the other databases but [`CacheStatements`](#fewer-round-trips-on-mysql-and-mariadb),
which has no round trip to save, and what this list says.

- **Turn on `foreign_keys` in the DSN.** SQLite does not check foreign keys without it.
  `Check` reports it when a table has any.
- **Make tables `STRICT`** (SQLite 3.37), as `Draft` and `AutoMigrate` do. Without it a
  text goes into an `INTEGER` column as it is, and `Check` reports the table.
- A time is written as text in UTC with six decimals, `2026-12-23 03:00:00.000000`,
  so that it sorts and compares in the order of time, and next to a
  `CURRENT_TIMESTAMP`. Use a `TEXT` column, and write every time through goichi-orm:
  a driver on its own may write another form, which sorts wrong. A text without a
  zone is read as UTC. A year outside 0 to 9999 is an error.
- NaN is an error, since SQLite would store NULL.
- `LIKE ?` needs `ESCAPE '\'`, because SQLite has no escape character until one is
  named and [`EscapeLike`](#search-and-sort-from-a-request) would find nothing. A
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
  statements itself, as [`ReadOnly`](#a-db-that-only-reads) does.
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

- `Contains`, `StartsWith` and `LIKE` do not tell `a` from `A`, but only for these 26
  letters: `é` does not find `É`. `Eq` and `=` do tell them apart.
- **Do not compare a time with `DATETIME(...)`.** That text has no decimals, so
  `at <= DATETIME(?)` misses the row of that very second. Pass a `time.Time`.
- A date that is none moves on without an error: `DATE('2026-02-31')` and a month after
  31 January are 3 March. A text it cannot read, such as `22/12/2026`, is NULL.
- NULL sorts first, as on MySQL. There is no `FOR UPDATE`, `DISTINCT ON`, `ILIKE` or
  `ROLLUP`, and `REGEXP` only if the driver brings it.
- Full-text search is an FTS5 table, made by hand in a migration:
  `CREATE VIRTUAL TABLE notes_fts USING fts5(body)`, then `WHERE notes_fts MATCH ?
  ORDER BY rank` with `fever cough`, `fever OR cough`, `"high fever"` or `fev*`. What a
  person typed can be a syntax error there too, and it does not find a Thai word inside a
  text without spaces: use `Contains`.

## Cloudflare D1

```go
import _ "github.com/syumai/workers-go/cloudflare/d1"

sqlDB, err := sql.Open("d1", "DB") // the binding's name
db := orm.New(sqlDB, orm.D1)
```

D1 is SQLite, so [the section above](#sqlite) holds, with these differences:

- **No transactions.** `Tx`, `TxRetry`, `AutoMigrate` and `Migrate` are errors. One statement
  is still all or nothing, and `InsertAll` and `UpsertAll` always send one: rows with more
  than 100 values go as one JSON text, up to 2,000,000 bytes. Rows that differ in which
  `omitzero` columns they leave to the `DEFAULT` need two calls.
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
tenth time in one request, once. [`Related`](#rows-that-belong-to-a-list) or
`InsertAll` does it in one.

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
