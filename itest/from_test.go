package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type fromPatient struct {
	ID    int64
	Name  string  `orm:"size=50,unique"`
	Hosp  string  `orm:"size=5"`
	Phone *string `orm:"size=20"`
	Born  orm.Date
}

func (fromPatient) TableName() string { return "orm_from" }

func TestFrom(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_from")
		checkFrom(t, db)
	})
}

func TestFromSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	checkFrom(t, db)
}

func checkFrom(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	if err := orm.AutoMigrate(ctx, db, fromPatient{}); err != nil {
		t.Fatal(err)
	}
	phone := "081"
	var rows []fromPatient
	for i := range 30 {
		p := fromPatient{Name: fmt.Sprintf("n%02d", 30-i), Hosp: "10001", Born: orm.NewDate(1990, time.January, 1+i%5)}
		if i%3 == 0 {
			p.Hosp, p.Phone = "10002", &phone
		}
		rows = append(rows, p)
	}
	if err := db.InsertAll(ctx, rows); err != nil {
		t.Fatal(err)
	}
	ids := func(got []fromPatient, err error) []int64 {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		out := []int64{}
		for _, p := range got {
			out = append(out, p.ID)
		}
		return out
	}
	same := func(what string, got, want any) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v, want %v", what, got, want)
		}
	}

	q := db.From[fromPatient]().Eq("hosp", "10002")
	var f orm.Filter
	f.Eq("hosp", "10002")
	list, err := orm.List[fromPatient](ctx, db, orm.Sort("-name", "name"), orm.NoLimit, f)
	want := ids(list, err)
	same("rows", len(want), 10)
	same("All", ids(q.OrderBy("name DESC").All(ctx)), want)
	same("Limit and Offset", ids(q.OrderBy("name DESC").Limit(3).Offset(2).All(ctx)), want[2:5])
	same("two orders", ids(q.OrderBy("born, name DESC").All(ctx)), ids(db.Select[fromPatient](ctx, "SELECT * FROM orm_from WHERE hosp = ? ORDER BY born, name DESC", "10002")))
	same("Where with an OR", ids(q.Where("name = ? OR name = ?", "n01", "n30").OrderBy("id").All(ctx)), want[:1])
	same("a list", ids(q.In("id", want[3:6]).OrderBy("name DESC").All(ctx)), want[3:6])
	same("no rows", ids(q.Eq("name", "none").All(ctx)), []int64{})
	page, total, err := q.OrderBy("name DESC").Page(ctx, 2, 4)
	same("Page", ids(page, err), want[4:8])
	same("total", total, int64(10))
	page, _, err = q.Page(ctx, 1, 4)
	same("Page by key", ids(page, err), want[:4])
	first, err := q.First(ctx)
	same("First", ids([]fromPatient{first}, err), want[:1])
	last, err := q.OrderBy("name").First(ctx)
	same("First in an order", ids([]fromPatient{last}, err), want[9:])
	if _, err := q.Eq("name", "none").First(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("First of nothing: %v", err)
	}
	if _, err := q.One(ctx); !errors.Is(err, orm.ErrManyRows) {
		t.Errorf("One of many: %v", err)
	}
	n, err := q.IsNull("phone").Count(ctx)
	if n != 0 || err != nil {
		t.Errorf("Count: %d %v", n, err)
	}
	if ok, err := q.IsNotNull("phone").Exists(ctx); !ok || err != nil {
		t.Errorf("Exists: %t %v", ok, err)
	}
	var each []int64
	for p, err := range q.OrderBy("name DESC").Each(ctx) {
		if err != nil {
			t.Fatal(err)
		}
		if each = append(each, p.ID); len(each) == 4 {
			break
		}
	}
	same("Each", each, want[:4])

	if err := db.Tx(ctx, func(tx *orm.DB) error {
		n, err := tx.From[fromPatient]().In("id", want[:2]).Update(ctx, map[string]any{"phone": nil})
		if n != 2 || err != nil {
			t.Errorf("Update: %d %v", n, err)
		}
		n, err = tx.From[fromPatient]().Eq("hosp", "10002").IsNull("phone").Delete(ctx)
		if n != 2 || err != nil {
			t.Errorf("Delete: %d %v", n, err)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if n, err := db.From[fromPatient]().Count(ctx); n != 28 || err != nil {
		t.Errorf("left: %d %v", n, err)
	}

	p := fromPatient{Name: "new", Hosp: "10003", Born: orm.NewDate(2000, time.May, 4)}
	if err := db.Insert(ctx, &p); err != nil || p.ID == 0 {
		t.Fatal(p.ID, err)
	}
	p.Name = "ใหม่"
	if n, err := db.Update(ctx, &p, "name"); n != 1 || err != nil {
		t.Errorf("DB.Update: %d %v", n, err)
	}
	got, err := db.Find[fromPatient](ctx, p.ID)
	if err != nil || got != p {
		t.Errorf("DB.Find: %+v %v", got, err)
	}
	again := fromPatient{Name: "ใหม่", Hosp: "10004", Born: p.Born}
	if err := db.Upsert(ctx, &again, orm.OnConflict("name").DoUpdate("hosp")); err != nil {
		t.Error(err)
	}
	if hosp, err := db.Get[string](ctx, "SELECT hosp FROM orm_from WHERE id = ?", p.ID); hosp != "10004" || err != nil {
		t.Errorf("after Upsert: %q %v", hosp, err)
	}
	if n, err := db.Delete(ctx, &p); n != 1 || err != nil {
		t.Errorf("DB.Delete: %d %v", n, err)
	}
	if _, err := db.From[fromPatient]().Where("1 = 1").Delete(ctx); err != nil {
		t.Error(err)
	}
	if ok, err := db.From[fromPatient]().Exists(ctx); ok || err != nil {
		t.Errorf("after deleting all: %t %v", ok, err)
	}
	if _, err := db.Exec(ctx, "DROP TABLE orm_from"); err != nil {
		t.Error(err)
	}
}
