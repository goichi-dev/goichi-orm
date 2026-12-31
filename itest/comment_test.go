package itest

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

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
	Name string `orm:"size=20,comment=ชื่อ"`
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
		draft, err := orm.Draft(ctx, db, commentV2{})
		if err != nil || !strings.Contains(draft, "-- NOTE comment_items: the database has another comment than the tag for id;") || strings.Contains(draft, "รหัส") {
			t.Fatalf("draft %q %v", draft, err)
		}
	})
}

type commentPlain struct {
	ID    int64     `orm:"pk"`
	Code  string    `orm:"size=20,default='-'"`
	Total int32     `orm:"default=5"`
	Seen  time.Time `orm:"nullzero"`
}

func (commentPlain) TableName() string { return "comment_items" }

type commentLater struct {
	ID    int64     `orm:"pk,comment=รหัส"`
	Code  string    `orm:"size=20,default='-',comment='it''s a code, ไทย; -- ? $1'"`
	Total int32     `orm:"default=5,comment=จำนวน"`
	Seen  time.Time `orm:"nullzero,comment=เห็นล่าสุด"`
}

func (commentLater) TableName() string { return "comment_items" }

// TestCommentsOfOldColumns gives comments to a table made without them, and looks that
// nothing else of its columns changed.
func TestCommentsOfOldColumns(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "comment_items")
		defer dropAll(t, db, "comment_items")
		if err := orm.AutoMigrate(ctx, db, commentPlain{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &commentPlain{Code: "ก", Total: 7}); err != nil {
			t.Fatal(err)
		}
		before, err := db.Columns(ctx, "comment_items")
		if err != nil {
			t.Fatal(err)
		}
		if err := orm.AutoMigrate(ctx, db, commentLater{}); err != nil {
			t.Fatal(err)
		}
		if d != orm.Postgres {
			after, err := db.Columns(ctx, "comment_items")
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatalf("AutoMigrate changed %+v to %+v %v", before, after, err)
			}
			draft, err := orm.Draft(ctx, db, commentLater{})
			if err != nil {
				t.Fatal(err)
			}
			_, alter, ok := strings.Cut(draft, "then run ")
			if !ok || strings.Count(alter, "MODIFY ") != 4 || !strings.HasPrefix(draft, "\n-- NOTE ") || strings.Count(draft, "\n") != 2 {
				t.Fatalf("draft %q", draft)
			}
			if _, err := sqlDB.ExecContext(ctx, strings.TrimSuffix(strings.TrimSpace(alter), ";")); err != nil {
				t.Fatalf("%v in %s", err, alter)
			}
		}
		after, err := db.Columns(ctx, "comment_items")
		if err != nil {
			t.Fatal(err)
		}
		for i, want := range []string{"รหัส", "it's a code, ไทย; -- ? $1", "จำนวน", "เห็นล่าสุด"} {
			if after[i].Comment != want {
				t.Errorf("%s: %q, want %q", after[i].Name, after[i].Comment, want)
			}
			after[i].Comment = ""
		}
		if !reflect.DeepEqual(before, after) {
			t.Errorf("more than the comments changed: %+v, then %+v", before, after)
		}
		if draft, err := orm.Draft(ctx, db, commentLater{}); err != nil || draft != "" {
			t.Errorf("a second draft %q %v", draft, err)
		}
		if got, err := db.From[commentLater]().Eq("code", "ก").One(ctx); err != nil || got.Code != "ก" || got.Total != 7 {
			t.Errorf("the row is %+v %v", got, err)
		}
	})
}

// TestCommentsOfAnotherOwner lets a user who does not own the table start as before.
func TestCommentsOfAnotherOwner(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d != orm.Postgres {
			t.Skip("who may alter a table is asked on Postgres only")
		}
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "comment_items")
		defer dropAll(t, db, "comment_items")
		if err := orm.AutoMigrate(ctx, db, commentPlain{}); err != nil {
			t.Fatal(err)
		}
		err := db.Tx(ctx, func(tx *orm.DB) error {
			for _, s := range []string{"CREATE ROLE orm_comment_guest", "GRANT SELECT, INSERT ON comment_items TO orm_comment_guest", "SET LOCAL ROLE orm_comment_guest"} {
				if _, err := tx.Exec(ctx, orm.Unsafe(s)); err != nil {
					return err
				}
			}
			if plan, err := orm.AutoMigratePlan(ctx, tx, commentLater{}); err != nil || len(plan) != 0 {
				t.Errorf("plan %q %v", plan, err)
			}
			if draft, err := orm.Draft(ctx, tx, commentLater{}); err != nil || !strings.Contains(draft, "only the owner of the table can") {
				t.Errorf("draft %q %v", draft, err)
			}
			return errors.New("undo")
		})
		if err == nil || !strings.Contains(err.Error(), "undo") {
			t.Fatal(err)
		}
	})
}
