package itest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	orm "github.com/goichi-dev/goichi-orm"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/lib/pq"
)

type parseOnly func(dsn string) error

func (p parseOnly) Open(dsn string) (driver.Conn, error) { return nil, p(dsn) }

func init() {
	sql.Register("parse-pgx", parseOnly(func(dsn string) error {
		cfg, err := pgconn.ParseConfig(dsn)
		if err != nil {
			return err
		}
		return fmt.Errorf("failed to connect to `user=%s database=%s`: lookup %s: no such host", cfg.User, cfg.Database, cfg.Host)
	}))
	sql.Register("parse-pq", parseOnly(func(dsn string) error {
		cfg, err := pq.NewConfig(dsn)
		if err != nil {
			return err
		}
		return fmt.Errorf("dial tcp: lookup %s: no such host", cfg.Host)
	}))
	sql.Register("parse-mysql", parseOnly(func(dsn string) error {
		cfg, err := mysql.ParseDSN(dsn)
		if err != nil {
			return err
		}
		return fmt.Errorf("dial %s: lookup %s: no such host", cfg.Net, cfg.Addr)
	}))
}

// TestOpenErrorRandom gives the readers of the real drivers connection strings with random
// passwords, most of them written wrong, and looks for the password in the error.
func TestOpenErrorRandom(t *testing.T) {
	const letters, marks = "QXZJKVWY", "/?#@:%&= '\"()\\[],;+"
	ctx := context.Background()
	shown, hidden := 0, 0
	for range 10 * roundsOr(300) {
		var b strings.Builder
		plain := true
		for range 1 + rand.IntN(4) {
			for range 1 + rand.IntN(6) {
				b.WriteByte(letters[rand.IntN(len(letters))])
			}
			if rand.IntN(3) == 0 {
				plain = false
				b.WriteByte(marks[rand.IntN(len(marks))])
			}
		}
		pw := b.String()
		for _, c := range []struct {
			driver  string
			dialect orm.Dialect
			dsns    []string
		}{
			{"parse-pgx", orm.Postgres, []string{"postgres://u:%s@db.host:5432/d", "postgres://u:%s/d", "postgres://u:%s@db.host:5432/d?sslmode=bogus", "postgres://u@db.host/d?password=%s&sslmode=bogus",
				"host=db.host user=u password=%s dbname=d", "host=db.host password='%s' port=x", "host=db.host user=u password=%s", "u:%s@db.host/d"}},
			{"parse-mysql", orm.MySQL, []string{"u:%s@tcp(db.host:3306)/d", "u:%s@tcp(db.host:3306)", "u:%s/d", "u:%s@db.host/d", "u:%stcp(db.host:3306)/d", "u:%s@tcp(db.host:3306/d", "u:%s@tcp(db.host:3306)/d?tls=bogus"}},
		} {
			for _, form := range c.dsns {
				if !strings.Contains(form, "%s@") && !strings.Contains(form, "=") && strings.Contains(pw, "@") {
					continue // u:pass@word/d reads as the host word
				}
				dsn := strings.Replace(form, "%s", pw, 1)
				names := []string{c.driver}
				if c.driver == "parse-pgx" {
					names = append(names, "parse-pq")
				}
				for _, name := range names {
					_, err := orm.Open(ctx, name, dsn, c.dialect)
					if err == nil {
						t.Fatalf("%s took %s", name, dsn)
					}
					text := err.Error()
					parts := strings.FieldsFunc(pw, func(r rune) bool { return strings.ContainsRune(marks, r) && r != '+' })
					if p, err := url.PathUnescape(pw); err == nil {
						parts = append(parts, strings.FieldsFunc(p, func(r rune) bool { return !strings.ContainsRune(letters, r) })...)
					}
					for _, part := range parts {
						if len(part) >= 3 && strings.Contains(text, part) {
							t.Errorf("%s: %q of the password of %s is in: %v", name, part, dsn, err)
						}
					}
					if strings.Contains(text, "is left out") {
						hidden++
						if plain && strings.Contains(form, "@tcp(db.host:3306)/d") {
							t.Fatalf("%s: the error for %s says nothing: %v", name, dsn, err)
						}
					} else {
						shown++
					}
				}
			}
		}
	}
	t.Logf("%d errors shown, %d left out", shown, hidden)
	if shown == 0 || hidden == 0 {
		t.Error("the strings are all of one kind")
	}
}

func TestOpen(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, tg := range targets {
		dsn := os.Getenv(tg.env)
		if dsn == "" {
			continue
		}
		drivers := []string{tg.driver}
		if tg.dialect == orm.Postgres {
			drivers = append(drivers, "postgres")
		}
		for _, name := range drivers {
			t.Run(tg.name+"/"+name, func(t *testing.T) { openAndClose(t, ctx, name, dsn, tg.dialect) })
		}
	}
	t.Run("sqlite", func(t *testing.T) {
		dir := filepath.ToSlash(t.TempDir())
		openAndClose(t, ctx, "sqlite", "file:"+dir+"/open.db", orm.SQLite)
		if _, err := orm.Open(ctx, "sqlite", "file:"+dir+"/none/x.db", orm.SQLite); err == nil || !strings.Contains(err.Error(), "unable to open") {
			t.Errorf("a folder that is not there: %v", err)
		}
		db, err := orm.Open(ctx, "sqlite", ":memory:", orm.SQLite, orm.Pool(orm.PoolConfig{MaxOpen: 1}))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		mustExec(t, db, "CREATE TABLE orm_memory (id INTEGER PRIMARY KEY) STRICT")
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				if _, err := orm.Get[int](ctx, db, "SELECT COUNT(*) FROM orm_memory"); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
	})
}

func openAndClose(t *testing.T, ctx context.Context, driver, dsn string, d orm.Dialect) {
	t.Helper()
	db, err := orm.Open(ctx, driver, dsn, d, orm.Pool(orm.PoolConfig{MaxOpen: 3, MaxIdle: 3, MaxIdleTime: time.Minute, MaxLifetime: time.Hour}), orm.ReadOnly())
	if err != nil {
		t.Fatal(err)
	}
	if n, err := orm.Get[int](ctx, db, "SELECT ? + 1", 1); err != nil || n != 2 {
		t.Errorf("%d, %v", n, err)
	}
	if _, err := orm.Get[int](ctx, db, "SELECT 1 WHERE 1 = 0"); !errors.Is(err, orm.ErrNoRows) {
		t.Errorf("no rows: %v", err)
	}
	if _, err := db.Exec(ctx, "DELETE FROM orm_none"); !errors.Is(err, orm.ErrReadOnly) {
		t.Errorf("a write: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Error(err)
	}
	if _, err := orm.Get[int](ctx, db, "SELECT 1"); err == nil {
		t.Error("a query ran after Close")
	}
}
