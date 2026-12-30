package orm

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestOrderExpr(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	tail := func(d Dialect, run func(q Table[listRow]) error) (string, error) {
		*c = captured{}
		err := run(New(c, d).From[listRow]())
		_, after, _ := strings.Cut(c.query, " ORDER BY ")
		return strings.ReplaceAll(after, "`", `"`), err
	}
	all := func(q Table[listRow]) error { _, err := q.All(ctx); return err }
	for _, tt := range []struct {
		d    Dialect
		run  func(q Table[listRow]) error
		want string
		args []any
	}{
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("id = ?", 7).OrderBy("name DESC, id")) }, `(id = $1), "name" DESC, "id"`, []any{7}},
		{MySQL, func(q Table[listRow]) error { return all(q.Eq("name", "a").OrderExpr("id = ?", 7).Limit(3)) }, `(id = ?), "id" LIMIT ?`, []any{"a", 7, 3}},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("id IN (?) desc", []int{7, 8})) }, `(id IN ($1, $2)) DESC`, []any{7, 8}},
		{Postgres, func(q Table[listRow]) error {
			return all(q.OrderExpr("COALESCE(age, ?) DESC NULLS LAST", 1).OrderExpr("length(name)").Limit(2))
		}, `(COALESCE(age, $1)) DESC NULLS LAST, (length(name)), "id" LIMIT $2`, []any{1, 2}},
		{SQLite, func(q Table[listRow]) error { return all(q.OrderExpr("age nulls first")) }, `(age) NULLS FIRST`, nil},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("name || ', ' || phone ASC")) }, `(name || ', ' || phone)`, nil},
		{Postgres, func(q Table[listRow]) error {
			return all(q.OrderExpr("(SELECT MAX(n) FROM x WHERE x.id = list_rows.id)"))
		}, `((SELECT MAX(n) FROM x WHERE x.id = list_rows.id))`, nil},
		{Postgres, func(q Table[listRow]) error {
			_, err := q.OrderExpr("name = ?", "b").Limit(5).Select[string](ctx, "name")
			return err
		}, `(name = $1), "id" LIMIT $2`, []any{"b", 5}},
		{Postgres, func(q Table[listRow]) error {
			_, err := q.OrderExpr("list_rows.name = ?", "b").Select[string](ctx, "UPPER(name) AS name")
			return err
		}, `(list_rows.name = $1)`, []any{"b"}},
	} {
		got, err := tail(tt.d, tt.run)
		if got != tt.want || len(tt.args) > 0 && !reflect.DeepEqual(c.args, tt.args) {
			t.Errorf("%s\n got %s %v\nwant %s %v\n%v", tt.d, got, c.args, tt.want, tt.args, err)
		}
	}
	_, _, _ = New(c, Postgres).From[listRow]().Eq("name", "a").OrderExpr("id = ?", 7).Page(ctx, 2, 10)
	if !strings.HasSuffix(c.query, `ORDER BY (id = $2), "id" LIMIT $3 OFFSET $4`) {
		t.Errorf("Page: %s", c.query)
	}

	for _, tt := range []struct {
		d    Dialect
		run  func(q Table[listRow]) error
		want string
	}{
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("")) }, "no column"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("1")) }, "no column"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("(2) DESC")) }, "no column"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("?", "name")) }, "no column"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("'name' DESC")) }, "no column"},
		{MySQL, func(q Table[listRow]) error { return all(q.OrderExpr(`"name"`)) }, "no column"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("id = ?, name DESC", 7)) }, "one expression at a time"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("id; DROP TABLE x")) }, "ends the statement"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("id) DESC, (name")) }, "parentheses"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("id -- x")) }, "comment"},
		{MySQL, func(q Table[listRow]) error { return all(q.OrderExpr("id # x")) }, "comment"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("id = $1", 7)) }, "placeholders"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("id = ?")) }, "0 values given for 1"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("id = ?", nil)) }, "NULL"},
		{Postgres, func(q Table[listRow]) error { return all(q.OrderExpr("COUNT(*) DESC")) }, "a total"},
		{MariaDB, func(q Table[listRow]) error { return all(q.OrderExpr("MAX(age)")) }, "a total"},
		{MySQL, func(q Table[listRow]) error { return all(q.OrderExpr("age DESC NULLS LAST")) }, "no NULLS LAST"},
		{Postgres, func(q Table[listRow]) error {
			_, err := q.GroupBy("name").OrderExpr("name = ?", "b").Select[string](ctx, "")
			return err
		}, "does not go with GroupBy"},
		{Postgres, func(q Table[listRow]) error {
			_, err := q.OrderExpr("name = ?", "b").Select[string](ctx, "DISTINCT name")
			return err
		}, "does not go with GroupBy"},
		{MySQL, func(q Table[listRow]) error {
			_, err := q.OrderExpr("LOWER(name) = ?", "b").Select[string](ctx, "UPPER(name) AS name")
			return err
		}, "a name given with AS"},
	} {
		if _, err := tail(tt.d, tt.run); err == nil || !strings.Contains(err.Error(), tt.want) || c.query != "" {
			t.Errorf("%s: want %q, got %v, ran %q", tt.d, tt.want, err, c.query)
		}
	}
	if _, err := (Table[listRow]{}).OrderExpr("id").All(ctx); err != errNoFrom {
		t.Error(err)
	}
}

func TestOrderSuffix(t *testing.T) {
	for text, want := range map[string]struct {
		rest  string
		desc  bool
		nulls string
	}{
		"a":                      {"a", false, ""},
		"a DESC":                 {"a", true, ""},
		"f(a)desc\n":             {"f(a)", true, ""},
		"a asc nulls  last":      {"a", false, " NULLS LAST"},
		"a DESC NULLS FIRST":     {"a", true, " NULLS FIRST"},
		"desc":                   {"desc", false, ""},
		"t.desc":                 {"t.desc", false, ""},
		"first":                  {"first", false, ""},
		"a first":                {"a first", false, ""},
		"'a DESC'":               {"'a DESC'", false, ""},
		"CASE WHEN a THEN b END": {"CASE WHEN a THEN b END", false, ""},
	} {
		if rest, desc, nulls := orderSuffix(text); rest != want.rest || desc != want.desc || nulls != want.nulls {
			t.Errorf("%q: %q %t %q", text, rest, desc, nulls)
		}
	}
}
