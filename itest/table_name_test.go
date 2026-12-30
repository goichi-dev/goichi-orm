package itest

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type labLine struct {
	ID     int64
	Code   string `orm:"size=20"`
	Active bool
	Ver    int64 `orm:"version"`
}

func (labLine) TableName() string { return "orm_pick_lab" }

type xrayLine struct{ labLine }

func (xrayLine) TableName() string { return "orm_pick_xray" }

// TestTablePicked works on the second of two tables through the struct of the
// first, which has to stay as it was.
func TestTablePicked(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_pick_lab", "orm_pick_xray")
		pickTables(t, db)
	})
}

func TestTablePickedSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	pickTables(t, db)
}

func pickTables(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, labLine{}, xrayLine{}); err != nil {
		t.Fatal(err)
	}
	if err := db.InsertAll(ctx, []labLine{{Code: "l1", Active: true}, {Code: "l2", Active: true}}); err != nil {
		t.Fatal(err)
	}
	if err := db.InsertAll(ctx, []xrayLine{{labLine{Code: "x1", Active: true}}, {labLine{Code: "x2", Active: true}}, {labLine{Code: "x3", Active: true}}}); err != nil {
		t.Fatal(err)
	}
	pick := func(db *orm.DB, name string) orm.Table[labLine] {
		return db.From[labLine]().UseTable(name, "orm_pick_lab", "orm_pick_xray")
	}
	codes := func(q orm.Table[labLine]) []string {
		list, err := q.OrderBy("code DESC").Limit(9).Select[string](ctx, "code")
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	if got := codes(pick(db, "orm_pick_xray")); !slices.Equal(got, []string{"x3", "x2", "x1"}) {
		t.Errorf("the picked table: %q", got)
	}
	if got := codes(pick(db, "orm_pick_lab")); !slices.Equal(got, []string{"l2", "l1"}) {
		t.Errorf("the table of TableName: %q", got)
	}

	err := db.Tx(ctx, func(tx *orm.DB) error {
		q := pick(tx, "orm_pick_xray").Eq("code", "x2")
		if db.Dialect() != orm.SQLite {
			q = q.ForUpdate()
		}
		line, err := q.One(ctx)
		if err != nil {
			return err
		}
		n, err := pick(tx, "orm_pick_xray").Eq("id", line.ID).Update(ctx, map[string]any{"active": false})
		if err == nil && n != 1 {
			err = errors.New("no row was changed")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	rows, total, err := pick(db, "orm_pick_xray").Eq("active", false).Page(ctx, 1, 5)
	if err != nil || total != 1 || len(rows) != 1 || rows[0].Code != "x2" || rows[0].Ver != 2 {
		t.Errorf("Page after Update: %+v of %d, %v", rows, total, err)
	}
	if n, err := pick(db, "orm_pick_xray").Eq("active", true).Delete(ctx); n != 2 || err != nil {
		t.Errorf("Delete: %d, %v", n, err)
	}
	if n, err := pick(db, "orm_pick_xray").Count(ctx); n != 1 || err != nil {
		t.Errorf("Count: %d, %v", n, err)
	}
	if n, err := db.From[labLine]().Eq("active", true).Count(ctx); n != 2 || err != nil {
		t.Errorf("the other table was changed: %d, %v", n, err)
	}
	for _, name := range []string{"", "orm_pick", "ORM_PICK_LAB", "orm_pick_lab; DELETE FROM orm_pick_xray"} {
		if _, err := pick(db, name).Where("1 = 1").Delete(ctx); !errors.Is(err, orm.ErrTable) {
			t.Errorf("table %q: %v", name, err)
		}
	}
}
