package itest

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

// zeroMoney is a number type of somebody else, which refuses NULL and knows its own zero.
type zeroMoney struct{ cents int64 }

func (m zeroMoney) IsZero() bool                 { return m.cents == 0 }
func (m zeroMoney) Value() (driver.Value, error) { return m.cents, nil }
func (m *zeroMoney) Scan(src any) error {
	switch v := src.(type) {
	case int64:
		m.cents = v
		return nil
	case []byte:
		_, err := fmt.Sscan(string(v), &m.cents)
		return err
	}
	return errors.New("no money")
}

type zeroRow struct {
	ID    int64         `orm:"pk"`
	Text  string        `orm:"nullzero,size=40"`
	Num   int32         `orm:"nullzero"`
	Big   uint64        `orm:"nullzero"`
	Real  float64       `orm:"nullzero"`
	Yes   bool          `orm:"nullzero"`
	At    time.Time     `orm:"nullzero"`
	Day   orm.Date      `orm:"nullzero"`
	Clock orm.TimeOfDay `orm:"nullzero"`
	Key   uuid.UUID     `orm:"nullzero"`
	Money zeroMoney     `orm:"nullzero,type=BIGINT"`
	Plain string        `orm:"size=40"`
}

func (zeroRow) TableName() string { return "orm_nullzero" }

// seenRow is the same table through pointers, which show what is NULL.
type seenRow struct {
	ID    int64 `orm:"pk"`
	Text  *string
	Num   *int32
	Big   *uint64
	Real  *float64
	Yes   *bool
	At    *time.Time
	Day   *orm.Date
	Clock *orm.TimeOfDay
	Key   *uuid.UUID
	Money *int64
	Plain string
}

func (seenRow) TableName() string { return "orm_nullzero" }

type zeroPet struct {
	ID    int64 `orm:"pk"`
	RowID int64
	Name  string
}

func (zeroPet) TableName() string { return "orm_nullzero_pet" }

func randomZero(r *rand.Rand, id int64) zeroRow {
	v := zeroRow{ID: id}
	set := func() bool { return r.IntN(2) == 0 }
	if set() {
		v.Text = []string{"ก", " ", "0", "a'b"}[r.IntN(4)]
	}
	if set() {
		v.Num = r.Int32() - 1<<30
	}
	if set() {
		v.Big = uint64(r.IntN(1<<30)) + 1
	}
	if set() {
		v.Real = float64(r.IntN(100)+1) / 4
	}
	v.Yes = set()
	if set() {
		v.At = time.Date(2000+r.IntN(30), 3, 1+r.IntN(28), r.IntN(24), 0, 1, 0, time.UTC)
	}
	if set() {
		v.Day = orm.NewDate(1990+r.IntN(40), 2, 1+r.IntN(28))
	}
	if set() {
		v.Clock = orm.NewTimeOfDay(1+r.IntN(22), r.IntN(60), 0)
	}
	if set() {
		v.Key = uuid.New()
	}
	if set() {
		v.Money = zeroMoney{r.Int64N(1000) + 1}
	}
	return v
}

func sameZero(t *testing.T, db *orm.DB, what string, want zeroRow) {
	t.Helper()
	ctx := context.Background()
	got, err := orm.Find[zeroRow](ctx, db, want.ID)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	seen, err := orm.Find[seenRow](ctx, db, want.ID)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if !got.At.Equal(want.At) {
		t.Errorf("%s: at %v, want %v", what, got.At, want.At)
	}
	got.At = want.At
	if got != want {
		t.Errorf("%s:\n got %+v\nwant %+v", what, got, want)
	}
	w, s := reflect.ValueOf(want), reflect.ValueOf(seen)
	for i := 1; i < w.NumField()-1; i++ {
		if w.Field(i).IsZero() != s.Field(i).IsNil() {
			t.Errorf("%s: %s is %v, and NULL in the database: %v", what, w.Type().Field(i).Name, w.Field(i), s.Field(i).IsNil())
		}
	}
}

func TestNullZero(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_nullzero", "orm_nullzero_pet")
		makeTables(t, db, zeroRow{}, zeroPet{})
		if db.Dialect() != orm.D1 {
			if err := orm.Check(ctx, db, zeroRow{}); err != nil {
				t.Errorf("Check: %v", err)
			}
		}
		r := rand.New(rand.NewPCG(1, 2))
		var many []zeroRow
		for id := int64(1); id <= 40; id++ {
			v := randomZero(r, id)
			if id%2 == 0 {
				many = append(many, v)
				continue
			}
			if err := orm.Insert(ctx, db, &v); err != nil {
				t.Fatal(err)
			}
			sameZero(t, db, "Insert", v)
		}
		if err := orm.InsertAll(ctx, db, many); err != nil {
			t.Fatal(err)
		}
		for _, v := range many {
			sameZero(t, db, "InsertAll", v)
			read, err := orm.Find[zeroRow](ctx, db, v.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := orm.Update(ctx, db, &read, orm.All); err != nil {
				t.Fatal(err)
			}
			sameZero(t, db, "a row read and written back", v)
			next := randomZero(r, v.ID)
			if err := orm.Upsert(ctx, db, &next, orm.OnConflict("id").DoUpdateAll()); err != nil {
				t.Fatal(err)
			}
			sameZero(t, db, "Upsert", next)
		}
		if _, err := orm.UpdateWhere[zeroRow](ctx, db, map[string]any{"text": "", "num": 0, "plain": ""}, "id = ?", 1); err != nil {
			t.Fatal(err)
		}
		if seen, err := orm.Find[seenRow](ctx, db, 1); err != nil || seen.Text != nil || seen.Num != nil {
			t.Errorf("UpdateWhere: %+v %v", seen, err)
		}
		if err := orm.Insert(ctx, db, &zeroPet{ID: 1, RowID: 999, Name: "x"}); err != nil {
			t.Fatal(err)
		}
		type joined struct {
			Name string
			Text string    `orm:"nullzero"`
			Num  int       `orm:"nullzero"`
			At   time.Time `orm:"nullzero"`
		}
		got, err := db.From[zeroPet]().As("p").LeftJoin[zeroRow]("r", "r.id = p.row_id").Select[joined](ctx, "p.name, r.text, r.num, r.at")
		if err != nil || len(got) != 1 || got[0] != (joined{Name: "x"}) {
			t.Errorf("LeftJoin: %+v %v", got, err)
		}
	})
}

type zeroStrict struct {
	ID   int64  `orm:"pk"`
	Text string `orm:"size=40"`
}

func (zeroStrict) TableName() string { return "orm_nullzero_strict" }

type zeroWrong struct {
	ID   int64  `orm:"pk"`
	Text string `orm:"size=40,nullzero"`
}

func (zeroWrong) TableName() string { return "orm_nullzero_strict" }

func TestNullZeroOnNotNull(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_nullzero_strict")
		makeTables(t, db, zeroStrict{})
		if err := orm.Insert(ctx, db, &zeroWrong{ID: 1}); err == nil {
			t.Error("a NULL went into a NOT NULL column")
		}
		if db.Dialect() == orm.D1 {
			return
		}
		if err := orm.Check(ctx, db, zeroWrong{}); err == nil || !strings.Contains(err.Error(), "is NOT NULL, but field Text is tagged nullzero") {
			t.Errorf("Check: %v", err)
		}
	})
}
