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
	Ward   string    `orm:"nullable"`
	Bed    int       `orm:"nullable,omitzero,default=7"`
	Active bool      `orm:"nullable"`
	SeenAt time.Time `orm:"nullable"`
	Code   string    `orm:"nullable,unique"`
}

func (keptVisit) TableName() string { return "kept_visits" }

func TestNullableTag(t *testing.T) {
	for name, tt := range map[string]struct {
		v    any
		want string
	}{
		"pk": {struct {
			ID int64 `orm:"pk,nullable"`
		}{}, "nullable is for a column that can be NULL"},
		"version": {struct {
			ID, V int64 `orm:"version,nullable"`
		}{}, "nullable is for a column that can be NULL"},
		"notnull": {struct {
			ID int64
			A  string `orm:"notnull,nullable"`
		}{}, "nullable is for a column that can be NULL"},
		"pointer": {struct {
			ID int64
			A  *string `orm:"nullable"`
		}{}, "nullable is for a field that cannot be NULL by itself, and *string can"},
		"json": {struct {
			ID int64
			A  struct{ B int } `orm:"json,nullable"`
		}{}, "nullable is not for JSON"},
		"both": {struct {
			ID int64
			A  int `orm:"nullzero,nullable"`
		}{}, "take one of them"},
		"both, turned": {struct {
			ID int64
			A  int `orm:"nullable,nullzero"`
		}{}, "take one of them"},
		"the old name": {struct {
			ID int64
			A  int `orm:"nullread"`
		}{}, "nullread is called nullable"},
		"the old name after a column": {struct {
			ID int64
			A  int `orm:"a,nullread"`
		}{}, "nullread is called nullable"},
		"the old name in db": {struct {
			ID int64
			A  int `db:"a,nullread"`
		}{}, "nullread is called nullable"},
		"value": {struct {
			ID int64
			A  int `orm:"nullable=1"`
		}{}, "takes no value"},
	} {
		if err := planFor(reflect.TypeOf(tt.v)).err; err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v, want %q", name, err, tt.want)
		}
	}
}

type keptKeyed struct {
	ID int64 `orm:"nullable"`
}

func (keptKeyed) TableName() string { return "kept_keyed" }

func TestNullableWrites(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	if _, err := modelOf(reflect.TypeFor[keptKeyed]()); err == nil || !strings.Contains(err.Error(), "keptKeyed.ID: nullable is for") {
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

func TestNullableReads(t *testing.T) {
	type row struct {
		Ward   string    `orm:"nullable"`
		Active bool      `orm:"nullable"`
		At     time.Time `orm:"nullable"`
	}
	at := time.Date(2026, time.December, 30, 8, 0, 0, 0, time.UTC)
	db := mapDB(t, &mapDriver{cols: []string{"ward", "active", "at"}, types: []string{"TEXT", "BOOL", "DATETIME"}, rows: [][]driver.Value{{nil, nil, nil}, {"a", true, at}}})
	got, err := Select[row](context.Background(), db, "SELECT ward, active, at FROM v")
	if want := []row{{}, {"a", true, at}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v %v", got, err)
	}
}

func TestNullableRefusals(t *testing.T) {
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
		if refused := err != nil && strings.Contains(err.Error(), "tagged nullable") && strings.Contains(err.Error(), " IS NULL"); refused != tt.refused {
			t.Errorf("%s: %v", what, err)
		}
	}
	if _, _, err := pageOrder(reflect.TypeFor[keptVisit](), Sort("ward", "ward"), nil); err == nil || !strings.Contains(err.Error(), "nullable") {
		t.Errorf("CursorPage: %v", err)
	}
	p := db.From[joinPerson]().As("p").LeftJoin[joinStay]("s", "s.person_id = p.id")
	if _, err := p.Select[struct {
		ID   int64
		Ward string `orm:"nullable"`
	}](ctx, "p.id, s.ward"); err != nil && strings.Contains(err.Error(), "cannot hold") {
		t.Errorf("LeftJoin: %v", err)
	}
}

func TestTagOptionsInAnyCase(t *testing.T) {
	for lower, upper := range map[string]string{
		"pk":                               "PK",
		"unique":                           "Unique",
		"index":                            "INDEX",
		"omitzero,default=now()":           "OmitZero,Default=now()",
		"nullable":                         "Nullable",
		"nullzero":                         "NullZero",
		"readonly":                         "ReadOnly",
		"notnull,size=20":                  "NotNull,Size=20",
		"type=numeric(10,2)":               "Type=numeric(10,2)",
		"comment='A, b'":                   "Comment='A, b'",
		"oneof=A b":                        "OneOf=A b",
		"check=N > 0":                      "Check=N > 0",
		"references=T.Id,ondelete=setnull": "References=T.Id,OnDelete=SetNull",
		"unique=X_idx:2:desc":              "Unique=X_idx:2:DESC",
		"index=x_idx:gin":                  "Index=x_idx:GIN",
		"Name,nullable":                    "Name,NULLABLE",
	} {
		read := func(tag string) (fieldTag, string) {
			got, err := readTag(reflect.StructField{Name: "Some", Type: reflect.TypeFor[string](), Tag: reflect.StructTag(`orm:"` + tag + `"`)})
			if err != nil {
				return got, strings.ToLower(err.Error())
			}
			return got, ""
		}
		a, errA := read(lower)
		b, errB := read(upper)
		if !reflect.DeepEqual(a, b) || errA != errB {
			t.Errorf("%s: %+v %s, %s: %+v %s", lower, a, errA, upper, b, errB)
		}
	}
	for tag, want := range map[string]string{`db:"Nullable"`: "Nullable", `orm:"Name"`: "Name"} {
		if got, err := readTag(reflect.StructField{Name: "Some", Type: reflect.TypeFor[string](), Tag: reflect.StructTag(tag)}); err != nil || got.name != want || got.nullZero {
			t.Errorf("%s: %+v %v", tag, got, err)
		}
	}
}

type wideStay struct {
	_       struct{} `orm:"Nullable"`
	ID      int64
	Ward    string
	Days    int    `orm:"notnull"`
	Phone   string `orm:"nullzero"`
	Note    *string
	Seen    time.Time
	Doctor  sql.Null[string]
	Version int               `orm:"version"`
	Extra   map[string]string `orm:"json"`
	wideAudit
}

type wideAudit struct {
	Room      string
	CreatedAt time.Time
}

func (wideStay) TableName() string { return "stays" }

type tagStay struct {
	ID      int64
	Ward    string `orm:"nullable"`
	Days    int    `orm:"notnull"`
	Phone   string `orm:"nullzero"`
	Note    *string
	Seen    time.Time `orm:"nullable"`
	Doctor  sql.Null[string]
	Version int               `orm:"version"`
	Extra   map[string]string `orm:"json"`
	tagAudit
}

type tagAudit struct {
	Room      string    `orm:"nullable"`
	CreatedAt time.Time `orm:"nullable"`
}

func (tagStay) TableName() string { return "stays" }

func TestNullableTable(t *testing.T) {
	wide, err := modelOf(reflect.TypeFor[wideStay]())
	if err != nil {
		t.Fatal(err)
	}
	each, err := modelOf(reflect.TypeFor[tagStay]())
	if err != nil {
		t.Fatal(err)
	}
	if len(wide.cols) != len(each.cols) || wide.sel != each.sel || wide.head != each.head {
		t.Fatalf("%v %v", wide.sel, each.sel)
	}
	for i, c := range wide.cols {
		want := each.cols[i].tag
		c.tag.allNull, c.tag.tagged = false, want.tagged
		if !reflect.DeepEqual(c.tag, want) || c.pk != each.cols[i].pk || c.altered != each.cols[i].altered {
			t.Errorf("%s: %+v, want %+v", c.name, c.tag, want)
		}
	}
	a, b := planFor(reflect.TypeFor[wideStay]()), planFor(reflect.TypeFor[tagStay]())
	if a.err != nil || b.err != nil || len(a.fields) != len(b.fields) {
		t.Fatal(a.err, b.err)
	}
	for name, ref := range b.fields {
		if a.fields[name].nullZero != ref.nullZero {
			t.Errorf("reading %s: %v, want %v", name, a.fields[name].nullZero, ref.nullZero)
		}
	}
	for _, d := range []Dialect{Postgres, MySQL, MariaDB, SQLite} {
		for i := range wide.cols {
			x, y := (&draft{d: d}).column(wide, i), (&draft{d: d}).column(each, i)
			if !reflect.DeepEqual(x, y) {
				t.Errorf("%s %s: %+v, want %+v", d, wide.cols[i].name, x, y)
			}
		}
	}
}

func TestNullableTableStaysInItsStruct(t *testing.T) {
	type base struct {
		_    struct{} `orm:"nullable"`
		Ward string
	}
	type row struct {
		base
		Name string
	}
	type keyed struct {
		_    struct{} `orm:"nullable"`
		ID   int64
		Code string `orm:"pk"`
	}
	p := planFor(reflect.TypeFor[row]())
	if p.err != nil || !p.fields["ward"].nullZero || p.fields["name"].nullZero {
		t.Errorf("%+v %v", p.fields, p.err)
	}
	if p := planFor(reflect.TypeFor[keyed]()); p.err != nil || !p.fields["id"].nullZero || p.fields["code"].nullZero {
		t.Errorf("a struct with a key of another name: %+v %v", p.fields, p.err)
	}
	q := New(&captured{}, Postgres).From[wideStay]()
	if _, err := q.Eq("room", "").All(context.Background()); err == nil || !strings.Contains(err.Error(), "nullable as every column of its struct; tag it notnull") {
		t.Errorf("Eq with a zero value: %v", err)
	}
	if _, err := q.Eq("days", 0).All(context.Background()); err != nil && strings.Contains(err.Error(), "nullable") {
		t.Errorf("Eq with a zero value of a notnull column: %v", err)
	}
}

func TestNullableTableTag(t *testing.T) {
	for what, v := range map[string]any{
		"another option": struct {
			_ struct{} `orm:"notnull"`
			A string
		}{},
		"two options": struct {
			_ struct{} `orm:"nullable,size=20"`
			A string
		}{},
		"a typo": struct {
			_ struct{} `orm:"nulable"`
			A string
		}{},
		"nothing": struct {
			_ struct{} `orm:""`
			A string
		}{},
		"in an embedded struct": struct {
			badTable
			B string
		}{},
	} {
		if err := planFor(reflect.TypeOf(v)).err; err == nil || !strings.Contains(err.Error(), "takes nullable alone") {
			t.Errorf("%s: %v", what, err)
		}
	}
	if _, err := modelOf(reflect.TypeFor[badTable]()); err == nil || !strings.Contains(err.Error(), "takes nullable alone") {
		t.Errorf("a model: %v", err)
	}
	type padded struct {
		_ struct{}
		_ int32 `json:"-"`
		A string
	}
	if p := planFor(reflect.TypeFor[padded]()); p.err != nil || p.fields["a"].nullZero || len(p.fields) != 1 {
		t.Errorf("a field _ without an orm tag: %+v %v", p.fields, p.err)
	}
}

type badTable struct {
	_  struct{} `orm:"unique"`
	ID int64
}

func (badTable) TableName() string { return "bad" }
