# Models

[goichi-orm](../README.md)

- [Tags](#tags)
  - [NULL as the zero value](#null-as-the-zero-value)
  - [Columns with fixed values](#columns-with-fixed-values)
  - [Foreign keys](#foreign-keys)
- [JSON](#json)
  - [JSON in a query](#json-in-a-query)
- [UUID](#uuid)
- [Dates and times](#dates-and-times)
  - [Other column types for a moment](#other-column-types-for-a-moment)
  - [Dates in a query](#dates-in-a-query)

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
| `nullable` | the column [can be NULL](#columns-that-can-be-null), which is read as `""`, 0 or `false`; on a field `_` it speaks for every column |
| `nullzero` | the same, and `""`, 0 or `false` [is written as NULL](#null-as-the-zero-value) |
| `readonly` | read, never written |
| `version` | an integer that stops [lost updates](writing.md#two-people-editing-one-row) |
| `json` | the field is kept as [JSON](#json) |
| `type=...`, `size=...`, `notnull`, `default=...` | for `Draft` and `AutoMigrate` |
| `comment=...` | the column's comment, for `Draft` and `AutoMigrate`; `comment='a, b'` when it holds a comma, with a `'` in it written `''`. See [comments](#comments-of-columns) |
| `oneof=a b c` | the only values the column takes, kept by a [`CHECK`](#columns-with-fixed-values) |
| `enum=a b c` | the same as a native [`ENUM`](#columns-with-fixed-values) of the database |
| `check=condition` | a `CHECK` of your own on the table, as in `check=days >= 0`; the condition is SQL and names the column |
| `references=table.column`, `ondelete=...` | a [foreign key](#foreign-keys) |

- Options may be written in any case: `Nullable`, `PK` and `Unique` are `nullable`, `pk` and `unique`.
- An option that does not exist is an error, so `primary` for `pk` cannot pass
  unseen. Commas inside `( )` and `' '` belong to the value.
- `default=0` is only the column's `DEFAULT`: a zero in the struct is still
  written as zero, where GORM would put the default over a `false`. Only a
  `time.Time` that was never set takes the default by itself.
- A column called `pk`, `unique` or like another option is named in the `db`
  tag: `db:"default"`.
- A `db` tag (sqlx) takes the same form, and is added to the `orm` one. Where
  they disagree `orm` wins.
- A `gorm` tag is not read, and a field that has one without an `orm` tag beside it is an
  error: a `primaryKey` passed over in silence would leave the key short.
  [Moving from GORM](moving-from-gorm.md#tags) has the `orm` option for each of GORM's.
- Every exported field is a column, also one that holds the rows of another table
  (`Orders []Order`): tag that one `orm:"-"`. The fields of a struct embedded
  without a name are columns of the table that embeds it.
- An index without a name is `<table>_<columns>_idx`. The columns of an index
  named on several fields come in field order. A column given a position,
  `index=name:1`, goes there, and the others fill the places left in field
  order; two columns at one position, or a position past the last column, is
  an error.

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
  | `trgm` | `gin` with `gin_trgm_ops`, where `pg_trgm` is enabled; [left out elsewhere](search.md#search-inside-a-text) | left out |
  | `fulltext`, `spatial` | no: `gin` on `to_tsvector(...)`, `gist` | yes |
  | `ngram` | no | MySQL: a fulltext index `WITH PARSER ngram`; MariaDB has none |

  SQLite has `btree` alone. For an index that lists no type the database has, `Draft`
  writes a `TODO`.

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

  A type the database has none of is never dropped quietly, but for `trgm`:
  `Draft` leaves a TODO and `Check` looks for the index by name. A type outside
  the table is an error, so a typo cannot pass. The columns of an index share
  its type, so one field naming it is enough.
- On MySQL and MariaDB a key is measured in bytes, 4 a character in utf8mb4,
  and InnoDB takes at most 3072, so four `VARCHAR(255)` columns are too many
  for one index; a `TEXT`, `BLOB` or `JSON` column takes a prefix length to be
  indexed at all. `Draft` leaves a TODO for both instead of a statement the
  server refuses (fulltext and spatial indexes are not measured).
- A tag cannot say an index with a condition, an expression or an operator class. Those go in
  [`Indexes()`](#indexes-that-a-tag-cannot-say).
- An index that a unique key or the primary key already gives, the same
  columns in the same order and direction, is not made twice.

### Indexes that a tag cannot say

An `Indexes() []orm.Index` method lists them, and `Draft`, `AutoMigrate` and `Check` read it:

```go
func (Event) Indexes() []orm.Index {
	return []orm.Index{
		orm.NewIndex("events_applied_idx", orm.Col("applied")).Where("applied IS NULL"),
		orm.NewIndex("events_hns_idx", orm.Col("hns").Ops("jsonb_path_ops")).Using("gin"),
		orm.NewIndex("events_hid_idx", orm.SQL("length(hid)").Desc(), orm.Col("hid").Desc()),
		orm.UniqueIndex("events_ward_idx", orm.Col("hosp"), orm.SQL("COALESCE(ward, '')")),
	}
}
```

- A part is `Col`, `Lower`, `Upper` or `SQL`, an expression. `Desc` turns its order round, and
  `Ops` gives it an operator class.
- `Using` takes the types of the table above; a database uses the first that it has.
- The SQL of `SQL` and `Where` is a constant and takes no value. The operator `?` is written `??`.
  A comment, a semicolon or a parenthesis that does not match leaves a TODO in place of the index.
- What a database does not have is a TODO in the draft, never an index that is a little different:

  | | Postgres | SQLite, D1 | MySQL | MariaDB |
  |---|---|---|---|---|
  | `Where` | yes | yes | no | no |
  | `SQL`, `Lower`, `Upper` | yes | yes | 8.0.13 or later | no: index a generated column |
  | `Ops` | yes | no | no | no |

- **`Check` finds an index with an expression or a condition by its name.** A database gives such
  text back in words of its own, so `Check` compares the rest: the type, the plain columns, the order,
  the operator classes, whether it is unique and whether it has a condition. When you change
  the text itself, change the name too, or the old index stays without a word.
- `Upsert` can target a unique index of columns, `Lower` and `Upper` with
  [`OnConflictIndex`](writing.md#upsert), but not one with `SQL`.

### Comments of columns

`comment=...` says in the database what a column means, for everybody who opens the table with another tool.

- A new column gets its comment with it.
- **`AutoMigrate` and `Draft` also write it for a column that has none yet**, which changes no data.
- An app never fails to start over a comment: on Postgres a user who does not own the table cannot write one, and on MySQL and MariaDB
  the server may refuse it. The app starts as before, and `Draft` still shows what is missing.
- MySQL and MariaDB take a comment only with the whole definition of the column. The statement repeats the definition the server shows,
  word for word, with `ALGORITHM=INSTANT`, which the server refuses when a row would have to change. It waits 2 seconds at most for a
  table in use. A generated column, or one with a `CHECK` of its own or a backslash in its default, is left to you, and `Draft` names it in a `-- NOTE`.
- **A comment that is in the database already stays**, whoever wrote it. `Draft` names the columns where it differs from the tag.
- SQLite and D1 have no comments.

### Comments in an API reference

`orm.ColumnComments` gives the same texts to the API reference of [goichi](https://github.com/goichi-dev/goichi), so what a field means is
written once:

```go
goichi.DocsConfig{
	Enable: true,
	Auto:   true,
	DescribeFields: []func(reflect.Type, reflect.StructField) string{
		orm.ColumnComments(Unit{}, Asset{}),
	},
}
```

- A field with `comment=` in its own tag has that text.
- Another field, such as `unit_code` of a request, has the text of the column with that name in the models you list. When two of them
  describe the column differently, or one does not describe it, the field has none and needs a `doc` tag.
- A list, a map or a struct borrows only from a column of its own type, and a `bool` only from a `bool`.
- A borrowed text can be less exact than one written beside the field: `department_name` of a repair is the department that reported it,
  and the column only says "department". So put this function last in the list, after the comments of the code, or give such a field a `doc` tag.
- **Whoever can open the reference reads these comments.** Do not list a model whose comments are for the team only.

### Columns that can be NULL

A `string` or an `int` cannot hold NULL, so a column is NOT NULL unless its field says something else:

```go
type Ward struct {
	ID    int64
	Name  string                    // never NULL
	Phone string  `orm:"nullable"` // may be NULL, which is read as ""
	Note  *string                   // may be NULL, which is read as nil
}
```

| Field | NULL is read as | `""` is written as |
|---|---|---|
| `string` | an error | `""` |
| `string` with `nullable` | `""` | `""` |
| `string` with [`nullzero`](#null-as-the-zero-value) | `""` | NULL |
| `*string`, `sql.Null[string]` | `nil`, not valid | `""` |

Take `nullable` when your program does not care whether a value is NULL or empty, and a pointer when it does: with `nullable` you
cannot tell the two apart. Numbers, `bool` and `time.Time` work the same way. **Give a `time.Time` that may be unset `nullzero`**: its zero
value is the first of January of the year 1, which Postgres stores as that and MySQL refuses.

**In a table where most columns can be NULL**, as in many a table that is older than its program, say it once for all of them, and tag
the few that never are:

```go
type Asset struct {
	_     struct{} `orm:"nullable"` // every column may be NULL
	ID    string                    // but for the primary key
	Name  string   `orm:"notnull"`  // and this one
	Phone string
	Price float64
}
```

- It speaks for the struct it is written in, with the structs embedded in it. One that embeds an `Asset` tags its own fields.
- A primary key, a `version`, a field with `notnull` or `nullzero`, JSON and a pointer stay what they are.
- `_` takes `nullable` alone; anything else there is an error.

In both forms:

- **A row that is read and written back with `orm.All` loses its NULLs**, which become `""` or 0. Name the columns that changed.
- `Eq`, `NotEq`, `In` and `NotIn` with the zero value are an error: `Eq("active", false)` would leave out the rows with NULL,
  which your program sees as false. Write `Where("active = ? OR active IS NULL", false)`, or `Where("active = ?", false)`
  for the others only.
- It works in the struct that `Select` reads into as well, which spares the pointers after a `LeftJoin`.
- `CursorPage` does not continue after such a column, since the end of a page would not tell `''` from NULL. A `pk`, a `version`, JSON
  and a field that can be NULL by itself (`*T`, `sql.Null[T]`, a slice) do not take the tag.
- `Draft` makes the column NULL-able. `Check` lets a column that is there already be `NOT NULL`.

### NULL as the zero value

`nullzero` reads as `nullable` does, and writes the zero value as NULL. A field takes one of the two. Take it for a table that keeps
NULL for what is not known; other programs and reports that ask for `active = false` or `phone = ''` no longer find such a row:

```go
type Patient struct {
	ID     int64
	Phone  string    `orm:"nullzero"` // NULL is read as "", and "" is written as NULL
	Height float64   `orm:"nullzero"`
	SeenAt time.Time `orm:"nullzero"`
}
```

- It goes both ways, so a row that is read and written back with `Update(ctx, db, &p, orm.All)` keeps its NULLs. A `''`
  or a 0 that is in the table already becomes NULL then.
- What is zero is asked of the value's `IsZero() bool` method where it has one, as `encoding/json` does: `0.00` of a decimal type is
  NULL too.
- `Eq`, `NotEq`, `In` and `NotIn` with the zero value are an error, as nothing equals NULL: use `IsNull` or `IsNotNull`. A condition
  written as text is not checked: `Where("phone = ?", "")` finds no row that has NULL.
- NULLs are not alike in a unique index, so any number of rows may have the zero value there. An `Upsert` on such a column inserts
  the row.
- With `omitzero`, `Insert` leaves the zero value to the column's `DEFAULT`, and `Update` writes NULL.
- `Select`, `CursorPage`, `Draft` and the fields that do not take the tag are as with `nullable`, but `Check` reports a column that
  is `NOT NULL`.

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
  says. The name GORM gives one, `chk_<table>_<column>`, is found too.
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

A field of any type can be kept as JSON with the tag option `json`:

```go
type Visit struct {
	ID     int64
	Tags   []string `orm:"json"`
	Vitals Vitals   `orm:"json"`
	Extra  *Vitals  `orm:"json"` // NULL-able
}
```

It is written as JSON text wherever the struct is written (`Insert`, `Update`,
`Upsert`) and in `UpdateWhere` and `InsertValues`, which take a value of the field's type, not
JSON text (anything else is an error, so it is not encoded twice). NULL
reads as nil into a pointer, map, slice or interface, and is an error for any
other type. A key or a version cannot be one.

**MySQL can change the last digit of a long fraction in JSON**, without an error:
`1.8804968183854522` comes back as `1.880496818385452`. Everyday numbers of up to 15 digits are kept, and
Postgres, MariaDB and SQLite keep them all. Where every digit counts use a column of its own, or
a text in the JSON.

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
- A `string` field tagged `orm:"pk,type=uuid"` gets a key from `Insert` too. So does a `UUID` type of another package that reads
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

a := Appointment{
	Born:  orm.NewDate(1990, time.February, 28),
	Day:   orm.DateOf(time.Now().In(bangkok)),
	Start: orm.NewTimeOfDay(8, 30, 0),
}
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

- A Postgres database that has `timestamp` columns already is read right with an option of `Open` or `New`:

  ```go
  bangkok, err := time.LoadLocation("Asia/Bangkok")
  if err != nil {
  	return err
  }
  db, err := orm.Open(ctx, "pgx", dsn, orm.Postgres,
  	orm.ReadTimestampsIn(bangkok), // 08:30 in a timestamp is 08:30 in Bangkok
  )
  ```

  It works for every read, maps and single values too, and leaves `timestamptz` alone. A time is still
  **written by its own clock**: `CreatedAt` and `UpdatedAt` get the clock of Bangkok, and one from elsewhere, such as a
  `...Z` out of a request, needs `t.In(bangkok)` before it goes to such a column or is compared with one.
  In a zone with summer time, the hour that is skipped in spring does not exist and comes back an hour off, and the one
  that comes twice in autumn is ambiguous. New columns are better a `timestamptz`.
- MySQL and MariaDB need `parseTime=true` in the DSN, or a `time.Time` cannot
  be read. Set `loc=UTC` too, in every program that uses the database: a
  `DATETIME` has no zone, so one written with `loc=UTC` and read with
  `loc=Asia%2FBangkok` is 7 hours off.
- A `TIMESTAMP` can take the current time by itself. MariaDB stores it for a NULL in one that is
  `NOT NULL`, and before 10.10 a plain `TIMESTAMP` is that, and the first one of a table also
  changes with every update of its row. `Draft` writes what keeps the server from it, and
  `Check` reports such a column of an existing table. A `DATETIME(6)`, which `Draft` chooses
  for a `time.Time`, does none of this.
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
MySQL and MariaDB (SQLite is [further down](sqlite.md#sql-on-sqlite)):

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
- A month after 31 January is the last day of February; on [SQLite](sqlite.md#sql-on-sqlite) it is 3 March.
- A year of the Buddhist era is `EXTRACT(YEAR FROM d) + 543`.
