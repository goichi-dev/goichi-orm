package itest

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type stockBefore struct {
	Code string `orm:"pk,size=20"`
	Left int64
}

func (stockBefore) TableName() string { return "orm_stock" }

type stock struct {
	Code string `orm:"pk,size=20"`
	Left int64
	V    int64 `orm:"version"`
}

func (stock) TableName() string { return "orm_stock" }

func TestVersionStopsLostUpdates(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_stock")
		if err := orm.AutoMigrate(ctx, db, stock{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &stock{Code: "para", Left: 100}); err != nil {
			t.Fatal(err)
		}
		a, _ := orm.Find[stock](ctx, db, "para")
		b, _ := orm.Find[stock](ctx, db, "para")
		a.Left--
		if n, err := orm.Update(ctx, db, &a, "left"); err != nil || n != 1 || a.V != 2 {
			t.Fatal(n, err, a)
		}
		b.Left--
		if _, err := orm.Update(ctx, db, &b, "left"); !errors.Is(err, orm.ErrStale) {
			t.Error(err)
		}
		if _, err := orm.Delete(ctx, db, &b); !errors.Is(err, orm.ErrStale) {
			t.Error(err)
		}
		if n, err := orm.Update(ctx, db, &a, "left"); err != nil || n != 1 {
			t.Error("nothing but the version changed:", n, err)
		}

		var wg sync.WaitGroup
		var stale atomic.Int64
		for range 8 {
			wg.Go(func() {
				for range 5 {
					for {
						s, err := orm.Find[stock](ctx, db, "para")
						if err != nil {
							t.Error(err)
							return
						}
						s.Left--
						_, err = orm.Update(ctx, db, &s, "left")
						if err == nil {
							break
						}
						if !errors.Is(err, orm.ErrStale) {
							t.Error(err)
							return
						}
						stale.Add(1)
					}
				}
			})
		}
		wg.Wait()
		got, err := orm.Find[stock](ctx, db, "para")
		if err != nil || got.Left != 59 || got.V != 43 {
			t.Errorf("%+v %v (%d stale)", got, err, stale.Load())
		}

		up := stock{Code: "para", Left: 10}
		if err := orm.Upsert(ctx, db, &up, orm.OnConflict().DoUpdateAll()); err != nil {
			t.Fatal(err)
		}
		if _, err := orm.UpdateWhere[stock](ctx, db, map[string]any{"left": 11}, "code = ?", "para"); err != nil {
			t.Fatal(err)
		}
		if _, err := orm.Update(ctx, db, &got, "left"); !errors.Is(err, orm.ErrStale) {
			t.Error("Upsert and UpdateWhere did not change the version:", err)
		}
		if got, err := orm.Find[stock](ctx, db, "para"); err != nil || got.Left != 11 || got.V != 45 {
			t.Error(got, err)
		}
	})
}

func TestVersionAddedToRows(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_stock")
		if err := orm.AutoMigrate(ctx, db, stockBefore{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &stockBefore{Code: "para", Left: 100}); err != nil {
			t.Fatal(err)
		}
		if err := orm.AutoMigrate(ctx, db, stock{}); err != nil {
			t.Fatal(err)
		}
		s, err := orm.Find[stock](ctx, db, "para")
		if err != nil || s.V != 1 {
			t.Fatal(s, err)
		}
		if n, err := orm.Update(ctx, db, &s, "left"); n != 1 || err != nil {
			t.Error(n, err)
		}
	})
}
