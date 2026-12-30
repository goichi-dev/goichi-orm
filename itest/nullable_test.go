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
	Text  string    `orm:"nullable,size=40"`
	Num   int32     `orm:"nullable"`
	Real  float64   `orm:"nullable"`
	Yes   bool      `orm:"nullable"`
	At    time.Time `orm:"nullable"`
	Money zeroMoney `orm:"nullable,type=BIGINT"`
}

func (readRow) TableName() string { return "orm_nullable" }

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

func (readSeen) TableName() string { return "orm_nullable" }

// TestNullable writes rows with and without values and with NULL, and asks what is in the table.
func TestNullable(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_nullable")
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
	Text string `orm:"size=40,nullable"`
}

func (readStrict) TableName() string { return "orm_nullzero_strict" }

// TestNullableOnNotNull writes "" into a column that is NOT NULL, which nullzero cannot.
func TestNullableOnNotNull(t *testing.T) {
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

type readAll struct {
	_     struct{} `orm:"nullable"`
	ID    int64
	Text  string `orm:"size=40"`
	Num   int32
	Real  float64
	Yes   bool
	At    time.Time
	Money zeroMoney `orm:"type=BIGINT"`
}

func (readAll) TableName() string { return "orm_nullable" }

// TestNullableTable has one tag for the struct do what the tag on every field does.
func TestNullableTable(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_nullable")
		makeTables(t, db, readAll{})
		if db.Dialect() != orm.D1 {
			if err := orm.Check(ctx, db, readRow{}, readAll{}); err != nil {
				t.Errorf("Check: %v", err)
			}
		}
		if _, err := db.Exec(ctx, "INSERT INTO orm_nullable (id) VALUES (1)"); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &readAll{ID: 2, At: time.Date(2026, 12, 31, 8, 0, 0, 0, time.UTC)}); err != nil {
			t.Fatal(err)
		}
		if v, err := orm.Find[readAll](ctx, db, 1); err != nil || v != (readAll{ID: 1}) {
			t.Errorf("a row of NULL: %+v %v", v, err)
		}
		empty, err := orm.Find[readSeen](ctx, db, 1)
		if err != nil || empty.Text != nil || empty.Num != nil || empty.At != nil {
			t.Errorf("the columns do not take NULL: %+v %v", empty, err)
		}
		if zero, err := orm.Find[readSeen](ctx, db, 2); err != nil || zero.Text == nil || zero.Num == nil || zero.Yes == nil {
			t.Errorf("the zero value was written as NULL: %+v %v", zero, err)
		}
	})
}
