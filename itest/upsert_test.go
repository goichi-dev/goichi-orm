package itest

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type opdVisit struct {
	ID        int64
	Hospcode  string `db:"hospcode,unique=orm_opd_hospcode_vn_idx"`
	VN        string `db:"vn,unique=orm_opd_hospcode_vn_idx"`
	Note      string
	Score     int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (opdVisit) TableName() string { return "orm_opd" }

type login struct {
	ID    int64
	Email string
	Name  string
}

func (login) TableName() string { return "orm_logins" }

func (login) Indexes() []orm.Index {
	return []orm.Index{orm.UniqueIndex("orm_logins_email_idx", orm.Lower("email"))}
}

type ticket struct {
	ID     int64
	Code   string
	Active bool
	Note   string
}

func (ticket) TableName() string { return "orm_tickets" }

func (ticket) Indexes() []orm.Index {
	return []orm.Index{orm.UniqueIndex("orm_tickets_code_idx", orm.Col("code")).Where("active")}
}

func createUpsertTables(t *testing.T, db *orm.DB) {
	t.Helper()
	id, text, ts := "BIGSERIAL PRIMARY KEY", "TEXT", "TIMESTAMP(6)"
	if isMySQL(db.Dialect()) {
		id, text = "BIGINT AUTO_INCREMENT PRIMARY KEY", "VARCHAR(100) CHARACTER SET utf8mb4"
	}
	for _, table := range []string{"orm_opd", "orm_logins", "orm_tickets", "orm_visits"} {
		mustExec(t, db, "DROP TABLE IF EXISTS "+table)
	}
	mustExec(t, db, fmt.Sprintf("CREATE TABLE orm_opd (id %s, hospcode VARCHAR(5) NOT NULL, vn VARCHAR(20) NOT NULL, note %s NOT NULL, score INT NOT NULL, created_at %s NOT NULL, updated_at %s NOT NULL)", id, text, ts, ts))
	mustExec(t, db, "CREATE UNIQUE INDEX orm_opd_hospcode_vn_idx ON orm_opd (hospcode, vn)")
	mustExec(t, db, fmt.Sprintf("CREATE TABLE orm_logins (id %s, email %s NOT NULL, name %s NOT NULL)", id, text, text))
	mustExec(t, db, "CREATE TABLE orm_visits (hospcode VARCHAR(5) NOT NULL, seq BIGINT NOT NULL, note VARCHAR(50) NOT NULL, PRIMARY KEY (hospcode, seq))")
	t.Cleanup(func() {
		for _, table := range []string{"orm_opd", "orm_logins", "orm_tickets", "orm_visits"} {
			_, _ = db.Exec(context.Background(), orm.Unsafe("DROP TABLE IF EXISTS "+table))
		}
	})
}

func TestUpsert(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		createUpsertTables(t, db)
		target := orm.OnConflict("hospcode", "vn")

		first := opdVisit{Hospcode: "10001", VN: "6900001", Note: "first", Score: 5}
		if err := orm.Upsert(ctx, db, &first, target.DoUpdate("note")); err != nil {
			t.Fatal(err)
		}
		stored, err := orm.Get[opdVisit](ctx, db, "SELECT * FROM orm_opd")
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Millisecond)

		again := opdVisit{Hospcode: "10001", VN: "6900001", Note: "second", Score: 9}
		if err := orm.Upsert(ctx, db, &again, orm.OnConflict("hospcode", "vn").DoUpdate("note")); err != nil {
			t.Fatal(err)
		}
		rows, err := orm.Select[opdVisit](ctx, db, "SELECT * FROM orm_opd")
		if err != nil || len(rows) != 1 {
			t.Fatalf("%d rows after upserting the same visit twice (%v)", len(rows), err)
		}
		got := rows[0]
		if got.Note != "second" || got.Score != 5 {
			t.Fatalf("DoUpdate(note) wrote %+v; want note second, score kept at 5", got)
		}
		if !got.CreatedAt.Equal(stored.CreatedAt) || !got.UpdatedAt.After(stored.UpdatedAt) {
			t.Fatalf("created_at %v -> %v, updated_at %v -> %v", stored.CreatedAt, got.CreatedAt, stored.UpdatedAt, got.UpdatedAt)
		}

		keep := opdVisit{Hospcode: "10001", VN: "6900001", Note: "ignored", Score: 1}
		if err := orm.Upsert(ctx, db, &keep, orm.OnConflict("vn", "hospcode").DoNothing()); err != nil {
			t.Fatal(err)
		}
		all := opdVisit{Hospcode: "10001", VN: "6900001", Note: "all", Score: 0}
		if err := orm.Upsert(ctx, db, &all, orm.OnConflict("hospcode", "vn").DoUpdateAll()); err != nil {
			t.Fatal(err)
		}
		got, _ = orm.Get[opdVisit](ctx, db, "SELECT * FROM orm_opd")
		if got.Note != "all" || got.Score != 0 || !got.CreatedAt.Equal(stored.CreatedAt) {
			t.Fatalf("DoNothing then DoUpdateAll left %+v", got)
		}

		if err := orm.Upsert(ctx, db, &all, orm.OnConflict("hospcode").DoNothing()); err == nil || !strings.Contains(err.Error(), "orm_opd_hospcode_vn_idx (hospcode, vn)") {
			t.Fatalf("a target that is part of a unique key: %v", err)
		}
		if err := orm.Upsert(ctx, db, &opdVisit{Hospcode: "10001", VN: "6900001"}, orm.OnConflict().DoNothing()); err == nil || !strings.Contains(err.Error(), "every row would be inserted") {
			t.Fatalf("the auto-numbered key as the target: %v", err)
		}
		existing := opdVisit{ID: got.ID, Hospcode: "10001", VN: "6900001", Note: "by id"}
		err = orm.Upsert(ctx, db, &existing, orm.OnConflict("hospcode", "vn").DoUpdate("note"))
		if isMySQL(d) {
			if err == nil || !strings.Contains(err.Error(), "any unique key starts the update") {
				t.Fatalf("a row with its key set on %s: %v", d, err)
			}
		} else if err != nil {
			t.Fatal(err)
		}
		if n := count(t, db, "orm_opd"); n != 1 {
			t.Fatalf("%d rows", n)
		}

		batch := []opdVisit{
			{Hospcode: "10001", VN: "6900001", Note: "batch"},
			{Hospcode: "10001", VN: "6900002", Note: "new"},
			{Hospcode: "10002", VN: "6900001", Note: "new"},
		}
		if err := orm.UpsertAll(ctx, db, batch, orm.OnConflict("hospcode", "vn").DoUpdate("note")); err != nil {
			t.Fatal(err)
		}
		notes, _ := orm.Select[string](ctx, db, "SELECT note FROM orm_opd ORDER BY hospcode, vn")
		if strings.Join(notes, ",") != "batch,new,new" {
			t.Fatalf("after UpsertAll: %v", notes)
		}
		dup := []opdVisit{{Hospcode: "1", VN: "x"}, {Hospcode: "1", VN: "x"}}
		if err := orm.UpsertAll(ctx, db, dup, orm.OnConflict("hospcode", "vn").DoNothing()); err == nil || !strings.Contains(err.Error(), "rows 0 and 1") {
			t.Fatalf("duplicates within a batch: %v", err)
		}
	})
}

func TestUpsertBigBatch(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		createUpsertTables(t, db)
		rows := make([]visitRow, 25000)
		for i := range rows {
			rows[i] = visitRow{Hospcode: "10001", Seq: int64(i + 1), Note: "old"}
		}
		if err := orm.UpsertAll(ctx, db, rows[:10000], orm.OnConflict().DoUpdate("note")); err != nil {
			t.Fatal(err)
		}
		for i := range rows {
			rows[i].Note = "new"
		}
		if err := orm.UpsertAll(ctx, db, rows, orm.OnConflict().DoUpdate("note")); err != nil {
			t.Fatal(err)
		}
		n, _ := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_visits WHERE note = ?", "new")
		if n != 25000 || count(t, db, "orm_visits") != 25000 {
			t.Fatalf("%d rows with the new note", n)
		}
	})
}

func TestUpsertOnLowerEmail(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d == orm.MariaDB {
			t.Skip("MariaDB has no indexes on expressions")
		}
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		createUpsertTables(t, db)
		index := "CREATE UNIQUE INDEX orm_logins_email_idx ON orm_logins (lower(email))"
		if d == orm.MySQL {
			index = "CREATE UNIQUE INDEX orm_logins_email_idx ON orm_logins ((lower(email)))"
		}
		mustExec(t, db, index)
		c := func() *orm.Conflict { return orm.OnConflictIndex("orm_logins_email_idx").DoUpdate("name") }
		if err := orm.Upsert(ctx, db, &login{Email: "Somchai@Example.com", Name: "a"}, c()); err != nil {
			t.Fatal(err)
		}
		if err := orm.Upsert(ctx, db, &login{Email: "somchai@example.COM", Name: "b"}, c()); err != nil {
			t.Fatal(err)
		}
		names, _ := orm.Select[string](ctx, db, "SELECT name FROM orm_logins WHERE lower(email) = lower(?)", "SOMCHAI@example.com")
		if strings.Join(names, ",") != "b" {
			t.Fatalf("names %v", names)
		}
	})
}

func TestUpsertOnPartialIndex(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		createUpsertTables(t, db)
		c := func() *orm.Conflict { return orm.OnConflictIndex("orm_tickets_code_idx").DoUpdate("note") }
		if d != orm.Postgres {
			if err := orm.Upsert(ctx, db, &ticket{Code: "A"}, c()); err == nil || !strings.Contains(err.Error(), "no partial indexes") {
				t.Fatalf("partial index on %s: %v", d, err)
			}
			return
		}
		mustExec(t, db, "CREATE TABLE orm_tickets (id BIGSERIAL PRIMARY KEY, code TEXT NOT NULL, active BOOLEAN NOT NULL, note TEXT NOT NULL)")
		mustExec(t, db, "CREATE UNIQUE INDEX orm_tickets_code_idx ON orm_tickets (code) WHERE active")
		for _, tk := range []ticket{{Code: "A", Active: true, Note: "1"}, {Code: "A", Active: false, Note: "old"}, {Code: "A", Active: true, Note: "2"}} {
			if err := orm.Upsert(ctx, db, &tk, c()); err != nil {
				t.Fatal(err)
			}
		}
		notes, _ := orm.Select[string](ctx, db, "SELECT note FROM orm_tickets ORDER BY note")
		if strings.Join(notes, ",") != "2,old" {
			t.Fatalf("notes %v", notes)
		}
	})
}

type jsonbWhere struct {
	ID   int64
	Code string
	Doc  string `orm:"type=jsonb"`
	Note string
}

func (jsonbWhere) TableName() string { return "orm_ward_docs" }

func (jsonbWhere) Indexes() []orm.Index {
	return []orm.Index{orm.UniqueIndex("orm_ward_docs_code_idx", orm.Col("code")).Where("doc ?? 'ward'")}
}

func TestIndexWhereWithTheQuestionMarkOperator(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		if d != orm.Postgres {
			t.Skip("the operator is one of Postgres")
		}
		ctx, db := context.Background(), orm.New(sqlDB, d)
		mustExec(t, db, "DROP TABLE IF EXISTS orm_ward_docs")
		t.Cleanup(func() { mustExec(t, db, "DROP TABLE IF EXISTS orm_ward_docs") })
		if err := orm.AutoMigrate(ctx, db, jsonbWhere{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Check(ctx, db, jsonbWhere{}); err != nil {
			t.Fatal(err)
		}
		for _, r := range []jsonbWhere{{Code: "a", Doc: `{"ward": 1}`, Note: "one"}, {Code: "a", Doc: `{"ward": 1}`, Note: "two"}, {Code: "a", Doc: `{}`, Note: "no ward"}} {
			if err := orm.Upsert(ctx, db, &r, orm.OnConflictIndex("orm_ward_docs_code_idx").DoUpdate("note")); err != nil {
				t.Fatal(err)
			}
		}
		notes, err := orm.Select[string](ctx, db, "SELECT note FROM orm_ward_docs ORDER BY id")
		if err != nil || strings.Join(notes, ",") != "two,no ward" {
			t.Fatalf("%v %v", notes, err)
		}
	})
}
