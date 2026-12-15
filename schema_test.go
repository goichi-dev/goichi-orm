package orm

import (
	"database/sql"
	"reflect"
	"testing"
	"time"
)

func TestFieldFits(t *testing.T) {
	cases := []struct {
		v    any
		db   string
		fits bool
	}{
		{int64(0), "bigint", true},
		{int64(0), "integer", true},
		{int32(0), "bigint", false},
		{int16(0), "int", false},
		{int16(0), "smallint", true},
		{int8(0), "tinyint(4)", true},
		{0, "numeric(10,0)", true},
		{0, "numeric(10,2)", false},
		{0, "text", false},
		{0, "interval", false},
		{1.5, "numeric(10,2)", true},
		{1.5, "double precision", true},
		{1.5, "varchar(10)", false},
		{true, "boolean", true},
		{true, "tinyint(1)", true},
		{true, "integer", false},
		{"", "uuid", true},
		{"", "jsonb", true},
		{[]byte(nil), "bytea", true},
		{time.Time{}, "timestamp with time zone", true},
		{time.Time{}, "datetime(6)", true},
		{time.Time{}, "date", true},
		{time.Time{}, "text", false},
		{&time.Time{}, "text", false},
		{sql.NullInt64{}, "text", true},
		{new(int32), "bigint", false},
	}
	for _, c := range cases {
		if got := fieldFits(reflect.TypeOf(c.v), c.db) == ""; got != c.fits {
			t.Errorf("%T into %s: fits=%v, want %v", c.v, c.db, got, c.fits)
		}
	}
}

func TestCanHoldNull(t *testing.T) {
	for v, want := range map[any]bool{"": false, 0: false, time.Time{}: false, new(string): true, sql.NullString{}: true, sql.Null[int]{}: true} {
		if got := canHoldNull(reflect.TypeOf(v)); got != want {
			t.Errorf("%T: %v", v, got)
		}
	}
	if !canHoldNull(reflect.TypeFor[[]byte]()) {
		t.Error("[]byte")
	}
}
