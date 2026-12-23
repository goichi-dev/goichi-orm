package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

func emptySQLite(t *testing.T, pragmas string) (*orm.DB, *sql.DB) {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(t.TempDir(), "s.db"))+"?_pragma=journal_mode(WAL)"+pragmas)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	return orm.New(sqlDB, orm.SQLite), sqlDB
}

const keysOn = "&_pragma=foreign_keys(1)"

type shopV1 struct {
	ID   int64
	Name string `orm:"unique"`
}

func (shopV1) TableName() string { return "shops" }

type shopV2 struct {
	ID      int64
	Name    string `orm:"unique"`
	Area    string `orm:"index"`
	Kind    string `orm:"enum=new old,default='new'"`
	Days    int    `orm:"check=days >= 0"`
	OwnerID *int64 `orm:"references=owners.id,ondelete=setnull"`
	Opened  *time.Time
}

func (shopV2) TableName() string { return "shops" }

type liteOwner struct {
	ID    int64
	Email string
	Age   uint32
}

func (liteOwner) TableName() string { return "owners" }

type liteAll struct {
	orm.Model
	Hosp    string `orm:"size=10,unique=hn"`
	HN      string `orm:"type=varchar(20),unique=hn"`
	Key     uuid.UUID
	Born    orm.Date
	Open    orm.TimeOfDay
	Data    orm.JSON[map[string]int]
	Tags    []string `orm:"json"`
	Blob    []byte
	OK      bool
	Rate    float64
	Small   int8
	Big     int64 `orm:"type=bigint"`
	Null    sql.Null[int32]
	Level   int           `orm:"oneof=1 2 3"`
	State   string        `orm:"oneof=waiting done,comment=สถานะ"`
	Owner   sql.NullInt64 `orm:"references=owners.id,ondelete=cascade"`
	Version int64         `orm:"version"`
}

func (liteAll) TableName() string { return "main.lite_all" }

func TestSQLiteAutoMigrate(t *testing.T) {
	ctx := context.Background()
	db, _ := emptySQLite(t, keysOn)
	models := []any{liteOwner{}, shopV1{}, liteAll{}}
	if err := orm.Check(ctx, db, models...); err == nil || strings.Count(err.Error(), "does not exist") != 3 {
		t.Fatalf("Check of an empty database: %v", err)
	}
	draft, err := orm.Draft(ctx, db, models...)
	if err != nil || strings.Contains(draft, "TODO") || strings.Count(draft, ") STRICT;") != 3 {
		t.Fatalf("%s\n%v", draft, err)
	}
	clean := func(models ...any) {
		t.Helper()
		if err := orm.Check(ctx, db, models...); err != nil {
			t.Fatalf("Check after AutoMigrate: %v", err)
		}
		if plan, err := orm.AutoMigratePlan(ctx, db, models...); err != nil || len(plan) != 0 {
			t.Fatalf("a second plan: %v %v", plan, err)
		}
	}
	if err := orm.AutoMigrate(ctx, db, models...); err != nil {
		t.Fatalf("%v\n%s", err, draft)
	}
	clean(models...)

	owner := liteOwner{Email: "a@x"}
	if err := orm.Insert(ctx, db, &owner); err != nil {
		t.Fatal(err)
	}
	row := liteAll{Hosp: "1", HN: "2", Key: uuid.New(), Born: orm.NewDate(1990, 1, 2), Blob: []byte{}, Tags: []string{"a"}, Level: 2, State: "done", Owner: sql.NullInt64{Int64: owner.ID, Valid: true}}
	if err := orm.Insert(ctx, db, &row); err != nil {
		t.Fatal(err)
	}
	if back, err := orm.Find[liteAll](ctx, db, row.ID); err != nil || back.Key != row.Key || back.Born != row.Born || !back.CreatedAt.Equal(row.CreatedAt) {
		t.Fatalf("%+v %v", back, err)
	}
	if err := orm.Upsert(ctx, db, &liteAll{Hosp: "1", HN: "2", Key: row.Key, Born: row.Born, Blob: []byte{}, Level: 3, State: "done"}, orm.OnConflict("hosp", "hn").DoUpdate("level")); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE lite_all SET level = 9"); err == nil || !strings.Contains(err.Error(), "CHECK") {
		t.Fatalf("a value outside oneof: %v", err)
	}

	if err := orm.InsertAll(ctx, db, []shopV1{{Name: "a"}, {Name: "b"}}); err != nil {
		t.Fatal(err)
	}
	if err := orm.AutoMigrate(ctx, db, liteOwner{}, shopV2{}); err != nil {
		draft, _ := orm.Draft(ctx, db, liteOwner{}, shopV2{})
		t.Fatalf("%v\n%s", err, draft)
	}
	clean(liteOwner{}, shopV2{})
	if _, err := db.Exec(ctx, "UPDATE shops SET kind = 'other'"); err == nil {
		t.Error("a value outside enum was stored")
	}
	if _, err := db.Exec(ctx, "UPDATE shops SET days = -1"); err == nil {
		t.Error("the check of a new column does not hold")
	}
	if _, err := db.Exec(ctx, "UPDATE shops SET owner_id = 99"); !errors.Is(err, orm.ErrForeignKey) {
		t.Errorf("the foreign key of a new column: %v", err)
	}

	last := shopV2{Name: "last", Kind: "old"}
	if err := orm.Insert(ctx, db, &last); err != nil {
		t.Fatal(err)
	}
	if _, err := orm.Delete(ctx, db, &last); err != nil {
		t.Fatal(err)
	}
	next := shopV2{Name: "next", Kind: "old"}
	if err := orm.Insert(ctx, db, &next); err != nil || next.ID <= last.ID {
		t.Errorf("the id of a deleted row came back: %d after %d, %v", next.ID, last.ID, err)
	}
}

type looseV struct {
	ID    int64
	Name  string `orm:"unique,oneof=a b"`
	At    time.Time
	N     int
	Owner int64 `orm:"references=owners.id"`
}

func (looseV) TableName() string { return "loose" }

type priced struct {
	ID    int64
	Price string `orm:"type=numeric(10,2)"`
	Body  string `orm:"index=priced_body_idx:fulltext"`
}

func (priced) TableName() string { return "priced" }

func TestSQLiteCheckFinds(t *testing.T) {
	ctx := context.Background()
	db, _ := emptySQLite(t, "")
	mustExec(t, db, "CREATE TABLE owners (id INTEGER PRIMARY KEY, email TEXT NOT NULL, age INTEGER NOT NULL) STRICT")
	mustExec(t, db, "CREATE TABLE loose (id INTEGER PRIMARY KEY DESC, name TEXT, at INTEGER NOT NULL, n TEXT NOT NULL, owner INTEGER NOT NULL, extra TEXT NOT NULL)")
	err := orm.Check(ctx, db, looseV{}, liteOwner{})
	for _, want := range []string{"foreign_keys is off", "not STRICT", "column id is not an INTEGER PRIMARY KEY", "column name can be NULL", "column at is INTEGER", "column n is TEXT",
		"column extra is NOT NULL", "no unique index matches", "no CHECK keeps column name", "no foreign key from (owner)"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Check does not say %q: %v", want, err)
		}
	}
	draft, err := orm.Draft(ctx, db, looseV{}, priced{})
	if err != nil || !strings.Contains(draft, "TODO loose: no foreign key") || !strings.Contains(draft, "TODO loose: no CONSTRAINT") || strings.Contains(draft, "ADD CONSTRAINT") ||
		!strings.Contains(draft, "numeric(10,2)") {
		t.Errorf("%s\n%v", draft, err)
	}
	if err := orm.AutoMigrate(ctx, db, looseV{}); err == nil {
		t.Error("AutoMigrate ran with differences it cannot settle")
	}
	mustExec(t, db, "CREATE TABLE taken (id INTEGER PRIMARY KEY, area TEXT) STRICT")
	mustExec(t, db, "CREATE INDEX shops_name_idx ON taken (area)")
	mustExec(t, db, "CREATE TABLE lite_partial (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, `CHECK (x IN ('a'))` TEXT DEFAULT 'CHECK (kind IN (''new'', ''old''))', level INTEGER NOT NULL DEFAULT 1, note TEXT DEFAULT 'CHECK (level IN (1, 2))', kind TEXT NOT NULL /* CHECK (kind IN ('new', 'old')) */ ) STRICT")
	if err := orm.Check(ctx, db, litePartial{}); err == nil || !strings.Contains(err.Error(), "no CHECK keeps column kind") || !strings.Contains(err.Error(), "no CHECK keeps column level") {
		t.Errorf("a CHECK in a comment, a text or a name counted: %v", err)
	}
}

type litePartial struct {
	ID    int64
	Name  string
	Level int    `orm:"oneof=1 2"`
	Kind  string `orm:"enum=new old"`
}

func (litePartial) TableName() string { return "lite_partial" }

func file(sql string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(sql)} }

func TestSQLiteMigrate(t *testing.T) {
	ctx := context.Background()
	db, sqlDB := emptySQLite(t, keysOn)
	files := fstest.MapFS{
		"0001_start.sql": file(`CREATE TABLE p (id INTEGER PRIMARY KEY, name TEXT) STRICT;
CREATE TABLE c (id INTEGER PRIMARY KEY, p_id INTEGER NOT NULL REFERENCES p (id) ON DELETE CASCADE) STRICT;
CREATE TABLE log (n INTEGER) STRICT;
CREATE TRIGGER p_log AFTER INSERT ON p BEGIN
  INSERT INTO log SELECT CASE WHEN NEW.id > 1 THEN 1 ELSE 0 END; -- one; two
  INSERT INTO log VALUES (2);
END;
INSERT INTO p VALUES (1, 'a;b'), (2, 'END;');
INSERT INTO c VALUES (1, 1), (2, 2);`),
	}
	done, err := orm.Migrate(ctx, db, files)
	if err != nil || len(done) != 1 || count(t, db, "log") != 4 {
		t.Fatalf("%v %v", done, err)
	}
	files["0002_anew.sql"] = file(`CREATE TABLE p_new (id INTEGER PRIMARY KEY, name TEXT NOT NULL) STRICT;
INSERT INTO p_new SELECT id, name FROM p; DROP TABLE p; ALTER TABLE p_new RENAME TO p`)
	if _, err = orm.Migrate(ctx, db, files); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, "c"); n != 2 {
		t.Fatalf("making p anew left %d of 2 rows that point at it", n)
	}
	keys := func() {
		t.Helper()
		for range 3 {
			if on, err := orm.Get[bool](ctx, db, "SELECT foreign_keys FROM pragma_foreign_keys"); err != nil || !on {
				t.Fatalf("foreign_keys after Migrate: %v %v", on, err)
			}
		}
		if _, err := db.Exec(ctx, "INSERT INTO c VALUES (50, 50)"); !errors.Is(err, orm.ErrForeignKey) {
			t.Fatalf("foreign keys after Migrate: %v", err)
		}
	}
	keys()

	files["0003_orphans.sql"] = file("CREATE TABLE half (id INTEGER) STRICT; DELETE FROM p WHERE id = 2")
	if _, err = orm.Migrate(ctx, db, files); !errors.Is(err, orm.ErrForeignKey) || !strings.Contains(err.Error(), "1 of c to p") {
		t.Fatalf("rows left pointing at nothing: %v", err)
	}
	keys()
	files["0003_orphans.sql"] = file("CREATE TABLE half (id INTEGER) STRICT; INSERT INTO nowhere VALUES (1)")
	if _, err = orm.Migrate(ctx, db, files); err == nil || !strings.Contains(err.Error(), "statement 2 of 2") {
		t.Fatalf("a failing file: %v", err)
	}
	keys()
	if n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM sqlite_schema WHERE name = 'half'"); err != nil || n != 0 || count(t, db, "p") != 2 {
		t.Fatalf("a failed file left something: %d %v", n, err)
	}
	for _, word := range []string{"COMMIT", "END", "BEGIN", "ROLLBACK"} {
		files["0003_orphans.sql"] = file("CREATE TABLE half (id INTEGER) STRICT; " + word)
		if _, err = orm.Migrate(ctx, db, files); err == nil || !strings.Contains(err.Error(), "runs "+word) {
			t.Fatalf("%s in a file: %v", word, err)
		}
	}
	files["0003_orphans.sql"] = file("-- orm:no-transaction\nVACUUM; PRAGMA foreign_keys = OFF; PRAGMA legacy_alter_table = ON")
	if done, err = orm.Migrate(ctx, db, files); err != nil || len(done) != 1 {
		t.Fatalf("no-transaction: %v %v", done, err)
	}
	keys()
	if on, err := orm.Get[bool](ctx, db, "SELECT legacy_alter_table FROM pragma_legacy_alter_table"); err != nil || on {
		t.Fatalf("a PRAGMA of a migration reached the pool: %v %v", on, err)
	}
	status, err := orm.MigrationStatus(ctx, db, files)
	if err != nil || len(status) != 3 || !status[2].Applied || status[2].Dirty || time.Since(status[2].AppliedAt).Abs() > time.Minute {
		t.Fatalf("%+v %v", status, err)
	}
	files["0001_start.sql"] = file("SELECT 1")
	if _, err = orm.Migrate(ctx, db, files); err == nil || !strings.Contains(err.Error(), "was changed") {
		t.Fatalf("a changed file: %v", err)
	}
	if s := sqlDB.Stats(); s.InUse != 0 {
		t.Fatalf("%d connections kept", s.InUse)
	}
}

func TestSQLiteMigrateTogether(t *testing.T) {
	ctx := context.Background()
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "m.db")) + "?_pragma=foreign_keys(1)"
	files := fstest.MapFS{}
	for i := range 6 {
		files[fmt.Sprintf("%04d_t.sql", i+1)] = file(fmt.Sprintf("CREATE TABLE t%d (n INTEGER) STRICT; INSERT INTO t%d VALUES (1)", i, i))
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0
	for range 6 {
		wg.Go(func() {
			sqlDB, err := sql.Open("sqlite", dsn)
			if err != nil {
				t.Error(err)
				return
			}
			defer sqlDB.Close()
			db := orm.New(sqlDB, orm.SQLite)
			done, err := orm.Migrate(ctx, db, files)
			if err != nil {
				t.Error(err)
			}
			if err := orm.AutoMigrate(ctx, db, liteOwner{}, shopV2{}); err != nil {
				t.Error(err)
			}
			mu.Lock()
			total += len(done)
			mu.Unlock()
		})
	}
	wg.Wait()
	if total != 6 {
		t.Errorf("%d files ran, want 6", total)
	}
}

func TestSQLiteMigrateInMemory(t *testing.T) {
	ctx := context.Background()
	sqlDB, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(1)
	db := orm.New(sqlDB, orm.SQLite)
	if _, err := orm.Migrate(ctx, db, fstest.MapFS{"1_a.sql": file("CREATE TABLE a (n INTEGER) STRICT")}); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "INSERT INTO a VALUES (1)")
	if on, err := orm.Get[bool](ctx, db, "PRAGMA foreign_keys"); err != nil || !on {
		t.Fatalf("foreign_keys after Migrate: %v %v", on, err)
	}
	if err := orm.AutoMigrate(ctx, db, liteOwner{}); err != nil {
		t.Fatal(err)
	}
	if err := orm.Check(ctx, db, liteOwner{}); err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if err := orm.Check(short, db, liteOwner{}); err != nil {
		t.Fatal(err)
	}
}

func TestSQLiteWrappedPool(t *testing.T) {
	ctx := context.Background()
	_, sqlDB := emptySQLite(t, keysOn)
	db := orm.New(onlyQuerier{sqlDB}, orm.SQLite)
	mustExec(t, db, "CREATE TABLE w (id INTEGER PRIMARY KEY, name TEXT UNIQUE) STRICT")
	mustExec(t, db, "INSERT INTO w VALUES (1, 'a')")
	if _, err := db.Exec(ctx, "INSERT INTO w VALUES (2, 'a')"); !errors.Is(err, orm.ErrDuplicate) {
		t.Fatal(err)
	}
	mustExec(t, db, "INSERT INTO w VALUES (3, 'c')")
}

func TestSQLiteAfterTrigger(t *testing.T) {
	ctx := context.Background()
	db, _ := emptySQLite(t, keysOn)
	mustExec(t, db, "CREATE TABLE w (n INTEGER) STRICT")
	if _, err := db.Exec(ctx, "CREATE TRIGGER tr AFTER INSERT ON w BEGIN DELETE FROM w WHERE n < 0; END; BEGIN"); err == nil || !strings.Contains(err.Error(), "use Tx") {
		t.Errorf("a BEGIN after a trigger: %v", err)
	}
	mustExec(t, db, "CREATE TRIGGER tr AFTER INSERT ON w BEGIN DELETE FROM w WHERE n < 0; DELETE FROM w WHERE n > 9; END;")
}

func TestSQLiteCheckReadOnly(t *testing.T) {
	ctx := context.Background()
	db, sqlDB := emptySQLite(t, keysOn)
	if err := orm.AutoMigrate(ctx, db, liteOwner{}, shopV2{}); err != nil {
		t.Fatal(err)
	}
	ro := orm.New(sqlDB, orm.SQLite, orm.ReadOnly())
	if err := orm.Check(ctx, ro, liteOwner{}, shopV2{}); err != nil {
		t.Error(err)
	}
	if _, err := ro.Exec(ctx, "DELETE FROM shops"); !errors.Is(err, orm.ErrReadOnly) {
		t.Errorf("Check left the DB writable: %v", err)
	}
}

func TestSQLitePartialUnique(t *testing.T) {
	ctx := context.Background()
	db, _ := emptySQLite(t, keysOn)
	if err := orm.AutoMigrate(ctx, db, ticket{}, login{}); err != nil {
		t.Fatal(err)
	}
	if err := orm.Check(ctx, db, ticket{}, login{}); err != nil {
		t.Fatal(err)
	}
	c := func() *orm.Conflict { return orm.OnConflictIndex("orm_tickets_code_idx").DoUpdate("note") }
	for _, tk := range []ticket{{Code: "A", Active: true, Note: "1"}, {Code: "A", Note: "old"}, {Code: "A", Active: true, Note: "2"}} {
		if err := orm.Upsert(ctx, db, &tk, c()); err != nil {
			t.Fatal(err)
		}
	}
	if notes, err := orm.Select[string](ctx, db, "SELECT note FROM orm_tickets ORDER BY note"); err != nil || strings.Join(notes, ",") != "2,old" {
		t.Fatalf("notes %v %v", notes, err)
	}
	mustExec(t, db, "DROP INDEX orm_tickets_code_idx")
	mustExec(t, db, "CREATE UNIQUE INDEX other ON orm_tickets (code, note)")
	if err := orm.Check(ctx, db, ticket{}); err == nil || !strings.Contains(err.Error(), "CREATE UNIQUE INDEX other") {
		t.Fatalf("another index: %v", err)
	}
}
