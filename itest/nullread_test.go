package itest

import (
	"context"
	"math/rand/v2"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type readRow struct {
	ID    int64     `orm:"pk"`
	Text  string    `orm:"nullread,size=40"`
	Num   int32     `orm:"nullread"`
	Real  float64   `orm:"nullread"`
	Yes   bool      `orm:"nullread"`
	At    time.Time `orm:"nullread"`
	Money zeroMoney `orm:"nullread,type=BIGINT"`
}

func (readRow) TableName() string { return "orm_nullread" }

// readSeen is the same table through pointers, which show what is NULL.
type readSeen struct {
	ID    int64 `orm:"pk"`
	Text  *string
	Num   *int32
	Real  *float64
	Yes   *bool
	At    *time.Time
	Money *int64
}

func (readSeen) TableName() string { return "orm_nullread" }

// TestNullRead writes rows with and without values and with NULL, and asks what is in the table.
func TestNullRead(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_nullread")
		makeTables(t, db, readRow{})
		if db.Dialect() != orm.D1 {
			if err := orm.Check(ctx, db, readRow{}); err != nil {
				t.Errorf("Check: %v", err)
			}
		}
		r := rand.New(rand.NewPCG(3, 4))
		at := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)
		for id := int64(1); id <= 20; id++ {
			v := readRow{ID: id, At: at, Text: []string{"", "ก"}[r.IntN(2)], Num: r.Int32N(2), Real: float64(r.IntN(2)), Yes: r.IntN(2) == 0, Money: zeroMoney{r.Int64N(2)}}
			if err := orm.Insert(ctx, db, &v); err != nil {
				t.Fatal(err)
			}
			seen, err := orm.Find[readSeen](ctx, db, id)
			if err != nil {
				t.Fatal(err)
			}
			if seen.Text == nil || *seen.Text != v.Text || seen.Num == nil || *seen.Num != v.Num || seen.Real == nil || *seen.Real != v.Real ||
				seen.Yes == nil || *seen.Yes != v.Yes || seen.Money == nil || *seen.Money != v.Money.cents {
				t.Errorf("%+v was written as %+v", v, seen)
			}
		}
		if err := orm.Insert(ctx, db, &readSeen{ID: 21}); err != nil {
			t.Fatal(err)
		}
		if got, err := orm.Find[readRow](ctx, db, 21); err != nil || got != (readRow{ID: 21}) {
			t.Errorf("NULLs: %+v %v", got, err)
		}
		if n, err := db.From[readRow]().Where("yes = ? OR yes IS NULL", false).Count(ctx); err != nil || n == 0 {
			t.Errorf("the condition of the error: %d %v", n, err)
		}
	})
}

type readStrict struct {
	ID   int64  `orm:"pk"`
	Text string `orm:"size=40,nullread"`
}

func (readStrict) TableName() string { return "orm_nullzero_strict" }

// TestNullReadOnNotNull writes "" into a column that is NOT NULL, which nullzero cannot.
func TestNullReadOnNotNull(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_nullzero_strict")
		makeTables(t, db, zeroStrict{})
		if err := orm.Insert(ctx, db, &readStrict{ID: 1}); err != nil {
			t.Error(err)
		}
		if db.Dialect() == orm.D1 {
			return
		}
		if err := orm.Check(ctx, db, readStrict{}); err != nil {
			t.Errorf("Check: %v", err)
		}
	})
}
