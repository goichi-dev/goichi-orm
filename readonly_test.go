package orm

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

type beginCapture struct {
	captured
	opts *sql.TxOptions
}

func (b *beginCapture) BeginTx(_ context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	b.opts = opts
	return nil, errors.New("captured")
}

func TestReadOnlyStatements(t *testing.T) {
	ctx := context.Background()
	for _, d := range []Dialect{Postgres, MySQL} {
		allowed := []string{
			"SELECT * FROM visit WHERE note = 'delete me; insert into x'",
			"  -- INSERT INTO x\n SELECT 1",
			"/* UPDATE */ SELECT id FROM visit;",
			"WITH v AS (SELECT * FROM visit) SELECT * FROM v",
			"SHOW TABLES",
			"EXPLAIN SELECT * FROM visit",
			"SELECT insert_date, updated_by, deleted FROM visit",
			"SELECT REPLACE(name, 'a', 'b') FROM visit",
			"SELECT 1.5e-3, 2., 0x1F, v1.update_1, a1into, t2.x FROM v1, t2",
		}
		refused := []string{
			"INSERT INTO visit (id) VALUES (1)",
			"update visit SET note = ''",
			"DELETE FROM visit",
			"TRUNCATE visit",
			"CALL cleanup()",
			"WITH d AS (DELETE FROM visit RETURNING *) SELECT * FROM d",
			"SELECT * INTO backup FROM visit",
			"EXPLAIN ANALYZE SELECT 1",
			"EXPLAIN (ANALYZE) DELETE FROM visit",
			"SELECT 1; DELETE FROM visit",
			"SET search_path = other",
			"MERGE INTO visit USING x ON true WHEN MATCHED THEN DELETE",
			"EXPLAIN ANALYSE CREATE TABLE x AS SELECT 1",
			"ROLLBACK TO sp; DELETE FROM visit",
			"SELECT 1.INTO backup",
			"SELECT 0.5INTO backup",
			"SELECT .5INTO backup",
			"SELECT 1e5INTO backup",
			"SELECT 1INTO backup",
			"SELECT 1FOR UPDATE",
		}
		if d == Postgres {
			allowed = append(allowed, `SELECT "update", $$INSERT$$ FROM visit WHERE id = $1`)
			refused = append(refused, "SELECT $$a$$INTO backup", "SELECT $a$x$a$INTO backup")
		} else {
			allowed = append(allowed, "SELECT `delete` FROM visit # UPDATE", "SELECT /*+ MAX_EXECUTION_TIME(1000) */ id FROM visit")
			refused = append(refused, "WITH c AS (SELECT 1) /*!DELETE*/ FROM visit", "/*!DELETE FROM visit WHERE 1 OR*/ VALUES(id) IS NULL",
				"SELECT * FROM visit /*!FOR UPDATE*/", "SELECT 1 /*M!INTO OUTFILE '/tmp/x'*/")
		}
		for _, s := range allowed {
			q := &captured{}
			var args []any
			if d == Postgres && strings.HasSuffix(s, "$1") {
				args = []any{1}
			}
			_, err := New(q, d, ReadOnly()).Rows(ctx, Unsafe(s), args...)
			if errors.Is(err, ErrReadOnly) || q.query == "" {
				t.Errorf("%s: refused %q: %v", d, s, err)
			}
		}
		for _, s := range refused {
			q := &captured{}
			db := New(q, d, ReadOnly())
			_, err1 := db.Rows(ctx, Unsafe(s))
			_, err2 := db.Exec(ctx, Unsafe(s))
			if !errors.Is(err1, ErrReadOnly) || !errors.Is(err2, ErrReadOnly) || q.query != "" {
				t.Errorf("%s: %q sent: %v / %v", d, s, err1, err2)
			}
		}
		q := &captured{}
		_, err := New(q, d, ReadOnly()).With(q).Rows(ctx, "SELECT * FROM visit FOR SHARE")
		if !errors.Is(err, ErrReadOnly) || q.query != "" {
			t.Errorf("%s: a locking SELECT in a transaction: %v", d, err)
		}
	}
}

func TestReadOnlyWordAfterParameter(t *testing.T) {
	for _, s := range []string{"SELECT 1$a$; DELETE FROM visit; $a$", "SELECT $1$a$; DELETE FROM visit; $a$", "SELECT $$a$$$$; DELETE FROM visit; $$", "SELECT 1$a$'$a$ INTO t -- '"} {
		if err := readsOnly(Postgres, s); !errors.Is(err, ErrReadOnly) {
			t.Errorf("%q: %v", s, err)
		}
	}
	if err := readsOnly(Postgres, "SELECT $1INTO backup"); !errors.Is(err, ErrReadOnly) {
		t.Error(err)
	}
	if err := readsOnly(Postgres, "SELECT a$1into FROM visit"); err != nil {
		t.Error(err)
	}
}

func TestReadOnlyWrites(t *testing.T) {
	ctx := context.Background()
	q := &captured{}
	db := New(q, Postgres, ReadOnly())
	v := stocked{ID: 1, Name: "tea"}
	errs := map[string]error{
		"Insert":    Insert(ctx, db, &stocked{Name: "x"}),
		"InsertAll": InsertAll(ctx, db, []stocked{{Name: "x"}, {Name: "y"}}),
		"Upsert":    Upsert(ctx, db, &v, OnConflict().DoUpdateAll()),
	}
	_, errs["Update"] = Update(ctx, db, &v, "name")
	_, errs["UpdateWhere"] = UpdateWhere[stocked](ctx, db, map[string]any{"name": "x"}, "id = ?", 1)
	_, errs["Delete"] = Delete(ctx, db, &v)
	_, errs["DeleteWhere"] = DeleteWhere[stocked](ctx, db, "id = ?", 1)
	_, errs["Migrate"] = Migrate(ctx, db, fstest.MapFS{"0001_a.sql": {Data: []byte("CREATE TABLE a (id int)")}})
	errs["AutoMigrate"] = AutoMigrate(ctx, db, stocked{})
	for name, err := range errs {
		if !errors.Is(err, ErrReadOnly) {
			t.Errorf("%s on a read-only DB: %v", name, err)
		}
	}
	if q.query != "" {
		t.Errorf("sent %q", q.query)
	}

	b := &beginCapture{}
	_ = New(b, MySQL, ReadOnly()).TxOptions(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable}, func(*DB) error { return nil })
	if b.opts == nil || !b.opts.ReadOnly || b.opts.Isolation != sql.LevelSerializable {
		t.Errorf("Tx options %+v", b.opts)
	}
	b = &beginCapture{}
	_ = New(b, MySQL).Tx(ctx, func(*DB) error { return nil })
	if b.opts != nil {
		t.Errorf("a DB that writes begins %+v", b.opts)
	}
}

func FuzzReadOnly(f *testing.F) {
	for _, s := range []string{
		"SELECT 1", "SELECT 'x; DELETE FROM a'", "SELECT 1; DELETE FROM a", "SELECT $$;$$, 1", "SELECT $a$ $$; $a$",
		"SELECT E'\\'; DELETE FROM a; --'", "SELECT 1 -- ;\nFROM a", "SELECT /* /* */ ; */ 1", "SELECT `a;b` FROM t # ;\n",
		"WITH d AS (DELETE FROM a RETURNING *) SELECT * FROM d", "SELECT \"x\"\"; DELETE\" FROM a", "SELECT 'a\\'; DELETE FROM b; -- '",
		"SELECT 1$a$; DELETE FROM a; $a$", "SELECT $1$a$; $a$", "SELECT $$a$$$$; $$", "SELECT 1--1;\nDELETE FROM a", "EXPLAIN ANALYZE SELECT 1", "SELECT * FROM a FOR UPDATE",
	} {
		f.Add(s, true)
		f.Add(s, false)
	}
	f.Fuzz(func(t *testing.T, s string, pg bool) {
		d := MySQL
		if pg {
			d = Postgres
		}
		db := New(&captured{}, d, ReadOnly())
		if db.readOnlyErr(s) != nil {
			return
		}
		stmts, err := splitSQL(d, s)
		if err != nil {
			return
		}
		if len(stmts) > 1 {
			t.Fatalf("ReadOnly let %d statements through as one", len(stmts))
		}
		for _, st := range stmts {
			if strings.ContainsAny(st, "'\"`$-#/.") {
				continue
			}
			words := strings.FieldsFunc(strings.ToUpper(st), func(r rune) bool { return r < 128 && !isIdent(byte(r)) })
			for _, w := range words {
				if slices.Contains(writeWords, w) {
					t.Fatalf("ReadOnly let %s through with no quote or comment around it", w)
				}
			}
		}
	})
}

func TestReadOnlyKnownReads(t *testing.T) {
	const comment = "SELECT 1 /*! INTO OUTFILE 'x' */"
	pg, my := New(&captured{}, Postgres, ReadOnly()), New(&captured{}, MySQL, ReadOnly())
	for range 3 {
		if err := pg.readOnlyErr(comment); err != nil {
			t.Fatal("Postgres:", err)
		}
		if err := my.readOnlyErr(comment); !errors.Is(err, ErrReadOnly) {
			t.Fatal("MySQL took what is only a comment on Postgres:", err)
		}
		if err := pg.readOnlyErr("SELECT 1; DELETE FROM a"); !errors.Is(err, ErrReadOnly) {
			t.Fatal("a refused statement was let through later:", err)
		}
	}
	const query = `SELECT id, lower(name) AS name FROM visit WHERE hospcode = $1`
	if n := testing.AllocsPerRun(100, func() { _ = pg.readOnlyErr(query) }); n != 0 {
		t.Fatalf("%v allocations for a statement seen before", n)
	}
	for i := range maxCachedQueries + 100 {
		if err := pg.readOnlyErr("SELECT " + strconv.Itoa(i)); err != nil {
			t.Fatal(err)
		}
	}
	if n := knownReadCount.Load(); n > maxCachedQueries {
		t.Fatalf("%d statements kept, limit %d", n, maxCachedQueries)
	}
}
