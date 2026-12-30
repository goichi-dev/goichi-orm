//go:build js && wasm

// Command d1worker checks goichi-orm on D1 itself, as a Cloudflare Worker with
// the real driver. ../d1_test.go has the same rules written by hand; checkRules
// fails when D1 no longer keeps them.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
	"github.com/goichi-dev/goichi-orm/d1js"
	"github.com/syumai/workers-go"
	"github.com/syumai/workers-go/cloudflare"
	_ "github.com/syumai/workers-go/cloudflare/d1"
)

type stock struct {
	Code string `orm:"pk"`
	Left int64  `orm:"check=left >= 0"`
}

func (stock) TableName() string { return "stock" }

type order struct {
	ID    string `orm:"type=uuid"`
	Note  string `orm:"unique"`
	Photo *[]byte
	Price float64
	Paid  bool
	At    time.Time
	Tags  []string `orm:"json"`
	Ver   int64    `orm:"version"`
}

func (order) TableName() string { return "orders" }

type line struct {
	ID      int64
	OrderID string `orm:"type=uuid,references=orders.id"`
	Code    string `orm:"references=stock.code"`
	N       int64
}

func (line) TableName() string { return "order_lines" }

type report struct {
	lines []string
	wrong int
}

func (r *report) say(name string, ok bool, detail any) {
	word := "ok   "
	if !ok {
		word = "WRONG"
		r.wrong++
	}
	r.lines = append(r.lines, fmt.Sprintf("%s %s: %v", word, name, detail))
}

func main() {
	workers.Serve(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r := &report{}
		r.run(req.Context())
		last := "all right"
		if r.wrong > 0 {
			last = fmt.Sprintf("%d wrong", r.wrong)
		}
		fmt.Fprintln(w, strings.Join(append(r.lines, last), "\n"))
	}))
}

func (r *report) run(ctx context.Context) {
	db, err := orm.Open(ctx, "d1", "DB", orm.D1, orm.D1Batch(d1js.Batch(cloudflare.GetBinding("DB"))))
	if err != nil {
		r.say("open", false, err)
		return
	}
	defer db.Close()
	r.checkRules(ctx, db.Querier().(*sql.DB))
	models := []any{stock{}, order{}, line{}}
	plan, err := orm.AutoMigratePlan(ctx, db, models...)
	r.say("AutoMigratePlan", err == nil && len(plan) > 0, err)
	err = db.Batch(ctx, func(b *orm.DB) error {
		for _, q := range plan {
			if _, err := b.Exec(ctx, orm.Unsafe(q)); err != nil {
				return err
			}
		}
		return nil
	})
	r.say("tables in a batch", err == nil, err)
	err = orm.Check(ctx, db, models...)
	r.say("Check", err == nil, err)
	r.checkCatalog(ctx, db)
	r.checkBatch(ctx, db)
	r.checkRandom(ctx, db)
}

func (r *report) checkCatalog(ctx context.Context, db *orm.DB) {
	tables, err := db.Tables(ctx)
	var names []string
	for _, t := range tables {
		names = append(names, t.Name)
	}
	r.say("Tables", err == nil && slices.Equal(names, []string{"order_lines", "orders", "stock"}), fmt.Sprint(names, " ", err))
	views, err := db.Views(ctx)
	r.say("Views", err == nil && len(views) == 0, fmt.Sprint(views, " ", err))
	cols, err := db.Columns(ctx, "stock")
	r.say("Columns", err == nil && len(cols) == 2 && cols[0].PrimaryKey == 1, fmt.Sprint(cols, " ", err))
	indexes, err := db.Indexes(ctx, "orders")
	r.say("Indexes", err == nil && len(indexes) == 2, fmt.Sprint(indexes, " ", err))
	text, err := db.CreateSQL(ctx, "stock")
	r.say("CreateSQL", err == nil && strings.HasPrefix(text, "CREATE TABLE"), fmt.Sprint(text, " ", err))
	found, err := db.FindColumns(ctx, "code")
	r.say("FindColumns", err == nil && len(found) == 2, fmt.Sprint(found, " ", err))
	for _, c := range found {
		n, err := db.ChangeValue(ctx, c, "no such", "other")
		r.say("ChangeValue in "+c.Table.Name, err == nil && n == 0, fmt.Sprint(n, " ", err))
	}
}

// checkRules asks the driver without goichi-orm.
func (r *report) checkRules(ctx context.Context, db *sql.DB) {
	one := func(q string, args ...any) (v any, err error) {
		err = db.QueryRowContext(ctx, q, args...).Scan(&v)
		return v, err
	}
	for _, c := range []struct {
		name, q string
		arg     any
		want    any
	}{
		{"an integer above 2^53 is rounded", "SELECT 9007199254740993 + 0 * ?", 1, int64(9007199254740992)},
		{"an integer is sent as a float", "SELECT ? || ''", 5, "5.0"},
		{"infinity comes back as NULL", "SELECT 9e999 + ?", 1, nil},
		{"text that is not UTF-8 is changed", "SELECT ? || ''", "a\xff", "a\uFFFD"},
		{"true is 1", "SELECT ?", true, int64(1)},
	} {
		v, err := one(c.q, c.arg)
		r.say(c.name, err == nil && v == c.want, fmt.Sprintf("%v %v", v, err))
	}
	many := make([]any, 101)
	for i := range many {
		many[i] = 1
	}
	list := strings.Repeat(", ?", 100)
	_, err := one("SELECT max(?"+list[:len(list)-3]+")", many[:100]...)
	r.say("100 values", err == nil, err)
	_, err = one("SELECT max(?"+list+")", many...)
	r.say("101 values are refused", err != nil, err)
	_, err = db.BeginTx(ctx, nil)
	r.say("no transactions", err != nil, err)
	_, err = db.ExecContext(ctx, "BEGIN")
	r.say("BEGIN is refused", err != nil && strings.Contains(err.Error(), "D1_ERROR: "), err)
}

func take(ctx context.Context, b *orm.DB, code string, n int64) error {
	_, err := orm.UpdateWhere[stock](ctx, b.RequireChange(), map[string]any{"left": orm.Expr("`left` - ?", n)}, "code = ? AND `left` >= ?", code, n)
	return err
}

func (r *report) checkBatch(ctx context.Context, db *orm.DB) {
	state := func() string {
		s, err := orm.Get[string](ctx, db, "SELECT (SELECT group_concat(`left`) FROM stock) || '/' || (SELECT COUNT(*) FROM orders) || '/' || (SELECT COUNT(*) FROM order_lines)")
		if err != nil {
			return err.Error()
		}
		return s
	}
	err := orm.InsertAll(ctx, db, []stock{{"a", 5}, {"b", 1}})
	r.say("InsertAll", err == nil, err)
	o := order{Note: "ก\x00😀", Photo: new([]byte{0, 1, 255}), Price: 0.1, Paid: true, Tags: []string{"a\"b", "ข"}}
	lines := make([]line, 300)
	err = db.Batch(ctx, func(b *orm.DB) error {
		e := orm.Insert(ctx, b, &o)
		for i := range lines {
			lines[i] = line{OrderID: o.ID, Code: "a", N: int64(i)}
		}
		return errors.Join(e, orm.InsertAll(ctx, b, lines), take(ctx, b, "a", 2), take(ctx, b, "b", 1))
	})
	r.say("a batch", err == nil && state() == "3,0/1/300", fmt.Sprint(err, " ", state()))
	back, err := orm.Find[order](ctx, db, o.ID)
	same := err == nil && back.Note == o.Note && back.Photo != nil && slices.Equal(*back.Photo, *o.Photo) && back.Price == o.Price && back.Paid && back.At.Equal(o.At) && slices.Equal(back.Tags, o.Tags) && back.Ver == 1
	r.say("the row read back", same, err)

	big := order{Note: "big", Price: math.Inf(1)}
	for name, err := range map[string]error{
		"infinity":    orm.Insert(ctx, db, &big),
		"2^53":        orm.Insert(ctx, db, &stock{"c", 1 << 53}),
		"a bad UTF-8": orm.Insert(ctx, db, &stock{"\xff", 1}),
	} {
		r.say("refused: "+name, err != nil && !strings.Contains(err.Error(), "D1_ERROR"), err)
	}
	stale := back
	stale.Ver = 7
	for _, c := range []struct {
		name, at string
		want     error
		fn       func(b *orm.DB) error
	}{
		{"out of stock", "statement 1 ", orm.ErrUnchanged, func(b *orm.DB) error { return take(ctx, b, "b", 1) }},
		{"the second statement", "statement 2 ", orm.ErrUnchanged, func(b *orm.DB) error { return errors.Join(take(ctx, b, "a", 1), take(ctx, b, "b", 1)) }},
		{"stale", "statement 1 ", orm.ErrStale, func(b *orm.DB) error { _, err := orm.Update(ctx, b, &stale, "note"); return err }},
		{"duplicate", "UNIQUE", orm.ErrDuplicate, func(b *orm.DB) error { return orm.Insert(ctx, b, &order{Note: o.Note}) }},
		{"foreign key", "FOREIGN", orm.ErrForeignKey, func(b *orm.DB) error { return orm.Insert(ctx, b, &line{ID: 9999, OrderID: o.ID, Code: "zz"}) }},
		{"CHECK", "CHECK", nil, func(b *orm.DB) error { _, err := b.Exec(ctx, "UPDATE stock SET `left` = -1"); return err }},
		{"not SQL", "syntax", nil, func(b *orm.DB) error { _, err := b.Exec(ctx, "UPDATE stock SETT x"); return err }},
	} {
		before := state()
		err := db.Batch(ctx, func(b *orm.DB) error { return errors.Join(c.fn(b), orm.Insert(ctx, b, &order{Note: "after"})) })
		r.say("undone: "+c.name, err != nil && (c.want == nil || errors.Is(err, c.want)) && strings.Contains(err.Error(), c.at) && state() == before, err)
	}
	err = orm.Insert(ctx, db, &order{Note: o.Note})
	r.say("Constraint", orm.Constraint(err) == "orders.note", orm.Constraint(err))
	l := line{OrderID: o.ID, Code: "a"}
	err = orm.Insert(ctx, db, &l)
	r.say("a numbered key", err == nil && l.ID == 301, fmt.Sprint(l.ID, " ", err))
}

// checkRandom compares batches with a map that has the same changes made to it.
func (r *report) checkRandom(ctx context.Context, db *orm.DB) {
	if _, err := orm.DeleteWhere[line](ctx, db, "1 = 1"); err != nil {
		r.say("random batches", false, err)
		return
	}
	if _, err := orm.DeleteWhere[stock](ctx, db, "1 = 1"); err != nil {
		r.say("random batches", false, err)
		return
	}
	const rounds = 300
	kept, undone := map[string]int64{}, 0
	for round := range rounds {
		next := maps.Clone(kept)
		var want error
		var did []string
		err := db.Batch(ctx, func(b *orm.DB) error {
			for range 1 + rand.IntN(5) {
				row := stock{Code: string(rune('a' + rand.IntN(6))), Left: rand.Int64N(9)}
				_, there := next[row.Code]
				kind, err := rand.IntN(4), error(nil)
				did = append(did, fmt.Sprint(kind, row))
				bad := error(nil)
				switch kind {
				case 0:
					err = orm.Insert(ctx, b, &row)
					if there {
						bad = orm.ErrDuplicate
					}
					next[row.Code] = row.Left
				case 1:
					_, err = orm.Update(ctx, b, &row, "left")
					if !there {
						bad = orm.ErrUnchanged
					}
					next[row.Code] = row.Left
				case 2:
					_, err = orm.Delete(ctx, b, &row)
					if !there {
						bad = orm.ErrUnchanged
					}
					delete(next, row.Code)
				case 3:
					err = orm.Upsert(ctx, b, &row, orm.OnConflict("code").DoUpdate("left"))
					next[row.Code] = row.Left
				}
				if err != nil {
					return err
				}
				if want == nil {
					want = bad
				}
			}
			return nil
		})
		if want == nil && err != nil || want != nil && !errors.Is(err, want) {
			r.say("random batches", false, fmt.Sprintf("round %d %v: %v, want %v", round, did, err, want))
			return
		}
		if err == nil {
			kept = next
		} else {
			undone++
		}
		rows, err := orm.Select[stock](ctx, db, "SELECT * FROM stock")
		got := map[string]int64{}
		for _, s := range rows {
			got[s.Code] = s.Left
		}
		if err != nil || !maps.Equal(got, kept) {
			r.say("random batches", false, fmt.Sprintf("round %d %v: %v %v, want %v", round, did, got, err, kept))
			return
		}
	}
	r.say("random batches", undone > 0 && undone < rounds, fmt.Sprintf("%d, %d undone", rounds, undone))
}
