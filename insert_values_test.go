package orm

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"
	"uuid"
)

type valueRow struct {
	Model
	Name  string
	Meta  map[string]int `orm:"json"`
	Seen  *time.Time
	Total int   `orm:"readonly"`
	Rev   int64 `orm:"version"`
}

func (valueRow) TableName() string { return "value_rows" }

type valueKey struct {
	Hosp  string `orm:"pk"`
	Seq   int64  `orm:"pk"`
	State string `orm:"pk,default='new'"`
}

func (valueKey) TableName() string { return "value_keys" }

type valueUUID struct {
	ID   uuid.UUID
	Name string
}

func (valueUUID) TableName() string { return "value_uuids" }

func TestInsertValues(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
	set := map[string]any{"seen": Expr("NOW() - ?", 5), "name": "tea", "created_at": at, "updated_at": at, "meta": map[string]int{"a": 1}}
	for _, d := range []Dialect{Postgres, MySQL, SQLite} {
		q := &captured{}
		_ = InsertValues[valueRow](ctx, New(q, d), set)
		want := `INSERT INTO "value_rows" ("created_at", "updated_at", "name", "meta", "seen", "rev") VALUES ($1, $2, $3, $4, (NOW() - $5), $6)`
		if d != Postgres {
			want = "INSERT INTO `value_rows` (`created_at`, `updated_at`, `name`, `meta`, `seen`, `rev`) VALUES (?, ?, ?, ?, (NOW() - ?), ?)"
		}
		if q.query != want || len(q.args) != 6 || q.args[2] != "tea" || q.args[4] != 5 || q.args[5] != 1 {
			t.Errorf("%s\n got %s %v\nwant %s", d, q.query, q.args, want)
		}
	}

	q := &captured{}
	db := New(q, Postgres)
	_ = db.InsertValues[valueRow](WithUser(ctx, "malee"), map[string]any{"id": 7, "created_by": "from the request"})
	if want := `("id", "created_at", "updated_at", "created_by", "updated_by", "rev")`; !strings.Contains(q.query, want) || q.args[0] != 7 {
		t.Errorf("%s %v", q.query, q.args)
	} else {
		for _, v := range q.args[3:5] {
			if by, ok := v.(*string); !ok || *by != "malee" {
				t.Errorf("the user is %v", v)
			}
		}
		if made, ok := q.args[1].(time.Time); !ok || time.Since(made) > time.Minute {
			t.Errorf("created_at is %v", q.args[1])
		}
	}
	_ = db.InsertValues[valueUUID](ctx, map[string]any{"name": "a"})
	if u, err := uuid.Parse(reflect.ValueOf(q.args[0]).String()); err != nil || u == uuid.Nil() || !strings.Contains(q.query, `("id", "name")`) {
		t.Errorf("a UUID key left out: %s %v", q.query, q.args)
	}
	_ = db.InsertValues[valueKey](ctx, map[string]any{"hosp": "1", "seq": Expr("nextval('s')")})
	if q.query != `INSERT INTO "value_keys" ("hosp", "seq") VALUES ($1, (nextval('s')))` {
		t.Error(q.query)
	}

	var none *int64
	bad := map[string]struct {
		run  func(db *DB) error
		want string
	}{
		"no values":     {func(db *DB) error { return db.InsertValues[valueRow](ctx, nil) }, "no values"},
		"unknown":       {func(db *DB) error { return db.InsertValues[valueRow](ctx, map[string]any{"nmae": 1}) }, "no column"},
		"twice":         {func(db *DB) error { return db.InsertValues[valueRow](ctx, map[string]any{"name": 1, "NAME": 1}) }, "given twice"},
		"read-only":     {func(db *DB) error { return db.InsertValues[valueRow](ctx, map[string]any{"total": 1}) }, "read-only"},
		"version":       {func(db *DB) error { return db.InsertValues[valueRow](ctx, map[string]any{"rev": 5}) }, "starts at 1"},
		"JSON as text":  {func(db *DB) error { return db.InsertValues[valueRow](ctx, map[string]any{"meta": "{}"}) }, "give InsertValues that type"},
		"zero key":      {func(db *DB) error { return db.InsertValues[valueRow](ctx, map[string]any{"id": 0}) }, "primary key id"},
		"nil key":       {func(db *DB) error { return db.InsertValues[valueRow](ctx, map[string]any{"id": nil}) }, "primary key id"},
		"nil pointer":   {func(db *DB) error { return db.InsertValues[valueRow](ctx, map[string]any{"id": none}) }, "primary key id"},
		"part of a key": {func(db *DB) error { return db.InsertValues[valueKey](ctx, map[string]any{"hosp": "1"}) }, "needs primary key seq"},
		"comment": {func(db *DB) error {
			return db.InsertValues[valueRow](ctx, map[string]any{"name": Expr("'a') -- ")})
		}, "comment"},
		"semicolon": {func(db *DB) error {
			return db.InsertValues[valueRow](ctx, map[string]any{"name": Expr("'a'); DROP TABLE x")})
		}, "semicolon"},
		"no user": {func(db *DB) error {
			return db.InsertValues[valueRow](WithUser(ctx, ""), map[string]any{"name": "a"})
		}, "empty user"},
		"Expr with too few values": {func(db *DB) error {
			return db.InsertValues[valueRow](ctx, map[string]any{"name": Expr("? || ?", "a")})
		}, ""},
	}
	for name, c := range bad {
		q := &captured{}
		if err := c.run(New(q, Postgres)); err == nil || !strings.Contains(err.Error(), c.want) || q.query != "" {
			t.Errorf("%s: %v, ran %q", name, err, q.query)
		}
	}
}

func TestInsertIntoPickedTable(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, MySQL)
	db.inTx = true
	for what, run := range map[string]func(q Table[listRow]) error{
		"Insert":       func(q Table[listRow]) error { return q.Insert(ctx, &listRow{Name: "a"}) },
		"InsertValues": func(q Table[listRow]) error { return q.InsertValues(ctx, map[string]any{"name": "a"}) },
	} {
		q := db.From[listRow]().UseTable("b", "a", "b")
		if _ = run(q); !strings.HasPrefix(c.query, "INSERT INTO `b` (") {
			t.Errorf("%s: %s", what, c.query)
		}
		if _ = run(db.From[listRow]()); !strings.HasPrefix(c.query, "INSERT INTO "+quoteIdent(MySQL, listRow{}.TableName())+" (") {
			t.Errorf("%s without Table: %s", what, c.query)
		}
		for name, q := range map[string]Table[listRow]{
			"another name": db.From[listRow]().UseTable("c", "a", "b"),
			"a condition":  q.Eq("name", "a"),
			"an order":     q.OrderBy("name"),
			"a limit":      q.Limit(1),
			"a lock":       q.ForUpdate(),
			"a group":      q.GroupBy("name"),
			"no From":      {},
		} {
			*c = captured{}
			if err := run(q); err == nil || c.query != "" {
				t.Errorf("%s with %s: %v, ran %q", what, name, err, c.query)
			}
		}
	}
}
