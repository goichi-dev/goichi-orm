package itest

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

// TestNull reads a NULL of every type: into a pointer it is nil, and into what cannot
// hold it the error says what to do, whatever words the driver has for it.
func TestNull(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		if d == orm.Postgres {
			checkNulls(t, db, "text", "bigint", "timestamptz", "date", "time", "uuid", "jsonb")
			return
		}
		checkNulls(t, db, "CHAR(20)", "SIGNED", "DATETIME", "DATE", "TIME", "CHAR(36)", "CHAR(20)")
	})
}

func TestNullSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	checkNulls(t, db, "TEXT", "INTEGER", "TEXT", "TEXT", "TEXT", "TEXT", "TEXT")
}

func TestNullD1(t *testing.T) {
	db, _ := openD1(t)
	checkNulls(t, db, "TEXT", "INTEGER", "TEXT", "TEXT", "TEXT", "TEXT", "TEXT")
}

func checkNulls(t *testing.T, db *orm.DB, text, number, at, day, clock, id, js string) {
	readNull[string](t, db, text)
	readNull[int64](t, db, number)
	readNull[uint8](t, db, number)
	readNull[float64](t, db, number)
	readNull[bool](t, db, number)
	readNull[time.Time](t, db, at)
	readNull[orm.Date](t, db, day)
	readNull[orm.TimeOfDay](t, db, clock)
	readNull[uuid.UUID](t, db, id)
	readNull[orm.JSON[[]string]](t, db, js)
	readNull[json.RawMessage](t, db, js)
}

func readNull[T any](t *testing.T, db *orm.DB, typ string) {
	t.Helper()
	type field struct{ X T }
	type pointer struct{ X *T }
	ctx, q := context.Background(), orm.Unsafe("SELECT CAST(NULL AS "+typ+") AS x")
	_, one := orm.Get[T](ctx, db, q)
	_, inStruct := orm.Get[field](ctx, db, q)
	for _, err := range []error{one, inStruct} {
		if err == nil || !strings.Contains(err.Error(), "read it into a pointer") && !strings.Contains(err.Error(), "; use *") {
			t.Errorf("a NULL %s read into a %T: %v", typ, *new(T), err)
		}
	}
	if v, err := orm.Get[*T](ctx, db, q); v != nil || err != nil {
		t.Errorf("a NULL %s read into a *%T: %v %v", typ, *new(T), v, err)
	}
	if v, err := orm.Get[pointer](ctx, db, q); v.X != nil || err != nil {
		t.Errorf("a NULL %s read into a field *%T: %v %v", typ, *new(T), v.X, err)
	}
}
