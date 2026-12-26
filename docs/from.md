# Without writing SQL

[goichi-orm](../README.md)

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
  [Search and sort from a request](search.md#search-and-sort-from-a-request).
- `Contains` and `StartsWith` with an empty text are an error: every row has it.
- A nil value in `Eq` and the like, or in `Where("phone = ?", nil)`, is an error, since
  nothing equals NULL: use `Null`. `Where("? IS NULL OR name = ?", v, v)` is fine.
- A value of another kind than the field is an error too, such as `"12abc"` for an `int64`,
  which MySQL reads as 12.
- `NotEq` and `NotIn` leave out the rows with NULL in that column, as SQL does.
- `Page` counts from page 1 and runs two queries. For a list that is only scrolled
  [`Keyset`](search.md#page-by-page) is faster: `q.Sort(p.Order()).Filter(p.After()).Limit(20)`,
  without an `OrderBy` before it.
- In a transaction start from `tx`: `tx.From[Patient]()`, or `q.On(tx)` for a query there
  is already. A `q` started from `db` runs outside the transaction and is not rolled back.
- To read a few columns only, make a struct with those and the same `TableName`.

Each of these is also a function that takes the DB, which is how the other pages
writes them: `db.Find[Patient](ctx, 7)` is `orm.Find[Patient](ctx, db, 7)`. The conditions
alone are an [`orm.Filter`](search.md#search-and-sort-from-a-request), which also goes into SQL of
your own, and into a query with `q.Filter(f)`.

A `JOIN`, a `GROUP BY` or a report is written in SQL and read into a struct with
[`Select`](queries.md#reading-rows); there is no builder for those.
