package itest

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/goichi-dev/goichi-orm"
)

type stmtRow struct {
	ID   int64  `orm:"pk"`
	Name string `orm:"size=50,unique"`
}

func (stmtRow) TableName() string { return "orm_stmts" }

func forEachMySQL(t *testing.T, fn func(t *testing.T, pool *sql.DB, d orm.Dialect)) {
	forEach(t, func(t *testing.T, pool *sql.DB, d orm.Dialect) {
		if isPostgres(d) {
			t.Skip("pgx keeps statements itself")
		}
		fn(t, pool, d)
	})
}

func stmtCount(t *testing.T, db *orm.DB, name string) int {
	t.Helper()
	rows, err := db.Rows(context.Background(), orm.Unsafe("SHOW SESSION STATUS LIKE '"+name+"'"))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var key, value string
	if !rows.Next() || rows.Scan(&key, &value) != nil {
		t.Fatalf("no status %s: %v", name, rows.Err())
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCacheStatements(t *testing.T) {
	forEachMySQL(t, func(t *testing.T, pool *sql.DB, d orm.Dialect) {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		pool.SetMaxOpenConns(1)
		db := orm.New(pool, d, orm.CacheStatements(20))
		dropAll(t, db, "orm_stmts")
		if err := orm.AutoMigrate(ctx, db, stmtRow{}); err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"ก", "b", "c"} {
			if err := orm.Insert(ctx, db, &stmtRow{Name: n}); err != nil {
				t.Fatal(err)
			}
		}
		read := func(db *orm.DB) {
			t.Helper()
			got, err := orm.Get[stmtRow](ctx, db, "SELECT * FROM orm_stmts WHERE id = ?", 1)
			if err != nil || got != (stmtRow{ID: 1, Name: "ก"}) {
				t.Fatalf("got %+v %v", got, err)
			}
		}
		read(db)
		read(db)
		before := stmtCount(t, db, "Com_stmt_prepare")
		for range 10 {
			read(db)
		}
		if n := stmtCount(t, db, "Com_stmt_prepare") - before; n != 0 {
			t.Errorf("10 reads prepared %d times", n)
		}
		if err := db.Tx(ctx, func(tx *orm.DB) error {
			read(tx)
			read(tx)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if n := stmtCount(t, db, "Com_stmt_prepare") - before; n != 0 {
			t.Errorf("a transaction prepared %d times", n)
		}

		for range 3 {
			if err := orm.Insert(ctx, db, &stmtRow{Name: "b"}); !errors.Is(err, orm.ErrDuplicate) {
				t.Fatalf("a duplicate through a kept statement: %v", err)
			}
		}

		mustExec(t, db, "ALTER TABLE orm_stmts ADD COLUMN extra INT NOT NULL DEFAULT 5 FIRST")
		type wide struct {
			ID    int64
			Name  string
			Extra int
		}
		got, err := orm.Get[wide](ctx, db, "SELECT * FROM orm_stmts WHERE id = ?", 1)
		if err != nil || got != (wide{1, "ก", 5}) {
			t.Errorf("after ADD COLUMN: got %+v %v", got, err)
		}
		mustExec(t, db, "ALTER TABLE orm_stmts DROP COLUMN extra, MODIFY name VARCHAR(80) NOT NULL FIRST")
		read(db)
		mustExec(t, db, "DROP TABLE orm_stmts")
		if _, err := orm.Get[stmtRow](ctx, db, "SELECT * FROM orm_stmts WHERE id = ?", 1); err == nil {
			t.Error("read a table that is gone")
		}
		if err := orm.AutoMigrate(ctx, db, stmtRow{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &stmtRow{Name: "ก"}); err != nil {
			t.Fatal(err)
		}
		read(db)

		pool.SetMaxOpenConns(2)
		id, err := orm.Get[int64](ctx, db, "SELECT CONNECTION_ID()")
		if err != nil {
			t.Fatal(err)
		}
		admin, err := sql.Open("mysql", mysqlDSN(d))
		if err != nil {
			t.Fatal(err)
		}
		defer admin.Close()
		if _, err := admin.ExecContext(ctx, "KILL "+strconv.FormatInt(id, 10)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
		read(db)
		read(db)
	})
}

func TestCacheStatementsAtTheServerLimit(t *testing.T) {
	forEachMySQL(t, func(t *testing.T, pool *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		admin, err := sql.Open("mysql", mysqlDSN(d))
		if err != nil {
			t.Fatal(err)
		}
		defer admin.Close()
		if _, err := admin.Exec("SET GLOBAL max_prepared_stmt_count = 3"); err != nil {
			t.Fatal(err)
		}
		defer admin.Exec("SET GLOBAL max_prepared_stmt_count = 16382")
		pool.SetMaxOpenConns(1)
		db := orm.New(pool, d, orm.CacheStatements(100))
		for i := range 60 {
			n, err := orm.Get[int](ctx, db, orm.Unsafe("SELECT ? + "+strconv.Itoa(i/6)), 1)
			if err != nil || n != 1+i/6 {
				t.Fatalf("statement %d: %d %v", i, n, err)
			}
		}
	})
}

func mysqlDSN(d orm.Dialect) string {
	if d == orm.MariaDB {
		return os.Getenv("GOICHI_ORM_MARIADB")
	}
	return os.Getenv("GOICHI_ORM_MYSQL")
}

func TestASKStatementSpeed(t *testing.T) {
	forEachMySQL(t, func(t *testing.T, pool *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		plain, kept := orm.New(pool, d), orm.New(pool, d, orm.CacheStatements(50))
		dropAll(t, plain, "orm_stmts")
		if err := orm.AutoMigrate(ctx, plain, stmtRow{}); err != nil {
			t.Fatal(err)
		}
		for i := range 200 {
			if err := orm.Insert(ctx, plain, &stmtRow{Name: strconv.Itoa(i)}); err != nil {
				t.Fatal(err)
			}
		}
		for name, run := range map[string]func(db *orm.DB, i int) error{
			"ByID": func(db *orm.DB, i int) error {
				_, err := orm.Get[stmtRow](ctx, db, "SELECT * FROM orm_stmts WHERE id = ?", i%200+1)
				return err
			},
			"Page100": func(db *orm.DB, i int) error {
				_, err := orm.Select[stmtRow](ctx, db, "SELECT * FROM orm_stmts WHERE id > ? LIMIT 100", i%100)
				return err
			},
			"Update": func(db *orm.DB, i int) error {
				_, err := db.Exec(ctx, "UPDATE orm_stmts SET name = name WHERE id = ?", i%200+1)
				return err
			},
			"TxByID": func(db *orm.DB, i int) error {
				return db.Tx(ctx, func(tx *orm.DB) error {
					_, err := orm.Get[stmtRow](ctx, tx, "SELECT * FROM orm_stmts WHERE id = ?", i%200+1)
					return err
				})
			},
		} {
			best := [2]time.Duration{time.Hour, time.Hour}
			for range 6 {
				for k, db := range []*orm.DB{plain, kept} {
					start := time.Now()
					for i := range 400 {
						if err := run(db, i); err != nil {
							t.Fatal(err)
						}
					}
					best[k] = min(best[k], time.Since(start)/400)
				}
			}
			t.Logf("ASK %s %s: plain %v, kept %v, x%.2f", d, name, best[0], best[1], float64(best[1])/float64(best[0]))
		}
	})
}
