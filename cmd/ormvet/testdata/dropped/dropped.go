package dropped

import (
	"context"

	orm "github.com/goichi-dev/goichi-orm"
)

type Row struct {
	ID   int64
	Name string
}

func (Row) TableName() string { return "rows" }

type query = orm.Table[Row]

func search(q query) query { return q.Eq("name", "a") }

func Use(ctx context.Context, db *orm.DB, name string) error {
	q := db.From[Row]().Eq("id", 1)
	q.Eq("id", 3)                           // want
	q.WhereIf(name != "", "name = ?", name) // want
	q.Search(name, "name")                  // want
	q.As("r").Join[Row]("o", "o.id > r.id") // want
	if name != "" {
		q.Contains("name", name).OrderBy("name") // want
	}
	(q.Limit(5))                  // want
	search(q)                     // want
	db.From[Row]()                // want
	defer q.Where("id = ?", 1)    // want
	func() { q.IsNull("name") }() // want
	o := orm.Sort(name, "name")
	o.Thai("name") // want
	db.With(nil)   // want
	_, err := q.Sort(o).Delete(ctx)
	return err
}

func Generic[T any](db *orm.DB) {
	q := db.From[T]()
	q.OrderBy("id") // want
	_ = q
}
