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

type zeroVisit struct {
	ID     int64
	Ward   string    `orm:"nullzero"`
	Bed    int       `orm:"nullzero,omitzero,default=7"`
	SeenAt time.Time `orm:"nullzero"`
	Code   string    `orm:"nullzero,unique"`
	Note   string
}

func (zeroVisit) TableName() string { return "zero_visits" }

type zeroNumber struct{ units int }

func (z zeroNumber) IsZero() bool { return z.units == 0 }

func TestNullZeroTag(t *testing.T) {
	for name, tt := range map[string]struct {
		v    any
		want string
	}{
		"pk": {struct {
			ID int64 `orm:"pk,nullzero"`
		}{}, "cannot hold"},
		"version": {struct {
			ID, V int64 `orm:"version,nullzero"`
		}{}, "cannot hold"},
		"notnull": {struct {
			ID int64
			A  string `orm:"notnull,nullzero"`
		}{}, "cannot hold"},
		"pointer": {struct {
			ID int64
			A  *string `orm:"nullzero"`
		}{}, "*string can"},
		"bytes": {struct {
			ID int64
			A  []byte `orm:"nullzero"`
		}{}, "[]uint8 can"},
		"sql.Null": {struct {
			ID int64
			A  sql.Null[int] `orm:"nullzero"`
		}{}, "can"},
		"json": {struct {
			ID int64
			A  struct{ B int } `orm:"json,nullzero"`
		}{}, "not for JSON"},
		"orm.JSON": {struct {
			ID int64
			A  JSON[int] `orm:"nullzero"`
		}{}, "not for JSON"},
		"value": {struct {
			ID int64
			A  int `orm:"nullzero=1"`
		}{}, "takes no value"},
	} {
		if err := planFor(reflect.TypeOf(tt.v)).err; err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v, want %q", name, err, tt.want)
		}
	}
	if err := planFor(reflect.TypeFor[struct {
		A string `db:"a,nullzero"`
	}]()).err; err != nil {
		t.Errorf("in a db tag: %v", err)
	}
}

func TestIsZero(t *testing.T) {
	zone := time.FixedZone("x", 25200)
	for _, v := range []any{"", 0, 0.0, false, time.Time{}, time.Time{}.In(zone), Date{}, zeroNumber{}} {
		if !isZero(v) {
			t.Errorf("%#v is not zero", v)
		}
	}
	for _, v := range []any{" ", 1, true, time.Unix(0, 0), zeroNumber{2}} {
		if isZero(v) {
			t.Errorf("%#v is zero", v)
		}
	}
}

func TestNullZeroWrites(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	zero, full, empty := "", "a", 0
	last := func(what, query string, want ...any) {
		t.Helper()
		got := c.args
		if query != "" && !strings.Contains(c.query, query) {
			t.Errorf("%s: %s", what, c.query)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %#v, want %#v", what, got, want)
		}
	}
	_ = Insert(ctx, db, &zeroVisit{ID: 1})
	last("insert", "$2, DEFAULT, $3", int64(1), nil, nil, nil, "")
	_, _ = Update(ctx, db, &zeroVisit{ID: 1}, All)
	last("update", "", nil, nil, nil, nil, "", int64(1))
	for what, tt := range map[string]struct{ v, want any }{
		"text":            {"", nil},
		"a pointer":       {&zero, nil},
		"a full pointer":  {&full, &full},
		"a value":         {"b", "b"},
		"a sql.Null":      {sql.Null[string]{Valid: true}, nil},
		"a NullString":    {sql.NullString{Valid: true}, nil},
		"a full sql.Null": {sql.Null[string]{V: "a", Valid: true}, sql.Null[string]{V: "a", Valid: true}},
		"nil":             {nil, nil},
		"another integer": {int8(0), nil},
		"a zero int":      {&empty, nil},
	} {
		_, _ = UpdateWhere[zeroVisit](ctx, db, map[string]any{"ward": tt.v}, "id = ?", 1)
		last("UpdateWhere with "+what, "", tt.want, 1)
	}
	_, _ = UpdateWhere[zeroVisit](ctx, db, map[string]any{"note": ""}, "id = ?", 1)
	last("a column without the tag", "", "", 1)
}

func TestNullZeroReads(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, time.December, 30, 8, 0, 0, 0, time.UTC)
	type row struct {
		Ward string    `orm:"nullzero"`
		Bed  uint8     `orm:"nullzero"`
		At   time.Time `orm:"nullzero"`
		Note string
	}
	read := func(rows ...[]driver.Value) ([]row, error) {
		db := mapDB(t, &mapDriver{cols: []string{"ward", "bed", "at", "note"}, types: []string{"TEXT", "INT", "DATETIME", "TEXT"}, rows: rows})
		return Select[row](ctx, db, "SELECT ward, bed, at, note FROM v")
	}
	got, err := read([]driver.Value{"a", int64(3), at, "n"}, []driver.Value{nil, nil, nil, "n"}, []driver.Value{[]byte("b"), []byte("4"), at, "n"})
	if want := []row{{"a", 3, at, "n"}, {Note: "n"}, {"b", 4, at, "n"}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v %v", got, err)
	}
	for what, vals := range map[string][]driver.Value{
		"a number too large":   {"a", int64(300), at, "n"},
		"text for a number":    {"a", "x", at, "n"},
		"NULL without the tag": {"a", int64(1), at, nil},
	} {
		if _, err := read(vals); err == nil {
			t.Errorf("%s was read", what)
		} else if what == "NULL without the tag" && !strings.Contains(err.Error(), "nullzero") {
			t.Errorf("the error does not name the tag: %v", err)
		}
	}
}

func TestNullZeroRefusals(t *testing.T) {
	ctx := context.Background()
	db := New(&captured{}, Postgres)
	eq := func(column constSQL, v any) Filter { var f Filter; f.Eq(column, v); return f }
	in := func(v any) Filter { var f Filter; f.In("ward", v); return f }
	notIn := func(v any) Filter { var f Filter; f.NotIn("ward", v); return f }
	notEq := func(v any) Filter { var f Filter; f.NotEq("ward", v); return f }
	gt := func(v any) Filter { var f Filter; f.Gt("bed", v); return f }
	for what, tt := range map[string]struct {
		f       Filter
		refused bool
	}{
		"Eq zero":               {eq("ward", ""), true},
		"Eq a value":            {eq("ward", "a"), false},
		"Eq without the tag":    {eq("note", ""), false},
		"NotEq zero":            {notEq(""), true},
		"In with a zero":        {in([]string{"a", ""}), true},
		"In":                    {in([]string{"a"}), false},
		"NotIn with a zero":     {notIn([]string{""}), true},
		"Gt zero has a meaning": {gt(0), false},
	} {
		_, err := List[zeroVisit](ctx, db, Sort("id", "id"), 5, tt.f)
		if refused := err != nil && strings.Contains(err.Error(), "tagged nullzero"); refused != tt.refused {
			t.Errorf("%s: %v", what, err)
		}
	}
	if _, _, err := pageOrder(reflect.TypeFor[zeroVisit](), Sort("ward", "ward"), nil); err == nil || !strings.Contains(err.Error(), "nullzero") {
		t.Errorf("CursorPage: %v", err)
	}
	p := db.From[joinPerson]().As("p").LeftJoin[joinStay]("s", "s.person_id = p.id")
	if _, err := p.Select[struct {
		ID   int64
		Ward string `orm:"nullzero"`
	}](ctx, "p.id, s.ward"); err != nil && strings.Contains(err.Error(), "cannot hold") {
		t.Errorf("LeftJoin: %v", err)
	}
}

func TestNullZeroUpsertKey(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[zeroVisit]())
	if err != nil {
		t.Fatal(err)
	}
	rows := []reflect.Value{reflect.ValueOf(zeroVisit{ID: 1}), reflect.ValueOf(zeroVisit{ID: 2})}
	target, err := m.conflictTarget(Postgres, OnConflict("code").DoNothing(), rows)
	if err != nil {
		t.Fatalf("two rows without a code are not alike: %v", err)
	}
	if q, args := m.findConflict(Postgres, rows[0], target); !strings.Contains(q, `"code" IS NULL`) || len(args) != 0 {
		t.Errorf("%s %v", q, args)
	}
	rows[0], rows[1] = reflect.ValueOf(zeroVisit{ID: 1, Code: "a"}), reflect.ValueOf(zeroVisit{ID: 2, Code: "a"})
	if _, err := m.conflictTarget(Postgres, OnConflict("code").DoNothing(), rows); err == nil {
		t.Error("two rows with one code")
	}
}

type zeroStay struct {
	ID     int64
	WardID string `orm:"nullzero,references=wards.id,ondelete=setnull"`
}

func (zeroStay) TableName() string { return "zero_stays" }

type zeroKeyed struct {
	ID int64 `orm:"nullzero"`
}

func (zeroKeyed) TableName() string { return "zero_keyed" }

func TestNullZeroKeyByName(t *testing.T) {
	if _, err := modelOf(reflect.TypeFor[zeroKeyed]()); err == nil || !strings.Contains(err.Error(), "zeroKeyed.ID: nullzero") {
		t.Errorf("an ID, which is the key by its name: %v", err)
	}
}

func TestNullZeroForeign(t *testing.T) {
	if _, err := modelOf(reflect.TypeFor[zeroStay]()); err != nil {
		t.Errorf("a nullzero column can be emptied: %v", err)
	}
}

func BenchmarkNullZeroRead(b *testing.B) {
	type plain struct{ A, B string }
	type tagged struct {
		A string `orm:"nullzero"`
		B string `orm:"nullzero"`
	}
	rows := make([][]driver.Value, 100)
	for i := range rows {
		rows[i] = []driver.Value{"a", "b"}
	}
	db := mapDB(b, &mapDriver{cols: []string{"a", "b"}, types: []string{"TEXT", "TEXT"}, rows: rows})
	b.Run("plain", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = Select[plain](context.Background(), db, "SELECT a, b FROM t")
		}
	})
	b.Run("tagged", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = Select[tagged](context.Background(), db, "SELECT a, b FROM t")
		}
	})
}
