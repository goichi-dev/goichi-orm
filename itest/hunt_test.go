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
