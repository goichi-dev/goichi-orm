package itest

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type valueRow struct {
	ID    int64
	Name  string `orm:"size=5"`
	Small int16
	Kind  string `orm:"size=9,oneof=a b"`
	Stock int64  `orm:"check=stock >= 0"`
	On    *orm.Date
}

func (valueRow) TableName() string { return "orm_value_rows" }

// TestErrValue sends what each column does not take, and what it does.
func TestErrValue(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_value_rows")
		if err := orm.AutoMigrate(context.Background(), db, valueRow{}); err != nil {
			t.Fatal(err)
		}
		refuseValues(t, db)
	})
}

func TestErrValueSQLite(t *testing.T) {
	db, _ := emptySQLite(t, keysOn)
	if err := orm.AutoMigrate(context.Background(), db, valueRow{}); err != nil {
		t.Fatal(err)
	}
	refuseValues(t, db)
}

func TestErrValueD1(t *testing.T) {
	db, _ := openD1(t)
	createD1(t, db, valueRow{})
	refuseValues(t, db)
	for what, v := range map[string]any{"a big integer": int64(math.MaxInt64), "text not UTF-8": "\xff", "infinity": math.Inf(1)} {
		if _, err := db.Select[int](context.Background(), "SELECT id FROM orm_value_rows WHERE name = ?", v); !errors.Is(err, orm.ErrValue) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

func refuseValues(t *testing.T, db *orm.DB) {
	ctx := context.Background()
	good := valueRow{Name: "ann", Small: 1, Kind: "a", Stock: 1}
	if err := db.Insert(ctx, &good); err != nil {
		t.Fatal(err)
	}
	byID := db.From[valueRow]().Eq("id", good.ID)
	set := func(query string, args ...any) func() error {
		return func() error { _, err := db.Exec(ctx, orm.Unsafe(query), args...); return err }
	}
	lite := db.Dialect() == orm.SQLite || db.Dialect() == orm.D1
	for what, c := range map[string]struct {
		do    func() error
		check string
		not   bool
	}{
		"a value of oneof": {func() error { _, err := byID.Update(ctx, map[string]any{"kind": "z"}); return err }, "kind", false},
		"a CHECK":          {func() error { _, err := byID.Update(ctx, map[string]any{"stock": -1}); return err }, "stock", false},
		"NULL":             {set("UPDATE orm_value_rows SET name = NULL"), "", false},
		"too long":         {func() error { _, err := byID.Update(ctx, map[string]any{"name": "too long"}); return err }, "", lite},
		"out of range":     {set("UPDATE orm_value_rows SET small = ?", 70000), "", lite},
		"not UTF-8":        {func() error { _, err := byID.Update(ctx, map[string]any{"name": "a\xff"}); return err }, "", db.Dialect() == orm.SQLite},
		"a good value":     {func() error { _, err := byID.Update(ctx, map[string]any{"name": "bob"}); return err }, "", true},
		"no such column":   {set("UPDATE orm_value_rows SET nothing = 1"), "", true},
	} {
		err := c.do()
		if errors.Is(err, orm.ErrValue) == c.not {
			t.Errorf("%s: ErrValue is %t: %v", what, !c.not, err)
			continue
		}
		if name := orm.Constraint(err); c.check == "" && !c.not && name != "" || !strings.Contains(name, c.check) {
			t.Errorf("%s: constraint %q of %v", what, name, err)
		}
	}
	for _, text := range []string{"\x00", "\xff"} {
		_, err := db.From[valueRow]().Eq("name", text).All(ctx)
		if want := db.Dialect() == orm.Postgres || db.Dialect() == orm.D1 && text == "\xff"; errors.Is(err, orm.ErrValue) != want {
			t.Errorf("a search for %q: %v", text, err)
		}
	}
	if db.Dialect() == orm.SQLite || db.Dialect() == orm.D1 {
		for _, text := range []string{"\x00", "\xff"} {
			if _, err := db.From[valueRow]().Contains("name", text).All(ctx); !errors.Is(err, orm.ErrValue) {
				t.Errorf("Contains with %q: %v", text, err)
			}
		}
	}
}
