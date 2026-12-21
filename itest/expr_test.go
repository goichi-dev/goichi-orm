package itest

import (
	"context"
	"database/sql"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type exprItem struct {
	ID    int64
	Stock int
	Code  string `gorm:"size:20"`
}

func (exprItem) TableName() string { return "expr_items" }

func TestExpr(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "expr_items")
		if err := orm.AutoMigrate(ctx, db, exprItem{}); err != nil {
			t.Fatal(err)
		}
		it := exprItem{Stock: 10, Code: "ab"}
		if err := orm.Insert(ctx, db, &it); err != nil {
			t.Fatal(err)
		}
		n, err := orm.UpdateWhere[exprItem](ctx, db, map[string]any{
			"stock": orm.Expr("stock - ?", 3),
			"code":  orm.Expr("UPPER(?)", "x'); DROP TABLE expr_items; --"),
		}, "id = ? AND stock >= ?", it.ID, 3)
		if err != nil || n != 1 {
			t.Fatal(n, err)
		}
		got, err := orm.Find[exprItem](ctx, db, it.ID)
		if err != nil || got.Stock != 7 || got.Code != "X'); DROP TABLE EXPR_ITEMS; --" {
			t.Fatalf("%+v %v", got, err)
		}
		if _, err := db.Exec(ctx, "UPDATE expr_items SET stock = ?", orm.Expr("1")); err == nil {
			t.Fatal("orm.Expr as an Exec value must fail")
		}
	})
}
