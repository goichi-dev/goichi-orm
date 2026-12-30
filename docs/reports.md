# Reports

[goichi-orm](../README.md)

- [Totals and duplicates](#totals-and-duplicates)
  - [Columns the client picks](#columns-the-client-picks)
- [Long reports](#long-reports)
- [Functions](#functions)

## Totals and duplicates

For the rows of one table [`GroupBy` and `Select`](from.md#totals-and-other-columns) do without most of the
SQL. For more, write the SQL, and read it into a struct of the columns it returns. A `Filter` goes after `HAVING` as it does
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

The last visit of each patient is `db.From[Visit]().FirstPer("hn").OrderBy("day DESC").All(ctx)`, for which see
[One row of each group](from.md#one-row-of-each-group). Written out, on every database, and the shorter form only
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
on Postgres ([SQLite](sqlite.md#sql-on-sqlite)). As JSON they come back as a list, also when a value holds a comma:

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

### Columns the client picks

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
  'YYYY-MM') AS month FROM visits v) x`, and list `"month"`. After `From` no subquery is needed:
  `q.Group(by).Select[Row](ctx, "TO_CHAR(day, 'YYYY-MM') AS month, COUNT(*) AS visits")`, when `by` has the month in it.

## Long reports

A report tends to grow until the same joins, the same formula and the same conditions
stand in every branch of a `UNION`. Constants can be added to each other with `+` and stay
constants, so write each part once. `@where` can stand in several places and is given once:

```go
const (
	cols = `l.id AS id, l.customer, s.name AS staff, b.no AS bill,
		f.fixed * l.cash / NULLIF(l.cash + l.debt, 0) AS cash_fee`
	from = `
		FROM lines l
		LEFT JOIN staff s ON s.id = l.staff_id
		LEFT JOIN fees f ON f.item_id = l.item_id `
	query = "SELECT 'cash' AS part, " + cols + from + `
		JOIN bills b ON b.no = l.cash_bill WHERE @where
		UNION ALL
		SELECT 'debt' AS part, ` + cols + from + `
		JOIN bills b ON b.no = l.debt_bill WHERE @where
		ORDER BY @sort`
)

where := orm.Where("l.sold_on BETWEEN ? AND ?", first, last)
if kind != "" {
	where.Eq("l.kind", kind)
}
if bill != "" {
	where.Contains("b.no", bill)
}
rows, err := db.Select[Row](ctx, query, map[string]any{
	"where": where, "sort": orm.Sort(sort, "bill", "id")})
```

- `NULLIF(x, 0)` gives NULL where a division by zero is an error on Postgres.
- What comes from a `LEFT JOIN` can be NULL: read it into a pointer, or write `COALESCE`.
- Two columns with one name, such as `i.name, s.name`, are an error: name them with `AS`.
- `UNION` drops rows that are alike in every column. `UNION ALL` keeps them, and is faster.

## Functions

Every function of the database works, in the `SELECT`, in a condition of a
`Filter` and in `GROUP BY`. Most are the same everywhere: `COALESCE`, `NULLIF`,
`CASE`, `CONCAT`, `REPLACE`, `TRIM`, `LOWER`, `LPAD`, `LEFT`, `RIGHT`, `ROUND`,
`EXTRACT`, `RANK`, `LAG`. These differ, and SQLite, which has no `LPAD`, `LEFT`, `RIGHT` or
`EXTRACT`, has [a table of its own](sqlite.md#sql-on-sqlite):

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
