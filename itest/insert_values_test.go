package itest

import (
	"context"
	"errors"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type setRow struct {
	orm.Model
	Name  string         `orm:"size=50,unique"`
	State string         `orm:"size=10,default='new'"`
	Left  int64          `orm:"default=5"`
	Meta  map[string]int `orm:"json"`
	Seen  *time.Time
	Rev   int64 `orm:"version"`
}

func (setRow) TableName() string { return "orm_key_auto" }

type setOther struct{ setRow }

func (setOther) TableName() string { return "orm_key_given" }

func TestInsertValues(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := orm.WithUser(context.Background(), "malee")
		makeTables(t, db, setRow{}, setOther{})
		if err := db.InsertValues[setRow](ctx, map[string]any{
			"name": orm.Expr("LOWER(?)", "TEA ชา?"),
			"left": orm.Expr("? + 2", 40),
			"seen": orm.Expr("CURRENT_TIMESTAMP"),
			"meta": map[string]int{"a": 1},
		}); err != nil {
			t.Fatal(err)
		}
		got, err := db.From[setRow]().Eq("name", "tea ชา?").One(ctx)
		if err != nil || got.ID != 1 || got.Name != "tea ชา?" || got.Left != 42 || got.State != "new" || got.Meta["a"] != 1 || got.Seen == nil || got.Rev != 1 || *got.CreatedBy != "malee" || *got.UpdatedBy != "malee" || time.Since(got.CreatedAt).Abs() > time.Hour {
			t.Errorf("%+v %v", got, err)
		}
		got.Left = 1
		if _, err := db.Update(ctx, &got, "left"); err != nil {
			t.Errorf("Update of the row: %v", err)
		}
		if err := db.InsertValues[setRow](ctx, map[string]any{"name": "tea ชา?", "meta": map[string]int{}}); !errors.Is(err, orm.ErrDuplicate) {
			t.Errorf("a name that is there: %v", err)
		}
		if err := db.InsertValues[setRow](ctx, map[string]any{"meta": map[string]int{}}); err == nil {
			t.Error("a NOT NULL column without a default was left out")
		}

		pick := func(name string) orm.Table[setRow] {
			return db.From[setRow]().UseTable(name, "orm_key_auto", "orm_key_given")
		}
		row := setRow{Name: "x", State: "old", Meta: map[string]int{}}
		if err := pick("orm_key_given").Insert(ctx, &row); err != nil || row.ID != 1 {
			t.Errorf("Insert into the other table: %+v %v", row, err)
		}
		if err := pick("orm_key_given").InsertValues(ctx, map[string]any{"name": "y", "meta": map[string]int{}}); err != nil {
			t.Error(err)
		}
		if a, b := count(t, db, "orm_key_auto"), count(t, db, "orm_key_given"); a != 1 || b != 2 {
			t.Errorf("%d and %d rows, want 1 and 2", a, b)
		}
		if err := pick("orm_key_other").Insert(ctx, &row); !errors.Is(err, orm.ErrTable) {
			t.Error(err)
		}
	})
}
