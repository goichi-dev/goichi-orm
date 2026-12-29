package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

type keyAuto struct {
	ID   int64
	Hosp string  `orm:"size=10,unique=orm_key_auto_pair"`
	Code *string `orm:"size=10,unique=orm_key_auto_pair"`
	Note string  `orm:"size=50"`
}

func (keyAuto) TableName() string { return "orm_key_auto" }

type keyUUID struct {
	ID   uuid.UUID
	Code string `orm:"size=20,unique"`
	Note string `orm:"size=50"`
}

func (keyUUID) TableName() string { return "orm_key_uuid" }

type keyText struct {
	ID   string `orm:"type=uuid"`
	Code string `orm:"size=20,unique"`
	Note string `orm:"size=50"`
	Rev  int64  `orm:"version"`
}

func (keyText) TableName() string { return "orm_key_text" }

type keyPair struct {
	Hosp string    `orm:"pk,size=10"`
	At   time.Time `orm:"pk"`
	Seq  int64     `orm:"unique"`
	Note string    `orm:"size=50"`
}

func (keyPair) TableName() string { return "orm_key_pair" }

type keyLower struct {
	ID     uuid.UUID
	Mail   string `orm:"size=50"`
	Active bool
	Note   string `orm:"size=50"`
}

func (keyLower) TableName() string { return "orm_key_lower" }

func (keyLower) Indexes() []orm.Index {
	return []orm.Index{orm.UniqueIndex("orm_key_lower_mail_idx", orm.Lower("mail")).Where("active")}
}

type keyGiven struct {
	ID    int64
	State string `orm:"size=10,omitzero,default='new',unique"`
	Note  string `orm:"size=50"`
}

func (keyGiven) TableName() string { return "orm_key_given" }

type keyRounded struct {
	ID    int64
	Price float64 `orm:"unique"`
	Note  string  `orm:"size=50"`
}

func (keyRounded) TableName() string { return "orm_key_rounded" }

var keyTables = []string{"orm_key_auto", "orm_key_uuid", "orm_key_text", "orm_key_pair", "orm_key_lower", "orm_key_given", "orm_key_rounded"}

func forEachKeyed(t *testing.T, fn func(t *testing.T, db *orm.DB)) {
	t.Run("SQLite", func(t *testing.T) {
		db, _ := emptySQLite(t, keysOn+"&_pragma=busy_timeout(10000)")
		fn(t, db)
	})
	t.Run("D1", func(t *testing.T) {
		db, _ := openD1(t)
		fn(t, db)
	})
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		db := orm.New(sqlDB, d)
		dropAll(t, db, keyTables...)
		fn(t, db)
	})
}

func makeTables(t *testing.T, db *orm.DB, models ...any) {
	t.Helper()
	if db.Dialect() == orm.D1 {
		createD1(t, db, models...)
	} else if err := orm.AutoMigrate(context.Background(), db, models...); err != nil {
		t.Fatal(err)
	}
}

func byAnyKey(d orm.Dialect) bool { return d == orm.MySQL || d == orm.MariaDB }

func TestUpsertReadsNumberedKey(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		makeTables(t, db, keyAuto{})
		pair := orm.OnConflict("hosp", "code")
		for i := range 3 {
			if err := orm.Insert(ctx, db, &keyAuto{Hosp: "x", Code: new(strconv.Itoa(i))}); err != nil {
				t.Fatal(err)
			}
		}
		first := keyAuto{Hosp: "1", Code: new("a"), Note: "one"}
		if err := orm.Upsert(ctx, db, &first, pair.DoUpdate("note")); err != nil || first.ID == 0 {
			t.Fatalf("a new row: %+v %v", first, err)
		}
		if err := orm.Insert(ctx, db, &keyAuto{Hosp: "x", Code: new("last")}); err != nil {
			t.Fatal(err)
		}
		for name, c := range map[string]*orm.Conflict{"DoUpdate": pair.DoUpdate("note"), "DoUpdateAll": pair.DoUpdateAll(), "DoNothing": pair.DoNothing()} {
			for _, note := range []string{"one", "two", "two"} {
				again := keyAuto{Hosp: "1", Code: new("a"), Note: note}
				if err := orm.Upsert(ctx, db, &again, c); err != nil || again.ID != first.ID {
					t.Errorf("%s %s: key %d, want %d, %v", name, note, again.ID, first.ID, err)
				}
			}
		}
		for range 2 {
			null := keyAuto{Hosp: "1"}
			if err := orm.Upsert(ctx, db, &null, pair.DoNothing()); err != nil || null.ID <= first.ID {
				t.Errorf("a NULL meets no row: %+v %v", null, err)
			}
		}
		fresh := keyAuto{Hosp: "2", Code: new("a")}
		if err := orm.Upsert(ctx, db, &fresh, pair.DoNothing()); err != nil {
			t.Fatal(err)
		}
		if got, err := orm.Find[keyAuto](ctx, db, fresh.ID); err != nil || got.Hosp != "2" {
			t.Errorf("DoNothing of a new row: %+v %v", got, err)
		}
	})
}

func TestUpsertReadsUUIDKey(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		code := orm.OnConflict("code")
		if byAnyKey(db.Dialect()) {
			v := keyUUID{Code: "a"}
			if err := orm.Upsert(ctx, db, &v, code.DoNothing()); err == nil || !strings.Contains(err.Error(), "any unique key starts the update") || v.ID != (uuid.UUID{}) {
				t.Errorf("a UUID key on %s: %v %v", db.Dialect(), v, err)
			}
			return
		}
		makeTables(t, db, keyUUID{}, keyText{}, keyPair{})
		first := keyUUID{Code: "a", Note: "one"}
		if err := orm.Upsert(ctx, db, &first, code.DoUpdate("note")); err != nil || first.ID == (uuid.UUID{}) {
			t.Fatalf("a new row: %+v %v", first, err)
		}
		for name, c := range map[string]*orm.Conflict{"DoUpdate": code.DoUpdate("note"), "DoNothing": code.DoNothing()} {
			for _, id := range []uuid.UUID{{}, uuid.NewV7()} {
				again := keyUUID{ID: id, Code: "a", Note: "two"}
				if err := orm.Upsert(ctx, db, &again, c); err != nil || again.ID != first.ID {
					t.Errorf("%s: %v, want %v, %v", name, again.ID, first.ID, err)
				}
			}
		}
		own := keyUUID{ID: uuid.NewV7(), Code: "b"}
		id := own.ID
		if err := orm.Upsert(ctx, db, &own, code.DoNothing()); err != nil || own.ID != id {
			t.Errorf("a key of our own: %v, want %v, %v", own.ID, id, err)
		}
		if err := orm.Upsert(ctx, db, &keyUUID{Code: "c"}, orm.OnConflict().DoUpdateAll()); err == nil || !strings.Contains(err.Error(), "primary key id") {
			t.Errorf("an empty key as the conflict key: %v", err)
		}
		if err := orm.UpsertAll(ctx, db, []keyUUID{{Code: "c"}}, code.DoNothing()); err == nil || !strings.Contains(err.Error(), "primary key id") {
			t.Errorf("UpsertAll with an empty key: %v", err)
		}

		text := keyText{Code: "a", Note: "one"}
		if err := orm.Upsert(ctx, db, &text, code.DoUpdateAll()); err != nil {
			t.Fatal(err)
		}
		more := keyText{Code: "a", Note: "two"}
		if err := orm.Upsert(ctx, db, &more, code.DoUpdateAll()); err != nil || more.ID != text.ID || more.Rev != 1 {
			t.Errorf("text key: %+v, want %s, %v", more, text.ID, err)
		}
		more.Note = "from fields nobody read"
		if _, err := orm.Update(ctx, db, &more, orm.All); !errors.Is(err, orm.ErrStale) {
			t.Errorf("Update after an upsert that raised the version: %v", err)
		}

		at := time.Date(2026, 12, 29, 21, 0, 0, 123456000, time.UTC)
		pair := keyPair{Hosp: "1", At: at, Seq: 7}
		if err := orm.Upsert(ctx, db, &pair, orm.OnConflict("seq").DoUpdate("note")); err != nil {
			t.Fatal(err)
		}
		for _, c := range []*orm.Conflict{orm.OnConflict("seq").DoUpdate("note"), orm.OnConflict("seq").DoNothing()} {
			other := keyPair{Hosp: "2", At: at.Add(time.Hour), Seq: 7}
			if err := orm.Upsert(ctx, db, &other, c); err != nil || other.Hosp != "1" || !other.At.Equal(at) {
				t.Errorf("a key of two columns: %+v %v", other, err)
			}
		}
	})
}

func TestUpsertReadsKeyByIndex(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		if byAnyKey(db.Dialect()) {
			t.Skip("no partial indexes")
		}
		ctx := context.Background()
		makeTables(t, db, keyLower{})
		c := orm.OnConflictIndex("orm_key_lower_mail_idx")
		off := keyLower{Mail: "A@x"}
		on := keyLower{Mail: "a@X", Active: true}
		for _, v := range []*keyLower{&off, &on} {
			if err := orm.Upsert(ctx, db, v, c.DoNothing()); err != nil {
				t.Fatal(err)
			}
		}
		if off.ID == on.ID {
			t.Fatal("a row outside the index was taken for one in it")
		}
		for _, c := range []*orm.Conflict{c.DoNothing(), c.DoUpdate("note")} {
			again := keyLower{Mail: "A@X", Active: true}
			if err := orm.Upsert(ctx, db, &again, c); err != nil || again.ID != on.ID {
				t.Errorf("%v, want %v, %v", again.ID, on.ID, err)
			}
		}
	})
}

func TestUpsertKeyThatCannotBeFound(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		makeTables(t, db, keyGiven{})
		state := orm.OnConflict("state")
		a := keyGiven{}
		if err := orm.Upsert(ctx, db, &a, state.DoUpdate("note")); err != nil || a.ID == 0 {
			t.Fatal(a, err)
		}
		if err := orm.Upsert(ctx, db, &keyGiven{State: " "}, state.DoUpdate("note")); err != nil {
			t.Fatal(err)
		}
		b := keyGiven{}
		if err := orm.Upsert(ctx, db, &b, state.DoUpdate("note")); err != nil || b.ID != a.ID {
			t.Errorf("DoUpdate on a default: %d, want %d, %v", b.ID, a.ID, err)
		}
		b = keyGiven{}
		err := orm.Upsert(ctx, db, &b, state.DoNothing())
		if byAnyKey(db.Dialect()) {
			if err != nil || b.ID != a.ID {
				t.Errorf("DoNothing on a default: %d, want %d, %v", b.ID, a.ID, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "column state its value") || b.ID != 0 {
			t.Errorf("DoNothing on a default: %d %v", b.ID, err)
		}

		if db.Dialect() != orm.Postgres {
			return
		}
		mustExec(t, db, "CREATE TABLE orm_key_rounded (id BIGSERIAL PRIMARY KEY, price NUMERIC(10,1) NOT NULL UNIQUE, note TEXT NOT NULL)")
		price := orm.OnConflict("price")
		if err := orm.Upsert(ctx, db, &keyRounded{Price: 1.31}, price.DoNothing()); err != nil {
			t.Fatal(err)
		}
		r := keyRounded{Price: 1.29}
		if err := orm.Upsert(ctx, db, &r, price.DoNothing()); err == nil || !strings.Contains(err.Error(), "may round") || r.ID != 0 || count(t, db, "orm_key_rounded") != 1 {
			t.Errorf("a rounded value: %+v %v", r, err)
		}
		if err := orm.Upsert(ctx, db, &r, price.DoUpdate("note")); err != nil || r.ID == 0 {
			t.Errorf("DoUpdate of a rounded value: %+v %v", r, err)
		}
	})
}

func TestUpsertKeyAfterRollback(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		if db.Dialect() == orm.D1 {
			t.Skip("no Tx")
		}
		ctx, stop := context.Background(), errors.New("stop")
		makeTables(t, db, keyAuto{})
		pair := orm.OnConflict("hosp", "code")
		n, kept := keyAuto{Hosp: "1", Code: new("a")}, keyAuto{Hosp: "1", Code: new("b")}
		err := db.Tx(ctx, func(tx *orm.DB) error {
			if err := orm.Upsert(ctx, tx, &kept, pair.DoNothing()); err != nil {
				return err
			}
			if err := tx.Tx(ctx, func(tx *orm.DB) error {
				if err := orm.Upsert(ctx, tx, &n, pair.DoNothing()); err != nil || n.ID == 0 {
					return fmt.Errorf("%v %v", n, err)
				}
				return stop
			}); !errors.Is(err, stop) {
				return err
			}
			return nil
		})
		if err != nil || n.ID != 0 || kept.ID == 0 {
			t.Errorf("after a savepoint: %+v %+v %v", n, kept, err)
		}
		if byAnyKey(db.Dialect()) {
			return
		}
		makeTables(t, db, keyUUID{})
		there := keyUUID{Code: "a"}
		if err := orm.Insert(ctx, db, &there); err != nil {
			t.Fatal(err)
		}
		mine := uuid.NewV7()
		v, moved := keyUUID{ID: mine, Code: "a"}, keyUUID{ID: mine, Code: "a"}
		other := uuid.NewV7()
		err = db.Tx(ctx, func(tx *orm.DB) error {
			for _, p := range []*keyUUID{&v, &moved} {
				if err := orm.Upsert(ctx, tx, p, orm.OnConflict("code").DoUpdate("note")); err != nil || p.ID != there.ID {
					return fmt.Errorf("%v %v", p, err)
				}
			}
			moved.ID = other
			return stop
		})
		if !errors.Is(err, stop) || v.ID != mine || moved.ID != other {
			t.Errorf("after a rollback: %v, want %v; %v, want %v; %v", v.ID, mine, moved.ID, other, err)
		}
	})
}

func TestUpsertKeyInBatch(t *testing.T) {
	db, sent := openBatch(t)
	createD1(t, db, keyUUID{})
	ctx := context.Background()
	v := keyUUID{Code: "a"}
	err := db.Batch(ctx, func(b *orm.DB) error { return orm.Upsert(ctx, b, &v, orm.OnConflict("code").DoNothing()) })
	if err == nil || !strings.Contains(err.Error(), "use UpsertAll") || v.ID != (uuid.UUID{}) || *sent != 0 {
		t.Errorf("%v %+v, %d sent", err, v, *sent)
	}
	v.ID = uuid.NewV7()
	if err := db.Batch(ctx, func(b *orm.DB) error {
		return errors.Join(orm.UpsertAll(ctx, b, []keyUUID{v}, orm.OnConflict("code").DoNothing()), orm.Upsert(ctx, b, &v, orm.OnConflict().DoUpdate("note")))
	}); err != nil {
		t.Error(err)
	}
}

// TestUpsertKeyRace has many writers upsert few rows while another deletes them:
// each key that comes back must be one that the row had at some time.
func TestUpsertKeyRace(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		if db.Dialect() == orm.D1 {
			t.Skip("the emulated D1 is SQLite")
		}
		ctx := context.Background()
		makeTables(t, db, keyAuto{})
		pair := orm.OnConflict("hosp", "code")
		each := 60
		if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
			each = n
		}
		var mu sync.Mutex
		owner, codes := map[int64]string{}, []string{"a", "b", "c"}
		for _, deletes := range []bool{false, true} {
			var wg sync.WaitGroup
			for w := range 8 {
				wg.Go(func() {
					for range each {
						code := codes[rand.IntN(len(codes))]
						if deletes && w == 0 {
							if _, err := orm.DeleteWhere[keyAuto](ctx, db, "code = ?", code); err != nil && !errors.Is(err, orm.ErrRetry) {
								t.Errorf("delete: %v", err)
							}
							continue
						}
						c, v := pair.DoNothing(), keyAuto{Hosp: "1", Code: &code, Note: strconv.Itoa(rand.IntN(3))}
						if rand.IntN(2) == 0 {
							c = pair.DoUpdate("note")
						}
						if err := orm.Upsert(ctx, db, &v, c); err != nil {
							if !errors.Is(err, orm.ErrRetry) && (!deletes || !strings.Contains(err.Error(), "DoNothing kept a row")) {
								t.Errorf("upsert: %v", err)
							}
							continue
						}
						mu.Lock()
						if was, ok := owner[v.ID]; v.ID == 0 || ok && was != code {
							t.Errorf("key %d came back for %s and %s", v.ID, was, code)
						}
						owner[v.ID] = code
						mu.Unlock()
					}
				})
			}
			wg.Wait()
			if !deletes && len(owner) != len(codes) {
				t.Errorf("%d keys for %d rows: %v", len(owner), len(codes), owner)
			}
		}
		rows, err := orm.Select[keyAuto](ctx, db, "SELECT * FROM orm_key_auto")
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if owner[r.ID] != *r.Code {
				t.Errorf("row %d is %s, and its key came back for %q", r.ID, *r.Code, owner[r.ID])
			}
		}
		if len(rows) > len(codes) {
			t.Errorf("%d rows", len(rows))
		}
	})
}
