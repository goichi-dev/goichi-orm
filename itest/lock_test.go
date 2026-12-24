package itest

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type lockStock struct {
	ID   int64
	Left int64 `orm:"left_no"`
}

func (lockStock) TableName() string { return "orm_lock" }

func TestLock(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_lock")
		if err := orm.AutoMigrate(ctx, db, lockStock{}); err != nil {
			t.Fatal(err)
		}
		if err := db.InsertAll(ctx, []lockStock{{Left: 200}, {Left: 1}, {Left: 1}, {Left: 1}}); err != nil {
			t.Fatal(err)
		}
		ids := func(rows []lockStock) []int64 {
			var out []int64
			for _, r := range rows {
				out = append(out, r.ID)
			}
			return out
		}
		holds := func(hold func(q orm.Table[lockStock]) orm.Table[lockStock], fn func(other *orm.DB)) {
			t.Helper()
			if err := db.Tx(ctx, func(tx *orm.DB) error {
				if _, err := hold(tx.From[lockStock]().Eq("id", 1)).One(ctx); err != nil {
					return err
				}
				return db.Tx(ctx, func(other *orm.DB) error { fn(other); return errUndo })
			}); !errors.Is(err, errUndo) {
				t.Fatal(err)
			}
		}
		update := func(q orm.Table[lockStock]) orm.Table[lockStock] { return q.ForUpdate() }
		share := func(q orm.Table[lockStock]) orm.Table[lockStock] { return q.ForShare() }

		holds(update, func(other *orm.DB) {
			rows, err := other.From[lockStock]().OrderBy("id").Limit(2).ForUpdate().SkipLocked().All(ctx)
			if got := ids(rows); err != nil || len(got) != 2 || got[0] != 2 || got[1] != 3 {
				t.Errorf("SkipLocked: %v %v", got, err)
			}
			if _, err := other.From[lockStock]().Eq("id", 1).ForUpdate().SkipLocked().One(ctx); !errors.Is(err, sql.ErrNoRows) {
				t.Errorf("SkipLocked of the one: %v", err)
			}
			if p, err := other.From[lockStock]().Eq("id", 1).One(ctx); err != nil || p.Left != 200 {
				t.Errorf("a read without a lock: %+v %v", p, err)
			}
		})
		holds(update, func(other *orm.DB) {
			if _, err := other.From[lockStock]().Eq("id", 1).ForUpdate().NoWait().One(ctx); !errors.Is(err, orm.ErrRetry) {
				t.Errorf("NoWait: %v", err)
			}
		})
		holds(update, func(other *orm.DB) {
			if _, err := other.From[lockStock]().Eq("id", 1).ForShare().NoWait().Into[int64](ctx, "left_no"); !errors.Is(err, orm.ErrRetry) {
				t.Errorf("ForShare of a row locked for update: %v", err)
			}
		})
		holds(share, func(other *orm.DB) {
			if _, err := other.From[lockStock]().Eq("id", 1).ForShare().NoWait().First(ctx); err != nil {
				t.Errorf("two with ForShare: %v", err)
			}
			if _, err := other.From[lockStock]().Eq("id", 1).ForUpdate().NoWait().First(ctx); !errors.Is(err, orm.ErrRetry) {
				t.Errorf("ForUpdate of a row with ForShare: %v", err)
			}
		})

		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				for range 25 {
					if err := db.TxRetry(ctx, 10, func(tx *orm.DB) error {
						s, err := tx.From[lockStock]().Eq("id", 1).ForUpdate().One(ctx)
						if err != nil {
							return err
						}
						s.Left--
						_, err = tx.Update(ctx, &s, "left_no")
						return err
					}); err != nil {
						t.Error(err)
					}
				}
			})
		}
		wg.Wait()
		if left, err := db.From[lockStock]().Eq("id", 1).IntoOne[int64](ctx, "left_no"); left != 0 || err != nil {
			t.Errorf("left after 200 of 200 were taken: %d %v", left, err)
		}
		if _, err := db.From[lockStock]().Eq("id", 1).ForUpdate().One(ctx); err == nil {
			t.Error("a lock outside a transaction")
		}
	})
}
