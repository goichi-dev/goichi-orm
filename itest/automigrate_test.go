package itest

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type autoItemV1 struct {
	ID        int64
	Code      string `gorm:"size:20"`
	CreatedAt time.Time
}

func (autoItemV1) TableName() string { return "auto_items" }

type autoItemV2 struct {
	ID        int64
	Code      string `db:"code,unique" gorm:"size:20"`
	Qty       int32
	Note      *string `gorm:"size:100"`
	CreatedAt time.Time
}

func (autoItemV2) TableName() string { return "auto_items" }

type autoItemBad struct {
	ID    int64
	Code  int64
	Extra string `gorm:"size:10"`
}

func (autoItemBad) TableName() string { return "auto_items" }

func hasColumn(t *testing.T, db *orm.DB, table, col string) bool {
	t.Helper()
	q := "SELECT COUNT(*) > 0 FROM information_schema.columns WHERE table_name = ? AND column_name = ?"
	if db.Dialect() != orm.Postgres {
		q += " AND table_schema = DATABASE()"
	}
	ok, err := orm.Get[bool](context.Background(), db, orm.Unsafe(q), table, col)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func TestAutoMigrate(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "auto_items")

		plan, err := orm.AutoMigratePlan(ctx, db, autoItemV1{})
		if err != nil || len(plan) != 1 || !strings.HasPrefix(plan[0], "CREATE TABLE") {
			t.Fatalf("plan %q %v", plan, err)
		}
		if ok, _ := orm.Get[bool](ctx, db, orm.Unsafe(existsSQL(d)), "auto_items"); ok {
			t.Fatal("the plan ran something")
		}

		var (
			wg   sync.WaitGroup
			mu   sync.Mutex
			errs []error
		)
		for round := range 5 {
			if round > 0 {
				mustExec(t, db, "DROP TABLE auto_items")
			}
			for range 8 {
				wg.Go(func() {
					if err := orm.AutoMigrate(ctx, db, autoItemV1{}); err != nil {
						mu.Lock()
						errs = append(errs, err)
						mu.Unlock()
					}
				})
			}
			wg.Wait()
			if len(errs) > 0 {
				t.Fatalf("concurrent AutoMigrate, round %d: %v", round+1, errs)
			}
		}
		mustExec(t, db, "DROP TABLE auto_items")
		if err := orm.AutoMigrate(ctx, db, autoItemV1{}); err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(orm.Check(ctx, db, autoItemV1{}), orm.Check(ctx, orm.New(sqlDB, d, orm.ReadOnly()), autoItemV1{})); err != nil {
			t.Fatal(err)
		}
		now := time.Now()
		for _, code := range []string{"A", "B", "B"} {
			if err := orm.Insert(ctx, db, &autoItemV1{Code: code, CreatedAt: now}); err != nil {
				t.Fatal(err)
			}
		}

		err = orm.AutoMigrate(ctx, db, autoItemV2{})
		if err == nil {
			t.Fatal("a unique index over duplicate rows must fail")
		}
		if d == orm.Postgres && hasColumn(t, db, "auto_items", "qty") {
			t.Fatal("Postgres must roll the whole run back")
		}
		mustExec(t, db, "DELETE FROM auto_items WHERE code = 'B' AND id > (SELECT m FROM (SELECT MIN(id) AS m FROM auto_items WHERE code = 'B') x)")
		if err := orm.AutoMigrate(ctx, db, autoItemV2{}); err != nil {
			t.Fatalf("second run must complete the first: %v", err)
		}
		if err := orm.Check(ctx, db, autoItemV2{}); err != nil {
			t.Fatal(err)
		}
		if plan, err := orm.AutoMigratePlan(ctx, db, autoItemV2{}); err != nil || len(plan) != 0 {
			t.Fatalf("plan after %q %v", plan, err)
		}
		items, err := orm.Select[autoItemV2](ctx, db, "SELECT * FROM auto_items ORDER BY id")
		if err != nil || len(items) != 2 || items[0].Qty != 0 || items[0].Note != nil {
			t.Fatalf("rows %+v %v", items, err)
		}

		err = orm.AutoMigrate(ctx, db, autoItemBad{})
		if err == nil || !strings.Contains(err.Error(), "only creates and adds") || !strings.Contains(err.Error(), "column code is") {
			t.Fatalf("type change: %v", err)
		}
		if hasColumn(t, db, "auto_items", "extra") {
			t.Fatal("AutoMigrate ran part of a draft with TODOs")
		}

		if err := orm.AutoMigrate(ctx, db, autoItemV1{}, &autoItemV2{}); err == nil || !strings.Contains(err.Error(), "both use table auto_items") {
			t.Fatalf("two models, one table: %v", err)
		}
		if err := db.Tx(ctx, func(tx *orm.DB) error { return orm.AutoMigrate(ctx, tx, autoItemV2{}) }); err == nil || !strings.Contains(err.Error(), "not a transaction") {
			t.Fatalf("in a transaction: %v", err)
		}
	})
}
