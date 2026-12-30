package itest

import (
	"database/sql"
	"errors"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type lateChild struct {
	ID       int64
	ParentID int64
	State    string `orm:"omitzero,default='new'"`
}

func (lateChild) TableName() string { return "orm_late_child" }

type lateKey struct {
	ID       int64
	ParentID int64
}

func (lateKey) TableName() string { return "orm_late_child" }

// A deferred constraint is checked when the statement commits, after the row it returns.
func TestInsertTellsADeferredConstraint(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d != orm.Postgres {
			t.Skip("only Postgres defers a constraint")
		}
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_late_child", "orm_late_parent")
		for _, q := range []string{
			"CREATE TABLE orm_late_parent (id bigint PRIMARY KEY)",
			"CREATE TABLE orm_late_child (id bigserial PRIMARY KEY, parent_id bigint REFERENCES orm_late_parent DEFERRABLE INITIALLY DEFERRED, state text DEFAULT 'new')",
		} {
			if _, err := sqlDB.ExecContext(t.Context(), q); err != nil {
				t.Fatal(err)
			}
		}
		full, key := lateChild{ParentID: 7}, lateKey{ParentID: 7}
		for name, err := range map[string]error{"with a default": orm.Insert(t.Context(), db, &full), "with a key": orm.Insert(t.Context(), db, &key)} {
			if !errors.Is(err, orm.ErrForeignKey) {
				t.Errorf("%s: %v", name, err)
			}
		}
		if full != (lateChild{ParentID: 7}) || key != (lateKey{ParentID: 7}) {
			t.Errorf("a row that was not stored: %+v %+v", full, key)
		}
		got, err := orm.Get[int64](t.Context(), db, "INSERT INTO orm_late_child (parent_id) VALUES (7) RETURNING id")
		if !errors.Is(err, orm.ErrForeignKey) || got != 0 {
			t.Errorf("Get: %d %v", got, err)
		}
		if n, err := db.From[lateKey]().Count(t.Context()); n != 0 || err != nil {
			t.Errorf("%d rows, %v", n, err)
		}
	})
}
