# Without writing SQL

[goichi-orm](../README.md)

Reading and changing rows needs no whole statement, and neither does a [join](#several-tables):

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
| `Search` | `(name ILIKE '%x%' OR hn ILIKE '%x%')`: the text in one of several columns; see [A search box](search.md#a-search-box) |
| `ContainsIgnoreCase` `StartsWithIgnoreCase` | the same, and `fever` finds `Fever` on every database; see [Search inside a text](search.md#search-inside-a-text) |

- **Write `q = q.Where(...)`.** Every step returns a new query and leaves the old
  one as it was, so one `q` serves the list, its count and the next search without their
  conditions mixing. `q.Where(...)` on a line of its own adds nothing, and
  a `q.Delete(ctx)` after it removes more rows than meant. Neither the compiler nor
  `go vet` reports that, so run `ormvet`, which does, in your CI:

  ```sh
  go get -tool github.com/goichi-dev/goichi-orm/cmd/ormvet   # once
  go tool ormvet ./...
  ```
- `WhereIf` is a `Where` that is left out when its first argument is false, for a search form
  where any field may be empty:

  ```go
  q := db.From[Patient]().
  	Eq("hosp", hosp).
  	WhereIf(name != "", "name = ?", name).
  	WhereIf(ward != "", "ward = ?", ward)
  ```

  Its values are worked out in both cases: `*req.Ward` stops the program when the pointer is nil,
  so give `req.Ward` itself.
- All conditions must be met. Without any, also when every `WhereIf` and `Search` was left out, `All` reads the whole table, while `One`,
  `Update` and `Delete` are `ErrNoCondition`; `Where("1 = 1")` says every row.
- `Get` wants one row and reports a second one. For the first of several say so:
  `q.OrderBy("day DESC").Limit(1).Get[string](ctx, "ward")`.
- Where a missing row is no error, `orm.OrZero` turns `ErrNoRows` into the zero value and passes on every other error:

  ```go
  config, err := orm.OrZero(db.From[Config]().Eq("hosp", hosp).First(ctx))
  ```
- `Limit` or `Offset` before `Count`, `Exists`, `One`, `Page`, `Update` or `Delete` is an
  error, since they work on every row that meets the conditions.
- `First`, `Page` and `Limit` add the primary key to the order, or sort by it when there is
  no `OrderBy`. Rows alike in the order would otherwise change places between two pages, and
  one be shown twice and another never. After a join that is the key of every table, but for one whose row `on` has
  settled: `LeftJoin[Ward]("w", "w.id = p.ward_id")` finds one ward at most, so `w.id` would only cost time. That takes each
  column of its key with `=`, a column of a table before it, and fields of one type. Texts, and values as in `w.hosp = ?`, settle
  it on Postgres only.
- `OrderExpr` sorts by one expression, with `?` for its values, and another call sorts what is alike in it:
  `q.OrderExpr("id = ?", otherID).OrderBy("updated_at DESC, id")` puts that row last, as false comes before
  true. `ASC`, `DESC` and, on Postgres and SQLite, `NULLS FIRST` or `NULLS LAST` may follow it. A comma, a comment
  and an expression without a column are errors. An index on the columns does not help such an order: keep it for
  short lists.
- `OrderBy` takes a constant. For an order the client picks give a list it may pick from:
  `q.SortBy(input, "name", "created_at")` takes `name`, `-created_at` and nothing else; see
  [Search and sort from a request](search.md#search-and-sort-from-a-request).
- `Contains` and `StartsWith` with an empty text are an error: every row has it.
- A nil value in `Eq` and the like, or in `Where("phone = ?", nil)`, is an error, since
  nothing equals NULL: use `IsNull`. `Where("? IS NULL OR name = ?", v, v)` is fine.
- In `Eq`, `In` and the like a value of another kind than the field is an error too, such as
  `"12abc"` for an `int64`, which MySQL reads as 12. The text of `Where` is not looked at for
  this: `Where("token = ?", v)` with a `v` of type `any` from JSON sends the number `0` as it
  is, and MySQL finds every token there that does not start with a digit. Read JSON into a
  struct with real types, or use `Eq`.
- `NotEq` and `NotIn` leave out the rows with NULL in that column, as SQL does.
- `Page` counts from page 1 and runs two queries. For a list that is only scrolled
  [`CursorPage`](search.md#page-by-page) is faster: `q.Sort(p.Order()).Filter(p.After()).Limit(20)`,
  without an `OrderBy` before it.
- In a transaction start from `tx`: `tx.From[Patient]()`, or `q.WithDB(tx)` for a query there
  is already. A `q` started from `db` runs outside the transaction and is not rolled back.

Each of these is also a function that takes the DB, which is how the other pages
writes them: `db.Find[Patient](ctx, 7)` is `orm.Find[Patient](ctx, db, 7)`. The conditions
alone are an [`orm.Filter`](search.md#search-and-sort-from-a-request), which also goes into SQL of
your own, and into a query with `q.Filter(f)`.

## One struct, several tables

Tables with the same columns, such as the orders for the laboratory and for X-ray, need one
struct. `UseTable` picks one by a name in a variable, from a list of constants:

```go
func cancel(ctx context.Context, tx *orm.DB, table string, id int64) error {
	q := tx.From[OrderLine]().UseTable(table, "lab_orders", "xray_orders").Eq("id", id)
	line, err := q.ForUpdate().One(ctx)
	if err != nil {
		return err
	}
	if !line.Active {
		return errCancelled
	}
	_, err = q.Update(ctx, map[string]any{"active": false})
	return err
}
```

- A name that is not in the list, or an empty one, is `ErrTable`, and nothing runs. When the
  client picks, turn its word into the name with a `switch` or a `map`, so that it does not
  need to know the names of tables.
- The struct holds the columns that all of the tables have. `Check` looks at the table of
  `TableName` only.
- `Insert` and `InsertValues` after `UseTable` write a new row to that table:
  `tx.From[OrderLine]().UseTable(table, "lab_orders", "xray_orders").Insert(ctx, &line)`. A condition, an
  order, a limit or a lock before them is an error.
- `db.Insert`, `db.Upsert` and the `Update` and `Delete` of one struct write to `TableName`.

Tables whose columns have other names, such as lookups with `unit_code` and `route_code`, get a
struct each, and one generic function reads them all:

```go
type Unit struct {
	Code string `db:"unit_code" orm:"pk"`
	Name string `db:"unit_name"`
}

func (Unit) TableName() string        { return "units" }
func (u Unit) Pair() (string, string) { return u.Code, u.Name }

func names[T interface{ Pair() (string, string) }](ctx context.Context, db *orm.DB, codes []string) (map[string]string, error) {
	rows, err := orm.FindAll[T](ctx, db, codes)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		code, name := r.Pair()
		out[code] = name
	}
	return out, nil
}

units, err := names[Unit](ctx, db, codes)
```

## Totals and other columns

`Select` reads what you write between `SELECT` and `FROM` into another struct, or into one
value a row. `Get` does so for one row, such as a total:

```go
type Contact struct{ Name, Phone string }
contacts, err := q.Select[Contact](ctx, "name, COALESCE(phone, ?) AS phone", "-")
hosps, err := q.Select[string](ctx, "DISTINCT hosp")

type Sums struct{ Visits, Price int64 }
sums, err := db.From[Visit]().Eq("hosp", hosp).
	Get[Sums](ctx, "COUNT(*) AS visits, COALESCE(SUM(price), 0) AS price")

type HospTotal struct {
	Hosp   string
	Visits int64
}
totals, err := db.From[Visit]().Gte("day", from).
	GroupBy("hosp").Having("COUNT(*) >= ?", 10).
	OrderBy("visits DESC").Limit(20).
	Select[HospTotal](ctx, "COUNT(*) AS visits") // hosp is read as well
```

- The columns are a constant, as a condition is, with values in place of `?`. Every one needs a
  field of that name, or of the name after `AS`.
- `GroupBy` puts its columns in the `SELECT` itself, so write only the totals; one that is
  written too is not read twice. For columns
  that the client picks: `q.Group(by).Sort(by.Sort(sort, "visits"))`, with `by` from
  [`orm.GroupBy`](reports.md#columns-the-client-picks).
- A column next to a total that is not in `GroupBy`, as in `"name, COUNT(*)"`, is an error.
  MariaDB and SQLite would give the name of any one row. So it is in `Having`, in the `OVER`
  of a window, and when it is a column of the table that the struct has no field for. What the databases
  do with one is [below](#a-column-outside-group-by).
- To group by an expression, give it a name with `AS` and group by that name. It is written once, also
  with values in it:
  `GroupBy("month").OrderBy("month").Select[Row](ctx, "EXTRACT(MONTH FROM day) AS month, COUNT(*) AS n")`.
  A name that is a column of the table is the column, on every database.
- In a subquery write such a column with its table, as in
  `(SELECT n FROM beds WHERE beds.hosp = visits.hosp)`. Without it only the database knows whose
  column it is, and MariaDB and SQLite do not say.
- A total that you added to the database yourself is known on Postgres only. Elsewhere its query
  is one for `db.Select`.
- `OrderBy` takes a column, or a name given with `AS`. In groups and with `DISTINCT` it takes only
  what is read. `Limit` adds the rest of the group, or of the columns of `DISTINCT`, to the
  order, so no page repeats a row.
- `SUM`, `MAX` and the like of no rows are NULL, which is an error in an `int64`: write
  `COALESCE`, or read them into a pointer.
- On MariaDB a time out of an expression with a value in it comes as text, which a `time.Time`
  does not take: write `CAST(COALESCE(seen, ?) AS DATETIME(6))`.

A `UNION` or a longer report is written in SQL and read with
[`db.Select`](queries.md#reading-rows), which takes the whole query; there is no builder for those.

### Pages of other columns

`SelectPage` is `Select` with a page number, counted from 1, and a size, and gives the number of all rows too:

```go
type Row struct{ Name, Ward string }

rows, total, err := db.From[Patient]().As("p").
	Join[Ward]("w", "w.id = p.ward_id").
	Search(input, "p.name", "w.name").
	OrderBy("p.name").
	SelectPage[Row](ctx, page, 20, "p.name, w.name AS ward")
```

- After `GroupBy` the total is the number of groups, with `DISTINCT` that of the rows that differ, and after `FirstPer` that of the rows it keeps.
- Rows alike in `OrderBy` are put in the order of the primary key, or of the group, so none is on two pages.
- The total is a second query, which is left out when the page says it: it is the last one and not full. A row written between
  the two can make them differ by one.
- Limit the size a client may ask for.

### A column outside GROUP BY

Whether the database refuses it depends on the database and on `ONLY_FULL_GROUP_BY` in its
`sql_mode`, which is a setting of its own and not part of the strict mode. Asked on Postgres 14 and 18, MySQL
5.7 to 9.7 and MariaDB 10.11 to 11.8:

| | Postgres | MySQL, as installed | MariaDB, as installed; MySQL with the mode off | MariaDB with the mode on |
|---|---|---|---|---|
| another column next to a total | error | error | **the value of any one row** | error |
| other columns next to the whole primary key | yes | yes | yes | error |
| `ORDER BY` a column outside the group | error | error | **sorts by any one row** | **sorts by any one row** |
| `GROUP BY` a name given with `AS` | yes | yes | yes | yes |

Any one row is not the first or the latest: after an index was added, MySQL and MariaDB 10.11 gave another row for
1,714 of 2,000 groups, and sorting in a subquery first gave the wrong one for 1,712. `Select` refuses the bold ones on every
database, whatever its setting. For one row of each group there is `FirstPer`.

## One row of each group

`FirstPer` keeps, of all rows alike in a column, the first by `OrderBy`. The last admission of
each patient:

```go
last, err := db.From[Admission]().Eq("hosp", hosp).
	FirstPer("patient_id").OrderBy("day DESC").
	All(ctx)
```

- `Limit`, `First`, `One`, `Page`, `Select` and `Get` go on from these rows: `Page` counts patients, not
  admissions, and `Get[int64](ctx, "COALESCE(SUM(price), 0)")` adds up the last admissions only.
- The conditions choose the rows that are compared: with `Eq("ward", "ICU")` it is the last admission
  to the ICU, not the patients whose last one was there.
- **`OrderBy` says which row and also sorts the result**, here the latest admission first. Without one it is an error,
  and so is one with only the columns of `FirstPer`, in which the rows are alike.
- Of two rows alike in `OrderBy` it takes the one by the primary key, so the answer is the same every time.
- A row with NULL in a column of `OrderBy` comes after those with a value, on every database, when the row is chosen. Postgres by itself
  puts NULL first with `DESC`, and the last admission would be the one without a day. On Postgres and SQLite `OrderExpr("day DESC NULLS FIRST")` asks for that.
- NULL in a column of `FirstPer` is a value like the others: the rows without a ward are one group.
- It goes with joins, after them. Each column that `Select` reads then needs a name of its own, so write the columns for `*` and `AS`
  after an expression:

```go
rows, err := db.From[Patient]().As("p").
	LeftJoin[Admission]("a", "a.patient_id = p.id").
	FirstPer("p.id").OrderBy("a.day DESC").
	Select[Row](ctx, "p.hn, p.name, COALESCE(a.ward, '-') AS ward")
```

- `GroupBy`, `ForUpdate`, a `CursorPage`, `Update`, `Delete` and `Insert` do not go with it and are errors.
- The database reads all rows that meet the conditions, so give it some, and an index on the column of `FirstPer` when they
  name one patient. 200,000 admissions of 20,000 patients took MySQL and MariaDB 0.5 to 1 second, and one patient with an index 1 ms.

## Several tables

```go
type Row struct {
	HN   string
	Name string
	Ward string
}

rows, err := db.From[Patient]().As("p").
	Join[Admission]("a", "a.patient_id = p.id AND a.hosp = ?", hosp).
	WhereIf(ward != "", "a.ward = ?", ward).
	OrderBy("p.name").
	Limit(20).
	Select[Row](ctx, "p.hn, p.name, a.ward")
```

`As` names the table of `From`, and the first argument of a join the table that it adds. Neither
is needed: without `As`, and with `""` in a join, a table goes by its own name, that of its struct.
Only a table that is there twice needs another one.

```go
rows, err := db.From[Patient]().
	Join[Admission]("", "admissions.patient_id = patients.id").
	Select[Row](ctx, "patients.hn, patients.name, admissions.ward")
```

| | Rows |
|---|---|
| `Join[J](name, on, values...)` | every pair that meets `on` |
| `LeftJoin[J](name, on, values...)` | those, and the rows before it without a partner, with NULL for `J` |
| `RightJoin[J](name, on, values...)` | those, and the rows of `J` without a partner, with NULL for the others |
| `CrossJoin[J](name)` | every row with every row of `J`, for a table of all combinations |

- `Select` reads columns of every table. `All`, `Each`, `First`, `One` and `Page` read those of `T`,
  and after a `RightJoin`, where a row of `T` can be missing, they are an error.
- **A patient with two admissions is there twice**, in `All`, `Count` and `Page` too. To ask only
  whether there is one, use no join:
  `Where("EXISTS (SELECT 1 FROM admissions a WHERE a.patient_id = patients.id)")`.
- A column that is misspelt after the name of its table, `p.nmae`, is an error before anything is
  sent, in conditions, orders and columns. So is a column that two tables have, without the name
  of its table, in `Eq` and the like, `OrderBy` and `GroupBy`; elsewhere the database says so.
  Every column you name so needs a field in its struct.
- An `on` that does not compare the new table with one before it is an error, as every row would
  meet every other. Where that is meant there is `CrossJoin`.
- A column that a `LeftJoin` or `RightJoin` can leave NULL is read into a pointer, a `sql.Null`, a field tagged [`nullable` or `nullzero`](models.md#columns-that-can-be-null),
  or as `COALESCE(a.ward, '-') AS ward`. Anything else is an error at once, not on the day of the
  first row without a partner.
- After a `LeftJoin` a condition on `J` belongs in `on`. In `Where` it leaves out the rows without
  a partner, as a `Join` does.
- `Limit`, `First` and `Page` add the keys of all the tables to the order, or two pages could show
  the same pair. Where a row has one partner that costs nothing. Where it has many, MariaDB sorts
  every pair before it gives the first: 57 ms for 60,000 of them, against 0.1 ms on Postgres. For a page
  of patients use `EXISTS` and no join, and keep the number of pairs small with `Where`.
- `GroupBy("p.id")` with the whole key of a table allows its other columns next to a total.
- `As` goes first and the joins before `OrderBy`, `GroupBy` and `FirstPer`. `Where` can stand anywhere, and a
  join can be added in an `if`.
- `Update`, `Delete`, `Insert`, `ForUpdate` and a [`CursorPage`](search.md#page-by-page) do not go with a join and are errors. To
  change rows by what is in another table write a condition with `IN` or `EXISTS`.
- SQLite has `RIGHT JOIN` since 3.39. There is no `FULL JOIN`, which MySQL and MariaDB do not have.

## Locking rows

```go
err := db.TxRetry(ctx, 3, func(tx *orm.DB) error {
	s, err := tx.From[Stock]().Eq("code", code).ForUpdate().One(ctx) // others wait here
	if err != nil {
		return err
	}
	if s.Left < n {
		return errSoldOut
	}
	s.Left -= n
	_, err = tx.Update(ctx, &s, "left")
	return err
})
```

| | |
|---|---|
| `ForUpdate()` | no one else can change or lock the rows until the transaction ends |
| `ForShare()` | others can read them with `ForShare` too, but not change them |
| `.NoWait()` | a locked row is `ErrRetry` at once |
| `.SkipLocked()` | locked rows are left out, for workers that share a queue |

- They go before `All`, `Each`, `First`, `One` or `Select`. Outside a transaction they are an
  error, as the lock would end at once, and so they are with a total, a group or `DISTINCT`.
- On Postgres, a row that was changed while `First` or `Limit` waited for it is looked at again,
  and left out when it no longer meets the conditions: fewer rows come back, or
  `orm.ErrNoRows`, although others would do. A queue takes `SkipLocked`, which does not wait.
- With `SkipLocked`, `orm.ErrNoRows` can mean that the row is there and locked.
- SQLite and D1 lock no single rows, and it is an error there.
- `SKIP LOCKED` needs MySQL 8.0 or MariaDB 10.6.
