package orm

import (
	"database/sql"
	"reflect"
	"testing"
	"time"
	"unsafe"
)

type audit struct {
	CreatedAt time.Time
	UpdatedBy string `db:"updated_by"`
}

type user struct {
	ID       int64
	UserName string `db:"name"`
	HN       string `gorm:"column:hn_code;not null"`
	Email    sql.NullString
	Ignored  string `db:"-"`
	Skipped  string `gorm:"-"`
	Migrated string `gorm:"-:migration"`
	secret   string
	audit
}

type clash struct {
	A string `db:"x"`
	B string `db:"X"`
}

func TestSnakeCase(t *testing.T) {
	for in, want := range map[string]string{
		"ID": "id", "UserID": "user_id", "HTTPCode": "http_code", "CreatedAt": "created_at",
		"Address1": "address1", "V2Name": "v2_name", "Hospcode": "hospcode", "PID": "pid",
	} {
		if got := snakeCase(in); got != want {
			t.Errorf("snakeCase(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPlan(t *testing.T) {
	p := planFor(reflect.TypeFor[user]())
	if p.scalar {
		t.Fatal("struct read as a scalar")
	}
	want := map[string][]int{
		"id": {0}, "name": {1}, "hn_code": {2}, "email": {3}, "migrated": {6},
		"created_at": {8, 0}, "updated_by": {8, 1},
	}
	if _, ok := p.fields["secret"]; ok || (user{secret: "s"}).secret == "" {
		t.Error("unexported field mapped")
	}
	if len(p.fields) != len(want) {
		t.Errorf("fields %v, want %v", p.fields, want)
	}
	for col, index := range want {
		if got := p.fields[col]; !reflect.DeepEqual(got.index, index) {
			t.Errorf("column %s -> %v, want %v", col, got.index, index)
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[int64](), reflect.TypeFor[string](), reflect.TypeFor[time.Time](),
		reflect.TypeFor[sql.NullInt64](), reflect.TypeFor[[]byte](),
	} {
		if !planFor(typ).scalar {
			t.Errorf("%s not read as a scalar", typ)
		}
	}
	if pp := planFor(reflect.TypeFor[*user]()); pp.scalar || !pp.ptr {
		t.Error("*user is not a struct pointer plan")
	}
	if !planFor(reflect.TypeFor[clash]()).fields["x"].ambiguous {
		t.Error("two fields for one column are not ambiguous")
	}
}

func TestScannerStaysOneSizeClass(t *testing.T) {
	if n := unsafe.Sizeof(scanner{}); n > 64 {
		t.Fatalf("scanner is %d bytes; every query allocates one, so state only map or JSON reads use belongs in scanMore", n)
	}
}
