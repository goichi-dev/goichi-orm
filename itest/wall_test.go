package itest

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type wallRow struct {
	ID        int64        `orm:"pk"`
	At        time.Time    `orm:"type=timestamp(6)"`
	Maybe     *time.Time   `orm:"type=timestamp(6)"`
	Null      sql.NullTime `orm:"type=timestamp(6)"`
	Read      time.Time    `orm:"type=timestamp(6),nullable"`
	Moment    time.Time    `orm:"type=timestamptz(6)"`
	Day       orm.Date
	Stamp     time.Time `orm:"type=timestamp(6),default=LOCALTIMESTAMP"`
	CreatedAt time.Time `orm:"type=timestamp(6)"`
}

func (wallRow) TableName() string { return "orm_wall" }

func TestReadTimestampsIn(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d != orm.Postgres {
			t.Skip("Postgres only")
		}
		ctx := context.Background()
		bangkok, err := time.LoadLocation("Asia/Bangkok")
		if err != nil {
			t.Fatal(err)
		}
		plain, db := orm.New(sqlDB, d), orm.New(sqlDB, d, orm.ReadTimestampsIn(bangkok))
		dropAll(t, db, "orm_wall")
		makeTables(t, db, wallRow{})
		at := time.Date(2026, 12, 31, 0, 30, 15, 123456000, bangkok)
		v := wallRow{ID: 1, At: at, Maybe: &at, Null: sql.NullTime{Time: at, Valid: true}, Read: at, Moment: at, Day: orm.DateOf(at)}
		if err := db.Insert(ctx, &v); err != nil {
			t.Fatal(err)
		}
		if v.Stamp.IsZero() || v.Stamp.Location() != bangkok {
			t.Errorf("the default came back as %v", v.Stamp)
		}
		check := func(what string, r wallRow) {
			t.Helper()
			if !r.At.Equal(at) || !r.Maybe.Equal(at) || !r.Null.Time.Equal(at) || !r.Read.Equal(at) || !r.Moment.Equal(at) || r.Day != orm.DateOf(at) || !r.CreatedAt.Equal(v.CreatedAt) {
				t.Errorf("%s: %+v", what, r)
			}
			if s := r.At.Format(time.RFC3339Nano); s != "2026-12-31T00:30:15.123456+07:00" {
				t.Errorf("%s shows %s", what, s)
			}
		}
		r, err := db.From[wallRow]().Where("at = ?", at).One(ctx)
		if err != nil {
			t.Fatal(err)
		}
		check("One", r)
		for r, err := range orm.Each[wallRow](ctx, db, "SELECT * FROM orm_wall") {
			if err != nil {
				t.Fatal(err)
			}
			check("Each", r)
		}
		if got, err := db.Get[time.Time](ctx, "SELECT at FROM orm_wall"); err != nil || !got.Equal(at) {
			t.Errorf("one value %v %v", got, err)
		}
		if got, err := db.Get[*time.Time](ctx, "SELECT MAX(at) FROM orm_wall"); err != nil || !got.Equal(at) {
			t.Errorf("a pointer %v %v", got, err)
		}
		if got, err := db.Get[*time.Time](ctx, "SELECT MAX(at) FROM orm_wall WHERE id = 9"); err != nil || got != nil {
			t.Errorf("NULL %v %v", got, err)
		}
		if _, err := db.Get[time.Time](ctx, "SELECT MAX(at) FROM orm_wall WHERE id = 9"); err == nil {
			t.Error("NULL into a time.Time is no error")
		}
		m, err := db.Get[map[string]any](ctx, "SELECT id, at, moment FROM orm_wall")
		if err != nil || !m["at"].(time.Time).Equal(at) || !m["moment"].(time.Time).Equal(at) {
			t.Errorf("a map %v %v", m, err)
		}
		for id := int64(2); id <= 9; id++ {
			next := v
			next.ID, next.At = id, at.Add(-time.Duration(id/2)*time.Hour)
			if err := db.Insert(ctx, &next); err != nil {
				t.Fatal(err)
			}
		}
		var ids []int64
		for cursor := ""; ; {
			p := orm.CursorPage[wallRow](orm.Sort("-at", "at"), cursor)
			rows, err := db.From[wallRow]().Sort(p.Order()).Filter(p.After()).Limit(2).All(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range rows {
				ids = append(ids, r.ID)
			}
			if cursor, err = p.Next(rows, 2); err != nil {
				t.Fatal(err)
			}
			if cursor == "" {
				break
			}
		}
		if len(ids) != 9 || ids[0] != 1 {
			t.Errorf("page by page %v", ids)
		}
		mustExec(t, db, "DELETE FROM orm_wall WHERE id > 1")
		if err := db.Tx(ctx, func(tx *orm.DB) error {
			r, err := orm.Find[wallRow](ctx, tx, int64(1))
			check("Tx", r)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if r, err := orm.Find[wallRow](ctx, plain, int64(1)); err != nil || r.At.Equal(at) || r.At.Format("15:04") != "00:30" {
			t.Errorf("without the option %v %v", r.At, err)
		}
		v.At = at.Add(time.Hour)
		if _, err := db.Update(ctx, &v, "at"); err != nil {
			t.Fatal(err)
		}
		if n, err := db.From[wallRow]().Where("at > ?", at).Count(ctx); err != nil || n != 1 {
			t.Errorf("after Update %d %v", n, err)
		}
	})
}

type defaulted struct {
	ID    int64
	Name  string    `orm:"size=40"`
	State string    `orm:"omitzero,default='new',size=10"`
	Level int       `orm:"omitzero,default=3"`
	Note  *string   `orm:"omitzero,default='n',size=10"`
	Kept  string    `orm:"default='x',size=10"`
	At    time.Time `orm:"default=CURRENT_TIMESTAMP"`
}

func (defaulted) TableName() string { return "orm_defaulted" }

// makeDefaulted writes the table by hand for MySQL, which wants CURRENT_TIMESTAMP(6) where SQLite knows no digits.
func makeDefaulted(t *testing.T, db *orm.DB) {
	t.Helper()
	if db.Dialect() != orm.MySQL {
		makeTables(t, db, defaulted{})
		return
	}
	mustExec(t, db, `CREATE TABLE orm_defaulted (id BIGINT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(40) NOT NULL, state VARCHAR(10) NOT NULL DEFAULT 'new',
		level BIGINT NOT NULL DEFAULT 3, note VARCHAR(10) DEFAULT 'n', kept VARCHAR(10) NOT NULL DEFAULT 'x', at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6))`)
}

// TestInsertReadsDefaults compares what Insert leaves in the struct with the row.
func TestInsertReadsDefaults(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_defaulted")
		makeDefaulted(t, db)
		reads := db.Dialect() != orm.MySQL
		insert := func(db *orm.DB, v defaulted) defaulted {
			t.Helper()
			if err := db.Insert(ctx, &v); err != nil {
				t.Fatal(err)
			}
			return v
		}
		at := time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)
		for _, v := range []defaulted{{Name: "a"}, {ID: 50, Name: "b"}, {Name: "c", State: "old"}, {Name: "d", Level: 9, At: at}, {Name: "e", State: "s", Level: 1, At: at, Note: new("m")}} {
			v = insert(db, v)
			row, err := orm.Find[defaulted](ctx, db, v.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !reads {
				continue
			}
			if v.State != row.State || v.Level != row.Level || v.Note == nil || *v.Note != *row.Note || v.Kept != "" || row.Kept != "" || !v.At.Equal(row.At) || v.At.IsZero() {
				t.Errorf("Insert left %+v and the row is %+v", v, row)
			}
		}
		if db.Dialect() == orm.D1 {
			return
		}
		v := defaulted{Name: "z"}
		stop := errors.New("stop")
		if err := db.Tx(ctx, func(tx *orm.DB) error {
			if err := tx.Insert(ctx, &v); err != nil {
				return err
			}
			if reads && (v.State != "new" || v.ID == 0) {
				t.Errorf("in the transaction %+v", v)
			}
			return stop
		}); !errors.Is(err, stop) {
			t.Fatal(err)
		}
		if v != (defaulted{Name: "z"}) {
			t.Errorf("after the rollback %+v", v)
		}
	})
}

func TestGetFirst(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_defaulted")
		makeDefaulted(t, db)
		q := db.From[defaulted]().OrderBy("name DESC")
		if v, err := orm.OrZero(q.Limit(1).Get[string](ctx, "name")); v != "" || err != nil {
			t.Errorf("no row %q %v", v, err)
		}
		for _, name := range []string{"a", "b", "c"} {
			if err := db.Insert(ctx, &defaulted{Name: name}); err != nil {
				t.Fatal(err)
			}
		}
		if v, err := q.Limit(1).Get[string](ctx, "name"); v != "c" || err != nil {
			t.Errorf("the first %q %v", v, err)
		}
		if v, err := q.Limit(1).Offset(2).Get[string](ctx, "name"); v != "a" || err != nil {
			t.Errorf("the third %q %v", v, err)
		}
		if _, err := q.Get[string](ctx, "name"); !errors.Is(err, orm.ErrManyRows) {
			t.Errorf("without Limit %v", err)
		}
		if _, err := orm.OrZero(q.Limit(2).Get[string](ctx, "name")); err == nil {
			t.Error("Limit(2) is no error")
		}
	})
}
