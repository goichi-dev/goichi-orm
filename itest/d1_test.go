package itest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
	"unicode/utf8"

	orm "github.com/goichi-dev/goichi-orm"
	"modernc.org/sqlite"
)

// likeD1 is SQLite behind the rules measured on D1 in wrangler dev: numbers pass
// through JavaScript, 100 values a statement, no transactions, errors as text.
type likeD1 struct{ dsn string }

func (d likeD1) Connect(context.Context) (driver.Conn, error) {
	c, err := (&sqlite.Driver{}).Open(d.dsn)
	return d1Conn{c}, err
}

func (d likeD1) Driver() driver.Driver { return nil }

type d1Conn struct{ driver.Conn }

func (d1Conn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return nil, errors.New("d1: transaction is not currently supported")
}

func d1Args(q string, args []driver.NamedValue) ([]driver.NamedValue, error) {
	for _, word := range []string{"BEGIN", "SAVEPOINT", "COMMIT"} {
		if strings.HasPrefix(q, word) {
			return nil, errors.New("D1_ERROR: To execute a transaction, please use the state.storage.transaction()")
		}
	}
	if len(args) > 100 {
		return nil, errors.New("D1_ERROR: too many SQL variables: SQLITE_ERROR")
	}
	out := make([]driver.NamedValue, len(args))
	for i, a := range args {
		switch v := a.Value.(type) {
		case int64:
			a.Value = float64(v)
		case bool:
			a.Value = float64(map[bool]int{true: 1}[v])
		case string:
			a.Value = strings.ToValidUTF8(v, "\uFFFD")
		case []byte:
			a.Value = append([]byte{}, v...)
		case time.Time:
			panic("ValueOf: invalid value")
		}
		out[i] = a
	}
	return out, nil
}

func d1Text(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.TrimPrefix(err.Error(), "constraint failed: ")
	if i := strings.LastIndex(msg, " ("); i > 0 {
		msg = msg[:i]
	}
	return errors.New("failed on promise: Error: D1_ERROR: " + msg + ": SQLITE_CONSTRAINT (extended: SQLITE_CONSTRAINT_X)")
}

func (c d1Conn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	args, err := d1Args(q, args)
	if err != nil {
		return nil, err
	}
	res, err := c.Conn.(driver.ExecerContext).ExecContext(ctx, q, args)
	return res, d1Text(err)
}

func (c d1Conn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	args, err := d1Args(q, args)
	if err != nil {
		return nil, err
	}
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, q, args)
	if err != nil {
		return nil, d1Text(err)
	}
	return d1Rows{rows}, nil
}

type d1Rows struct{ driver.Rows }

func (r d1Rows) Next(dest []driver.Value) error {
	if err := r.Rows.Next(dest); err != nil {
		return err
	}
	for i, v := range dest {
		f, ok := v.(float64)
		if n, isInt := v.(int64); isInt {
			f, ok = float64(n), true
		}
		switch {
		case ok && math.IsInf(f, 0):
			dest[i] = nil
		case ok && f == math.Trunc(f):
			dest[i] = int64(f)
		}
	}
	return nil
}

func openD1(t *testing.T, opts ...orm.Option) (*orm.DB, *sql.DB) {
	t.Helper()
	sqlDB := sql.OpenDB(likeD1{"file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "d1.db")) + "?_pragma=foreign_keys(1)"})
	t.Cleanup(func() { sqlDB.Close() })
	return orm.New(sqlDB, orm.D1, opts...), sqlDB
}

func createD1(t *testing.T, db *orm.DB, models ...any) {
	t.Helper()
	ctx := context.Background()
	plan, err := orm.AutoMigratePlan(ctx, db, models...)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range plan {
		if _, err := db.Exec(ctx, orm.Unsafe(q)); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if err := orm.Check(ctx, db, models...); err != nil {
		t.Fatalf("Check after Draft: %v", err)
	}
}

type d1Item struct {
	ID    int64
	Code  string `orm:"unique"`
	N     int64
	Price float64
	Blob  []byte
	Note  *string
	OK    bool
	At    time.Time
	Kind  string            `orm:"omitzero,default='new'"`
	Tags  []string          `orm:"json"`
	Extra sql.Null[float64] `orm:"check=extra <> 13"`
}

func (d1Item) TableName() string { return "d1_items" }

func d1Items(n int) []d1Item {
	note := "ก\x00\"'\\\u2028<&>"
	rows := make([]d1Item, n)
	for i := range rows {
		rows[i] = d1Item{Code: fmt.Sprintf("c%04d", i), N: int64(i) - 5, Price: float64(i) / 7, Blob: []byte{0, byte(i), 255}, OK: i%2 == 0,
			At: time.Date(2026, 12, 23, 1, 2, 3, i*1000, time.UTC), Kind: "k", Tags: []string{"a\"b", "ข"}}
		if i%3 == 0 {
			rows[i].Note = &note
			rows[i].Blob = nil
		}
	}
	rows[0].N, rows[n-1].N = 1<<53-1, -(1<<53 - 1)
	return rows
}

func TestD1InsertAll(t *testing.T) {
	ctx := context.Background()
	sent := 0
	db, _ := openD1(t, orm.OnQuery(func(orm.Query) { sent++ }))
	mustExec(t, db, "CREATE TABLE d1_items (id INTEGER PRIMARY KEY AUTOINCREMENT, code TEXT NOT NULL UNIQUE, n INTEGER NOT NULL, price REAL NOT NULL, blob BLOB, note TEXT, ok INTEGER NOT NULL, at TEXT NOT NULL, kind TEXT NOT NULL DEFAULT 'new', tags TEXT NOT NULL, extra REAL CHECK (extra <> 13)) STRICT")
	for _, n := range []int{2, 300} {
		mustExec(t, db, "DELETE FROM d1_items")
		rows := d1Items(n)
		sent = 0
		if err := orm.InsertAll(ctx, db, rows); err != nil || sent != 1 {
			t.Fatalf("%d rows in %d statements: %v", n, sent, err)
		}
		back, err := orm.Select[d1Item](ctx, db, "SELECT * FROM d1_items ORDER BY id")
		if err != nil || len(back) != n {
			t.Fatalf("%d rows, %v", len(back), err)
		}
		for i := range rows {
			back[i].ID = 0
			if got, want := fmt.Sprintf("%#v %v", back[i], deref(back[i].Note)), fmt.Sprintf("%#v %v", rows[i], deref(rows[i].Note)); stripPtr(got) != stripPtr(want) {
				t.Fatalf("row %d of %d:\n got %s\nwant %s", i, n, got, want)
			}
		}
	}

	rows := d1Items(50)
	for i := range rows {
		rows[i].Code = fmt.Sprintf("x%d", i)
	}
	rows[49].Code = "c0007"
	if err := orm.InsertAll(ctx, db, rows); !errors.Is(err, orm.ErrDuplicate) || orm.Constraint(err) != "d1_items.code" {
		t.Fatalf("duplicate: %v, %q", err, orm.Constraint(err))
	}
	if n := count(t, db, "d1_items"); n != 300 {
		t.Fatalf("a failed InsertAll left rows: %d", n)
	}
	for i := range rows {
		rows[i].Code = fmt.Sprintf("c%04d", i+280)
		rows[i].N = 100000
	}
	if err := orm.UpsertAll(ctx, db, rows, orm.OnConflict("code").DoUpdate("n")); err != nil {
		t.Fatal(err)
	}
	if n, err := orm.Get[int](ctx, db, "SELECT COUNT(*) FROM d1_items WHERE n = 100000"); err != nil || n != 50 || count(t, db, "d1_items") != 330 {
		t.Fatalf("upsert: %d %v", n, err)
	}

	for name, change := range map[string]func(*d1Item){
		"DEFAULT": func(v *d1Item) { v.Kind = "" },
		"2^53":    func(v *d1Item) { v.N = 1 << 53 },
		"finite":  func(v *d1Item) { v.Price = math.Inf(1) },
		"UTF-8":   func(v *d1Item) { v.Code = "a\xff" },
		"bytes":   func(v *d1Item) { v.Code = strings.Repeat("x", 2_000_000) },
	} {
		for _, n := range []int{50, 2} {
			if name == "bytes" && n == 2 {
				continue
			}
			rows := d1Items(n)
			change(&rows[n-1])
			if n == 2 && name == "DEFAULT" {
				rows = append(rows, d1Items(50)[2:]...)
			}
			if err := orm.InsertAll(ctx, db, rows); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("%s in one of %d rows: %v", name, n, err)
			}
		}
	}
	if n := count(t, db, "d1_items"); n != 330 {
		t.Fatalf("refused rows were written: %d", n)
	}
}

func deref(s *string) string {
	if s == nil {
		return "nil"
	}
	return *s
}

func stripPtr(s string) string {
	i := strings.Index(s, "Note:")
	return s[:i] + s[i+strings.Index(s[i:], ", "):]
}

type d1Key struct {
	ID   int64
	Name string `orm:"unique"`
}

func (d1Key) TableName() string { return "d1_keys" }

type d1Child struct {
	ID    int64
	KeyID int64 `orm:"references=d1_keys.id"`
	Seq   int64 `orm:"version"`
}

func (d1Child) TableName() string { return "d1_children" }

func TestD1Everyday(t *testing.T) {
	ctx := context.Background()
	db, sqlDB := openD1(t)
	createD1(t, db, d1Key{}, d1Child{})
	k := d1Key{Name: "a"}
	if err := orm.Insert(ctx, db, &k); err != nil || k.ID != 1 {
		t.Fatalf("%+v %v", k, err)
	}
	if err := orm.Insert(ctx, db, &d1Key{Name: "a"}); !errors.Is(err, orm.ErrDuplicate) || orm.Constraint(err) != "d1_keys.name" {
		t.Fatalf("duplicate: %v %q", err, orm.Constraint(err))
	}
	if err := orm.Insert(ctx, db, &d1Child{KeyID: 99}); !errors.Is(err, orm.ErrForeignKey) || orm.Constraint(err) != "" {
		t.Fatalf("foreign key: %v", err)
	}
	c := d1Child{KeyID: 1}
	if err := orm.Insert(ctx, db, &c); err != nil {
		t.Fatal(err)
	}
	old := c
	if _, err := orm.Update(ctx, db, &c, "key_id"); err != nil {
		t.Fatal(err)
	}
	if _, err := orm.Update(ctx, db, &old, "key_id"); !errors.Is(err, orm.ErrStale) {
		t.Fatalf("lost update: %v", err)
	}

	keys := make([]d1Key, 250)
	for i := range keys {
		keys[i] = d1Key{ID: int64(i + 10), Name: fmt.Sprint("n", i)}
	}
	if err := orm.InsertAll(ctx, db, keys); err != nil {
		t.Fatal(err)
	}
	kids := make([]d1Child, 250)
	for i := range kids {
		kids[i].KeyID = keys[i].ID
	}
	if err := orm.InsertAll(ctx, db, kids); err != nil {
		t.Fatal(err)
	}
	id, parent := func(k d1Key) int64 { return k.ID }, func(c d1Child) int64 { return c.KeyID }
	got, err := orm.Related(ctx, db, keys, id, parent, "SELECT * FROM d1_children WHERE seq > ? AND id NOT IN (?) AND key_id IN (?)", 0, []int{7777, 8888})
	if err != nil || len(got) != 250 {
		t.Fatalf("Related: %d keys, %v", len(got), err)
	}
	got, err = orm.Related(ctx, db, keys, id, parent, "SELECT * FROM d1_children WHERE ? AND key_id IN (?)", orm.Where("seq >= ? AND id > ?", 0, 0))
	if err != nil || len(got) != 250 {
		t.Fatalf("Related with a Filter: %d keys, %v", len(got), err)
	}

	ids := make([]int64, 101)
	for i := range ids {
		ids[i] = int64(i)
	}
	if _, err := orm.Select[d1Key](ctx, db, "SELECT * FROM d1_keys WHERE id IN (?)", ids); err == nil || !strings.Contains(err.Error(), "json_each") {
		t.Fatalf("101 values: %v", err)
	}
	if rows, err := orm.Select[d1Key](ctx, db, "SELECT * FROM d1_keys WHERE id IN (SELECT value FROM json_each(?))", orm.NewJSON(ids)); err != nil || len(rows) != 92 {
		t.Fatalf("a list as JSON: %d %v", len(rows), err)
	}

	for what, err := range map[string]error{
		"Tx":              db.Tx(ctx, func(*orm.DB) error { return nil }),
		"TxRetry":         db.TxRetry(ctx, 3, func(*orm.DB) error { return nil }),
		"Tx of a wrapper": db.With(onlyQuerier{sqlDB}).Tx(ctx, func(*orm.DB) error { return nil }),
	} {
		if err == nil || !strings.Contains(err.Error(), "D1 has no transactions") {
			t.Errorf("%s: %v", what, err)
		}
	}
	_, migrate := orm.Migrate(ctx, db, fstest.MapFS{})
	_, status := orm.MigrationStatus(ctx, db, fstest.MapFS{})
	for what, err := range map[string]error{"AutoMigrate": orm.AutoMigrate(ctx, db, d1Key{}), "Migrate": migrate, "MigrationStatus": status} {
		if err == nil || !strings.Contains(err.Error(), "wrangler") {
			t.Errorf("%s: %v", what, err)
		}
	}
}

type onlyQuerier struct{ orm.Querier }

func TestD1Values(t *testing.T) {
	ctx := context.Background()
	db, _ := openD1(t)
	big, u := int64(1<<53), uint64(1<<53)
	var none *int64
	for _, v := range []any{big, -big, &big, u, &u, sql.NullInt64{Int64: big, Valid: true}, sql.Null[uint64]{V: u, Valid: true}, uint64(math.MaxUint64), math.Inf(-1), math.NaN(), "\xff", sql.NullString{String: "\xff", Valid: true}} {
		if got, err := orm.Get[any](ctx, db, "SELECT ? AS v", v); err == nil {
			t.Errorf("%T %v was sent and came back as %v", v, v, got)
		}
	}
	for _, v := range []any{big - 1, 1 - big, u - 1, "ก\x00", 1.5, true, none, []byte{0xff}} {
		if _, err := orm.Get[any](ctx, db, "SELECT ? AS v", v); err != nil {
			t.Errorf("%T %v: %v", v, v, err)
		}
	}
	if empty, err := orm.Get[bool](ctx, db, "SELECT ? IS NULL", []byte(nil)); err != nil || !empty {
		t.Errorf("a nil []byte is not NULL: %v", err)
	}

	type one struct{ V int64 }
	type ptr struct{ V *int64 }
	type null struct{ V sql.Null[int64] }
	type null64 struct{ V sql.NullInt64 }
	type anyV struct{ V any }
	const q = "SELECT 9007199254740993 AS v"
	_, e1 := orm.Get[int64](ctx, db, q)
	_, e2 := orm.Get[one](ctx, db, q)
	_, e3 := orm.Get[*ptr](ctx, db, q)
	_, e4 := orm.Get[null](ctx, db, q)
	_, e5 := orm.Get[null64](ctx, db, q)
	_, e6 := orm.Get[anyV](ctx, db, q)
	_, e7 := orm.Get[map[string]any](ctx, db, q)
	_, e8 := orm.Get[*int64](ctx, db, q)
	_, e9 := orm.Get[uint64](ctx, db, q)
	for i, err := range []error{e1, e2, e3, e4, e5, e6, e7, e8, e9} {
		if err == nil || !strings.Contains(err.Error(), "2^53") {
			t.Errorf("read %d of a rounded integer: %v", i+1, err)
		}
	}
	const far = "SELECT 1e20 AS v"
	_, f1 := orm.Get[float64](ctx, db, far)
	_, f2 := orm.Get[sql.NullFloat64](ctx, db, far)
	_, f3 := orm.Get[map[string]any](ctx, db, far)
	for i, err := range []error{f1, f2, f3} {
		if err == nil || !strings.Contains(err.Error(), "D1 may have changed it") {
			t.Errorf("read %d of a float the driver changes: %v", i+1, err)
		}
	}
	if f, err := orm.Get[float64](ctx, db, "SELECT 1e18"); err != nil || f != 1e18 {
		t.Errorf("a large float: %v %v", f, err)
	}
	if s, err := orm.Get[string](ctx, db, "SELECT CAST(9007199254740993 AS TEXT)"); err != nil || s != "9007199254740993" || !utf8.ValidString(s) {
		t.Errorf("as text: %q %v", s, err)
	}
}
