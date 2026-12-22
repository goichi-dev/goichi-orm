package itest

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type fkVisit struct {
	Hosp string `orm:"pk,size=5"`
	Seq  int64  `orm:"pk"`
}

func (fkVisit) TableName() string { return "orm_fk_visits" }

type fkOrder struct {
	ID     int64
	Hosp   string `orm:"size=5,references=orm_fk_orders_visit_fk:orm_fk_visits.hosp"`
	Visit  int64  `orm:"references=orm_fk_orders_visit_fk:orm_fk_visits.seq,ondelete=cascade"`
	Parent *int64 `orm:"references=orm_fk_orders.id,ondelete=setnull"`
}

func (fkOrder) TableName() string { return "orm_fk_orders" }

type fkOrderLater struct {
	ID     int64
	Hosp   string `orm:"size=5,references=orm_fk_orders_visit_fk:orm_fk_visits.hosp"`
	Visit  int64  `orm:"references=orm_fk_orders_visit_fk:orm_fk_visits.seq,ondelete=cascade"`
	Parent *int64 `orm:"references=orm_fk_orders.id,ondelete=setnull"`
	Copied *int64 `orm:"references=orm_fk_orders.id"`
}

func (fkOrderLater) TableName() string { return "orm_fk_orders" }

type fkOrderDrift struct {
	ID     int64
	Hosp   string `orm:"size=5,references=orm_fk_orders_visit_fk:orm_fk_visits.hosp"`
	Visit  int64  `orm:"references=orm_fk_orders_visit_fk:orm_fk_visits.seq"`
	Parent *int64
	Copied *int64
}

func (fkOrderDrift) TableName() string { return "orm_fk_orders" }

func TestForeignKeys(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_fk_orders", "orm_fk_visits")
		if err := orm.AutoMigrate(ctx, db, fkOrder{}, fkVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, fkOrder{}, fkVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &fkVisit{"10001", 1}); err != nil {
			t.Fatal(err)
		}
		a := fkOrder{Hosp: "10001", Visit: 1}
		if err := orm.Insert(ctx, db, &a); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &fkOrder{Hosp: "10001", Visit: 2}); !errors.Is(err, orm.ErrForeignKey) {
			t.Errorf("got %v", err)
		}
		b := fkOrder{Hosp: "10001", Visit: 1, Parent: &a.ID}
		if err := orm.Insert(ctx, db, &b); err != nil {
			t.Fatal(err)
		}
		if _, err := orm.Delete(ctx, db, &a); err != nil {
			t.Fatal(err)
		}
		if got, err := orm.Find[fkOrder](ctx, db, b.ID); err != nil || got.Parent != nil {
			t.Errorf("got %+v %v", got, err)
		}
		if err := orm.AutoMigrate(ctx, db, fkOrderLater{}); err != nil {
			t.Fatal(err)
		}
		if plan, err := orm.AutoMigratePlan(ctx, db, fkOrderLater{}, fkVisit{}); err != nil || len(plan) != 0 {
			t.Errorf("plan %q %v", plan, err)
		}
		if err := orm.Check(ctx, db, fkOrderDrift{}); err == nil || !strings.Contains(err.Error(), "ON DELETE CASCADE, the struct says NO ACTION") {
			t.Errorf("got %v", err)
		}
		if _, err := orm.Delete(ctx, db, &fkVisit{"10001", 1}); err != nil {
			t.Fatal(err)
		}
		if n := count(t, db, "orm_fk_orders"); n != 0 {
			t.Errorf("%d orders left", n)
		}
	})
}
