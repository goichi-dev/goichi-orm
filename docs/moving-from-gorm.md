# Moving from GORM

[goichi-orm](../README.md)

- [Tags](#tags)
- [Calls](#calls)
- [What works otherwise](#what-works-otherwise)

## Tags

GORM's struct tags are not read. A field with a `gorm` tag and no `orm` tag is an error the
first time its struct is used: a `primaryKey` passed over in silence would leave `Update` with
half a key, and it would change rows it should not. Say the same in an [`orm` tag](models.md#tags);
as long as the program uses GORM too, a field can have both:
`gorm:"column:hn_code;primaryKey" orm:"hn_code,pk"`. A struct also needs a `TableName`.

| GORM | goichi-orm |
|---|---|
| `column:hn_code` | `orm:"hn_code"` |
| `primaryKey` | `orm:"pk"`, on every field of the key |
| `autoIncrement` | nothing: a key of one integer is numbered by the database |
| `type:varchar(20)`, `size:20` | `orm:"type=varchar(20)"`, `orm:"size=20"` |
| `precision:10;scale:2` | `orm:"type=numeric(10,2)"` |
| `not null` | nothing: only a pointer, a `sql.Null` or a field tagged `nullable` or `nullzero` can be NULL |
| no tag, on a column that can be NULL | [`orm:"nullable"`](models.md#columns-that-can-be-null), once on a field `_` for the whole struct or on the field, which does what GORM does without a word: NULL is read as `""` or 0, and `""` or 0 is written as it is. With `orm:"nullzero"` [the zero value is written as NULL](models.md#null-as-the-zero-value) |
| `default:0` | `orm:"default=0"`. GORM leaves every zero value to the default; here only a `time.Time` never set, and what is tagged `omitzero` |
| `unique`, `uniqueIndex`, `uniqueIndex:name` | `orm:"unique"`, `orm:"unique=name"` |
| `index`, `index:name,priority:2,sort:desc,type:gin` | `orm:"index"`, `orm:"index=name:2:desc:gin"` |
| `index:name,type:gin,expression:name gin_trgm_ops` | `orm:"index=name:trgm"`; see [Search inside a text](search.md#search-inside-a-text) |
| `index` or `uniqueIndex` with `where:...` or `expression:...`, also `expression:name varchar_pattern_ops` | [`Indexes()`](models.md#indexes-that-a-tag-cannot-say) |
| `check:days >= 0` | `orm:"check=days >= 0"` |
| `comment:...` | `orm:"comment=..."` |
| `serializer:json` | `orm:"json"` |
| `->`, `<-:false` | `orm:"readonly"` |
| `-` | `orm:"-"` |
| `<-:create` | nothing says it: name the columns in `Update` |
| `autoCreateTime`, `autoUpdateTime` | nothing on `CreatedAt` and `UpdatedAt`. The name of the field decides, not the column's: `UpdatedAt time.Time` with `orm:"d_update"` |
| `autoUpdateTime:false` | another name for the field: `ChangedAt time.Time` with `orm:"updated_at"` |
| `CreatedAt int64`, filled in as Unix seconds | set it yourself: only a time is filled in |
| `embedded` | embed the struct without a field name; for an `embeddedPrefix`, name each column in it |
| `foreignKey`, `many2many` on a field with rows | `orm:"-"`, and [`orm.Related`](queries.md#rows-that-belong-to-a-list) to read them |
| `constraint:OnDelete:CASCADE` | on the column: `orm:"references=wards.id,ondelete=cascade"` |
| `gorm.Model` | `ID int64`, `CreatedAt time.Time` and `UpdatedAt time.Time`; or [`orm.Model`](writing.md#ormmodel-and-who-changed-a-row), which also has who |

Then run [`Check`](migrations.md#checking-structs-against-the-database), which compares the
struct with the table.

## Calls

| GORM | goichi-orm |
|---|---|
| `db.WithContext(ctx).First(&p, 7)` | `p, err := db.Find[Patient](ctx, 7)` |
| `db.Where("hosp = ?", h).Find(&list)` | `list, err := db.From[Patient]().Where("hosp = ?", h).All(ctx)` |
| `.Where(...).First(&p)` | `p, err := db.From[Patient]().Where(...).First(ctx)` |
| `.Order("id DESC").Limit(20).Offset(40)` | `.OrderBy("id DESC").Limit(20).Offset(40)`, or `.Page(ctx, 3, 20)` |
| `.Count(&total)`, then `.Select("p.name, w.name AS ward").Limit(20).Offset(40).Scan(&rows)` | `rows, total, err := q.SelectPage[Row](ctx, 3, 20, "p.name, w.name AS ward")` |
| `.Order(clause.OrderBy{Expression: clause.Expr{SQL: "id = ?, name", Vars: []any{x}, WithoutParentheses: true}})` | `.OrderExpr("id = ?", x).OrderBy("name")` |
| `.Order("COALESCE(updated_at, created_at) DESC, id")` | `.OrderExpr("COALESCE(updated_at, created_at) DESC").OrderBy("id")` |
| `.Where("name ILIKE ? OR code ILIKE ?", "%"+text+"%", "%"+text+"%")` | `.Search(text, "name", "code")`, which is left out for an empty text |
| `.Where("name ILIKE ?", "%"+text+"%")` | `.ContainsIgnoreCase("name", text)`, where a `%` in the text matches itself |
| `db.Model(&Patient{}).Where(...).Count(&n)` | `n, err := db.From[Patient]().Where(...).Count(ctx)` |
| `if name != "" { q = q.Where("name = ?", name) }` | `q.WhereIf(name != "", "name = ?", name)` |
| `db.Table("patients p").Joins("JOIN admissions a ON a.patient_id = p.id AND a.hosp = ?", h).Select("p.hn, a.ward").Scan(&rows)` | `rows, err := db.From[Patient]().As("p").Join[Admission]("a", "a.patient_id = p.id AND a.hosp = ?", h).Select[Row](ctx, "p.hn, a.ward")`; `LeftJoin`, `RightJoin` and `CrossJoin` likewise, see [Several tables](from.md#several-tables) |
| `db.Create(&p)` | `db.Insert(ctx, &p)` |
| `db.Model(&Patient{}).Create(map[string]any{"name": n, "seen_at": gorm.Expr("NOW()")})` | `db.InsertValues[Patient](ctx, map[string]any{"name": n, "seen_at": orm.Expr("NOW()")})` |
| `db.Table(name).Create(&line)` | `db.From[Line]().UseTable(name, "lab_orders", "xray_orders").Insert(ctx, &line)`, or `.InsertValues(ctx, map[string]any{...})` |
| `db.Clauses(clause.Insert{Modifier: "IGNORE"}).Create(&p)` | `db.Upsert(ctx, &p, orm.OnConflict("code").DoNothing())`. `IGNORE` also hides a value that does not fit and a missing foreign key; here those are errors |
| `db.CreateInBatches(rows, 100)` | `db.InsertAll(ctx, rows)` |
| `db.Save(&p)` | `db.Update(ctx, &p, orm.All)`; it does not insert a row that is missing |
| `db.Model(&p).Select("name").Updates(p)` | `db.Update(ctx, &p, "name")` |
| `db.Model(&Patient{}).Where(...).Updates(map[string]any{...})` | `db.From[Patient]().Where(...).Update(ctx, map[string]any{...})` |
| `gorm.Expr("stock - ?", n)` | `orm.Expr("stock - ?", n)` |
| `db.Delete(&Patient{}, 7)` | `db.Delete(ctx, &Patient{ID: 7})` |
| `db.Where(...).Delete(&Patient{})` | `db.From[Patient]().Where(...).Delete(ctx)` |
| `db.Clauses(clause.OnConflict{...}).Create(&p)` | `db.Upsert(ctx, &p, orm.OnConflict("code").DoUpdate("name"))` |
| `db.Where(Device{Code: c}).Assign(d).FirstOrCreate(&d)` | `db.Upsert(ctx, &d, orm.OnConflict("code").DoUpdate("active"))`, or `.DoNothing()` for `Attrs`; `d` then has the key of the row, and its other fields need a `Find` |
| `db.Model(&Visit{}).Select("hosp, COUNT(*) AS n").Group("hosp").Having("COUNT(*) > ?", 9).Scan(&rows)` | `rows, err := db.From[Visit]().GroupBy("hosp").Having("COUNT(*) > ?", 9).Select[Row](ctx, "COUNT(*) AS n")` |
| `db.Raw("SELECT ... ROW_NUMBER() OVER (PARTITION BY hn ORDER BY day DESC) ...").Scan(&visits)` | `visits, err := db.From[Visit]().FirstPer("hn").OrderBy("day DESC").All(ctx)` |
| `db.Model(&Visit{}).Distinct().Pluck("hn", &hns)` | `hns, err := db.From[Visit]().Select[string](ctx, "DISTINCT hn")` |
| `tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&s)` | `s, err := tx.From[Stock]().Eq("code", c).ForUpdate().One(ctx)` |
| `db.Table(name).Where(...).Count(&n)` | `n, err := db.From[Line]().UseTable(name, "lab_orders", "xray_orders").Where(...).Count(ctx)`; see [One struct, several tables](from.md#one-struct-several-tables) |
| `db.Raw(sql, args...).Scan(&rows)` | `rows, err := db.Select[Row](ctx, sql, args...)` |
| `db.Exec(sql, args...)` | `db.Exec(ctx, sql, args...)` |
| `db.Preload("Orders")` | [`orm.Related`](queries.md#rows-that-belong-to-a-list) |
| `db.Transaction(func(tx *gorm.DB) error {...})` | `db.Tx(ctx, func(tx *orm.DB) error {...})` |
| `gorm.ErrRecordNotFound` | `orm.ErrNoRows` |
| `.Limit(1).Find(&p)`, for a row that may be missing | `p, err := orm.OrZero(q.First(ctx))` |
| `TimeZone=Asia/Bangkok` in the DSN, for `timestamp` columns | the option [`orm.ReadTimestampsIn(bangkok)`](models.md#other-column-types-for-a-moment) |
| `gorm.ErrDuplicatedKey`, `gorm.ErrForeignKeyViolated`, `gorm.ErrCheckConstraintViolated` | [`orm.ErrDuplicate`, `orm.ErrForeignKey`, `orm.ErrValue`](running.md#errors-you-can-act-on), without an option |
| `gorm.Open(postgres.Open(dsn), &gorm.Config{})` | `orm.Open(ctx, "pgx", dsn, orm.Postgres)`, and `db.Close()` at the end |
| `sqlDB, _ := db.DB()`, then `sqlDB.SetMaxOpenConns(25)` | the option `orm.Pool(orm.PoolConfig{MaxOpen: 25})` of `Open`; see [Connections](running.md#connections) |

## Values and pointers

A query is a value, not a pointer that every call changes, and so is a row that was read:

| What | GORM | goichi-orm |
|---|---|---|
| a query | `*gorm.DB`: `q.Where(...)` may change `q` | a value: `q = q.Where(...)` |
| the rows read | `var p Patient`, then `First(&p)` | returned: `p, err := ...First(ctx)` |
| a row to write | `Create(&p)` | `Insert(ctx, &p)`, a pointer, as the key is filled in |
| the DB | `*gorm.DB` | `*orm.DB` |

```go
q := db.From[Patient]().Eq("hosp", hosp)
if ward != "" {
	q.Where("ward = ?", ward)     // wrong: the result is thrown away, and ormvet reports it
	q = q.Where("ward = ?", ward) // right
}
```

`q` can be used again after a read, and two goroutines may go on from it.

## What works otherwise

- The result is what the call returns, with its error next to it: there is no `.Error` to
  forget.
- `Insert` writes a `0`, a `false` and an empty text; GORM leaves them to the column's default.
  `Update` writes them too, in the columns you name, where `Updates` with a struct skips them.
- A list without rows is empty, `[]` in JSON. GORM's `Scan` leaves the slice nil, `null` in JSON, where its `Find` gives `[]`.
- Every struct needs a primary key. GORM reads and writes a table without one; give it one first, and look for
  rows that are there twice.
- `Pool` refuses a `MaxIdle` above `MaxOpen`, which `database/sql` lowers without a word.
- `InsertAll` does not read back the keys the database numbers: the `ID` of each row stays 0,
  where GORM fills it in. If the program goes on with them, as for the rows of a child table,
  `Insert` the rows one by one in a `Tx`, or use a [UUID key](models.md#uuid).
- `Delete` removes the row; there is no soft delete. A struct with a `gorm.DeletedAt` is an
  error in `From`, `db.Find` and `db.Delete`: make the field a `*time.Time`, read with
  `IsNull("deleted_at")` and set it with `Update`. Look first whether the program ever sets it;
  where it only calls `Unscoped().Delete`, the field can go. A deleted row still holds its
  unique keys, so a unique index needs `WHERE deleted_at IS NULL`, which MySQL and MariaDB do
  not have.
- A query with a condition or an order built by joining strings does not compile.
- `q.Where(...)` does not change `q`: write `q = q.Where(...)`, and let `go tool ormvet ./...`
  find where it was forgotten.
- There are no hooks and no associations that are saved along. A `BeforeCreate` that makes a
  UUID key can go: `Insert` and `InsertAll` [give an empty one a value](models.md#uuid). For who
  wrote a row there is [`WithUser`](writing.md#ormmodel-and-who-changed-a-row).
