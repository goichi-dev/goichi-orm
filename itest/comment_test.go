package itest

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type commentV1 struct {
	ID   int64  `orm:"pk,comment=รหัส"`
	Code string `orm:"size=20,default='-',comment='it''s a code, ไทย; -- ?'"`
}

func (commentV1) TableName() string { return "comment_items" }

type commentV2 struct {
	ID   int64  `orm:"pk,comment=changed later"`
	Code string `orm:"size=20,default='-',comment='it''s a code, ไทย; -- ?'"`
	Name string `gorm:"size:20;comment:ชื่อ"`
}

func (commentV2) TableName() string { return "comment_items" }

func TestColumnComments(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "comment_items")
		defer dropAll(t, db, "comment_items")
		read := "SELECT COLUMN_COMMENT FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'comment_items' ORDER BY ORDINAL_POSITION"
		if d == orm.Postgres {
			read = "SELECT COALESCE(col_description(attrelid, attnum), '') FROM pg_attribute WHERE attrelid = to_regclass('comment_items') AND attnum > 0 ORDER BY attnum"
		}
		check := func(want ...string) {
			t.Helper()
			got, err := orm.Select[string](ctx, db, orm.Unsafe(read))
			if err != nil || strings.Join(got, "|") != strings.Join(want, "|") {
				t.Fatalf("got %q %v, want %q", got, err, want)
			}
		}
		if err := orm.AutoMigrate(ctx, db, commentV1{}); err != nil {
			t.Fatal(err)
		}
		check("รหัส", "it's a code, ไทย; -- ?")
		if err := orm.AutoMigrate(ctx, db, commentV2{}); err != nil {
			t.Fatal(err)
		}
		check("รหัส", "it's a code, ไทย; -- ?", "ชื่อ")
		if plan, err := orm.AutoMigratePlan(ctx, db, commentV2{}); err != nil || len(plan) != 0 {
			t.Fatalf("plan %q %v", plan, err)
		}
		if err := orm.Check(ctx, db, commentV2{}); err != nil {
			t.Fatal(err)
		}
	})
}
