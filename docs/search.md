# Search, sort and pages

[goichi-orm](../README.md)

- [Search and sort from a request](#search-and-sort-from-a-request)
  - [Thai order](#thai-order)
  - [Page by page](#page-by-page)
- [Full-text search](#full-text-search)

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
  Postgres, MySQL and MariaDB; on SQLite it is an error. See [Thai order](#thai-order).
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
- `Thai`, `desc`, several columns and NULL work, on every database but SQLite,
  which has no `Thai`.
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

## Full-text search

On SQLite it is an FTS5 table; see [SQL on SQLite](sqlite.md#sql-on-sqlite).

| Rows with | Postgres | MySQL, MariaDB |
|---|---|---|
| any of the words | `TO_TSVECTOR('simple', body) @@ WEBSEARCH_TO_TSQUERY('simple', ?)` with `fever or cough` | `MATCH(body) AGAINST (?)` with `fever cough` |
| every word | the same with `fever cough` | `MATCH(body) AGAINST (? IN BOOLEAN MODE)` with `+fever +cough` |
| a phrase | the same with `"high fever"` | `IN BOOLEAN MODE` with `"high fever"` |
| one word and not another | the same with `fever -cough` | `IN BOOLEAN MODE` with `+fever -cough` |
| the start of a word | `... @@ TO_TSQUERY('simple', ?)` with `fev:*` | `IN BOOLEAN MODE` with `fev*` |
| best match first | `ORDER BY TS_RANK(TO_TSVECTOR('simple', body), WEBSEARCH_TO_TSQUERY('simple', ?)) DESC` | `ORDER BY MATCH(body) AGAINST (?) DESC` |
| the index | `CREATE INDEX ... USING gin (TO_TSVECTOR('simple', body))` | `index=notes_body_idx:fulltext` in the [tag](models.md#tags); required |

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
