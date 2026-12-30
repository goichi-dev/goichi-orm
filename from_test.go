package orm

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestFromSQL(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	base := db.From[listRow]().Eq("name", "a")
	phone := "081"
	for _, tt := range []struct {
		what string
		run  func() error
		want string
		args []any
	}{
		{"All", func() error { _, err := db.From[listRow]().All(ctx); return err }, listCols, []any{}},
		{"a chain", func() error {
			_, err := base.In("id", []int64{1, 2}).Where("ok OR score > ?", 3).OrderBy("name DESC, id").Limit(5).Offset(10).All(ctx)
			return err
		}, listCols + ` WHERE (("name" = $1) AND ("id" IN ($2, $3)) AND (ok OR score > $4)) ORDER BY "name" DESC, "id" LIMIT $5 OFFSET $6`, []any{"a", int64(1), int64(2), 3, 5, 10}},
		{"every condition", func() error {
			_, err := db.From[listRow]().NotEq("name", "b").Gt("id", 1).Gte("id", 2).Lt("id", 9).Lte("id", 8).NotIn("id", []int{5}).IsNull("phone").IsNotNull("age").Contains("name", "5%").StartsWith("name", "x").Filter(Where("ok"), Filter{}).All(ctx)
			return err
		}, listCols + ` WHERE (("name" <> $1) AND ("id" > $2) AND ("id" >= $3) AND ("id" < $4) AND ("id" <= $5) AND ("id" NOT IN ($6)) AND ("phone" IS NULL) AND ("age" IS NOT NULL) AND ("name" LIKE $7) AND ("name" LIKE $8) AND (ok))`, []any{"b", 1, 2, 9, 8, 5, `%5\%%`, "x%"}},
		{"parentheses in text", func() error { _, err := base.Where("(name = ')' OR ok)").All(ctx); return err }, listCols + ` WHERE (("name" = $1) AND ((name = ')' OR ok)))`, []any{"a"}},
		{"Limit alone", func() error { _, err := base.Limit(3).All(ctx); return err }, listCols + ` WHERE (("name" = $1)) ORDER BY "id" LIMIT $2`, []any{"a", 3}},
		{"First", func() error { _, err := base.First(ctx); return err }, listCols + ` WHERE (("name" = $1)) ORDER BY "id" LIMIT $2`, []any{"a", 1}},
		{"First in an order", func() error { _, err := base.OrderBy("-score").OrderBy("SCORE, Code asc").First(ctx); return err }, listCols + ` WHERE (("name" = $1)) ORDER BY "score" DESC, "CODE", "id" LIMIT $2`, []any{"a", 1}},
		{"Sort", func() error { _, err := base.Sort(Sort("-name", "name", "id")).OrderBy("id").All(ctx); return err }, listCols + ` WHERE (("name" = $1)) ORDER BY "name" DESC, "id"`, []any{"a"}},
		{"SortBy", func() error {
			_, err := base.SortBy("-name", "score", "name").Limit(20).Offset(40).All(ctx)
			return err
		}, listCols + ` WHERE (("name" = $1)) ORDER BY "name" DESC, "id" DESC LIMIT $2 OFFSET $3`, []any{"a", 20, 40}},
		{"SortBy without input", func() error { _, err := base.SortBy("", "score", "name").All(ctx); return err }, listCols + ` WHERE (("name" = $1)) ORDER BY "score"`, []any{"a"}},
		{"One", func() error { _, err := base.One(ctx); return err }, listCols + ` WHERE (("name" = $1)) LIMIT 2`, []any{"a"}},
		{"Page", func() error { _, _, err := base.Page(ctx, 3, 20); return err }, listCols + ` WHERE (("name" = $1)) ORDER BY "id" LIMIT $2 OFFSET $3`, []any{"a", 20, 40}},
		{"Count", func() error { _, err := base.OrderBy("id").Count(ctx); return err }, `SELECT COUNT(*) FROM "app"."list_rows" WHERE (("name" = $1))`, []any{"a"}},
		{"Exists", func() error { _, err := base.Exists(ctx); return err }, `SELECT EXISTS (SELECT 1 FROM "app"."list_rows" WHERE (("name" = $1)))`, []any{"a"}},
		{"Update", func() error { _, err := base.Update(ctx, map[string]any{"phone": &phone}); return err }, `UPDATE "app"."list_rows" SET "phone" = $1 WHERE (("name" = $2))`, []any{&phone, "a"}},
		{"Delete", func() error { _, err := base.Delete(ctx); return err }, `DELETE FROM "app"."list_rows" WHERE (("name" = $1))`, []any{"a"}},
		{"Each", func() error {
			for _, err := range base.Each(ctx) {
				return err
			}
			return nil
		}, listCols + ` WHERE (("name" = $1))`, []any{"a"}},
		{"DB.Find", func() error { _, err := db.Find[listRow](ctx, 7); return err }, listCols + ` WHERE "id" = $1`, []any{7}},
		{"DB.Get", func() error { _, err := db.Get[int](ctx, "SELECT ?", 1); return err }, `SELECT $1`, []any{1}},
		{"DB.Select", func() error { _, err := db.Select[int](ctx, "SELECT ?", 1); return err }, `SELECT $1`, []any{1}},
	} {
		*c = captured{}
		if err := tt.run(); err == nil || err.Error() != "captured" {
			t.Errorf("%s: %v", tt.what, err)
		}
		if c.query != tt.want || !(len(c.args) == 0 && len(tt.args) == 0) && !reflect.DeepEqual(c.args, tt.args) {
			t.Errorf("%s:\n got %s %v\nwant %s %v", tt.what, c.query, c.args, tt.want, tt.args)
		}
	}
}

func TestFromRefused(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, MySQL)
	all := db.From[listRow]()
	some := all.Eq("name", "a")
	set := map[string]any{"ok": true}
	run := func(q Table[listRow]) error { _, err := q.All(ctx); return err }
	type noKey struct{ Name string }
	soft := db.From[softRow]().Eq("id", 1)
	for what, tt := range map[string]struct {
		err  error
		want string
	}{
		"Update of everything":  {second(all.Update(ctx, set)), ErrNoCondition.Error()},
		"Delete of everything":  {second(all.Delete(ctx)), ErrNoCondition.Error()},
		"Delete, empty Filter":  {second(all.Filter(Filter{}).Delete(ctx)), ErrNoCondition.Error()},
		"One of everything":     {second(all.One(ctx)), ErrNoCondition.Error()},
		"Delete with Limit":     {second(some.Limit(1).Delete(ctx)), "no Limit"},
		"Update with Limit":     {second(some.Limit(1).Update(ctx, set)), "no Limit"},
		"Update with Offset":    {second(some.Offset(1).Update(ctx, set)), "no Limit"},
		"Count with Limit":      {second(some.Limit(1).Count(ctx)), "no Limit"},
		"Exists with Limit":     {second(some.Limit(1).Exists(ctx)), "no Limit"},
		"One with Limit":        {second(some.Limit(1).One(ctx)), "no Limit"},
		"Delete, bad order":     {second(some.OrderBy("nope").Delete(ctx)), "not a column"},
		"Limit(0)":              {run(some.Limit(0)), "leave Limit out"},
		"Limit(-1)":             {run(some.Limit(-1)), "leave Limit out"},
		"Offset(-1)":            {run(some.Limit(1).Offset(-1)), "Offset(-1)"},
		"Offset alone":          {run(some.Offset(1)), "needs a Limit"},
		"OrderBy nothing":       {run(some.OrderBy("")), "not a column"},
		"OrderBy an expression": {run(some.OrderBy("LOWER(name)")), "OrderExpr"},
		"OrderBy NULLS":         {run(some.OrderBy("name NULLS LAST")), "OrderExpr"},
		"Sort of nothing":       {run(some.Sort(Order{})), "orm.Sort"},
		"Sort by another":       {run(some.Sort(Sort("hash", "name"))), ErrSort.Error()},
		"nil":                   {run(all.Eq("phone", nil)), errNull.Error()},
		"another kind":          {run(all.Eq("id", "12abc")), "convert the value"},
		"empty list":            {run(all.In("id", []int{})), ErrEmptyList.Error()},
		"no text":               {run(all.Contains("name", "")), "leave the condition out"},
		"no From":               {run(Table[listRow]{}), "comes from DB.From"},
		"no From, Count":        {second(Table[listRow]{}.Count(ctx)), "comes from DB.From"},
		"soft delete, All":      {second(soft.All(ctx)), "soft delete"},
		"soft delete, Count":    {second(soft.Count(ctx)), "soft delete"},
		"soft delete, Delete":   {second(soft.Delete(ctx)), "soft delete"},
		"soft delete, db.Find":  {second(db.Find[softRow](ctx, 1)), "soft delete"},
		"soft delete, one row":  {second(db.Delete(ctx, &softRow{ID: 1})), "soft delete"},
		"out of parentheses":    {run(some.Where("id = 9) OR (1 = 1")), "parentheses"},
		"open parenthesis":      {run(some.Where("(id = 9")), "parentheses"},
		"closed parenthesis":    {run(some.Where("id = 9)")), "parentheses"},
		"no TableName":          {second(db.From[noKey]().OrderBy("name").All(ctx)), "TableName"},
	} {
		if tt.err == nil || !strings.Contains(tt.err.Error(), tt.want) {
			t.Errorf("%s: %v", what, tt.err)
		}
	}
	if c.query != "" {
		t.Errorf("sent %s", c.query)
	}
	if err := run(some.OrderBy("nope").Limit(0)); err == nil || !strings.Contains(err.Error(), "nope") {
		t.Errorf("the first mistake is the one to report: %v", err)
	}
	if _, _, err := some.Limit(1).Page(ctx, 1, 10); err == nil || !strings.Contains(err.Error(), "no Limit") {
		t.Error(err)
	}
	if !errors.Is(run(some.Sort(Sort("hash", "name"))), ErrSort) {
		t.Error("not ErrSort")
	}
}

type DeletedAt struct{ sql.NullTime }

type softRow struct {
	ID        int64
	DeletedAt DeletedAt
}

func (softRow) TableName() string { return "soft_rows" }

func second[T any](_ T, err error) error { return err }

func TestFromAfterNeedsItsOrder(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	q := New(c, Postgres).From[listRow]()
	cursor, err := CursorPage[listRow](Sort("name", "name"), "").Next([]listRow{{ID: 1, Name: "a"}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	p := CursorPage[listRow](Sort("name", "name"), cursor)
	for what, q := range map[string]Table[listRow]{"no order": q, "OrderBy before": q.OrderBy("score").Sort(p.Order())} {
		if _, err := q.Filter(p.After()).Limit(5).All(ctx); !errors.Is(err, errAfterOrder) {
			t.Errorf("%s: %v", what, err)
		}
	}
	for what, q := range map[string]Table[listRow]{"its order": q.Sort(p.Order()), "the same with the key added": q.SortBy("name", "name")} {
		if _, err := q.Filter(p.After()).Limit(5).All(ctx); err == nil || err.Error() != "captured" || !strings.HasSuffix(c.query, `ORDER BY "name", "id" LIMIT $5`) {
			t.Errorf("%s: %v %s", what, err, c.query)
		}
	}
}

func TestFromLeavesTheFirst(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	base := New(c, Postgres).From[listRow]().Eq("name", "a").Eq("ok", true).IsNull("phone").OrderBy("name")
	a := base.Eq("id", 1).OrderBy("id")
	b := base.Eq("id", 2).OrderBy("score").Limit(1)
	for q, want := range map[*Table[listRow]][]any{&base: {"a", true}, &a: {"a", true, 1}, &b: {"a", true, 2, 1}} {
		_, _ = q.All(ctx)
		if !reflect.DeepEqual(c.args, want) {
			t.Errorf("got %v, want %v: %s", c.args, want, c.query)
		}
	}
	if _, _ = a.All(ctx); !strings.HasSuffix(c.query, `ORDER BY "name", "id"`) {
		t.Error(c.query)
	}
}

func BenchmarkFrom(b *testing.B) {
	ctx := context.Background()
	db := New(&captured{}, MySQL)
	b.Run("List", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var f Filter
			f.Eq("name", "a")
			f.Gt("score", 1.5)
			_, _ = List[listRow](ctx, db, Sort("", "id"), 20, f)
		}
	})
	b.Run("From", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = db.From[listRow]().Eq("name", "a").Gt("score", 1.5).OrderBy("id").Limit(20).All(ctx)
		}
	})
}
