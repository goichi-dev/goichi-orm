package itest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type batchStock struct {
	Code string `orm:"pk"`
	Left int64  `orm:"check=left >= 0"`
}

func (batchStock) TableName() string { return "d1_stock" }

type batchOrder struct {
	ID    string `orm:"type=uuid"`
	Note  string `orm:"unique"`
	Photo *[]byte
	Ver   int64 `orm:"version"`
}

func (batchOrder) TableName() string { return "d1_orders" }

type batchLine struct {
	ID      int64
	OrderID string `orm:"type=uuid,references=d1_orders.id"`
	Code    string `orm:"references=d1_stock.code"`
	N       int64
}

func (batchLine) TableName() string { return "d1_lines" }

// openBatch is openD1 with batch(), which runs in one transaction of SQLite as
// D1 does, with the values and errors D1 has.
func openBatch(t *testing.T, opts ...orm.Option) (*orm.DB, *int) {
	t.Helper()
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "d1.db")) + "?_pragma=foreign_keys(1)"
	plain, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB := sql.OpenDB(likeD1{dsn})
	t.Cleanup(func() { sqlDB.Close(); plain.Close() })
	sent := 0
	send := func(ctx context.Context, list []orm.BatchStatement) error {
		sent++
		tx, err := plain.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		for _, s := range list {
			named := make([]driver.NamedValue, len(s.Args))
			for i, v := range s.Args {
				named[i].Value = v
			}
			if named, err = d1Args(s.SQL, named); err != nil {
				return err
			}
			args := make([]any, len(named))
			for i, v := range named {
				args[i] = v.Value
			}
			rows, err := tx.QueryContext(ctx, s.SQL, args...)
			if err != nil {
				return d1Text(err)
			}
			for rows.Next() {
			}
			if err := errors.Join(rows.Err(), rows.Close()); err != nil {
				return d1Text(err)
			}
		}
		return tx.Commit()
	}
	db := orm.New(sqlDB, orm.D1, append(opts, orm.D1Batch(send))...)
	createD1(t, db, batchStock{}, batchOrder{}, batchLine{})
	return db, &sent
}

func TestD1Batch(t *testing.T) {
	ctx := context.Background()
	var seen []orm.Query
	db, sent := openBatch(t, orm.OnQuery(func(q orm.Query) { seen = append(seen, q) }))
	if err := orm.InsertAll(ctx, db, []batchStock{{"a", 5}, {"b", 1}}); err != nil {
		t.Fatal(err)
	}
	take := func(b *orm.DB, code string, n int64) error {
		_, err := orm.UpdateWhere[batchStock](ctx, b.RequireChange(), map[string]any{"left": orm.Expr("`left` - ?", n)}, "code = ? AND `left` >= ?", code, n)
		return err
	}
	state := func() string {
		s, err := orm.Get[string](ctx, db, "SELECT (SELECT group_concat(`left`) FROM d1_stock) || '/' || (SELECT COUNT(*) FROM d1_orders) || '/' || (SELECT COUNT(*) FROM d1_lines)")
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	seen, *sent = nil, 0
	order := batchOrder{Note: "one", Photo: new([]byte("abc"))}
	err := db.Batch(ctx, func(b *orm.DB) error {
		if err := orm.Insert(ctx, b, &order); err != nil {
			return err
		}
		copy(*order.Photo, "xyz")
		if err := orm.InsertAll(ctx, b, []batchLine{{OrderID: order.ID, Code: "a", N: 2}, {OrderID: order.ID, Code: "b", N: 1}}); err != nil {
			return err
		}
		return errors.Join(take(b, "a", 2), take(b, "b", 1))
	})
	if err != nil || *sent != 1 || state() != "3,0/1/2" {
		t.Fatalf("%v, sent %d, %s", err, *sent, state())
	}
	if len(seen) == 0 || strings.Count(seen[0].SQL, ";\n") != 5 || seen[0].Args == 0 {
		t.Fatalf("OnQuery of a batch: %+v", seen)
	}
	back, err := orm.Find[batchOrder](ctx, db, order.ID)
	if err != nil || string(*back.Photo) != "abc" {
		t.Fatalf("bytes changed after Insert were sent: %q, %v", *back.Photo, err)
	}

	gone, stale := batchOrder{ID: "019b4a3e-0000-7000-8000-000000000000", Note: "x", Ver: 1}, back
	stale.Ver = 9
	missing := batchStock{Code: "zz", Left: 1}
	for name, c := range map[string]struct {
		want error
		at   string
		fn   func(b *orm.DB) error
	}{
		"out of stock":     {orm.ErrUnchanged, "statement 1 ", func(b *orm.DB) error { return take(b, "b", 1) }},
		"stale":            {orm.ErrStale, "statement 1 ", func(b *orm.DB) error { _, err := orm.Update(ctx, b, &stale, "note"); return err }},
		"stale delete":     {orm.ErrStale, "statement 1 ", func(b *orm.DB) error { _, err := orm.Delete(ctx, b, &gone); return err }},
		"no row to delete": {orm.ErrUnchanged, "statement 1 ", func(b *orm.DB) error { _, err := orm.Delete(ctx, b, &missing); return err }},
		"no such row":      {orm.ErrUnchanged, "statement 1 ", func(b *orm.DB) error { _, err := orm.Update(ctx, b, &missing, "left"); return err }},
		"second of two": {orm.ErrUnchanged, "statement 2 ", func(b *orm.DB) error {
			return errors.Join(take(b, "a", 1), take(b, "b", 1))
		}},
		"duplicate":   {orm.ErrDuplicate, "d1_orders.note", func(b *orm.DB) error { return orm.Insert(ctx, b, &batchOrder{Note: "one"}) }},
		"foreign key": {orm.ErrForeignKey, "", func(b *orm.DB) error { return orm.Insert(ctx, b, &batchLine{ID: 99, OrderID: gone.ID, Code: "a"}) }},
		"check": {nil, "CHECK", func(b *orm.DB) error {
			_, err := b.Exec(ctx, "UPDATE d1_stock SET `left` = -1")
			return err
		}},
	} {
		before := state()
		err := db.Batch(ctx, func(b *orm.DB) error {
			if err := c.fn(b); err != nil {
				t.Errorf("%s: %v before it was sent", name, err)
			}
			return orm.Insert(ctx, b, &batchOrder{Note: "after " + name})
		})
		if err == nil || c.want != nil && !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.at) || state() != before {
			t.Errorf("%s: %v, %s -> %s", name, err, before, state())
		}
	}

	*sent = 0
	boom := errors.New("boom")
	var kept *orm.DB
	one := func(b *orm.DB) error { return orm.Insert(ctx, b, &batchOrder{Note: "never"}) }
	if err := db.Batch(ctx, func(b *orm.DB) error { kept = b; return errors.Join(one(b), boom) }); !errors.Is(err, boom) {
		t.Errorf("an error of the function: %v", err)
	}
	func() {
		defer func() { _ = recover() }()
		_ = db.Batch(ctx, func(b *orm.DB) error { _ = one(b); panic("p") })
	}()
	if err := db.Batch(ctx, func(*orm.DB) error { return nil }); err != nil {
		t.Errorf("an empty batch: %v", err)
	}
	over, cancel := context.WithCancel(ctx)
	cancel()
	if err := db.Batch(over, one); !errors.Is(err, context.Canceled) {
		t.Errorf("a cancelled context: %v", err)
	}
	refused := func(what, want string, fn func(b *orm.DB) error) {
		t.Helper()
		if err := db.Batch(ctx, fn); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", what, err)
		}
	}
	refused("a read", "read before Batch", func(b *orm.DB) error {
		_, err := orm.Select[batchStock](ctx, b, "SELECT * FROM d1_stock")
		return err
	})
	refused("List", "read before Batch", func(b *orm.DB) error {
		_, err := orm.One[batchStock](ctx, b, orm.Where("code = ?", "a"))
		return err
	})
	refused("a numbered key", "would not be known in a batch", func(b *orm.DB) error { return orm.Insert(ctx, b, &batchLine{OrderID: order.ID, Code: "a"}) })
	refused("Tx", "no transactions", func(b *orm.DB) error { return b.Tx(ctx, one) })
	refused("a batch in it", "inside a batch", func(b *orm.DB) error { return b.Batch(ctx, one) })
	refused("the Querier", "outside the batch", func(b *orm.DB) error { _, err := b.Querier().ExecContext(ctx, "DELETE FROM d1_lines"); return err })
	refused("2^53", "2^53", func(b *orm.DB) error { return orm.Insert(ctx, b, &batchStock{"c", 1 << 53}) })
	refused("the DB of an earlier batch", "has ended", func(*orm.DB) error { return one(kept) })
	if _, err := kept.Exec(ctx, "DELETE FROM d1_lines"); err == nil {
		t.Error("the DB of a batch works after it")
	}
	if err := one(db.RequireChange()); err == nil || !strings.Contains(err.Error(), "RequireChange is for") {
		t.Errorf("RequireChange without a batch: %v", err)
	}
	lite := orm.New(db.Querier(), orm.SQLite).RequireChange()
	for name, err := range map[string]error{
		"Tx": lite.Tx(ctx, one), "TxRetry": lite.TxRetry(ctx, 2, one),
		"With": one(lite.With(db.Querier())), "Batch": db.RequireChange().Batch(ctx, one),
	} {
		if err == nil || !strings.Contains(err.Error(), "RequireChange is for") {
			t.Errorf("%s of RequireChange without a batch: %v", name, err)
		}
	}
	refused("With of RequireChange", "RequireChange is for", func(b *orm.DB) error { return one(b.RequireChange().With(db.Querier())) })
	if *sent != 0 {
		t.Errorf("%d batches were sent that should not have been", *sent)
	}
	without, _ := openD1(t)
	if err := without.Batch(ctx, one); err == nil || !strings.Contains(err.Error(), "D1Batch") {
		t.Errorf("without the option: %v", err)
	}
	if err := orm.New(db.Querier(), orm.SQLite).Batch(ctx, one); err == nil || !strings.Contains(err.Error(), "use Tx") {
		t.Errorf("on SQLite: %v", err)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("D1Batch was taken on SQLite")
			}
		}()
		orm.New(db.Querier(), orm.SQLite, orm.D1Batch(func(context.Context, []orm.BatchStatement) error { return nil }))
	}()
	if n, err := orm.DeleteWhere[batchLine](ctx, db, "1 = 1"); err != nil || n != 2 {
		t.Errorf("after the batches: %d %v", n, err)
	}
}

// TestD1BatchVersion loses a race and tries again with the same struct. The version
// raised for the batch that failed is the one the winner gave the row.
func TestD1BatchVersion(t *testing.T) {
	ctx := context.Background()
	db, _ := openBatch(t)
	mine := batchOrder{Note: "first"}
	if err := orm.Insert(ctx, db, &mine); err != nil {
		t.Fatal(err)
	}
	theirs := mine
	theirs.Note = "theirs"
	if _, err := orm.Update(ctx, db, &theirs, "note"); err != nil {
		t.Fatal(err)
	}
	save := func(b *orm.DB) error { _, err := orm.Update(ctx, b, &mine, "note"); return err }
	for try := range 3 {
		if err := db.Batch(ctx, save); !errors.Is(err, orm.ErrStale) || mine.Ver != 1 {
			t.Fatalf("try %d: version %d, %v", try+1, mine.Ver, err)
		}
	}
	if err := db.Batch(ctx, func(b *orm.DB) error { return errors.Join(save(b), errors.New("boom")) }); err == nil || mine.Ver != 1 {
		t.Errorf("after an error of the function: version %d, %v", mine.Ver, err)
	}
	mine = theirs
	if err := db.Batch(ctx, func(b *orm.DB) error { return errors.Join(save(b), save(b)) }); err != nil || mine.Ver != 4 {
		t.Errorf("two updates: version %d, %v", mine.Ver, err)
	}
	if back, err := orm.Find[batchOrder](ctx, db, mine.ID); err != nil || back.Ver != 4 || back.Note != "theirs" {
		t.Errorf("the row: %+v, %v", back, err)
	}
}

// TestD1BatchRandom compares batches with a model of the table kept in Go, where
// one bad statement must undo all of them.
func TestD1BatchRandom(t *testing.T) {
	ctx := context.Background()
	db, _ := openBatch(t)
	kept := map[string]int64{}
	undone, rounds := 0, 400
	if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
		rounds = n
	}
	for round := range rounds {
		next := map[string]int64{}
		for k, v := range kept {
			next[k] = v
		}
		var want error
		var did []string
		fail := func(kind error) {
			if want == nil {
				want = kind
			}
		}
		err := db.Batch(ctx, func(b *orm.DB) error {
			for range 1 + rand.IntN(5) {
				row := batchStock{Code: string(rune('a' + rand.IntN(6))), Left: rand.Int64N(9)}
				_, there := next[row.Code]
				var err error
				kind := rand.IntN(6)
				did = append(did, fmt.Sprintf("%d %v", kind, row))
				switch kind {
				case 0:
					err = orm.Insert(ctx, b, &row)
					if there {
						fail(orm.ErrDuplicate)
					}
					next[row.Code] = row.Left
				case 1:
					_, err = orm.Update(ctx, b, &row, "left")
					if !there {
						fail(orm.ErrUnchanged)
					}
					next[row.Code] = row.Left
				case 2:
					_, err = orm.Delete(ctx, b, &row)
					if !there {
						fail(orm.ErrUnchanged)
					}
					delete(next, row.Code)
				case 3:
					err = orm.Upsert(ctx, b, &row, orm.OnConflict("code").DoUpdate("left"))
					next[row.Code] = row.Left
				case 4:
					_, err = orm.DeleteWhere[batchStock](ctx, b, "code = ?", row.Code)
					delete(next, row.Code)
				case 5:
					_, err = orm.UpdateWhere[batchStock](ctx, b.RequireChange(), map[string]any{"left": orm.Expr("`left` + ?", row.Left)}, "code >= ?", row.Code)
					any := false
					for k := range next {
						if k >= row.Code {
							next[k] += row.Left
							any = true
						}
					}
					if !any {
						fail(orm.ErrUnchanged)
					}
				}
				if err != nil {
					return err
				}
			}
			return nil
		})
		if want != nil && !errors.Is(err, want) || want == nil && err != nil {
			t.Fatalf("round %d %v: %v, want %v", round, did, err, want)
		}
		if err == nil {
			kept = next
		} else {
			undone++
		}
		rows, err := orm.Select[batchStock](ctx, db, "SELECT * FROM d1_stock")
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]int64{}
		for _, r := range rows {
			got[r.Code] = r.Left
		}
		if !reflect.DeepEqual(got, kept) {
			t.Fatalf("round %d %v: %v, want %v", round, did, got, kept)
		}
	}
	if undone == 0 {
		t.Fatal("no batch was undone")
	}
}

func TestD1BatchFrom(t *testing.T) {
	ctx := context.Background()
	db, _ := openBatch(t)
	if err := db.InsertAll(ctx, []batchStock{{"a", 5}, {"b", 1}}); err != nil {
		t.Fatal(err)
	}
	set := map[string]any{"left": 9}
	q := db.From[batchStock]()
	exec := func(query string) func(*orm.DB) error {
		return func(b *orm.DB) error {
			if _, err := q.Eq("code", "a").WithDB(b).Update(ctx, set); err != nil {
				return err
			}
			_, err := b.RequireChange().Exec(ctx, orm.Unsafe(query))
			return err
		}
	}
	for what, c := range map[string]struct {
		fn   func(b *orm.DB) error
		want string
	}{
		"Update":           {func(b *orm.DB) error { _, err := b.From[batchStock]().Eq("code", "a").Update(ctx, set); return err }, ""},
		"Update of no row": {func(b *orm.DB) error { _, err := b.From[batchStock]().Eq("code", "q").Update(ctx, set); return err }, ""},
		"RequireChange": {func(b *orm.DB) error {
			_, err := b.RequireChange().From[batchStock]().Eq("code", "q").Delete(ctx)
			return err
		}, "changed no row"},
		"WithDB":                   {func(b *orm.DB) error { _, err := q.Eq("code", "q").WithDB(b.RequireChange()).Delete(ctx); return err }, "changed no row"},
		"All":                      {func(b *orm.DB) error { _, err := b.From[batchStock]().All(ctx); return err }, "only writes"},
		"Get":                      {func(b *orm.DB) error { _, err := b.From[batchStock]().Get[int](ctx, "COUNT(*)"); return err }, "only writes"},
		"TxRetry":                  {func(b *orm.DB) error { return b.TxRetry(ctx, 2, func(*orm.DB) error { return nil }) }, "no transactions"},
		"RequireChange of SELECT":  {exec("SELECT 1"), "this statement changes no row"},
		"RequireChange of PRAGMA":  {exec("PRAGMA foreign_keys = 0"), "this statement changes no row"},
		"RequireChange of a table": {exec("CREATE TABLE other (a)"), "this statement changes no row"},
		"RequireChange of WITH":    {exec("WITH x AS (SELECT 1) SELECT * FROM x"), "this statement changes no row"},
		"RequireChange of a write": {exec("WITH x AS (SELECT 'b' AS c) UPDATE d1_stock SET `left` = 2 WHERE code IN (SELECT c FROM x)"), ""},
	} {
		err := db.Batch(ctx, c.fn)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: %v, want %q", what, err, c.want)
		}
	}
}

func TestD1BatchTogether(t *testing.T) {
	ctx := context.Background()
	db, _ := openBatch(t)
	const n = 40
	for round := range 10 {
		var wg sync.WaitGroup
		rows := make([]batchOrder, n)
		err := db.Batch(ctx, func(b *orm.DB) error {
			errs := make([]error, n)
			for i := range rows {
				wg.Go(func() {
					rows[i] = batchOrder{Note: fmt.Sprint(round, "-", i)}
					errs[i] = orm.Insert(ctx, b, &rows[i])
					if errs[i] == nil {
						_, errs[i] = orm.Update(ctx, b, &rows[i], "note")
					}
				})
			}
			wg.Wait()
			return errors.Join(errs...)
		})
		if err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		if got, err := orm.Count[batchOrder](ctx, db); err != nil || got != int64(n*(round+1)) {
			t.Fatalf("round %d: %d rows written of %d, %v", round, got, n*(round+1), err)
		}
	}
}
