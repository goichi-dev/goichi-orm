# Moving from GORM

[goichi-orm](../README.md)

GORM's struct tags are [read as they are](models.md#tags), so a model only needs its `TableName`.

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
| `db.Delete(&Patient{}, 7)` | `db.Delete(ctx, &Patient{ID: 7})` |
| `db.Where(...).Delete(&Patient{})` | `db.From[Patient]().Where(...).Delete(ctx)` |
| `db.Clauses(clause.OnConflict{...}).Create(&p)` | `db.Upsert(ctx, &p, orm.OnConflict("code").DoUpdate("name"))` |
| `db.Where(Device{Code: c}).Assign(d).FirstOrCreate(&d)` | `db.Upsert(ctx, &d, orm.OnConflict("code").DoUpdate("active"))`, or `.DoNothing()` for `Attrs`; read the row after it for its key |
| `db.Model(&Visit{}).Select("hosp, COUNT(*) AS n").Group("hosp").Having("COUNT(*) > ?", 9).Scan(&rows)` | `rows, err := db.From[Visit]().GroupBy("hosp").Having("COUNT(*) > ?", 9).Into[Row](ctx, "COUNT(*) AS n")` |
| `db.Model(&Visit{}).Distinct().Pluck("hn", &hns)` | `hns, err := db.From[Visit]().Into[string](ctx, "DISTINCT hn")` |
| `tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&s)` | `s, err := tx.From[Stock]().Eq("code", c).ForUpdate().One(ctx)` |
| `db.Raw(sql, args...).Scan(&rows)` | `rows, err := db.Select[Row](ctx, sql, args...)` |
| `db.Exec(sql, args...)` | `db.Exec(ctx, sql, args...)` |
| `db.Preload("Orders")` | [`orm.Related`](queries.md#rows-that-belong-to-a-list) |
| `db.Transaction(func(tx *gorm.DB) error {...})` | `db.Tx(ctx, func(tx *orm.DB) error {...})` |
| `gorm.ErrRecordNotFound` | `sql.ErrNoRows` |
| `gorm.ErrDuplicatedKey`, `gorm.ErrForeignKeyViolated`, `gorm.ErrCheckConstraintViolated` | [`orm.ErrDuplicate`, `orm.ErrForeignKey`, `orm.ErrValue`](running.md#errors-you-can-act-on), without an option |
| `sqlDB, _ := db.DB()`, then `sqlDB.SetMaxOpenConns(25)` | the same on the `*sql.DB` given to `orm.New`; see [Connections](running.md#connections) |

What works otherwise than in GORM:

- The result is what the call returns, with its error next to it: there is no `.Error` to
  forget.
- `Insert` writes a `0`, a `false` and an empty text; GORM leaves them to the column's default.
  `Update` writes them too, in the columns you name, where `Updates` with a struct skips them.
- `InsertAll` does not read back the keys the database numbers: the `ID` of each row stays 0,
  where GORM fills it in. If the program goes on with them, as for the rows of a child table,
  `Insert` the rows one by one in a `Tx`, or use a [UUID key](models.md#uuid).
- `Delete` removes the row; there is no soft delete. A struct with a `gorm.DeletedAt` is an
  error in `From`, `db.Find` and `db.Delete`: make the field a `*time.Time`, read with
  `Null("deleted_at")` and set it with `Update`. Look first whether the program ever sets it;
  where it only calls `Unscoped().Delete`, the field can go. A deleted row still holds its
  unique keys, so a unique index needs `WHERE deleted_at IS NULL`, which MySQL and MariaDB do
  not have.
- A query with a condition or an order built by joining strings does not compile.
- `q.Where(...)` does not change `q`: write `q = q.Where(...)`, and let `go tool ormvet ./...`
  find where it was forgotten.
- There are no hooks and no associations that are saved along. A `BeforeCreate` that makes a
  UUID key can go: `Insert` and `InsertAll` [give an empty one a value](models.md#uuid). For who
  wrote a row there is [`WithUser`](writing.md#ormmodel-and-who-changed-a-row).
