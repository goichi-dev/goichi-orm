# Writing rows

[goichi-orm](../README.md)

  - [Through another table](#through-another-table)
- [orm.Model and who changed a row](#ormmodel-and-who-changed-a-row)
- [Two people editing one row](#two-people-editing-one-row)
- [Upsert](#upsert)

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
err = orm.InsertValues[Visit](ctx, db, map[string]any{ // these columns, some computed
	"hospcode": "10001", "seq": orm.Expr("nextval('visit_seq')"), "note": ""})
n, err := orm.Update(ctx, db, &v, "status", "note")  // only these columns, by primary key
n, err = orm.Update(ctx, db, &v, orm.All)            // every column but the key and CreatedAt
n, err = orm.UpdateWhere[Visit](ctx, db, map[string]any{"status": "closed"},
	"hospcode = ? AND seq < ?", "10001", 100)
n, err = orm.Delete(ctx, db, &v)
n, err = orm.DeleteWhere[Visit](ctx, db, "hospcode = ?", "10001")
```

- The table comes from a `TableName() string` method, which is required:
  nothing is guessed. The primary key is the fields tagged `orm:"pk"`, or else
  the field `ID`; composite keys work.
- **Zero values are written.** `0`, `false` and `""` go to the database as
  they are, where GORM would skip them and leave the column's default. To
  get the default for a zero value, tag the field `orm:"omitzero"`. Only a
  `time.Time` that was never set takes the default of a column tagged
  `default=now()` by itself: it would be stored as the year 1.
  `orm:"readonly"` is never written.
- A single integer key that is zero is numbered by the database, and `Insert`
  sets it in the struct (`RETURNING` on Postgres and SQLite, `LastInsertId` on MySQL).
  `InsertAll` does not read the new keys back. An empty [UUID](models.md#uuid) key is
  made by `Insert` and `InsertAll` before they write.
- What `Insert` leaves to a `default=` that the tag names is read back into the struct in the same statement, so an answer can show it.
  This is for `omitzero` with `default=`, and an unset `time.Time` with one. MySQL cannot return it, and `InsertAll`,
  `Upsert` and a batch on D1 do not: read the row with `Find` there. A rollback of the `Tx` takes the values out again.
- A `CreatedAt` / `UpdatedAt` without a value (`time.Time`, `*time.Time` or
  `sql.NullTime`) is set to `time.Now()` on insert, and `UpdatedAt` on every
  update, as in GORM. Which column type to give them:
  [Dates and times](models.md#dates-and-times).
- `Update` writes only the columns you list (or `orm.All`), so a field the
  caller did not mean to change cannot be written by accident. An empty key
  part is an error, never `WHERE id = 0`.
- `UpdateWhere` and `DeleteWhere` refuse an empty condition (`ErrNoCondition`);
  to mean every row, write it: `"1 = 1"`. The keys of `UpdateWhere`'s map
  are checked against the struct's columns before any SQL is built, and cannot
  be the primary key. Do not copy the names of a request into it: the client
  would choose which columns to change. The same goes for `InsertValues`, where the
  client could pick the primary key too.
- `InsertValues` writes one row from a map, with the same checks: for a value the
  database computes, or when the other columns are the database's to fill. A UUID key
  and the times, user and version are set as in `Insert`; a key that is neither numbered
  nor a UUID must be in the map, and the key is not read back. A column left out gets
  its default or NULL. One that is `NOT NULL` without a default is an error, except on a
  MySQL or MariaDB whose `sql_mode` is not strict, which stores `''` or 0 in silence:
  `orm.Check` reports that mode.
- A value of `UpdateWhere` or `InsertValues` that the database computes is `orm.Expr`, GORM's
  `gorm.Expr`: `map[string]any{"stock": orm.Expr("stock - ?", n), "seen_at":
  orm.Expr("NOW()")}`. Its SQL is a constant like every query, and its
  values are parameters. It is written in parentheses, and a comment or a
  semicolon in it is an error: `-- note` would hide the `WHERE` after it and
  change every row. Used anywhere else it is an error.
- `InsertAll` splits rows so that no statement has more than 65,535 values (32,766 on
  SQLite; on [D1](sqlite.md#cloudflare-d1) it is always one statement), and runs the statements in one transaction (a savepoint inside one), so a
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

- With `WithUser`, `Insert`, `InsertAll`, `InsertValues`, `Upsert`, `Update` and `UpdateWhere`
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
if err != nil {
	return err
}
v.Note = "..."
n, err := orm.Update(ctx, db, &v, "note") // ... SET version = version + 1 WHERE id = 7 AND version = 3
if errors.Is(err, orm.ErrStale) {
	// 409: someone saved, or deleted it, after v was read
}
```

- `Update` and `Delete` check the version. `Update` raises it in the row and in
  the struct, and puts it back there when the transaction it ran in, begun with `Tx`, is
  rolled back, or its `Batch` fails. The key that `Insert` read back goes back to 0 with it.
- Versions start at 1. A client that forgot to send one leaves 0 in the struct,
  which is `ErrStale` too. Adding the column by hand to a table with rows, give
  it `DEFAULT 1`, as `Draft` does.
- `UpdateWhere` and `Upsert` raise it without checking, so whoever read the row
  before them gets `ErrStale`. None of them can be told to write it.
- Send the version to the client with the record and back with the change. One
  read again just before the update protects nothing.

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
  multi-column one, or an `Indexes() []orm.Index` method for what tags
  cannot say:

  ```go
  func (Login) Indexes() []orm.Index {
  	return []orm.Index{
  		orm.UniqueIndex("logins_email_idx", orm.Lower("email")),               // LOWER(email)
  		orm.UniqueIndex("tickets_code_idx", orm.Col("code")).Where("active"), // partial (Postgres and SQLite)
  		orm.UniqueIndex("shifts_day_idx", orm.Col("ward"), orm.Col("day").Desc()),
  	}
  }
  ```

  and target those with `OnConflictIndex("logins_email_idx")`. Search with
  the same expression (`WHERE lower(email) = lower(?)`) so the index is used.
  Indexes that are not unique go in the same method: see
  [Indexes that a tag cannot say](models.md#indexes-that-a-tag-cannot-say).
- `DoUpdate(columns...)` writes only those columns; `DoUpdateAll()` all but
  the key, the conflict columns, `CreatedAt`, `CreatedBy` and read-only ones;
  `UpdatedAt` is written in both. `DoNothing()` keeps the existing row.
- Two rows of one `UpsertAll` with the same conflict key are an error on
  every database (Postgres would fail, MySQL would keep the last).
- MySQL and MariaDB cannot name the conflict key: any unique key starts the
  update. So a struct that has another unique key the rows could hit (the
  primary key counts unless the database numbers it for these rows) is an
  error there, and partial indexes, which they do not have, too. MySQL
  8.0.19 or later is needed (row alias `AS goichi_new`); MariaDB uses `VALUES()`.
- When the conflict key is not the primary key, `Upsert` reads the primary key of
  the row back into the struct: the new one, or that of the row that was there, also
  over a key you set. An empty UUID key gets a new one first, as in `Insert`.
  **Only the key is read.** After a conflict the other fields are what you gave, not
  the row; read it with `Find` before showing or updating it.
- **An upsert reaches any row with that key, whoever owns it.** With `unique` on `code`
  alone, a client of one hospital that sends the code of another one overwrites that
  row and gets its key. Put the owner in the unique key,
  `OnConflict("hospcode", "code")`, and set it from the login, not from the request.
- `DoNothing` finds the key of the row it keeps with a second query, by the conflict
  key (not on MySQL and MariaDB, which need none). When that finds no row, as with a
  value the column rounds, it is an error, and so is a conflict column left to the
  database's default.
- `UpsertAll` splits rows and runs them in one transaction like `InsertAll`, and reads
  no key back: an empty UUID key is an error (set it with `uuid.NewV7()`), and after a
  conflict the key you set is not the row's. Use it when the key does not matter, and
  in a [`Batch`](sqlite.md) on D1, which cannot read.
- The text of `Where(...)` goes into the SQL as written, takes no placeholder, and the
  operator `?` of JSONB is written `??`.
- A unique key declared in the struct but missing in the table is found by
  [`orm.Check`](migrations.md#checking-structs-against-the-database), not by `Upsert`.
