package clean

import (
	"context"

	orm "github.com/goichi-dev/goichi-orm"
)

type Row struct{ ID int64 }

func (Row) TableName() string { return "rows" }

type Table struct{}

func (t Table) Eq(string, any) Table { return t }

func Use(ctx context.Context, db *orm.DB) error {
	q := db.From[Row]().Eq("id", 1)
	q = q.Lt("id", 9)
	_ = q.Gt("id", 0)
	var f orm.Filter
	f.Eq("id", 1)
	Table{}.Eq("id", 1)
	q.Count(ctx)
	_, err := q.Filter(f).Delete(ctx)
	return err
}
