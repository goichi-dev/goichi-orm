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

type commentParent struct {
	Code string `orm:"pk,type=varchar(20),comment=รหัสแม่"`
}

func (commentParent) TableName() string { return "comment_items_parent" }

type commentWide struct {
	ID     int64     `orm:"pk,comment=รหัส"`
	Parent string    `orm:"type=varchar(20),comment=แม่"`
	Price  float64   `orm:"type=decimal(10,2),comment=ราคา"`
	Up     time.Time `orm:"type=datetime,readonly,comment=แก้ล่าสุด"`
	Kind   string    `orm:"type=enum('a','b'),comment=ชนิด"`
	Note   *string   `orm:"type=text,comment=หมายเหตุ"`
	Small  int8      `orm:"type=tinyint,comment=เล็ก"`
	Sum    *int64    `orm:"type=bigint,readonly,comment=รวม"`
}

func (commentWide) TableName() string { return "comment_items" }

// TestCommentsKeepTheDefinition gives comments to columns that say much about themselves
// on MySQL and MariaDB, where a comment takes the whole definition again.
func TestCommentsKeepTheDefinition(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d == orm.Postgres {
			t.Skip("Postgres takes a comment alone")
		}
		ctx := context.Background()
		var failed []string
		db := orm.New(sqlDB, d, orm.OnQuery(func(q orm.Query) {
			if q.Err != nil {
				failed = append(failed, q.SQL+": "+q.Err.Error())
			}
		}))
		dropAll(t, db, "comment_items", "comment_items_parent")
		defer dropAll(t, db, "comment_items", "comment_items_parent")
		for _, s := range []string{
			"CREATE TABLE comment_items_parent (code varchar(20) COLLATE utf8mb4_bin NOT NULL PRIMARY KEY) DEFAULT CHARSET=utf8mb4",
			`CREATE TABLE comment_items (id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, parent varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT 'it''s, a',
				price decimal(10,2) NOT NULL DEFAULT 1.50, up datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, kind enum('a','b') CHARACTER SET utf8mb4 NOT NULL DEFAULT 'b',
				note text CHARACTER SET utf8mb4, small tinyint(1) NOT NULL DEFAULT 0, sum bigint GENERATED ALWAYS AS (small + 1) VIRTUAL,
				KEY comment_items_parent_idx (parent), CONSTRAINT comment_items_fk FOREIGN KEY (parent) REFERENCES comment_items_parent (code) ON DELETE CASCADE) DEFAULT CHARSET=latin1`,
			"INSERT INTO comment_items_parent VALUES ('ก')",
			"INSERT INTO comment_items (parent, note) VALUES ('ก', 'x')",
		} {
			if _, err := sqlDB.ExecContext(ctx, s); err != nil {
				t.Fatal(err)
			}
		}
		made := func() string {
			var name, text string
			if err := sqlDB.QueryRowContext(ctx, "SHOW CREATE TABLE comment_items").Scan(&name, &text); err != nil {
				t.Fatal(err)
			}
			return text
		}
		before := made()
		tx, err := sqlDB.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, "UPDATE comment_items SET price = 2"); err != nil {
			t.Fatal(err)
		}
		began := time.Now()
		if err := orm.AutoMigrate(ctx, db, commentWide{}); err != nil {
			t.Fatal(err)
		}
		if took := time.Since(began); took < time.Second || took > 8*time.Second || made() != before || len(failed) != 1 || !strings.Contains(failed[0], "ALGORITHM=INSTANT") {
			t.Errorf("a table in use: %v %q\n%s", took, failed, made())
		}
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}
		failed = nil
		plan, err := orm.AutoMigratePlan(ctx, db, commentParent{}, commentWide{})
		if err != nil || len(plan) != 2 {
			t.Fatalf("plan %q %v", plan, err)
		}
		if draft, err := orm.Draft(ctx, db, commentParent{}, commentWide{}); err != nil || !strings.HasPrefix(draft, strings.Join(plan, ";\n")+";\n") {
			t.Errorf("the draft lacks the statements: %q %v", draft, err)
		}
		if err := orm.AutoMigrate(ctx, db, commentParent{}, commentWide{}); err != nil || len(failed) != 0 {
			t.Fatal(err, failed)
		}
		after := made()
		for _, c := range []string{"รหัส", "แม่", "ราคา", "แก้ล่าสุด", "ชนิด", "หมายเหตุ", "เล็ก"} {
			if strings.Count(after, " COMMENT '"+c+"'") != 1 {
				t.Errorf("no comment %s", c)
			}
			after = strings.Replace(after, " COMMENT '"+c+"'", "", 1)
		}
		if after != before {
			t.Errorf("more than the comments changed:\n%s\n%s", before, after)
		}
		draft, err := orm.Draft(ctx, db, commentParent{}, commentWide{})
		if err != nil || !strings.HasPrefix(draft, "\n-- NOTE ") || !strings.Contains(draft, "sum; write it by hand") || strings.Count(draft, "\n") != 2 {
			t.Errorf("draft %q %v", draft, err)
		}
	})
}

// TestCommentsLeaveTheWaitAsItWas reads the session after AutoMigrate shortened its wait.
func TestCommentsLeaveTheWaitAsItWas(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d == orm.Postgres {
			t.Skip("Postgres has no such wait here")
		}
		ctx := context.Background()
		dropAll(t, orm.New(sqlDB, d), "comment_items")
		defer dropAll(t, orm.New(sqlDB, d), "comment_items")
		conn, err := sqlDB.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if _, err := conn.ExecContext(ctx, "SET SESSION lock_wait_timeout = 77"); err != nil {
			t.Fatal(err)
		}
		db := orm.New(conn, d)
		for _, m := range []any{commentPlain{}, commentLater{}} {
			if err := orm.AutoMigrate(ctx, db, m); err != nil {
				t.Fatal(err)
			}
		}
		var wait int
		var comment string
		if err := conn.QueryRowContext(ctx, "SELECT @@SESSION.lock_wait_timeout, (SELECT COLUMN_COMMENT FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'comment_items' AND COLUMN_NAME = 'total')").Scan(&wait, &comment); err != nil || wait != 77 || comment != "จำนวน" {
			t.Fatal(wait, comment, err)
		}
	})
}
