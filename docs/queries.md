# Queries in SQL

[goichi-orm](../README.md)

- [Placeholders](#placeholders)
- [SQL injection does not compile](#sql-injection-does-not-compile)
- [Reading rows](#reading-rows)
- [Rows that belong to a list](#rows-that-belong-to-a-list)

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
- `[]byte` is one value and `[]uint8` is the same type to Go, so a list of `uint8` needs a
  type of its own (`type Status uint8`, `[]Status`) or a wider one.
- The reader takes the servers' default settings: with `NO_BACKSLASH_ESCAPES`
  in MySQL's `sql_mode`, or `standard_conforming_strings` off in Postgres, keep
  backslashes out of string literals in the SQL text and pass them as values.
- `@name` is read only when named values are given, and never in `<@`, `@>`
  or `@@`.
- Error messages of this package never contain the values; those of the database
  and of `database/sql` can.

## SQL injection does not compile

Every parameter that takes SQL text (`Select`, `Get`, `Exec`, `Rows`,
`UpdateWhere`, `DeleteWhere`, `Filter.Where`, the columns of `Sort` and
`Where` of an index) accepts only a constant:

```go
orm.Get[User](ctx, db, "SELECT * FROM users WHERE name = ?", name)         // fine
orm.Get[User](ctx, db, "SELECT * FROM users WHERE name = '"+name+"'")      // does not compile
orm.Get[User](ctx, db, fmt.Sprintf("SELECT * FROM users ORDER BY %s", by)) // does not compile
```

- The compiler says `cannot use ... as orm.constSQL value`. Put the query in
  a `const` (not a `var`), pass what varies as a value, and use
  [`Filter` and `Sort`](search.md#search-and-sort-from-a-request) for optional
  conditions and orders.
- `orm.Unsafe(text)` is for text that is really made at run time: a query
  read from a file, a query builder's output, a table name from your own
  configuration. Searching a code base for `orm.Unsafe` finds every place
  where an injection could be.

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

- `Find` and `Get` return `orm.ErrNoRows` when there is none, which is `sql.ErrNoRows` itself.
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

- Columns go to fields by the name in the [tag](models.md#tags), or else the field name
  in snake_case (`UserID` -> `user_id`). `orm:"-"` skips a field. Embedded
  structs are flattened.
- A column with no field is an error, not dropped. So is one returned twice, as
  `SELECT *` of a JOIN does with `id`: list the columns, or use `AS`.
- NULL into a field that cannot hold it and is not tagged [`nullable` or `nullzero`](models.md#columns-that-can-be-null) is an error from `database/sql`, not a zero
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

## Rows that belong to a list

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
