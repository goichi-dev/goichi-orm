package itest

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

func isPostgres(d orm.Dialect) bool { return d == orm.Postgres }

func dropAll(t *testing.T, db *orm.DB, tables ...string) {
	t.Helper()
	drop := func() {
		for _, tb := range tables {
			_, _ = db.Exec(context.Background(), orm.Unsafe("DROP TABLE IF EXISTS "+tb))
		}
	}
	drop()
	t.Cleanup(drop)
}

func TestMigrate(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_mig_items", "orm_mig_log", "orm_mig_v")
		table := orm.MigrationsTable("orm_mig_v")
		third := `CREATE FUNCTION orm_mig_log_fn() RETURNS trigger AS $$
BEGIN
  INSERT INTO orm_mig_log VALUES (NEW.id);
  RETURN NEW;
END $$ LANGUAGE plpgsql;
CREATE TRIGGER orm_mig_log_tr AFTER INSERT ON orm_mig_items FOR EACH ROW EXECUTE FUNCTION orm_mig_log_fn();
SELECT '{"a":1}'::jsonb ? 'a';`
		if !isPostgres(d) {
			third = `DELIMITER //
CREATE TRIGGER orm_mig_log_tr AFTER INSERT ON orm_mig_items FOR EACH ROW
BEGIN
  INSERT INTO orm_mig_log VALUES (NEW.id);
END//
DELIMITER ;
SELECT 'a?b';`
		}
		if isPostgres(d) {
			t.Cleanup(func() { _, _ = db.Exec(ctx, "DROP FUNCTION IF EXISTS orm_mig_log_fn() CASCADE") })
		}
		fsys := fstest.MapFS{
			"0001_create.sql": {Data: []byte("-- items and their log\nCREATE TABLE orm_mig_items (id INT PRIMARY KEY, name VARCHAR(50) NOT NULL);\r\nCREATE TABLE orm_mig_log (id INT NOT NULL);\r\n")},
			"0002_seed.sql":   {Data: []byte("INSERT INTO orm_mig_items VALUES (1, 'one; two');")},
			"0003_log.sql":    {Data: []byte(third)},
		}
		done, err := orm.Migrate(ctx, db, fsys, table)
		if err != nil || len(done) != 3 || done[2].Name != "log" {
			t.Fatalf("first run %+v %v", done, err)
		}
		if n := count(t, db, "orm_mig_items"); n != 1 {
			t.Fatalf("seed rows %d", n)
		}
		mustExec(t, db, "INSERT INTO orm_mig_items VALUES (2, 'x')")
		if n := count(t, db, "orm_mig_log"); n != 1 {
			t.Fatalf("trigger did not run: %d", n)
		}

		if done, err := orm.Migrate(ctx, db, fsys, table); err != nil || len(done) != 0 {
			t.Fatalf("second run %+v %v", done, err)
		}

		fsys["0004_more.sql"] = &fstest.MapFile{Data: []byte("ALTER TABLE orm_mig_items ADD note VARCHAR(20) NULL")}
		if done, err := orm.Migrate(ctx, db, fsys, table); err != nil || len(done) != 1 || done[0].Version != 4 {
			t.Fatalf("new file %+v %v", done, err)
		}

		states, err := orm.MigrationStatus(ctx, db, fsys, table)
		if err != nil || len(states) != 4 {
			t.Fatalf("status %+v %v", states, err)
		}
		for _, s := range states {
			if !s.Applied || s.Dirty || s.Changed || s.Missing || time.Since(s.AppliedAt) > time.Hour || time.Since(s.AppliedAt) < -time.Hour {
				t.Fatalf("state %+v", s)
			}
		}

		fsys["0002_seed.sql"] = &fstest.MapFile{Data: []byte("INSERT INTO orm_mig_items VALUES (1, 'changed');")}
		fsys["0005_never.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE orm_mig_never (id INT)")}
		delete(fsys, "0004_more.sql")
		_, err = orm.Migrate(ctx, db, fsys, table)
		if err == nil || !strings.Contains(err.Error(), "0002_seed.sql was changed") || !strings.Contains(err.Error(), "4 (more) was applied but its file is gone") {
			t.Fatalf("changed and gone: %v", err)
		}
		if ok, _ := orm.Get[bool](ctx, db, orm.Unsafe(existsSQL(d)), "orm_mig_never"); ok {
			t.Fatal("a pending migration ran although the checks failed")
		}
		states, _ = orm.MigrationStatus(ctx, db, fsys, table)
		if len(states) != 5 || !states[1].Changed || !states[3].Missing || states[4].Applied {
			t.Fatalf("status after changes %+v", states)
		}

		empty, err := orm.MigrationStatus(ctx, db, fsys, orm.MigrationsTable("orm_mig_none"))
		if err != nil || len(empty) != 4 || empty[0].Applied {
			t.Fatalf("status without the table %+v %v", empty, err)
		}

		if err := db.Tx(ctx, func(tx *orm.DB) error {
			_, err := orm.Migrate(ctx, tx, fsys, table)
			return err
		}); err == nil || !strings.Contains(err.Error(), "not a transaction") {
			t.Fatalf("Migrate in a transaction: %v", err)
		}
	})
}

func existsSQL(d orm.Dialect) string {
	if isPostgres(d) {
		return "SELECT to_regclass(?) IS NOT NULL"
	}
	return "SELECT COUNT(*) > 0 FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?"
}

func TestMigrateFailure(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_mig_f1", "orm_mig_f2", "orm_mig_fv")
		table := orm.MigrationsTable("orm_mig_fv")
		fsys := fstest.MapFS{
			"1_ok.sql":  {Data: []byte("CREATE TABLE orm_mig_f1 (id INT)")},
			"2_bad.sql": {Data: []byte("CREATE TABLE orm_mig_f2 (id INT);\nINSERT INTO orm_mig_nope VALUES (1);")},
		}
		done, err := orm.Migrate(ctx, db, fsys, table)
		if err == nil || len(done) != 1 || done[0].Version != 1 {
			t.Fatalf("failing run %+v %v", done, err)
		}
		f2, _ := orm.Get[bool](ctx, db, orm.Unsafe(existsSQL(d)), "orm_mig_f2")
		states, serr := orm.MigrationStatus(ctx, db, fsys, table)
		if serr != nil {
			t.Fatal(serr)
		}
		if isPostgres(d) {
			if !strings.Contains(err.Error(), "nothing of it was applied") || f2 || states[1].Applied {
				t.Fatalf("Postgres must roll the file back: %v, table %v, %+v", err, f2, states[1])
			}
			return
		}
		if !strings.Contains(err.Error(), "statement 2 of 2") || !f2 || !states[1].Dirty {
			t.Fatalf("MySQL must keep it dirty: %v, table %v, %+v", err, f2, states[1])
		}
		fsys["2_bad.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE orm_mig_f2 (id INT);")}
		if _, err := orm.Migrate(ctx, db, fsys, table); err == nil || !strings.Contains(err.Error(), "did not finish") {
			t.Fatalf("dirty must block: %v", err)
		}
		mustExec(t, db, "DROP TABLE orm_mig_f2")
		mustExec(t, db, "DELETE FROM orm_mig_fv WHERE version = 2")
		if done, err := orm.Migrate(ctx, db, fsys, table); err != nil || len(done) != 1 {
			t.Fatalf("after the fix %+v %v", done, err)
		}
	})
}

func TestMigrateConcurrent(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_mig_c", "orm_mig_cv")
		sleep := "SELECT pg_sleep(0.3);"
		if !isPostgres(d) {
			sleep = "DO SLEEP(0.3);"
		}
		fsys := fstest.MapFS{
			"1_create.sql": {Data: []byte("CREATE TABLE orm_mig_c (n INT);")},
			"2_insert.sql": {Data: []byte(sleep + "\nINSERT INTO orm_mig_c VALUES (1);")},
			"3_insert.sql": {Data: []byte("INSERT INTO orm_mig_c VALUES (2);")},
		}
		var (
			wg    sync.WaitGroup
			mu    sync.Mutex
			total int
			errs  []error
		)
		for range 6 {
			wg.Go(func() {
				done, err := orm.Migrate(ctx, db, fsys, orm.MigrationsTable("orm_mig_cv"))
				mu.Lock()
				defer mu.Unlock()
				total += len(done)
				if err != nil {
					errs = append(errs, err)
				}
			})
		}
		wg.Wait()
		if len(errs) > 0 || total != 3 {
			t.Fatalf("applied %d, errors %v", total, errs)
		}
		if n := count(t, db, "orm_mig_c"); n != 2 {
			t.Fatalf("rows %d, want 2", n)
		}
		if stats := sqlDB.Stats(); stats.InUse != 0 {
			t.Fatalf("connections still in use: %d", stats.InUse)
		}
	})
}

func TestMigrateNoTransaction(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if !isPostgres(d) {
			t.Skip("Postgres only")
		}
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_mig_n", "orm_mig_nv")
		table := orm.MigrationsTable("orm_mig_nv")
		fsys := fstest.MapFS{
			"1_create.sql": {Data: []byte("CREATE TABLE orm_mig_n (id INT)")},
			"2_index.sql":  {Data: []byte("CREATE INDEX CONCURRENTLY orm_mig_n_id_idx ON orm_mig_n (id);")},
		}
		if _, err := orm.Migrate(ctx, db, fsys, table); err == nil || !strings.Contains(err.Error(), "orm:no-transaction") {
			t.Fatalf("CONCURRENTLY in a transaction: %v", err)
		}
		fsys["2_index.sql"] = &fstest.MapFile{Data: []byte("-- orm:no-transaction\nCREATE INDEX CONCURRENTLY orm_mig_n_id_idx ON orm_mig_n (id);\nCREATE INDEX CONCURRENTLY orm_mig_n_id2_idx ON orm_mig_n (id);")}
		if done, err := orm.Migrate(ctx, db, fsys, table); err != nil || len(done) != 1 {
			t.Fatalf("no-transaction %+v %v", done, err)
		}
		n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM pg_indexes WHERE tablename = 'orm_mig_n'")
		if err != nil || n != 2 {
			t.Fatalf("indexes %d %v", n, err)
		}
	})
}
