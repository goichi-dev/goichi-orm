package itest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type pageStay struct {
	ID       int64  `orm:"pk"`
	WardID   int64  `orm:"index"`
	Hosp     string `orm:"size=5"`
	Days     int
	PersonID int64
}

func (pageStay) TableName() string { return "orm_page_stay" }

type pageWard struct {
	ID   int64  `orm:"pk"`
	Name string `orm:"size=20"`
}

func (pageWard) TableName() string { return "orm_page_ward" }

// samePages reads q page by page, and compares it with q read at once and sorted in the
// same way.
func samePages[R comparable](t *testing.T, what string, q orm.Table[pageStay], all []R, page func(q orm.Table[pageStay], no, size int) ([]R, int64, error)) {
	t.Helper()
	for _, size := range []int{1, 3, 7, len(all), len(all) + 1} {
		if size == 0 {
			continue
		}
		var got []R
		last := (len(all)+size-1)/size + 2
		for no := 1; no <= last; no++ {
			rows, total, err := page(q, no, size)
			if err != nil {
				t.Fatalf("%s, page %d of %d: %v", what, no, size, err)
			}
			if total != int64(len(all)) {
				t.Fatalf("%s, page %d of %d: %d rows in all, want %d", what, no, size, total, len(all))
			}
			got = append(got, rows...)
		}
		if len(got) != len(all) {
			t.Fatalf("%s: pages of %d have %d rows, want %d", what, size, len(got), len(all))
		}
		count := map[R]int{}
		for i := range all {
			count[all[i]]++
			count[got[i]]--
		}
		for v, n := range count {
			if n != 0 {
				t.Fatalf("%s: pages of %d have %+v %d times too few", what, size, v, n)
			}
		}
	}
}

func TestSelectPage(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		dropAll(t, db, "orm_page_stay", "orm_page_ward")
		makeTables(t, db, pageStay{}, pageWard{})
		r := rand.New(rand.NewPCG(5, 6))
		var wards []pageWard
		for id := range 5 {
			wards = append(wards, pageWard{ID: int64(id + 1), Name: fmt.Sprintf("w%d", id/2)})
		}
		var stays []pageStay
		for id := range 43 {
			stays = append(stays, pageStay{ID: int64(id + 1), WardID: r.Int64N(7) + 1, Hosp: []string{"1", "2", "3"}[r.IntN(3)], Days: r.IntN(4), PersonID: r.Int64N(12)})
		}
		if err := orm.InsertAll(ctx, db, wards); err != nil {
			t.Fatal(err)
		}
		if err := orm.InsertAll(ctx, db, stays); err != nil {
			t.Fatal(err)
		}
		type row struct {
			ID   int64
			Ward string
			Plus int
		}
		join := db.From[pageStay]().As("s").LeftJoin[pageWard]("w", "w.id = s.ward_id")
		type total struct {
			Hosp string
			N    int64
			Days int64
		}
		type kind struct {
			Kind int
			N    int64
		}
		for _, q := range []struct {
			what string
			q    orm.Table[pageStay]
		}{
			{"all", join},
			{"by days", join.OrderBy("s.days DESC")},
			{"by a name of AS", join.OrderBy("ward")},
			{"by an expression", join.OrderExpr("s.days = ?", 2)},
			{"with a condition", join.Where("s.days > ?", 1).OrderBy("w.name, s.days")},
			{"with a search", join.Search("W1", "w.name").OrderBy("s.days")},
			{"with none", join.Where("s.days > 100")},
		} {
			cols := func(q orm.Table[pageStay]) ([]row, error) {
				return q.Select[row](ctx, "s.id, COALESCE(w.name, '-') AS ward, s.days + ? AS plus", 5)
			}
			all, err := cols(q.q)
			if err != nil {
				t.Fatalf("%s: %v", q.what, err)
			}
			samePages(t, "a join, "+q.what, q.q, all, func(q orm.Table[pageStay], no, size int) ([]row, int64, error) {
				return q.SelectPage[row](ctx, no, size, "s.id, COALESCE(w.name, '-') AS ward, s.days + ? AS plus", 5)
			})
		}
		stay := db.From[pageStay]()
		for what, q := range map[string]orm.Table[pageStay]{
			"groups":              stay.GroupBy("hosp"),
			"groups by the total": stay.GroupBy("hosp").OrderBy("n DESC"),
			"Having":              stay.GroupBy("hosp").Having("COUNT(*) > ?", 13).OrderBy("days"),
		} {
			all, err := q.Select[total](ctx, "COUNT(*) AS n, SUM(days) AS days")
			if err != nil {
				t.Fatalf("%s: %v", what, err)
			}
			samePages(t, what, q, all, func(q orm.Table[pageStay], no, size int) ([]total, int64, error) {
				return q.SelectPage[total](ctx, no, size, "COUNT(*) AS n, SUM(days) AS days")
			})
		}
		byKind := stay.GroupBy("kind").OrderBy("n")
		kinds, err := byKind.Select[kind](ctx, "days % 3 AS kind, COUNT(*) AS n")
		if err != nil {
			t.Fatal(err)
		}
		samePages(t, "groups by an expression", byKind, kinds, func(q orm.Table[pageStay], no, size int) ([]kind, int64, error) {
			return q.SelectPage[kind](ctx, no, size, "days % 3 AS kind, COUNT(*) AS n")
		})
		people, err := stay.Select[int64](ctx, "DISTINCT person_id")
		if err != nil {
			t.Fatal(err)
		}
		samePages(t, "DISTINCT", stay.OrderBy("person_id DESC"), people, func(q orm.Table[pageStay], no, size int) ([]int64, int64, error) {
			return q.SelectPage[int64](ctx, no, size, "DISTINCT person_id")
		})
		first := stay.FirstPer("person_id").OrderBy("days DESC")
		longest, err := first.Select[kind](ctx, "days AS kind, id AS n")
		if err != nil {
			t.Fatal(err)
		}
		samePages(t, "FirstPer", first, longest, func(q orm.Table[pageStay], no, size int) ([]kind, int64, error) {
			return q.SelectPage[kind](ctx, no, size, "days AS kind, id AS n")
		})
		firstDays, err := first.Select[int](ctx, "DISTINCT days")
		if err != nil {
			t.Fatal(err)
		}
		samePages(t, "FirstPer and DISTINCT", first, firstDays, func(q orm.Table[pageStay], no, size int) ([]int, int64, error) {
			return q.SelectPage[int](ctx, no, size, "DISTINCT days")
		})
		// A subquery names its columns after the expression, which may be longer than a name can be.
		const long = "DISTINCT CASE WHEN days > 2 THEN hosp WHEN days > 1 THEN hosp WHEN days > 0 THEN hosp ELSE COALESCE(hosp, ' ') END"
		if hosps, n, err := stay.SelectPage[string](ctx, 1, 2, long); err != nil || len(hosps) != 2 || n != 3 {
			t.Errorf("a column without a name: %v %d %v", hosps, n, err)
		}
		type pair struct{ ID int64 }
		_, all := join.Select[pair](ctx, "DISTINCT s.id, w.id")
		if _, _, err := join.SelectPage[pair](ctx, 1, 2, "DISTINCT s.id, w.id"); all == nil || err == nil {
			t.Errorf("two columns of one name: %v, and with a page %v", all, err)
		}
		if _, n, err := stay.Page(ctx, 5, 10); err != nil || n != 43 {
			t.Errorf("the last page of Page: %d %v", n, err)
		}
		if _, n, err := stay.Page(ctx, 9, 10); err != nil || n != 43 {
			t.Errorf("a page after the last of Page: %d %v", n, err)
		}
		slices.Sort(people)
		if _, n, err := first.Page(ctx, 1, 100); err != nil || int(n) != len(people) {
			t.Errorf("FirstPer.Page: %d %v", n, err)
		}
	})
}
