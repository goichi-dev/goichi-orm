package itest

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type roItem struct {
	ID   int64
	Name string `gorm:"size:20"`
}

func (roItem) TableName() string { return "ro_items" }

func TestReadOnly(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "ro_items")
		if err := orm.AutoMigrate(ctx, db, roItem{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &roItem{Name: "tea"}); err != nil {
			t.Fatal(err)
		}
		ro := orm.New(sqlDB, d, orm.ReadOnly())
		got, err := orm.Select[roItem](ctx, ro, "SELECT id, name FROM ro_items WHERE name = ?", "tea")
		if err != nil || len(got) != 1 {
			t.Fatal(got, err)
		}
		if err := orm.Check(ctx, ro, roItem{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, ro, &roItem{Name: "x"}); !errors.Is(err, orm.ErrReadOnly) {
			t.Fatal(err)
		}
		err = ro.Tx(ctx, func(tx *orm.DB) error {
			if _, err := orm.Get[roItem](ctx, tx, "SELECT id, name FROM ro_items WHERE name = ?", "tea"); err != nil {
				t.Error(err)
			}
			_, err := tx.Querier().ExecContext(ctx, "INSERT INTO ro_items (name) VALUES ('x')")
			return err
		})
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), "read") {
			t.Fatalf("the database took an INSERT in a transaction ReadOnly began: %v", err)
		}
		var n int
		if err := sqlDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM ro_items").Scan(&n); err != nil || n != 1 {
			t.Fatal(n, err)
		}
	})
}
