package orm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"
	"uuid"
)

type audit struct {
	CreatedAt time.Time
	UpdatedBy string `db:"updated_by"`
}

type user struct {
	ID       int64
	UserName string `db:"name"`
	HN       string `orm:"hn_code,notnull" gorm:"column:hn_code;not null"`
	Email    sql.NullString
	Ignored  string `db:"-"`
	Skipped  string `orm:"-" gorm:"-"`
	Migrated string `orm:"migrated" gorm:"-:migration"`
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

// The memory of sql.RawBytes is the driver's: a row would change when the next is read.
func TestRawBytesRefused(t *testing.T) {
	ctx := context.Background()
	type row struct{ Name sql.RawBytes }
	type outer struct{ row }
	type pointer struct{ Name *sql.RawBytes }
	for what, read := range map[string]func(*DB) error{
		"a value":    func(db *DB) error { return second(Select[sql.RawBytes](ctx, db, "SELECT name FROM t")) },
		"a pointer":  func(db *DB) error { return second(Select[*sql.RawBytes](ctx, db, "SELECT name FROM t")) },
		"a field":    func(db *DB) error { return second(Select[row](ctx, db, "SELECT name FROM t")) },
		"an inner":   func(db *DB) error { return second(Select[outer](ctx, db, "SELECT name FROM t")) },
		"a pointer ": func(db *DB) error { return second(Get[pointer](ctx, db, "SELECT name FROM t")) },
	} {
		db := mapDB(t, &mapDriver{cols: []string{"name"}, types: []string{"TEXT"}, rows: [][]driver.Value{{[]byte("a")}, {[]byte("b")}}})
		if err := read(db); err == nil || !strings.Contains(err.Error(), "use []byte") {
			t.Errorf("%s: %v", what, err)
		}
	}
	db := mapDB(t, &mapDriver{cols: []string{"name"}, types: []string{"TEXT"}, rows: [][]driver.Value{{[]byte("a")}, {[]byte("b")}}})
	if got, err := Select[[]byte](ctx, db, "SELECT name FROM t"); err != nil || len(got) != 2 || string(got[0]) != "a" {
		t.Errorf("[]byte: %q %v", got, err)
	}
}

func TestPointerToOneValue(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, time.December, 25, 8, 30, 0, 0, time.UTC)
	db := mapDB(t, &mapDriver{cols: []string{"x"}, types: []string{"DATETIME"}, rows: [][]driver.Value{{nil}, {at}}})
	if got, err := Select[*time.Time](ctx, db, "SELECT seen FROM visits"); err != nil || len(got) != 2 || got[0] != nil || got[1] == nil || !got[1].Equal(at) {
		t.Errorf("times: %v %v", got, err)
	}
	db = mapDB(t, &mapDriver{cols: []string{"x"}, types: []string{"DATE"}, rows: [][]driver.Value{{nil}, {at.Truncate(24 * time.Hour)}}})
	if got, err := Select[*Date](ctx, db, "SELECT born FROM patients"); err != nil || len(got) != 2 || got[0] != nil || got[1] == nil || *got[1] != NewDate(2026, time.December, 25) {
		t.Errorf("dates: %v %v", got, err)
	}
	for what, err := range map[string]error{
		"string":          second(Select[string](ctx, db, "SELECT x FROM t")),
		"bool":            second(Select[bool](ctx, db, "SELECT x FROM t")),
		"time.Time":       second(Select[time.Time](ctx, db, "SELECT x FROM t")),
		"uuid.UUID":       second(Select[uuid.UUID](ctx, db, "SELECT x FROM t")),
		"json.RawMessage": second(Select[json.RawMessage](ctx, db, "SELECT x FROM t")),
	} {
		if err == nil || !strings.Contains(err.Error(), "read it into a pointer") {
			t.Errorf("a NULL read into a %s: %v", what, err)
		}
	}
	db = mapDB(t, &mapDriver{cols: []string{"x"}, types: []string{"VARCHAR"}, rows: [][]driver.Value{{[]byte("2026-12-25 08:30:00")}}})
	if _, err := Get[*time.Time](ctx, db, "SELECT COALESCE(seen, ?) FROM visits", at); err == nil || !strings.Contains(err.Error(), "AS DATETIME(6)") {
		t.Errorf("a time that comes as text: %v", err)
	}
}

func TestScannerStaysOneSizeClass(t *testing.T) {
	if n := unsafe.Sizeof(scanner{}); n > 64 {
		t.Fatalf("scanner is %d bytes; every query allocates one, so state only map or JSON reads use belongs in scanMore", n)
	}
}
