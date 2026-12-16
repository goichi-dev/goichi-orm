package itest

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

// TestImplicitCommits asks the database which statements commit the
// transaction they are in, and that Exec refuses those and no others.
func TestImplicitCommits(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		statements := []string{
			"CREATE TABLE orm_impl_new (id INT)", "ALTER TABLE orm_impl_other ADD COLUMN b INT", "DROP TABLE orm_impl_other",
			"TRUNCATE TABLE orm_impl_other", "CREATE INDEX orm_impl_other_id_idx ON orm_impl_other (id)",
			"CREATE VIEW orm_impl_view AS SELECT 1 AS a", "DELETE FROM orm_impl_other",
		}
		if isMySQL(d) {
			statements = append(statements, "RENAME TABLE orm_impl_other TO orm_impl_new", "ANALYZE TABLE orm_impl_other", "OPTIMIZE TABLE orm_impl_other",
				"REPAIR TABLE orm_impl_other", "CHECK TABLE orm_impl_other", "FLUSH TABLES", "LOCK TABLES orm_impl_rows WRITE, orm_impl_other WRITE",
				"CREATE TEMPORARY TABLE orm_impl_temp (id INT)", "DROP TEMPORARY TABLE IF EXISTS orm_impl_temp", "SET @a = 1", "DO 1")
		}
		if d == orm.MariaDB {
			statements = append(statements, "CREATE OR REPLACE TABLE orm_impl_new (id INT)", "CREATE OR REPLACE TEMPORARY TABLE orm_impl_temp (id INT)", "ANALYZE SELECT 1")
		}
		for _, s := range statements {
			mustExec(t, db, "DROP VIEW IF EXISTS orm_impl_view")
			dropAll(t, db, "orm_impl_rows", "orm_impl_other", "orm_impl_new")
			mustExec(t, db, "CREATE TABLE orm_impl_rows (id INT)")
			mustExec(t, db, "CREATE TABLE orm_impl_other (id INT)")

			conn, err := sqlDB.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			tx, err := conn.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO orm_impl_rows VALUES (1)"); err != nil {
				t.Fatal(err)
			}
			if _, err := tx.ExecContext(ctx, s); err != nil {
				t.Errorf("%s: %v", s, err)
			}
			_ = tx.Rollback()
			if strings.HasPrefix(s, "LOCK") {
				_, _ = conn.ExecContext(ctx, "UNLOCK TABLES")
			}
			_ = conn.Close()
			commits := count(t, db, "orm_impl_rows") == 1

			refused := false
			_ = db.Tx(ctx, func(tx *orm.DB) error {
				_, err := tx.Exec(ctx, orm.Unsafe(s))
				refused = err != nil && strings.Contains(err.Error(), "commits the transaction")
				return sql.ErrTxDone
			})
			if commits != refused {
				t.Errorf("%s: the database commits: %v, Exec refuses: %v", s, commits, refused)
			}
		}
		mustExec(t, db, "DROP VIEW IF EXISTS orm_impl_view")
	})
}

func TestCheckSQLMode(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if !isMySQL(d) {
			t.Skip("MySQL and MariaDB only")
		}
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_stock")
		if err := orm.AutoMigrate(ctx, db, stock{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, stock{}); err != nil {
			t.Error(err)
		}
		conn, err := sqlDB.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		one := db.With(conn)
		mustExec(t, one, "SET SESSION sql_mode = ''")
		defer mustExec(t, one, "SET SESSION sql_mode = DEFAULT")
		if err := orm.Check(ctx, one, stock{}); err == nil || !strings.Contains(err.Error(), "sql_mode") {
			t.Error(err)
		}
		if err := orm.Insert(ctx, one, &stock{Code: strings.Repeat("x", 30)}); err != nil {
			t.Error("the text was not cut, so Check warns for nothing:", err)
		}
		mustExec(t, one, "SET SESSION sql_mode = 'TRADITIONAL'")
		if err := orm.Check(ctx, one, stock{}); err != nil {
			t.Error(err)
		}
	})
}

func TestLockingRead(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_stock")
		if err := orm.AutoMigrate(ctx, db, stock{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &stock{Code: "para", Left: 1}); err != nil {
			t.Fatal(err)
		}
		err := db.Tx(ctx, func(tx *orm.DB) error {
			if _, err := orm.Get[stock](ctx, db, "SELECT * FROM orm_stock WHERE code = ? FOR UPDATE", "para"); err == nil {
				t.Error("db instead of tx passed")
			}
			s, err := orm.Get[stock](ctx, tx, "SELECT * FROM orm_stock WHERE code = ? FOR UPDATE", "para")
			if err != nil {
				return err
			}
			_, err = orm.Select[stock](ctx, tx, "SELECT * FROM orm_stock FOR UPDATE")
			s.Left--
			if err == nil {
				_, err = orm.Update(ctx, tx, &s, "left")
			}
			return err
		})
		if err != nil {
			t.Error(err)
		}
	})
}
