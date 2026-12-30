package orm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"reflect"
	"strings"
	"testing"
	"time"
)

type keptVisit struct {
	ID     int64
	Ward   string    `orm:"nullread"`
	Bed    int       `orm:"nullread,omitzero,default=7"`
	Active bool      `orm:"nullread"`
	SeenAt time.Time `orm:"nullread"`
	Code   string    `orm:"nullread,unique"`
}

func (keptVisit) TableName() string { return "kept_visits" }

func TestNullReadTag(t *testing.T) {
	for name, tt := range map[string]struct {
		v    any
		want string
	}{
		"pk": {struct {
			ID int64 `orm:"pk,nullread"`
		}{}, "nullread is for a column that can be NULL"},
		"version": {struct {
			ID, V int64 `orm:"version,nullread"`
		}{}, "nullread is for a column that can be NULL"},
		"notnull": {struct {
			ID int64
			A  string `orm:"notnull,nullread"`
		}{}, "nullread is for a column that can be NULL"},
		"pointer": {struct {
			ID int64
			A  *string `orm:"nullread"`
		}{}, "nullread is for a field that cannot be NULL by itself, and *string can"},
		"json": {struct {
			ID int64
			A  struct{ B int } `orm:"json,nullread"`
		}{}, "nullread is not for JSON"},
		"both": {struct {
			ID int64
			A  int `orm:"nullzero,nullread"`
		}{}, "take one of them"},
		"both, turned": {struct {
			ID int64
			A  int `orm:"nullread,nullzero"`
		}{}, "take one of them"},
		"value": {struct {
			ID int64
			A  int `orm:"nullread=1"`
		}{}, "takes no value"},
	} {
		if err := planFor(reflect.TypeOf(tt.v)).err; err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v, want %q", name, err, tt.want)
		}
	}
}

type keptKeyed struct {
	ID int64 `orm:"nullread"`
}

func (keptKeyed) TableName() string { return "kept_keyed" }

func TestNullReadWrites(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	if _, err := modelOf(reflect.TypeFor[keptKeyed]()); err == nil || !strings.Contains(err.Error(), "keptKeyed.ID: nullread is for") {
		t.Errorf("a key by its name: %v", err)
	}
	_ = Insert(ctx, db, &keptVisit{ID: 1})
	if want := []any{int64(1), "", false, time.Time{}, ""}; !strings.Contains(c.query, "$2, DEFAULT, $3") || !reflect.DeepEqual(c.args, want) {
		t.Errorf("insert: %s %#v", c.query, c.args)
	}
	_, _ = Update(ctx, db, &keptVisit{ID: 1}, All)
	if want := []any{"", 0, false, time.Time{}, "", int64(1)}; !reflect.DeepEqual(c.args, want) {
		t.Errorf("update: %#v", c.args)
	}
	empty := ""
	for what, v := range map[string]any{"text": "", "a pointer": &empty, "a sql.Null": sql.Null[string]{Valid: true}, "nil": nil} {
		_, _ = UpdateWhere[keptVisit](ctx, db, map[string]any{"ward": v}, "id = ?", 1)
		if !reflect.DeepEqual(c.args, []any{v, 1}) {
			t.Errorf("UpdateWhere with %s: %#v", what, c.args)
		}
	}
	m, err := modelOf(reflect.TypeFor[keptVisit]())
	if err != nil {
		t.Fatal(err)
	}
	rows := []reflect.Value{reflect.ValueOf(keptVisit{ID: 1}), reflect.ValueOf(keptVisit{ID: 2})}
	if _, err := m.conflictTarget(Postgres, OnConflict("code").DoNothing(), rows); err == nil {
		t.Error("two rows with an empty code are one key, as it is not NULL")
	}
	target, err := m.conflictTarget(Postgres, OnConflict("code").DoNothing(), rows[:1])
	if err != nil {
		t.Fatal(err)
	}
	if q, args := m.findConflict(Postgres, rows[0], target); strings.Contains(q, "IS NULL") || !reflect.DeepEqual(args, []any{""}) {
		t.Errorf("%s %v", q, args)
	}
}

func TestNullReadReads(t *testing.T) {
	type row struct {
		Ward   string    `orm:"nullread"`
		Active bool      `orm:"nullread"`
		At     time.Time `orm:"nullread"`
	}
	at := time.Date(2026, time.December, 30, 8, 0, 0, 0, time.UTC)
	db := mapDB(t, &mapDriver{cols: []string{"ward", "active", "at"}, types: []string{"TEXT", "BOOL", "DATETIME"}, rows: [][]driver.Value{{nil, nil, nil}, {"a", true, at}}})
	got, err := Select[row](context.Background(), db, "SELECT ward, active, at FROM v")
	if want := []row{{}, {"a", true, at}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v %v", got, err)
	}
}

func TestNullReadRefusals(t *testing.T) {
	ctx := context.Background()
	db := New(&captured{}, Postgres)
	q := db.From[keptVisit]()
	for what, tt := range map[string]struct {
		q       Table[keptVisit]
		refused bool
	}{
		"Eq zero":           {q.Eq("active", false), true},
		"Eq a value":        {q.Eq("active", true), false},
		"NotEq zero":        {q.NotEq("ward", ""), true},
		"In with a zero":    {q.In("ward", []string{"a", ""}), true},
		"NotIn with a zero": {q.NotIn("ward", []string{""}), true},
		"Where":             {q.Where("active = ?", false), false},
	} {
		_, err := tt.q.All(ctx)
		if refused := err != nil && strings.Contains(err.Error(), "tagged nullread") && strings.Contains(err.Error(), " IS NULL"); refused != tt.refused {
			t.Errorf("%s: %v", what, err)
		}
	}
	if _, _, err := pageOrder(reflect.TypeFor[keptVisit](), Sort("ward", "ward"), nil); err == nil || !strings.Contains(err.Error(), "nullread") {
		t.Errorf("Keyset: %v", err)
	}
	p := db.From[joinPerson]().As("p").LeftJoin[joinStay]("s", "s.person_id = p.id")
	if _, err := p.Select[struct {
		ID   int64
		Ward string `orm:"nullread"`
	}](ctx, "p.id, s.ward"); err != nil && strings.Contains(err.Error(), "cannot hold") {
		t.Errorf("LeftJoin: %v", err)
	}
}
