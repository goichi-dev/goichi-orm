package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"reflect"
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

// MySQL settles the kind of a parameter at the first run of a prepared
// statement and reads later values as that.
func TestCacheStatementsKinds(t *testing.T) {
	forEachMySQL(t, func(t *testing.T, pool *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		pool.SetMaxOpenConns(1)
		plain, kept := orm.New(pool, d), orm.New(pool, d, orm.CacheStatements(50))
		dropAll(t, plain, "orm_kinds")
		mustExec(t, plain, "CREATE TABLE orm_kinds (id INT PRIMARY KEY, s VARCHAR(40)) CHARACTER SET utf8mb4")
		mustExec(t, plain, "INSERT INTO orm_kinds VALUES (1, 'ไทย'), (2, '2026-12-23 01:02:03.000000'), (3, '0')")
		name := "ไทย"
		values := []any{5, nil, name, 0.5, "😀", true, &name, uint64(1 << 63), []byte("ไทย"), time.Date(2026, 12, 23, 1, 2, 3, 0, time.UTC),
			orm.NewDate(2026, 1, 2), sql.NullString{}, sql.NullString{String: "😀", Valid: true}, -3, "12", "a", "1.5"}
		for range 3 {
			for i := range values {
				for j, v := range []any{values[i], values[(i*5+3)%len(values)], values[i], values[i]} {
					for _, q := range []string{"SELECT ? AS v", "SELECT CONCAT(?, 'x') AS v", "SELECT id FROM orm_kinds WHERE s = ? ORDER BY id", "SELECT id FROM orm_kinds WHERE id > ? ORDER BY id", "SELECT ? + 1 AS v"} {
						want, e1 := orm.Select[map[string]any](ctx, plain, orm.Unsafe(q), v)
						got, e2 := orm.Select[map[string]any](ctx, kept, orm.Unsafe(q), v)
						if fmt.Sprint(e1) != fmt.Sprint(e2) || !reflect.DeepEqual(got, want) {
							t.Fatalf("%s with %v (%d.%d): got %v %v, want %v %v", q, v, i, j, got, e2, want, e1)
						}
					}
				}
			}
		}
		mustExec(t, plain, "DROP TABLE orm_kinds")
	})
}
