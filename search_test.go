package orm

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestSearchSQL(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	for _, tt := range []struct {
		d    Dialect
		run  func(q Table[listRow])
		want string
		args []any
	}{
		{Postgres, func(q Table[listRow]) { q.Eq("id", 1).Search(" a_b ", "name", "phone").IsNull("phone").Count(ctx) },
			`WHERE (("id" = $1) AND (("name" ILIKE $2) OR ("phone" ILIKE $3)) AND ("phone" IS NULL))`, []any{1, `%a\_b%`, `%a\_b%`}},
		{MySQL, func(q Table[listRow]) { q.Search("A%", "name", "phone").Count(ctx) },
			"WHERE (((LOWER(`name`) LIKE LOWER(?)) OR (LOWER(`phone`) LIKE LOWER(?))))", []any{`%A\%%`, `%A\%%`}},
		{SQLite, func(q Table[listRow]) { q.Search("aé", "name").Count(ctx) },
			"WHERE (((REPLACE(`name`, ?, ?) LIKE ? ESCAPE '\\')))", []any{"É", "é", "%aé%"}},
		{Postgres, func(q Table[listRow]) { q.Search("a", "name").Search("b", "name", "phone").Count(ctx) },
			`WHERE ((("name" ILIKE $1)) AND (("name" ILIKE $2) OR ("phone" ILIKE $3)))`, []any{"%a%", "%b%", "%b%"}},
		{Postgres, func(q Table[listRow]) { q.Search("  ", "name").Eq("id", 1).Count(ctx) }, `WHERE (("id" = $1))`, []any{1}},
		{Postgres, func(q Table[listRow]) { q.Search("a", "name").Delete(ctx) },
			`DELETE FROM "app"."list_rows" WHERE ((("name" ILIKE $1)))`, []any{"%a%"}},
	} {
		*c = captured{}
		tt.run(New(c, tt.d).From[listRow]())
		if !strings.HasSuffix(c.query, tt.want) || !reflect.DeepEqual(c.args, tt.args) {
			t.Errorf("%s %v\nwant %s %v", c.query, c.args, tt.want, tt.args)
		}
	}
	*c = captured{}
	if _, _ = New(c, Postgres).From[listRow]().Search("", "name").All(ctx); c.query == "" || strings.Contains(c.query, "WHERE") {
		t.Errorf("no text: %s", c.query)
	}
}

func TestSearchMistakes(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	q := db.From[listRow]()
	var none Filter
	none.Search("", "name")
	if !none.Empty() {
		t.Error("a search for no text is a condition")
	}
	set := map[string]any{"name": "x"}
	for what, tt := range map[string]struct {
		do   func() error
		want string
	}{
		"no columns":           {func() error { return second(q.Search("a").All(ctx)) }, "needs the columns"},
		"no columns, no text":  {func() error { return second(q.Search("").All(ctx)) }, "needs the columns"},
		"a number":             {func() error { return second(q.Search("a", "name", "id").All(ctx)) }, "not text to search in"},
		"no such column":       {func() error { return second(q.As("p").Search("a", "p.nam").All(ctx)) }, "nam"},
		"Delete":               {func() error { return second(q.Eq("id", 1).Search(" ", "name").Delete(ctx)) }, "no condition"},
		"Update":               {func() error { return second(q.Eq("id", 1).Search("", "name").Update(ctx, set)) }, "no condition"},
		"Delete with a Filter": {func() error { return second(q.Eq("id", 1).Filter(none, Where("id = 2")).Delete(ctx)) }, "no condition"},
		"DeleteWhere":          {func() error { return second(DeleteWhere[listRow](ctx, db, "id = 1 AND ?", none)) }, "no condition"},
		"DeleteWhere, pointer": {func() error { return second(DeleteWhere[listRow](ctx, db, "id = 1 AND ?", &none)) }, "no condition"},
		"One":                  {func() error { return second(q.Search("", "name").One(ctx)) }, "no condition"},
	} {
		*c = captured{}
		err := tt.do()
		if err == nil || !strings.Contains(err.Error(), tt.want) || c.query != "" {
			t.Errorf("%s: %v, ran %q", what, err, c.query)
		}
		if tt.want == "no condition" && !errors.Is(err, ErrNoCondition) {
			t.Errorf("%s is not ErrNoCondition: %v", what, err)
		}
	}
}
