package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	orm "github.com/goichi-dev/goichi-orm"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type target struct {
	name    string
	env     string
	driver  string
	dialect orm.Dialect
}

type person struct {
	ID        int64
	Name      string
	Hospcode  string `db:"hosp"`
	Email     sql.NullString
	CreatedAt time.Time
}

var targets = []target{
	{"postgres", "GOICHI_ORM_POSTGRES", "pgx", orm.Postgres},
	{"mysql", "GOICHI_ORM_MYSQL", "mysql", orm.MySQL},
	{"mariadb", "GOICHI_ORM_MARIADB", "mysql", orm.MariaDB},
}

func forEach(t *testing.T, fn func(t *testing.T, sqlDB *sql.DB, d orm.Dialect)) {
	ran := false
	for _, tg := range targets {
		dsn := os.Getenv(tg.env)
		if dsn == "" {
			continue
		}
		ran = true
		t.Run(tg.name, func(t *testing.T) {
			sqlDB, err := sql.Open(tg.driver, dsn)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { sqlDB.Close() })
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := sqlDB.PingContext(ctx); err != nil {
				t.Fatal(err)
			}
			fn(t, sqlDB, tg.dialect)
		})
	}
	if !ran {
		t.Skip("set GOICHI_ORM_POSTGRES, GOICHI_ORM_MYSQL or GOICHI_ORM_MARIADB to a test database")
	}
}

func createPeople(t *testing.T, db *orm.DB, table string) {
	t.Helper()
	ctx := context.Background()
	idType, textType, timeType := "BIGINT PRIMARY KEY", "TEXT", "TIMESTAMP(6)"
	if isMySQL(db.Dialect()) {
		textType = "VARCHAR(200) CHARACTER SET utf8mb4"
	}
	mustExec(t, db, "DROP TABLE IF EXISTS "+table)
	mustExec(t, db, fmt.Sprintf("CREATE TABLE %s (id %s, name %s NOT NULL, hosp %s NOT NULL, email %s NULL, created_at %s NOT NULL)",
		table, idType, textType, textType, textType, timeType))
	t.Cleanup(func() { _, _ = db.Exec(ctx, orm.Unsafe("DROP TABLE IF EXISTS "+table)) })
}

func mustExec(t *testing.T, db *orm.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(context.Background(), orm.Unsafe(query), args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func count(t *testing.T, db *orm.DB, table string) int64 {
	t.Helper()
	n, err := orm.Get[int64](context.Background(), db, orm.Unsafe("SELECT COUNT(*) FROM "+table))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSelectAndGet(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		var seen []orm.Query
		db := orm.New(sqlDB, d, orm.OnQuery(func(q orm.Query) { seen = append(seen, q) }))
		createPeople(t, db, "orm_people")
		at := time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)
		mustExec(t, db, "INSERT INTO orm_people (id, name, hosp, email, created_at) VALUES (?, ?, ?, ?, ?), (?, ?, ?, ?, ?), (?, ?, ?, ?, ?)",
			1, "สมชาย ใจดี", "10001", "a@example.com", at,
			2, "Mary", "10001", nil, at,
			3, "O'Brien ?", "10002", nil, at)

		people, err := orm.Select[person](ctx, db, "SELECT id, name, hosp, email, created_at FROM orm_people WHERE id IN (?) ORDER BY id", []int{1, 3})
		if err != nil {
			t.Fatal(err)
		}
		if len(people) != 2 || people[0].Name != "สมชาย ใจดี" || people[1].Name != "O'Brien ?" || people[0].Hospcode != "10001" {
			t.Fatalf("got %+v", people)
		}
		if !people[0].Email.Valid || people[0].Email.String != "a@example.com" || people[1].Email.Valid {
			t.Fatalf("emails %+v %+v", people[0].Email, people[1].Email)
		}
		if !people[0].CreatedAt.Equal(at) {
			t.Fatalf("created_at %v, want %v", people[0].CreatedAt, at)
		}

		ptrs, err := orm.Select[*person](ctx, db, "SELECT id, name FROM orm_people WHERE hosp = @hosp ORDER BY id", map[string]any{"hosp": "10001"})
		if err != nil || len(ptrs) != 2 || ptrs[1].Name != "Mary" {
			t.Fatalf("pointers %v %v", ptrs, err)
		}

		none, err := orm.Select[person](ctx, db, "SELECT id FROM orm_people WHERE id = ?", 99)
		if err != nil || none == nil || len(none) != 0 {
			t.Fatalf("no rows gave %v %v", none, err)
		}
		if _, err := orm.Get[person](ctx, db, "SELECT id FROM orm_people WHERE id = ?", 99); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("Get without rows: %v", err)
		}
		name, err := orm.Get[string](ctx, db, "SELECT name FROM orm_people WHERE id = ?", 2)
		if err != nil || name != "Mary" {
			t.Fatalf("scalar %q %v", name, err)
		}
		if _, err := orm.Select[person](ctx, db, "SELECT id, name AS nickname FROM orm_people"); err == nil || !strings.Contains(err.Error(), `"nickname"`) {
			t.Fatalf("unknown column: %v", err)
		}
		if _, err := orm.Get[string](ctx, db, "SELECT name FROM orm_people WHERE email IS NULL ORDER BY id"); !errors.Is(err, orm.ErrManyRows) {
			t.Fatal(err)
		}
		if _, err := orm.Get[string](ctx, db, "SELECT name FROM orm_people WHERE email IS NULL ORDER BY id LIMIT 1"); err != nil {
			t.Fatal(err)
		}
		if _, err := orm.Get[string](ctx, db, "SELECT email FROM orm_people WHERE id = 2"); err == nil {
			t.Fatal("NULL read into a string without an error")
		}

		for _, q := range seen {
			for _, secret := range []string{"สมชาย", "a@example.com", "10001"} {
				if strings.Contains(q.SQL, secret) {
					t.Fatalf("OnQuery shows a value: %s", q.SQL)
				}
			}
		}
		inserts := 0
		for _, q := range seen {
			if strings.HasPrefix(q.SQL, "INSERT") && q.Args == 15 && q.Err == nil {
				inserts++
			}
		}
		if inserts != 1 {
			t.Fatalf("OnQuery saw %d inserts with 15 values in %d statements", inserts, len(seen))
		}
		if isPostgres(d) {
			mustExec(t, db, "SELECT pg_sleep(0.05)")
		} else {
			mustExec(t, db, "DO SLEEP(0.05)")
		}
		if took := seen[len(seen)-1].Duration; took < 30*time.Millisecond || took > 5*time.Second {
			t.Fatalf("OnQuery says that a sleep of 50 ms took %v", took)
		}
	})
}

func TestTransactions(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		createPeople(t, db, "orm_tx")
		insert := func(tx *orm.DB, id int) error {
			_, err := tx.Exec(ctx, "INSERT INTO orm_tx (id, name, hosp, created_at) VALUES (?, ?, ?, ?)", id, "n", "h", time.Now())
			return err
		}

		if err := db.Tx(ctx, func(tx *orm.DB) error { return insert(tx, 1) }); err != nil {
			t.Fatal(err)
		}
		boom := errors.New("boom")
		if err := db.Tx(ctx, func(tx *orm.DB) error {
			if err := insert(tx, 2); err != nil {
				return err
			}
			return boom
		}); !errors.Is(err, boom) {
			t.Fatalf("Tx returned %v", err)
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("panic was swallowed")
				}
			}()
			_ = db.Tx(ctx, func(tx *orm.DB) error {
				_ = insert(tx, 3)
				panic("handler bug")
			})
		}()
		if n := count(t, db, "orm_tx"); n != 1 {
			t.Fatalf("%d rows after a commit, an error and a panic; want 1", n)
		}

		err := db.Tx(ctx, func(tx *orm.DB) error {
			if err := insert(tx, 10); err != nil {
				return err
			}
			if err := tx.Tx(ctx, func(inner *orm.DB) error {
				if err := insert(inner, 11); err != nil {
					return err
				}
				return boom
			}); !errors.Is(err, boom) {
				return fmt.Errorf("inner Tx returned %v", err)
			}
			return tx.Tx(ctx, func(inner *orm.DB) error { return insert(inner, 12) })
		})
		if err != nil {
			t.Fatal(err)
		}
		ids, err := orm.Select[int64](ctx, db, "SELECT id FROM orm_tx ORDER BY id")
		if err != nil || fmt.Sprint(ids) != "[1 10 12]" {
			t.Fatalf("after savepoints ids = %v (%v), want [1 10 12]", ids, err)
		}
		if err := db.Tx(ctx, func(tx *orm.DB) error {
			return tx.TxOptions(ctx, &sql.TxOptions{ReadOnly: true}, func(*orm.DB) error { return nil })
		}); err == nil {
			t.Fatal("options inside a transaction were accepted")
		}
	})
}

func TestSqlxSharesTheTransaction(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		driver := "pgx"
		if isMySQL(d) {
			driver = "mysql"
		}
		xdb := sqlx.NewDb(sqlDB, driver)
		db := orm.New(xdb, d)
		createPeople(t, db, "orm_sqlx")

		xtx, err := xdb.BeginTxx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		tx := db.With(xtx)
		mustExec(t, tx, "INSERT INTO orm_sqlx (id, name, hosp, created_at) VALUES (?, ?, ?, ?)", 1, "x", "h", time.Now())
		var n int
		if err := xtx.GetContext(ctx, &n, xtx.Rebind("SELECT COUNT(*) FROM orm_sqlx WHERE id = ?"), 1); err != nil || n != 1 {
			t.Fatalf("sqlx does not see the row in the shared transaction: %d %v", n, err)
		}
		if err := tx.Tx(ctx, func(inner *orm.DB) error {
			mustExec(t, inner, "INSERT INTO orm_sqlx (id, name, hosp, created_at) VALUES (?, ?, ?, ?)", 2, "y", "h", time.Now())
			return errors.New("undo")
		}); err == nil {
			t.Fatal("savepoint error lost")
		}
		if err := xtx.Rollback(); err != nil {
			t.Fatal(err)
		}
		if c := count(t, db, "orm_sqlx"); c != 0 {
			t.Fatalf("%d rows after the sqlx rollback", c)
		}
	})
}

// TestPlaceholdersAsTheServerReadsThem builds random select lists of strings,
// comments, quoted identifiers and placeholders, and checks that the server
// put each value exactly where goichi-orm saw a placeholder.
func TestPlaceholdersAsTheServerReadsThem(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		type item struct {
			sql  string
			want string
		}
		cast := "CAST(%s AS TEXT)"
		literals := []item{
			{"'a?b'", "a?b"}, {"'it''s ?'", "it's ?"}, {"/* ? */ 'c'", "c"}, {"'d' -- ?\n", "d"},
			{"'ทดสอบ ?'", "ทดสอบ ?"}, {`'@x'`, "@x"},
		}
		if d == orm.Postgres {
			literals = append(literals,
				item{`E'x\'?'`, "x'?"}, item{"$$?$$", "?"}, item{"$t$ $$ ? $t$", " $$ ? "}, item{`'back\'`, `back\`},
				item{"E'p'\n  '\\'?'", "p'?"}, item{"E'p' -- ?\n '\\'?'", "p'?"}, item{"'p'\n'\\'", `p\`}, item{"'r' -- ?\r", "r"},
				item{"/* /* ? */ ? */ 'n'", "n"}, item{`CAST('{"k":1}'::jsonb ?? 'k' AS TEXT)`, "true"},
				item{`(SELECT "q?" FROM (SELECT 'v' AS "q?") s)`, "v"})
		} else {
			cast = "CAST(%s AS CHAR(40))"
			literals = append(literals,
				item{`'a\'?'`, "a'?"}, item{`"dq?"`, "dq?"}, item{"'e' # ?\n", "e"},
				item{"(SELECT `q?` FROM (SELECT 'v' AS `q?`) s)", "v"})
		}
		rng := rand.New(rand.NewPCG(1, 2))
		for round := range 300 {
			n := 1 + rng.IntN(8)
			var parts []string
			var want []string
			var args []any
			for range n {
				if rng.IntN(3) == 0 {
					v := fmt.Sprintf("v%d-%d", round, len(args))
					args = append(args, v)
					parts = append(parts, fmt.Sprintf(cast, "?"))
					want = append(want, v)
					continue
				}
				it := literals[rng.IntN(len(literals))]
				parts = append(parts, it.sql)
				want = append(want, it.want)
			}
			query := "SELECT " + strings.Join(parts, ", ")
			rows, err := db.Rows(ctx, orm.Unsafe(query), args...)
			if err != nil {
				t.Fatalf("round %d: %v\n%s", round, err, query)
			}
			got := make([]string, n)
			dest := make([]any, n)
			for i := range got {
				dest[i] = &got[i]
			}
			if !rows.Next() {
				rows.Close()
				t.Fatalf("round %d: no row: %v", round, rows.Err())
			}
			err = rows.Scan(dest...)
			rows.Close()
			if err != nil {
				t.Fatalf("round %d: %v\n%s", round, err, query)
			}
			if strings.Join(got, "|") != strings.Join(want, "|") {
				t.Fatalf("round %d: server read\n %q\nwant\n %q\n%s", round, got, want, query)
			}
		}
	})
}

func isMySQL(d orm.Dialect) bool { return d != orm.Postgres }
