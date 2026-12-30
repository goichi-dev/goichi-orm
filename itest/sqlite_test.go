package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
	_ "modernc.org/sqlite"
)

type liteUser struct {
	ID        int64
	Email     string `orm:"unique"`
	Name      string
	Score     float64
	Active    bool
	Note      *string
	Seen      *time.Time
	Checked   sql.NullTime
	Kind      string         `orm:"omitzero"`
	Tags      map[string]int `orm:"json"`
	Version   int64          `orm:"version"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (liteUser) TableName() string { return "lite_users" }

func openSQLite(t *testing.T, opts ...orm.Option) (*orm.DB, *sql.DB) {
	t.Helper()
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "t.db")) + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(50)&_pragma=journal_mode(WAL)"
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	db := orm.New(sqlDB, orm.SQLite, opts...)
	mustExec(t, db, `CREATE TABLE lite_users (id INTEGER PRIMARY KEY, email TEXT NOT NULL UNIQUE, name TEXT NOT NULL,
		score REAL NOT NULL, active INTEGER NOT NULL, note TEXT, seen TEXT, checked TEXT, kind TEXT NOT NULL DEFAULT 'plain',
		tags TEXT, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL) STRICT`)
	mustExec(t, db, `CREATE TABLE lite_visits (id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES lite_users (id)) STRICT`)
	return db, sqlDB
}

func TestSQLiteRoundTrip(t *testing.T) {
	ctx := context.Background()
	db, _ := openSQLite(t)
	bangkok := time.FixedZone("ICT", 7*3600)
	seen := time.Date(2026, 12, 23, 1, 2, 3, 456789000, bangkok)
	u := liteUser{Email: "a@x", Name: "สมชาย O'Brien", Score: 1.5, Active: true, Seen: &seen, Tags: map[string]int{"a": 1}}
	if err := orm.Insert(ctx, db, &u); err != nil {
		t.Fatal(err)
	}
	if u.ID != 1 || u.Version != 1 {
		t.Fatalf("after Insert: %+v", u)
	}
	got, err := orm.Find[liteUser](ctx, db, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != u.Name || got.Score != 1.5 || !got.Active || got.Note != nil || got.Checked.Valid || got.Kind != "plain" || got.Tags["a"] != 1 ||
		!got.Seen.Equal(seen) || !got.CreatedAt.Equal(u.CreatedAt) || got.CreatedAt.Location() != time.UTC {
		t.Fatalf("read back %+v, wrote %+v", got, u)
	}
	text, err := orm.Get[string](ctx, db, "SELECT seen FROM lite_users")
	if err != nil || text != "2026-12-22 18:02:03.456789" {
		t.Fatalf("stored time %q %v", text, err)
	}
	at, err := orm.Get[time.Time](ctx, db, "SELECT MAX(seen) FROM lite_users")
	if err != nil || !at.Equal(seen) {
		t.Fatalf("scalar time %v %v", at, err)
	}
	if none, err := orm.Get[sql.NullTime](ctx, db, "SELECT MAX(checked) FROM lite_users"); err != nil || none.Valid {
		t.Fatalf("NULL time %v %v", none, err)
	}
	if _, err := orm.Get[time.Time](ctx, db, "SELECT MAX(checked) FROM lite_users"); err == nil {
		t.Fatal("NULL read into time.Time")
	}
	if _, err := orm.Get[time.Time](ctx, db, "SELECT CURRENT_TIMESTAMP"); err != nil {
		t.Fatal(err)
	}
	if _, err := orm.Get[time.Time](ctx, db, "SELECT name FROM lite_users"); err == nil || strings.Contains(err.Error(), "สมชาย") {
		t.Fatalf("a name read as a time: %v", err)
	}
	found, err := orm.Select[liteUser](ctx, db, "SELECT * FROM lite_users WHERE seen = @at AND seen >= @from", map[string]any{"at": seen.UTC(), "from": &seen})
	if err != nil || len(found) != 1 {
		t.Fatalf("by time %d %v", len(found), err)
	}

	got.Name = "new"
	if n, err := orm.Update(ctx, db, &got, "name"); err != nil || n != 1 || got.Version != 2 {
		t.Fatalf("Update %d %v %d", n, err, got.Version)
	}
	if _, err := orm.Update(ctx, db, &u, "name"); !errors.Is(err, orm.ErrStale) {
		t.Fatalf("stale Update: %v", err)
	}
	if n, err := orm.UpdateWhere[liteUser](ctx, db, map[string]any{"score": orm.Expr("score + ?", 2)}, "id = ?", 1); err != nil || n != 1 {
		t.Fatalf("UpdateWhere %d %v", n, err)
	}
	if s, err := orm.Get[float64](ctx, db, "SELECT score FROM lite_users"); err != nil || s != 3.5 {
		t.Fatalf("score %v %v", s, err)
	}
}

func TestSQLiteInsertAllAndUpsert(t *testing.T) {
	ctx := context.Background()
	var sent []string
	db, _ := openSQLite(t, orm.OnQuery(func(q orm.Query) { sent = append(sent, q.SQL) }))
	rows := make([]liteUser, 6000)
	for i := range rows {
		rows[i] = liteUser{Email: fmt.Sprintf("u%d@x", i), Name: "n"}
		if i >= 5990 {
			rows[i].Kind = "special"
		}
	}
	if err := orm.InsertAll(ctx, db, rows); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, "lite_users"); n != 6000 {
		t.Fatalf("%d rows", n)
	}
	kinds, err := orm.Select[string](ctx, db, "SELECT kind || ' ' || COUNT(*) FROM lite_users GROUP BY kind ORDER BY kind")
	if err != nil || fmt.Sprint(kinds) != "[plain 5990 special 10]" {
		t.Fatalf("kinds %v %v", kinds, err)
	}
	bad := []liteUser{{Email: "fresh@x"}, {Email: "u1@x", Kind: "other"}}
	err = orm.InsertAll(ctx, db, bad)
	if !errors.Is(err, orm.ErrDuplicate) || orm.Constraint(err) != "lite_users.email" {
		t.Fatalf("duplicate: %v, constraint %q", err, orm.Constraint(err))
	}
	if n := count(t, db, "lite_users"); n != 6000 {
		t.Fatalf("%d rows after a refused InsertAll", n)
	}

	up := []liteUser{{Email: "u1@x", Name: "changed"}, {Email: "u2@x", Name: "changed", Kind: "k"}, {Email: "new@x", Name: "new"}}
	if err := orm.UpsertAll(ctx, db, up, orm.OnConflict("email").DoUpdate("name")); err != nil {
		t.Fatal(err)
	}
	got, err := orm.Select[string](ctx, db, "SELECT name || version FROM lite_users WHERE email IN (?) ORDER BY email", []string{"u1@x", "u2@x", "new@x"})
	if err != nil || fmt.Sprint(got) != "[new1 changed2 changed2]" {
		t.Fatalf("after UpsertAll %v %v", got, err)
	}
	if err := orm.Upsert(ctx, db, &liteUser{Email: "u1@x", Name: "no"}, orm.OnConflict("email").DoNothing()); err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(ctx, "INSERT INTO lite_visits (user_id) VALUES (?)", 999999)
	if !errors.Is(err, orm.ErrForeignKey) {
		t.Fatalf("foreign key: %v", err)
	}
	_, err = db.Exec(ctx, "INSERT INTO lite_visits (id, user_id) VALUES (1, 1), (1, 1)")
	if !errors.Is(err, orm.ErrDuplicate) || orm.Constraint(err) != "lite_visits.id" {
		t.Fatalf("primary key: %v, constraint %q", err, orm.Constraint(err))
	}
	if len(sent) == 0 {
		t.Fatal("OnQuery saw nothing")
	}
}

type liteEmpty struct {
	ID int64
	A  string `orm:"omitzero"`
}

func (liteEmpty) TableName() string { return "lite_empty" }

func TestSQLiteDefaultValues(t *testing.T) {
	ctx := context.Background()
	db, _ := openSQLite(t)
	mustExec(t, db, "CREATE TABLE lite_empty (id INTEGER PRIMARY KEY, a TEXT NOT NULL DEFAULT 'd') STRICT")
	v := liteEmpty{}
	if err := orm.Insert(ctx, db, &v); err != nil || v.ID != 1 {
		t.Fatalf("Insert of defaults: %d %v", v.ID, err)
	}
	if err := orm.InsertAll(ctx, db, make([]liteEmpty, 3)); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, "lite_empty"); n != 4 {
		t.Fatalf("%d rows", n)
	}
}

func TestSQLiteFilterSortKeyset(t *testing.T) {
	ctx := context.Background()
	db, _ := openSQLite(t)
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	rows := make([]liteUser, 25)
	for i := range rows {
		rows[i] = liteUser{Email: fmt.Sprintf("u%02d@x", i), Name: "n", CreatedAt: at.Add(time.Duration(i/3) * time.Hour)}
		if i%4 != 0 {
			s := at.Add(time.Duration(i) * time.Minute)
			rows[i].Seen = &s
		}
	}
	rows[3].Name, rows[4].Name = "100%", "100x"
	if err := orm.InsertAll(ctx, db, rows); err != nil {
		t.Fatal(err)
	}
	var f orm.Filter
	f.Contains("name", "0%")
	names, err := orm.Select[string](ctx, db, "SELECT name FROM lite_users WHERE ?", f)
	if err != nil || fmt.Sprint(names) != "[100%]" {
		t.Fatalf("Contains %v %v", names, err)
	}
	if names, err = orm.Select[string](ctx, db, `SELECT name FROM lite_users WHERE name LIKE ? ESCAPE '\'`, orm.EscapeLike("100%")); err != nil || len(names) != 1 {
		t.Fatalf("LIKE with ESCAPE %v %v", names, err)
	}
	if _, err = orm.Select[string](ctx, db, "SELECT name FROM lite_users WHERE name LIKE ?", "a%"); err == nil {
		t.Fatal("LIKE ? without ESCAPE was sent")
	}
	for _, sortBy := range []string{"created_at", "-created_at", "seen", "-seen"} {
		o := orm.Sort(sortBy, "created_at", "seen")
		all, err := orm.Select[int64](ctx, db, "SELECT id FROM lite_users ORDER BY ?", orm.CursorPage[liteUser](o, "").Order())
		if err != nil {
			t.Fatal(err)
		}
		var ids []int64
		cursor := ""
		for range 20 {
			p := orm.CursorPage[liteUser](o, cursor)
			page, err := orm.Select[liteUser](ctx, db, "SELECT * FROM lite_users WHERE ? ORDER BY ? LIMIT ?", p.After(), p.Order(), 4)
			if err != nil {
				t.Fatalf("%s: %v", sortBy, err)
			}
			for _, u := range page {
				ids = append(ids, u.ID)
			}
			if cursor, err = p.Next(page, 4); err != nil {
				t.Fatal(err)
			}
			if cursor == "" {
				break
			}
		}
		if fmt.Sprint(ids) != fmt.Sprint(all) {
			t.Fatalf("%s: pages %v, want %v", sortBy, ids, all)
		}
	}
	order := orm.Sort("name", "name")
	if _, err := orm.Select[int64](ctx, db, "SELECT id FROM lite_users ORDER BY ?", order.Thai("name")); err == nil {
		t.Fatal("Thai order was accepted")
	}
}

func TestSQLiteRefusesWhatWouldBeSilent(t *testing.T) {
	ctx := context.Background()
	db, _ := openSQLite(t)
	for _, q := range []string{"SELECT :a", "SELECT $a", "SELECT @a", "SELECT ?1", "SELECT #a", "SELECT ??", "SELECT:a", "SELECT :ก", "SELECT ?, :a"} {
		if v, err := orm.Get[any](ctx, db, orm.Unsafe(q), 1); err == nil {
			t.Errorf("%s gave %v", q, v)
		}
	}
	for _, q := range []string{"SELECT :a", "SELECT $a", "SELECT @a", "SELECT #a"} {
		if v, err := orm.Get[any](ctx, db, orm.Unsafe(q)); err == nil || !strings.HasPrefix(err.Error(), "orm: ") {
			t.Errorf("%s without values was sent: %v %v", q, v, err)
		}
	}
	if got, err := orm.Get[string](ctx, db, `SELECT ? || ':a $b @c ?1 \'`, "x"); err != nil || got != `x:a $b @c ?1 \` {
		t.Errorf("markers in a string: %q %v", got, err)
	}
	if got, err := orm.Get[int64](ctx, db, "SELECT [a?b] FROM (SELECT ? AS [a?b])", 7); err != nil || got != 7 {
		t.Errorf("bracket name: %d %v", got, err)
	}
	nan := 0.0
	if _, err := db.Exec(ctx, "SELECT ?", nan/nan); err == nil {
		t.Error("NaN was sent")
	}
	if _, err := db.Exec(ctx, "SELECT ?", time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Error("year 10000 was sent")
	}
	mustExec(t, db, "CREATE TABLE lite_log (n INTEGER) STRICT")
	mustExec(t, db, "CREATE TRIGGER lite_t AFTER INSERT ON lite_visits BEGIN INSERT INTO lite_log VALUES (1); INSERT INTO lite_log VALUES (2); END")
	if _, err := db.Exec(ctx, "END"); err == nil {
		t.Error("END was sent")
	}
}

func TestSQLiteTransactionEndedByTheDatabase(t *testing.T) {
	ctx := context.Background()
	db, _ := openSQLite(t)
	mustExec(t, db, "CREATE TABLE lite_roll (id INTEGER PRIMARY KEY ON CONFLICT ROLLBACK) STRICT")
	err := db.Tx(ctx, func(tx *orm.DB) error {
		mustExec(t, tx, "INSERT INTO lite_roll VALUES (1)")
		if _, err := tx.Exec(ctx, "INSERT INTO lite_roll VALUES (1)"); !errors.Is(err, orm.ErrDuplicate) {
			t.Errorf("duplicate: %v", err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO lite_roll VALUES (2)"); err == nil {
			t.Error("a statement ran after SQLite had rolled the transaction back")
		}
		return nil
	})
	if err == nil {
		t.Error("Tx reported a commit")
	}
	if n := count(t, db, "lite_roll"); n != 0 {
		t.Errorf("%d rows were kept", n)
	}
	err = db.Tx(ctx, func(tx *orm.DB) error {
		mustExec(t, tx, "INSERT INTO lite_roll VALUES (5)")
		if _, err := tx.Exec(ctx, "INSERT INTO lite_visits (user_id) VALUES (9)"); !errors.Is(err, orm.ErrForeignKey) {
			t.Errorf("foreign key: %v", err)
		}
		return tx.Tx(ctx, func(inner *orm.DB) error {
			mustExec(t, inner, "INSERT INTO lite_roll VALUES (6)")
			return nil
		})
	})
	if n := count(t, db, "lite_roll"); err != nil || n != 2 {
		t.Errorf("an ordinary error ended the transaction: %d rows, %v", n, err)
	}
	short, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	err = db.Tx(ctx, func(tx *orm.DB) error {
		mustExec(t, tx, "INSERT INTO lite_roll VALUES (7)")
		if _, err := tx.Exec(short, "INSERT INTO lite_roll WITH RECURSIVE c(n) AS (SELECT 100 UNION ALL SELECT n+1 FROM c) SELECT n FROM c"); err == nil {
			t.Error("an endless insert finished")
		}
		_, err := tx.Exec(ctx, "INSERT INTO lite_roll VALUES (8)")
		return err
	})
	n := count(t, db, "lite_roll")
	if err == nil && n != 4 || err != nil && n != 2 {
		t.Errorf("after a cancelled write: %d rows, %v", n, err)
	}
	t.Logf("cancelled write inside Tx: %v", err)
}

func TestSQLiteEndedInTheCallersTx(t *testing.T) {
	ctx := context.Background()
	db, sqlDB := openSQLite(t)
	mustExec(t, db, "CREATE TABLE lite_roll (id INTEGER PRIMARY KEY ON CONFLICT ROLLBACK) STRICT")
	sqlTx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	tx := db.With(sqlTx)
	mustExec(t, tx, "INSERT INTO lite_roll VALUES (1)")
	if _, err := tx.Exec(ctx, "INSERT INTO lite_roll VALUES (1)"); !errors.Is(err, orm.ErrDuplicate) {
		t.Fatal(err)
	}
	if err := sqlTx.Commit(); err == nil {
		t.Error("Commit reported success after SQLite had rolled the transaction back")
	}
	mustExec(t, db, "INSERT INTO lite_roll VALUES (2)")
	if n := count(t, db, "lite_roll"); n != 1 {
		t.Errorf("%d rows", n)
	}
}

func TestSQLiteBusyIsRetry(t *testing.T) {
	ctx := context.Background()
	db, _ := openSQLite(t)
	mustExec(t, db, "CREATE TABLE lite_n (n INTEGER) STRICT")
	mustExec(t, db, "INSERT INTO lite_n VALUES (0)")
	err := db.Tx(ctx, func(tx *orm.DB) error {
		mustExec(t, tx, "UPDATE lite_n SET n = 1")
		_, err := db.Exec(ctx, "UPDATE lite_n SET n = 2")
		if !errors.Is(err, orm.ErrRetry) {
			t.Errorf("a locked database: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	runs := 0
	err = db.TxRetry(ctx, 3, func(tx *orm.DB) error {
		runs++
		n, err := orm.Get[int64](ctx, tx, "SELECT n FROM lite_n")
		if err != nil {
			return err
		}
		if runs == 1 {
			mustExec(t, db, "UPDATE lite_n SET n = n + 10")
		}
		_, err = tx.Exec(ctx, "UPDATE lite_n SET n = ?", n+1)
		return err
	})
	if err != nil || runs != 2 {
		t.Fatalf("%d runs, %v", runs, err)
	}
	if n, err := orm.Get[int64](ctx, db, "SELECT n FROM lite_n"); err != nil || n != 12 {
		t.Fatalf("n = %d %v, want 12", n, err)
	}
}

func TestSQLiteReadOnly(t *testing.T) {
	ctx := context.Background()
	db, sqlDB := openSQLite(t)
	ro := orm.New(sqlDB, orm.SQLite, orm.ReadOnly())
	for _, q := range []string{"INSERT INTO lite_visits VALUES (1, 1)", "REPLACE INTO lite_visits VALUES (1, 1)", "PRAGMA user_version = 3",
		"WITH a AS (SELECT 1) DELETE FROM lite_visits", "ATTACH DATABASE 'x' AS y", "VACUUM"} {
		if _, err := ro.Exec(ctx, orm.Unsafe(q)); !errors.Is(err, orm.ErrReadOnly) {
			t.Errorf("%s: %v", q, err)
		}
	}
	err := db.TxOptions(ctx, &sql.TxOptions{ReadOnly: true}, func(tx *orm.DB) error {
		_, err := tx.Exec(ctx, "CREATE TABLE lite_ro (n INTEGER)")
		return err
	})
	if !errors.Is(err, orm.ErrReadOnly) {
		t.Error("a write ran in a read-only transaction")
	}
	mustExec(t, db, "CREATE TABLE lite_after (n INTEGER) STRICT")
}

type liteState uint8

func TestSQLiteDeleteNotInSmallNumbers(t *testing.T) {
	db, _ := openSQLite(t)
	ctx := t.Context()
	mustExec(t, db, "CREATE TABLE lite_states (id INTEGER PRIMARY KEY, state INTEGER NOT NULL) STRICT")
	mustExec(t, db, "INSERT INTO lite_states (state) VALUES (0), (1), (2), (3)")
	res, err := db.Exec(ctx, "DELETE FROM lite_states WHERE state NOT IN (?)", []liteState{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 2 {
		t.Errorf("deleted %d rows of 2: %v", n, err)
	}
}
