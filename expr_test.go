package orm

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

type stocked struct {
	ID    int64
	Name  string
	Stock int
	Code  string
}

func (stocked) TableName() string { return "stocked" }

func TestExprInUpdateWhere(t *testing.T) {
	ctx := context.Background()
	for _, d := range []Dialect{Postgres, MySQL} {
		q := &captured{}
		db := New(q, d)
		_, _ = UpdateWhere[stocked](ctx, db, map[string]any{
			"name":  "tea",
			"stock": Expr("stock - ?", 2),
			"code":  Expr("UPPER(?)", "ab"),
		}, "id = ? AND stock >= ?", 7, 2)
		want := `UPDATE "stocked" SET "name" = $1, "stock" = stock - $2, "code" = UPPER($3) WHERE id = $4 AND stock >= $5`
		if d == MySQL {
			want = "UPDATE `stocked` SET `name` = ?, `stock` = stock - ?, `code` = UPPER(?) WHERE id = ? AND stock >= ?"
		}
		if q.query != want || !reflect.DeepEqual(q.args, []any{"tea", 2, "ab", 7, 2}) {
			t.Errorf("%s:\n%s %v\nwant\n%s", d, q.query, q.args, want)
		}
	}
	db := New(&captured{}, Postgres)
	if _, err := UpdateWhere[stocked](ctx, db, map[string]any{"stock": Expr(" ")}, "id = ?", 1); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Errorf("empty Expr: %v", err)
	}
	if _, err := UpdateWhere[stocked](ctx, db, map[string]any{"stock": Expr("stock - $1", 1)}, "id = ?", 1); err == nil {
		t.Error("a $1 placeholder in Expr next to ? must be refused")
	}
	q := &captured{}
	_, _ = UpdateWhere[jsonFields](ctx, New(q, Postgres), map[string]any{"meta": Expr("?::jsonb", `{"a":1}`)}, "id = ?", 1)
	if !strings.Contains(q.query, `"meta" = $1::jsonb`) || q.args[0] != `{"a":1}` {
		t.Errorf("an Expr for a json column is written as JSON: %s %v", q.query, q.args)
	}
	if _, err := Expr("NOW()").Value(); err == nil {
		t.Error("an Expr sent as a value must fail")
	}
}
