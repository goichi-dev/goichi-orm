package orm

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

type listRow struct {
	ID    int64
	Name  string
	Phone *string
	Age   sql.Null[int32]
	Score float64
	OK    bool `orm:"ok"`
	Born  Date
	Seen  time.Time
	Hash  []byte
	Code  string `db:"CODE"`
	At    *TimeOfDay
}

func (listRow) TableName() string { return "app.list_rows" }

const listCols = `SELECT "id", "name", "phone", "age", "score", "ok", "born", "seen", "hash", "CODE", "at" FROM "app"."list_rows"`

func TestListSQL(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	var f, none Filter
	f.Eq("name", "a")
	f.In("id", []int64{1, 2})
	f.IsNull("phone")
	byName := Sort("-name", "name")
	for _, tt := range []struct {
		what string
		run  func() error
		want string
		args []any
	}{
		{"List", func() error { _, err := List[listRow](ctx, db, byName, 5, f); return err }, listCols + ` WHERE (("name" = $1) AND ("id" IN ($2, $3)) AND ("phone" IS NULL)) ORDER BY "name" DESC LIMIT $4`, []any{"a", int64(1), int64(2), 5}},
		{"List of all", func() error { _, err := List[listRow](ctx, db, byName, NoLimit, none); return err }, listCols + ` ORDER BY "name" DESC`, []any{}},
		{"two Filters", func() error {
			_, err := List[listRow](ctx, db, byName, NoLimit, none, Where("ok"), none, Where("score > ?", 1))
			return err
		}, listCols + ` WHERE ((ok)) AND ((score > $1)) ORDER BY "name" DESC`, []any{1}},
		{"ListPage", func() error { _, _, err := ListPage[listRow](ctx, db, byName, 3, 20); return err }, listCols + ` ORDER BY "name" DESC, "id" DESC LIMIT $1 OFFSET $2`, []any{20, 40}},
		{"One", func() error { _, err := One[listRow](ctx, db, Where("name = ?", "x")); return err }, listCols + ` WHERE ((name = $1)) LIMIT 2`, []any{"x"}},
		{"FindAll", func() error { _, err := FindAll[listRow](ctx, db, []int64{3, 4}); return err }, listCols + ` WHERE (("id" IN ($1, $2))) ORDER BY "id"`, []any{int64(3), int64(4)}},
		{"Count", func() error { _, err := Count[listRow](ctx, db); return err }, `SELECT COUNT(*) FROM "app"."list_rows"`, []any(nil)},
		{"Exists", func() error { _, err := Exists[listRow](ctx, db, Where("ok")); return err }, `SELECT EXISTS (SELECT 1 FROM "app"."list_rows" WHERE ((ok)))`, []any{}},
		{"UpdateWhere", func() error {
			_, err := UpdateWhere[listRow](ctx, db, map[string]any{"ok": true}, "?", f)
			return err
		}, `UPDATE "app"."list_rows" SET "ok" = $1 WHERE (("name" = $2) AND ("id" IN ($3, $4)) AND ("phone" IS NULL))`, []any{true, "a", int64(1), int64(2)}},
	} {
		*c = captured{}
		if err := tt.run(); err == nil || err.Error() != "captured" {
			t.Errorf("%s: %v", tt.what, err)
		}
		if c.query != tt.want || len(c.args)+len(tt.args) > 0 && !reflect.DeepEqual(c.args, tt.args) {
			t.Errorf("%s\n got %s %v\nwant %s %v", tt.what, c.query, c.args, tt.want, tt.args)
		}
	}
	*c = captured{}
	if rows, err := FindAll[listRow](ctx, db, []int64{}); err != nil || rows == nil || c.query != "" {
		t.Errorf("no keys: %v %v %q", rows, err, c.query)
	}
}

func TestListMistakes(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, MySQL)
	order := Sort("id", "id")
	with := func(add func(f *Filter)) func() error {
		return func() error {
			var f Filter
			add(&f)
			_, err := List[listRow](ctx, db, order, 1, f)
			return err
		}
	}
	var noText *string
	for what, tt := range map[string]struct {
		run  func() error
		want string
	}{
		"limit 0":          {func() error { _, err := List[listRow](ctx, db, order, 0); return err }, "NoLimit"},
		"no Sort":          {func() error { _, err := List[listRow](ctx, db, Order{}, 1); return err }, "orm.Sort"},
		"bad sort":         {func() error { _, err := List[listRow](ctx, db, Sort("x", "id"), 1); return err }, "cannot sort"},
		"page 0":           {func() error { _, _, err := ListPage[listRow](ctx, db, order, 0, 10); return err }, "from 1"},
		"size 0":           {func() error { _, _, err := ListPage[listRow](ctx, db, order, 1, 0); return err }, "from 1"},
		"page overflow":    {func() error { _, _, err := ListPage[listRow](ctx, db, order, math.MaxInt, 10); return err }, "from 1"},
		"page bad sort":    {func() error { _, _, err := ListPage[listRow](ctx, db, Sort("x", "id"), 1, 10); return err }, "cannot sort"},
		"One of anything":  {func() error { _, err := One[listRow](ctx, db); return err }, ErrNoCondition.Error()},
		"One, empty":       {func() error { _, err := One[listRow](ctx, db, Filter{}); return err }, ErrNoCondition.Error()},
		"keys of a kind":   {func() error { _, err := FindAll[listRow](ctx, db, []string{"12abc"}); return err }, "convert"},
		"two part key":     {func() error { _, err := FindAll[pageKey](ctx, db, []int64{1}); return err }, "one column"},
		"text for int":     {with(func(f *Filter) { f.Eq("id", "12abc") }), "convert"},
		"text in ints":     {with(func(f *Filter) { f.In("id", []any{1, "2"}) }), "convert"},
		"int for text":     {with(func(f *Filter) { f.Eq("name", 5) }), "convert"},
		"text for Null":    {with(func(f *Filter) { f.Gt("age", "x") }), "convert"},
		"time for Date":    {with(func(f *Filter) { f.Eq("born", time.Now()) }), "convert"},
		"Date for time":    {with(func(f *Filter) { f.Eq("seen", NewDate(2026, 1, 1)) }), "convert"},
		"int for bool":     {with(func(f *Filter) { f.Eq("ok", 1) }), "convert"},
		"search an int":    {with(func(f *Filter) { f.Contains("id", "1") }), "not text"},
		"nil":              {with(func(f *Filter) { f.Eq("name", nil) }), "NULL"},
		"nil pointer":      {with(func(f *Filter) { f.NotEq("phone", noText) }), "NULL"},
		"nil in NotIn":     {with(func(f *Filter) { f.NotIn("phone", []any{"a", nil}) }), "NULL"},
		"a Null":           {with(func(f *Filter) { f.Eq("other", sql.NullString{}) }), "NULL"},
		"slice for Eq":     {with(func(f *Filter) { f.Eq("id", []int{1}) }), "one value"},
		"value for In":     {with(func(f *Filter) { f.In("id", 1) }), "a slice"},
		"other case":       {with(func(f *Filter) { f.Eq("ID", "12abc") }), "convert"},
		"upper case":       {with(func(f *Filter) { f.Eq("CODE", 5) }), "convert"},
		"with the table":   {with(func(f *Filter) { f.Eq("app.list_rows.id", "12abc") }), "convert"},
		"nil bytes":        {with(func(f *Filter) { f.Eq("hash", []byte(nil)) }), "NULL"},
		"half a date":      {with(func(f *Filter) { f.Eq("born", "2026-01-01abc") }), "convert"},
		"half a time":      {with(func(f *Filter) { f.Eq("at", "10:00abc") }), "convert"},
		"date key":         {func() error { _, err := Find[dayKey](ctx, db, "2026-01-01abc"); return err }, "convert"},
		"search nothing":   {with(func(f *Filter) { f.Contains("name", "") }), "no text"},
		"start of nothing": {with(func(f *Filter) { f.StartsWith("name", "") }), "no text"},
		"DeleteWhere map": {func() error {
			_, err := DeleteWhere[listRow](ctx, db, "@f", map[string]any{"f": eqFilter("id", "7x")})
			return err
		}, "convert"},
		"UpdateWhere map": {func() error {
			_, err := UpdateWhere[listRow](ctx, db, map[string]any{"ok": true}, "@f", map[string]any{"f": eqFilter("id", "7x")})
			return err
		}, "convert"},
		"Sort in SELECT": {func() error {
			_, err := Select[listRow](ctx, db, "SELECT ?, COUNT(*) FROM t GROUP BY id", order)
			return err
		}, "ORDER BY"},
		"empty In":     {with(func(f *Filter) { f.In("id", []int{}) }), ErrEmptyList.Error()},
		"no column":    {with(func(f *Filter) { f.Eq(" ", 1) }), "needs its column"},
		"empty column": {with(func(f *Filter) { f.IsNull("") }), "needs its column"},
		"UpdateWhere kind": {func() error {
			_, err := UpdateWhere[listRow](ctx, db, map[string]any{"ok": true}, "?", eqFilter("id", "7x"))
			return err
		}, "convert"},
		"DeleteWhere kind": {func() error {
			_, err := DeleteWhere[listRow](ctx, db, "@f", sql.Named("f", eqFilter("id", "7x")))
			return err
		}, "convert"},
	} {
		*c = captured{}
		if err := tt.run(); err == nil || !strings.Contains(err.Error(), tt.want) || c.query != "" {
			t.Errorf("%s: %v, want %q; sent %q", what, err, tt.want, c.query)
		}
	}
	phone := "08"
	for what, run := range map[string]func() error{
		"pointer":       with(func(f *Filter) { f.Eq("phone", &phone) }),
		"int for float": with(func(f *Filter) { f.Gt("score", 1) }),
		"int for Null":  with(func(f *Filter) { f.Gt("age", 1) }),
		"date text":     with(func(f *Filter) { f.Eq("born", "2026-01-01") }),
		"time text":     with(func(f *Filter) { f.Eq("at", "10:00:00") }),
		"bytes":         with(func(f *Filter) { f.Eq("hash", []byte("x")) }),
		"search %":      with(func(f *Filter) { f.Contains("name", "%") }),
		"not a field":   with(func(f *Filter) { f.Eq("deleted", "x") }),
	} {
		if err := run(); err == nil || err.Error() != "captured" {
			t.Errorf("%s: %v", what, err)
		}
	}
	*c = captured{}
	if err := with(func(f *Filter) { f.Contains("name", `50%_\`) })(); err == nil || c.args[0] != `%50\%\_\\%` || !strings.Contains(c.query, "`name` LIKE ?") {
		t.Errorf("Contains: %q %v %v", c.query, c.args, err)
	}
	if err := with(func(f *Filter) { f.Eq("a`; DROP TABLE x", 1) })(); err == nil || !strings.Contains(c.query, "`a``; DROP TABLE x` = ?") {
		t.Errorf("quoting: %q", c.query)
	}
}

func eqFilter(col constSQL, v any) Filter {
	var f Filter
	f.Eq(col, v)
	return f
}

func TestFilterCopies(t *testing.T) {
	base := eqFilter("a", 1)
	mine, theirs := base, base
	mine.Eq("b", 2)
	theirs.Eq("b", 3)
	if _, args, err := bind(MySQL, "SELECT 1 WHERE ?", []any{mine}); err != nil || !reflect.DeepEqual(args, []any{1, 2}) {
		t.Errorf("%v %v", args, err)
	}
	if err := checkFilters("DELETE FROM t WHERE ?", []any{Filter{}}, true); !errors.Is(err, ErrNoCondition) {
		t.Error(err)
	}
}

type pageKey struct {
	Hosp string `orm:"pk"`
	Seq  int64  `orm:"pk"`
}

func (pageKey) TableName() string { return "page_keys" }

type dayKey struct {
	Day Date `orm:"pk"`
}

func (dayKey) TableName() string { return "day_keys" }
