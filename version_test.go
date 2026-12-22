package orm

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type versioned struct {
	ID   int64
	Name string
	V    int32 `orm:"lock_version,version"`
}

func (versioned) TableName() string { return "versioned" }

type twoVersions struct {
	ID int64
	A  int `orm:"version"`
	B  int `orm:"version"`
}

func (twoVersions) TableName() string { return "x" }

type textVersion struct {
	ID int64
	V  string `orm:"version"`
}

func (textVersion) TableName() string { return "x" }

type keyVersion struct {
	ID int64 `orm:"pk,version"`
}

func (keyVersion) TableName() string { return "x" }

type nullVersion struct {
	ID int64
	V  *int `orm:"version"`
}

func (nullVersion) TableName() string { return "x" }

type done struct {
	captured
	rows int64
}

func (d *done) ExecContext(_ context.Context, q string, args ...any) (sql.Result, error) {
	d.query, d.args = q, args
	return result(d.rows), nil
}

type result int64

func (result) LastInsertId() (int64, error)   { return 0, errors.New("none") }
func (r result) RowsAffected() (int64, error) { return int64(r), nil }

func TestVersion(t *testing.T) {
	ctx := context.Background()
	q := &done{rows: 1}
	db := New(q, MySQL)
	v := versioned{ID: 7, Name: "a", V: 3}
	if n, err := Update(ctx, db, &v, All); err != nil || n != 1 || v.V != 4 {
		t.Error(n, err, v)
	}
	if want := "UPDATE `versioned` SET `name` = ?, `lock_version` = `lock_version` + 1 WHERE `id` = ? AND `lock_version` = ?"; q.query != want || !reflect.DeepEqual(q.args, []any{"a", int64(7), int32(3)}) {
		t.Error(q.query, q.args)
	}
	q.rows = 0
	if _, err := Update(ctx, db, &v, "name"); !errors.Is(err, ErrStale) || v.V != 4 {
		t.Error(err, v)
	}
	if _, err := Delete(ctx, db, &v); !errors.Is(err, ErrStale) || !strings.HasSuffix(q.query, "WHERE `id` = ? AND `lock_version` = ?") {
		t.Error(q.query, err)
	}
	if n, err := UpdateWhere[versioned](ctx, db, map[string]any{"name": "b"}, "id > ?", 1); n != 0 || err != nil {
		t.Error(n, err)
	}
	if want := "UPDATE `versioned` SET `name` = ?, `lock_version` = `lock_version` + 1 WHERE id > ?"; q.query != want {
		t.Error(q.query)
	}
	pg := New(q, Postgres)
	for _, c := range []*Conflict{OnConflict().DoUpdateAll(), OnConflict().DoUpdate("name")} {
		if err := Upsert(ctx, pg, &v, c); err != nil || !strings.HasSuffix(q.query, `DO UPDATE SET "name" = EXCLUDED."name", "lock_version" = "versioned"."lock_version" + 1`) {
			t.Error(q.query, err)
		}
	}
	if err := Upsert(ctx, pg, &v, OnConflict().DoNothing()); err != nil || strings.Contains(q.query, "+ 1") {
		t.Error(q.query, err)
	}
	if err := Upsert(ctx, db, &v, OnConflict().DoUpdateAll()); err != nil || !strings.HasSuffix(q.query, "`name` = goichi_new.`name`, `lock_version` = `versioned`.`lock_version` + 1") {
		t.Error(q.query, err)
	}
	q.query = ""
	if _, err := Update(ctx, db, &v, "lock_version"); err == nil {
		t.Error("Update set the version")
	}
	if _, err := UpdateWhere[versioned](ctx, db, map[string]any{"lock_version": 1}, "1 = 1"); err == nil {
		t.Error("UpdateWhere set the version")
	}
	if err := Upsert(ctx, db, &v, OnConflict().DoUpdate("lock_version")); err == nil {
		t.Error("Upsert set the version")
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[twoVersions](), reflect.TypeFor[textVersion](), reflect.TypeFor[keyVersion](), reflect.TypeFor[nullVersion]()} {
		if _, err := modelOf(typ); err == nil || !strings.Contains(err.Error(), "version") {
			t.Errorf("%s: %v", typ, err)
		}
	}
	if q.query != "" {
		t.Error(q.query)
	}
}

func TestVersionStartsAtOne(t *testing.T) {
	ctx := context.Background()
	q := &done{rows: 1}
	db := New(q, MySQL)
	unread := versioned{ID: 7, Name: "a"}
	if n, err := Update(ctx, db, &unread, "name"); n != 0 || !errors.Is(err, ErrStale) || unread.V != 0 || q.query != "" {
		t.Error(n, err, unread, q.query)
	}
	if n, err := Delete(ctx, db, &unread); n != 0 || !errors.Is(err, ErrStale) || q.query != "" {
		t.Error(n, err, q.query)
	}
	one := versioned{ID: 7}
	if err := Insert(ctx, db, &one); err != nil || one.V != 1 {
		t.Error(err, one)
	}
	restored := versioned{ID: 7, V: 5}
	if err := Insert(ctx, db, &restored); err != nil || restored.V != 5 {
		t.Error(err, restored)
	}
	many := []versioned{{ID: 1}, {ID: 2}}
	if err := InsertAll(ctx, db.With(noBegin{q}), many); err != nil || many[1].V != 1 {
		t.Error(err, many)
	}
	up := versioned{ID: 7}
	if err := Upsert(ctx, db, &up, OnConflict().DoUpdateAll()); err != nil || up.V != 1 {
		t.Error(err, up)
	}
}

func TestRepeats(t *testing.T) {
	var got []Repeat
	q := &done{rows: 1}
	db := New(q, MySQL, OnRepeat(3, func(r Repeat) { got = append(got, r) }))
	loop := func(ctx context.Context, n int) {
		for i := range n {
			_, _ = Get[string](ctx, db, "SELECT name FROM t WHERE id = ?", i)
		}
	}
	loop(context.Background(), 10)
	ctx := WatchRepeats(context.Background())
	loop(ctx, 2)
	if len(got) != 0 {
		t.Error(got)
	}
	loop(ctx, 5)
	if len(got) != 1 || got[0] != (Repeat{"SELECT name FROM t WHERE id = ?", 3}) {
		t.Error(got)
	}
	loop(WatchRepeats(ctx), 3)
	if len(got) != 2 {
		t.Error("a new request is counted with the old one:", got)
	}
	got = nil
	for range 5 {
		_ = db.With(noBegin{q}).Tx(ctx, func(*DB) error { return nil })
	}
	_ = InsertAll(ctx, db.With(noBegin{q}), make([]versioned, 5*maxParams/3))
	many := make([]versioned, 5*maxParams/3)
	for i := range many {
		many[i].ID = int64(i + 1)
	}
	_ = UpsertAll(ctx, db.With(noBegin{q}), many, OnConflict().DoUpdateAll())
	if len(got) != 0 {
		t.Errorf("%d reported for savepoints or a split InsertAll: %s", len(got), got[0].SQL[:40])
	}
	for range 3 {
		_ = InsertAll(ctx, db, []versioned{{Name: "a"}})
	}
	if len(got) != 1 {
		t.Error("InsertAll in a loop:", got)
	}
	w := ctx.Value(repeatKey{}).(*watched)
	for i := range 2 * maxWatched {
		_, _ = db.Exec(ctx, Unsafe("SELECT "+strings.Repeat("1", i%7+1)+" /* "+strings.Repeat("x", i)+" */"))
	}
	if len(w.counts) > maxWatched {
		t.Error(len(w.counts))
	}
	defer func() {
		if recover() == nil {
			t.Error("a limit of 1")
		}
	}()
	OnRepeat(1, nil)
}

type noBegin struct{ Querier }

type wideRow struct {
	Hospcode            string `orm:"pk"`
	VisitNumber         int64  `orm:"pk"`
	PatientName         string
	DiagnosisCode       string
	DiagnosisText       string
	AttendingDoctorName string
	WardName            string
	BedNumber           int
	AdmittedFrom        string
	DischargeStatusCode string
	RemarkForNextVisit  string
	LastChangedBy       string
	V                   int64 `orm:"row_version_number,version"`
}

func (wideRow) TableName() string { return "inpatient_visit_summary_table" }

type evenRow struct {
	C01 int64 `orm:"c01,pk"`
	C02 int64 `orm:"c02,pk"`
	C03 string
	C04 string
	C05 string
	C06 string
	C07 string
	C08 string
	C09 string
	C10 string
	C11 string
	C12 string
}

func (evenRow) TableName() string { return "t" }

func TestUpdateAndDeleteSQLFitsItsBuffer(t *testing.T) {
	check := func(t *testing.T, m *model, d Dialect, q string) {
		t.Helper()
		n := strings.Count(q, " = ")
		if m.version >= 0 {
			n -= 2
		}
		if size := m.sqlSize(d, n); len(q) > size {
			t.Errorf("%d bytes of SQL in a buffer of %d: %s", len(q), size, q)
		}
	}
	for _, d := range []Dialect{Postgres, MySQL} {
		q := &done{rows: 1}
		db := New(q, d)
		ctx := context.Background()
		w := wideRow{Hospcode: "10669", VisitNumber: 1, V: 1}
		m, _ := modelOf(reflect.TypeFor[wideRow]())
		if _, err := Update(ctx, db, &w, All); err != nil {
			t.Fatal(err)
		}
		check(t, m, d, q.query)
		if _, err := Update(ctx, db, &w, "ward_name"); err != nil {
			t.Fatal(err)
		}
		check(t, m, d, q.query)
		if _, err := Delete(ctx, db, &w); err != nil {
			t.Fatal(err)
		}
		check(t, m, d, q.query)
		e := evenRow{C01: 1, C02: 2}
		me, _ := modelOf(reflect.TypeFor[evenRow]())
		if _, err := Update(ctx, db, &e, All); err != nil {
			t.Fatal(err)
		}
		check(t, me, d, q.query)
		v := versioned{ID: 1, Name: "a", V: 1}
		mv, _ := modelOf(reflect.TypeFor[versioned]())
		if _, err := Update(ctx, db, &v, "name"); err != nil {
			t.Fatal(err)
		}
		check(t, mv, d, q.query)
	}
}
