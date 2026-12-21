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
		want := `UPDATE "stocked" SET "name" = $1, "stock" = (stock - $2), "code" = (UPPER($3)) WHERE id = $4 AND stock >= $5`
		if d == MySQL {
			want = "UPDATE `stocked` SET `name` = ?, `stock` = (stock - ?), `code` = (UPPER(?)) WHERE id = ? AND stock >= ?"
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
	if !strings.Contains(q.query, `"meta" = ($1::jsonb)`) || q.args[0] != `{"a":1}` {
		t.Errorf("an Expr for a json column is written as JSON: %s %v", q.query, q.args)
	}
	for _, bad := range []string{"stock - 1 -- never below 0", "stock /* x */ - 1", "stock - 1; DELETE FROM stocked", "'a", "stock - 1 # x"} {
		q := &captured{}
		if _, err := UpdateWhere[stocked](ctx, New(q, MySQL), map[string]any{"stock": Expr(Unsafe(bad))}, "id = 5"); err == nil || q.query != "" {
			t.Errorf("Expr(%q) sent: %s", bad, q.query)
		}
	}
	q = &captured{}
	_, _ = UpdateWhere[stocked](ctx, New(q, Postgres), map[string]any{"code": Expr("'--' || ? || '#;'", "x")}, "id = 5")
	if q.query != `UPDATE "stocked" SET "code" = ('--' || $1 || '#;') WHERE id = 5` {
		t.Errorf("quotes in Expr: %s", q.query)
	}
	if _, err := Expr("NOW()").Value(); err == nil {
		t.Error("an Expr sent as a value must fail")
	}
}

type uniquePrio struct {
	ID int64
	A  string `gorm:"uniqueIndex:ab,priority:2"`
	B  string `gorm:"uniqueIndex:ab,priority:1"`
	E  string `gorm:"index:,where:e <> ''"`
}

func (uniquePrio) TableName() string { return "unique_prio" }

func TestReviewFixes(t *testing.T) {
	ctx := context.Background()
	for _, v := range []any{`{"a":1}`, 7, []string{"x"}} {
		q := &captured{}
		if _, err := UpdateWhere[jsonFields](ctx, New(q, Postgres), map[string]any{"meta": v}, "id = 1"); err == nil || q.query != "" {
			t.Errorf("JSON column given %T: %v %s", v, err, q.query)
		}
	}
	q := &captured{}
	_, _ = UpdateWhere[jsonFields](ctx, New(q, Postgres), map[string]any{"meta": nil, "tags": []string{"a"}}, "id = 1")
	if q.query == "" {
		t.Error("a JSON column given its own type or nil was refused")
	}
	m, err := modelOf(reflect.TypeFor[uniquePrio]())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, u := range append(append([]uniqueKey(nil), m.uniques...), m.indexes...) {
		var cols []string
		for _, p := range u.parts {
			cols = append(cols, m.cols[p.col].name)
		}
		names = append(names, u.name+"("+strings.Join(cols, ",")+")")
	}
	got := strings.Join(names, " ")
	if !strings.Contains(got, "ab(b,a)") || !strings.Contains(got, "idx_unique_prio_e(e)") {
		t.Errorf("indexes: %s", got)
	}
}
