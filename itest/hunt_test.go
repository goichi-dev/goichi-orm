package itest

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	orm "github.com/goichi-dev/goichi-orm"
)

type huntRow struct {
	ID   int64
	Name string
}

func (huntRow) TableName() string { return "orm_Hunt" }

func TestJoinWithTwoIDs(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		_, err := orm.Select[huntRow](ctx, db, "SELECT * FROM (SELECT 1 AS id, 'a' AS name) a JOIN (SELECT 2 AS id) b ON 1 = 1")
		if err == nil || !strings.Contains(err.Error(), "twice") {
			t.Errorf("two id columns: %v", err)
		}
		got, err := orm.Get[huntRow](ctx, db, "SELECT a.* FROM (SELECT 1 AS id, 'a' AS name) a JOIN (SELECT 2 AS id) b ON 1 = 1")
		if err != nil || got.ID != 1 {
			t.Error(got, err)
		}
	})
}

func TestMixedCaseTable(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		drop := "DROP TABLE IF EXISTS `orm_Hunt`"
		if d == orm.Postgres {
			drop = `DROP TABLE IF EXISTS "orm_Hunt"`
		}
		clean := func() { mustExec(t, db, drop) }
		clean()
		t.Cleanup(clean)
		for range 2 {
			if err := orm.AutoMigrate(ctx, db, huntRow{}); err != nil {
				t.Fatal(err)
			}
		}
		if err := orm.Check(ctx, db, huntRow{}); err != nil {
			t.Error(err)
		}
	})
}

func TestMigrationSettingsDoNotReachTheApp(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		sqlDB.SetMaxOpenConns(1)
		dropAll(t, db, "orm_hunt_migrations")
		var (
			set = "SET SESSION foreign_key_checks = 0;"
			get = func() (string, error) {
				return orm.Get[string](ctx, db, "SELECT CONCAT(@@foreign_key_checks, '')")
			}
		)
		if d == orm.Postgres {
			set = "SET statement_timeout = '7min';"
			get = func() (string, error) { return orm.Get[string](ctx, db, "SHOW statement_timeout") }
		}
		before, err := get()
		if err != nil {
			t.Fatal(err)
		}
		files := fstest.MapFS{"0001_dump.sql": {Data: []byte(set)}}
		if _, err := orm.Migrate(ctx, db, files, orm.MigrationsTable("orm_hunt_migrations")); err != nil {
			t.Fatal(err)
		}
		if after, err := get(); err != nil || after != before {
			t.Errorf("the setting was %s and is %s after Migrate (%v)", before, after, err)
		}
		if done, err := orm.Migrate(ctx, db, files, orm.MigrationsTable("orm_hunt_migrations")); err != nil || len(done) != 0 {
			t.Error(done, err)
		}
	})
}

func TestInnerTxFailsAtItsEnd(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_hunt_inner")
		mustExec(t, db, "CREATE TABLE orm_hunt_inner (id BIGINT PRIMARY KEY)")
		err := db.Tx(ctx, func(tx *orm.DB) error {
			short, cancel := context.WithCancel(ctx)
			inner := tx.Tx(short, func(tx *orm.DB) error {
				_, err := tx.Exec(ctx, "INSERT INTO orm_hunt_inner (id) VALUES (1)")
				cancel()
				return err
			})
			if !errors.Is(inner, context.Canceled) {
				t.Errorf("inner: %v", inner)
			}
			_, err := tx.Exec(ctx, "INSERT INTO orm_hunt_inner (id) VALUES (2)")
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if n := count(t, db, "orm_hunt_inner"); n != 1 {
			t.Errorf("%d rows: the inner Tx failed but its row was kept", n)
		}
	})
}

type upperRow struct {
	Code string `orm:"pk,size=20"`
	Mail string `orm:"size=50"`
	Note string `orm:"size=50"`
}

func (upperRow) TableName() string { return "orm_hunt_upper" }

func (upperRow) Indexes() []orm.Index {
	return []orm.Index{orm.UniqueIndex("orm_hunt_upper_mail_idx", orm.Upper("mail"))}
}

func TestUpperIndexTarget(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d != orm.Postgres {
			t.Skip("a struct with two unique keys cannot be upserted here")
		}
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_hunt_upper")
		if err := orm.AutoMigrate(ctx, db, upperRow{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, upperRow{}); err != nil {
			t.Error(err)
		}
		for _, r := range []upperRow{{"1", "a@x.com", "old"}, {"2", "A@X.com", "new"}} {
			if err := orm.Upsert(ctx, db, &r, orm.OnConflictIndex("orm_hunt_upper_mail_idx").DoUpdate("note")); err != nil {
				t.Fatal(err)
			}
		}
		got, err := orm.Select[upperRow](ctx, db, "SELECT * FROM orm_hunt_upper")
		if err != nil || len(got) != 1 || got[0] != (upperRow{"1", "a@x.com", "new"}) {
			t.Error(got, err)
		}
	})
}

func TestArrayValue(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d != orm.Postgres {
			t.Skip("no arrays")
		}
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		for _, ids := range [][]int64{{1, 3}, {}} {
			n, err := orm.Get[int](ctx, db, "SELECT COUNT(*) FROM generate_series(1, 4) g WHERE g = ANY(?)", orm.Array(ids))
			if err != nil || n != len(ids) {
				t.Errorf("%v: %d %v", ids, n, err)
			}
		}
	})
}

func TestMigrationFromAMergedBranch(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_hunt_order", "orm_hunt_order_migrations")
		table := orm.MigrationsTable("orm_hunt_order_migrations")
		files := fstest.MapFS{
			"0001_a.sql": {Data: []byte("CREATE TABLE orm_hunt_order (id BIGINT PRIMARY KEY)")},
			"0003_c.sql": {Data: []byte("INSERT INTO orm_hunt_order VALUES (3)")},
		}
		if _, err := orm.Migrate(ctx, db, files, table); err != nil {
			t.Fatal(err)
		}
		files["0002_b.sql"] = &fstest.MapFile{Data: []byte("INSERT INTO orm_hunt_order VALUES (2)")}
		if _, err := orm.Migrate(ctx, db, files, table); err == nil || !strings.Contains(err.Error(), "AllowOutOfOrder") {
			t.Errorf("an older file: %v", err)
		}
		if n := count(t, db, "orm_hunt_order"); n != 1 {
			t.Errorf("%d rows after the refusal", n)
		}
		done, err := orm.Migrate(ctx, db, files, table, orm.AllowOutOfOrder())
		if err != nil || len(done) != 1 || done[0].Version != 2 {
			t.Errorf("%+v %v", done, err)
		}
		if n := count(t, db, "orm_hunt_order"); n != 2 {
			t.Errorf("%d rows", n)
		}
	})
}
