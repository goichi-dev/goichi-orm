package itest

import (
	"cmp"
	"context"
	"math/rand/v2"
	"slices"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type sorted struct {
	ID   int64
	Name string `orm:"size=20"`
	N    *int64
}

func (sorted) TableName() string { return "orm_key_auto" }

// TestOrderExpr compares orders with those that Go makes of the same rows.
func TestOrderExpr(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		makeTables(t, db, sorted{})
		rows := make([]sorted, 40)
		for i := range rows {
			rows[i] = sorted{ID: int64(i + 1), Name: "abcdef"[:1+rand.IntN(5)]}
			if rand.IntN(4) > 0 {
				rows[i].N = new(rand.Int64N(4))
			}
		}
		if err := orm.InsertAll(ctx, db, rows); err != nil {
			t.Fatal(err)
		}
		other := int64(1 + rand.IntN(40))
		is := func(b bool) int {
			if b {
				return 1
			}
			return 0
		}
		num := func(p *int64, none int64) int64 {
			if p == nil {
				return none
			}
			return *p
		}
		from := db.From[sorted]
		for name, c := range map[string]struct {
			q    orm.Table[sorted]
			less func(a, b sorted) int
		}{
			"one row last": {from().OrderExpr("id = ?", other).OrderBy("name DESC, id"), func(a, b sorted) int {
				return cmp.Or(is(a.ID == other)-is(b.ID == other), cmp.Compare(b.Name, a.Name), cmp.Compare(a.ID, b.ID))
			}},
			"one row first": {from().OrderExpr("id = ? DESC", other).OrderBy("id"), func(a, b sorted) int {
				return cmp.Or(is(b.ID == other)-is(a.ID == other), cmp.Compare(a.ID, b.ID))
			}},
			"length": {from().OrderExpr("LENGTH(name) DESC").OrderBy("name DESC, id DESC"), func(a, b sorted) int {
				return cmp.Or(cmp.Compare(len(b.Name), len(a.Name)), cmp.Compare(b.ID, a.ID))
			}},
			"NULL as a value": {from().OrderExpr("COALESCE(n, ?)", 2).OrderExpr("n IS NULL").OrderBy("id"), func(a, b sorted) int {
				return cmp.Or(cmp.Compare(num(a.N, 2), num(b.N, 2)), is(a.N == nil)-is(b.N == nil), cmp.Compare(a.ID, b.ID))
			}},
			"a list": {from().OrderExpr("CASE WHEN id IN (?) THEN 0 ELSE 1 END", []int64{3, 1, 2}).OrderBy("id DESC"), func(a, b sorted) int {
				return cmp.Or(is(a.ID > 3)-is(b.ID > 3), cmp.Compare(b.ID, a.ID))
			}},
		} {
			want := slices.SortedFunc(slices.Values(rows), c.less)
			same := func(what string, got []sorted, err error) {
				t.Helper()
				if err != nil || !slices.EqualFunc(got, want, func(a, b sorted) bool { return a.ID == b.ID }) {
					t.Errorf("%s, %s: %v %v", name, what, got, err)
				}
			}
			got, err := c.q.All(ctx)
			same("All", got, err)
			got = nil
			for page := 1; page <= 4; page++ {
				part, total, err := c.q.Page(ctx, page, 11)
				if err != nil || total != 40 {
					t.Fatal(name, total, err)
				}
				got = append(got, part...)
			}
			same("Page", got, nil)
			got, err = c.q.Limit(40).Select[sorted](ctx, "id, name")
			same("Select", got, err)
			if first, err := c.q.First(ctx); err != nil || first.ID != want[0].ID {
				t.Errorf("%s, First: %v %v", name, first, err)
			}
		}
		if byAnyKey(db.Dialect()) {
			return
		}
		for text, last := range map[string]bool{"first": false, "last": true} {
			q := from().OrderExpr("n * 2 DESC NULLS LAST")
			if !last {
				q = from().OrderExpr("n * 2 NULLS FIRST")
			}
			got, err := q.All(ctx)
			if err != nil {
				t.Fatal(err)
			}
			end := got[0]
			if last {
				end = got[len(got)-1]
			}
			if slices.ContainsFunc(rows, func(r sorted) bool { return r.N == nil }) && end.N != nil {
				t.Errorf("NULLS %s: %v", text, got)
			}
		}
	})
}
