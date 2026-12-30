package itest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type joinPerson struct {
	ID   int64
	Name string `orm:"size=20"`
	Hosp int32
	Age  *int32
}

func (joinPerson) TableName() string { return "orm_join_person" }

type joinStay struct {
	PersonID int64  `orm:"pk"`
	Hosp     int32  `orm:"pk"`
	Ward     string `orm:"size=20"`
	Days     int32
	LeftOn   *orm.Date
}

func (joinStay) TableName() string { return "orm_join_stay" }

type joinWard struct {
	ID    int64
	Ward  string `orm:"size=20"`
	Floor int32
}

func (joinWard) TableName() string { return "orm_join_ward" }

type joinRow struct {
	ID    *int64
	Name  *string
	Hosp  *int32
	Ward  *string
	Floor *int32
}

func (r joinRow) String() string {
	return strings.Join([]string{orDash(r.ID), orDash(r.Name), orDash(r.Hosp), orDash(r.Ward), orDash(r.Floor)}, " ")
}

func orDash[V any](v *V) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprint(*v)
}

func forEachJoin(t *testing.T, fn func(t *testing.T, db *orm.DB)) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		if db.Dialect() != orm.D1 && db.Dialect() != orm.SQLite {
			dropAll(t, db, "orm_join_person", "orm_join_stay", "orm_join_ward")
		}
		makeTables(t, db, joinPerson{}, joinStay{}, joinWard{})
		fn(t, db)
	})
}

func TestJoin(t *testing.T) {
	forEachJoin(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		check := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		same := func(what string, got, want any) {
			t.Helper()
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: got %v, want %v", what, got, want)
			}
		}
		day := orm.NewDate(2026, time.March, 4)
		check(db.InsertAll(ctx, []joinPerson{{ID: 1, Name: "ก", Hosp: 1}, {ID: 2, Name: "b", Hosp: 2, Age: new(int32(40))}, {ID: 3, Name: "c", Hosp: 1}}))
		check(db.InsertAll(ctx, []joinStay{{PersonID: 1, Hosp: 1, Ward: "w1", Days: 3, LeftOn: &day}, {PersonID: 1, Hosp: 2, Ward: "w2", Days: 5}, {PersonID: 2, Hosp: 1, Ward: "w1", Days: 7}}))
		names := func(rows []joinPerson, err error) []string {
			t.Helper()
			check(err)
			out := []string{}
			for _, r := range rows {
				out = append(out, r.Name)
			}
			return out
		}

		p := db.From[joinPerson]().As("p")
		q := p.Join[joinStay]("s", "s.person_id = p.id")
		left := p.LeftJoin[joinStay]("s", "s.person_id = p.id AND s.hosp = ?", 1)
		same("a row for each pair", names(q.OrderBy("p.id, s.hosp").All(ctx)), []string{"ก", "ก", "b"})
		same("the columns are those of T", names(q.Eq("ward", "w2").Eq("p.hosp", 1).All(ctx)), []string{"ก"})
		same("LeftJoin", names(left.OrderBy("p.id").All(ctx)), []string{"ก", "b", "c"})
		same("without a partner", names(left.IsNull("s.person_id").All(ctx)), []string{"c"})
		first, err := q.OrderBy("days DESC").First(ctx)
		check(err)
		same("First", first.Name, "b")
		one, err := q.Eq("s.days", 5).One(ctx)
		check(err)
		same("One", one, joinPerson{ID: 1, Name: "ก", Hosp: 1})
		n, err := q.Count(ctx)
		check(err)
		same("Count", n, int64(3))
		page, n, err := left.Page(ctx, 2, 2)
		same("Page", names(page, err), []string{"c"})
		same("the total of Page", n, int64(3))
		yes, err := q.Eq("ward", "w9").Exists(ctx)
		check(err)
		same("Exists", yes, false)
		var each []string
		for v, err := range q.OrderBy("p.name DESC, days").Each(ctx) {
			check(err)
			each = append(each, v.Name)
		}
		same("Each", len(each), 3)

		type total struct {
			Name string
			Days int64
			N    int64
		}
		totals, err := left.GroupBy("p.id, p.name").OrderBy("days DESC, name").Select[total](ctx, "COALESCE(SUM(s.days), 0) AS days, COUNT(s.ward) AS n")
		if err == nil || !strings.Contains(err.Error(), "id") {
			t.Errorf("a column of the group without a field: %v", err)
		}
		if totals != nil {
			t.Errorf("rows with an error: %v", totals)
		}
		totals, err = left.GroupBy("p.name").OrderBy("days DESC, name").Select[total](ctx, "COALESCE(SUM(s.days), 0) AS days, COUNT(s.ward) AS n")
		check(err)
		same("GroupBy", totals, []total{{"b", 7, 1}, {"ก", 3, 1}, {"c", 0, 0}})
		type byKey struct {
			ID   int64
			Name string
			N    int64
		}
		keys, err := left.GroupBy("p.id").OrderBy("p.id").Select[byKey](ctx, "p.name, COUNT(s.ward) AS n")
		check(err)
		same("a group by the key of one table", keys, []byKey{{1, "ก", 1}, {2, "b", 1}, {3, "c", 0}})
		wards, err := q.OrderBy("ward").Limit(5).Select[string](ctx, "DISTINCT s.ward")
		check(err)
		same("DISTINCT", wards, []string{"w1", "w2"})
		wards, err = q.OrderBy("p.id, s.hosp").Select[string](ctx, "s.ward")
		check(err)
		same("one column", wards, []string{"w1", "w2", "w1"})
		days, err := left.OrderBy("p.id").Select[*orm.Date](ctx, "s.left_on")
		check(err)
		if len(days) != 3 || days[0] == nil || *days[0] != day || days[1] != nil || days[2] != nil {
			t.Errorf("dates of a LeftJoin: %v", days)
		}
		type both struct{ Hosp, At int32 }
		pairs, err := q.OrderBy("p.id, s.hosp").Select[both](ctx, "p.hosp, s.hosp AS at")
		check(err)
		same("a column of both", pairs, []both{{1, 1}, {1, 2}, {2, 1}})
		named, err := q.OrderBy("ward DESC").Limit(1).Select[string](ctx, "CONCAT(p.name, s.ward) AS ward")
		check(err)
		same("a name given with AS comes before the column", named, []string{"กw2"})

		own, err := db.From[joinPerson]().
			Join[joinStay]("", "orm_join_stay.person_id = orm_join_person.id").
			Eq("orm_join_person.hosp", 1).
			OrderBy("orm_join_stay.days").
			Select[string](ctx, "orm_join_stay.ward")
		check(err)
		same("the tables' own names", own, []string{"w1", "w2"})
		cross, err := p.CrossJoin[joinStay]("s").Count(ctx)
		check(err)
		same("CrossJoin", cross, int64(9))
		check(db.Insert(ctx, &joinWard{ID: 1, Ward: "w2", Floor: 4}))
		check(db.Insert(ctx, &joinWard{ID: 2, Ward: "w7", Floor: 5}))
		right := q.RightJoin[joinWard]("w", "w.ward = s.ward")
		floors, err := right.OrderBy("w.id").Select[joinRow](ctx, "p.id, p.name, s.hosp, w.ward, w.floor")
		check(err)
		if len(floors) != 2 || floors[0].String() != "1 ก 2 w2 4" || floors[1].String() != "- - - w7 5" {
			t.Errorf("RightJoin: %v", floors)
		}
		if _, err := right.All(ctx); err == nil || !strings.Contains(err.Error(), "after RightJoin") {
			t.Errorf("All after RightJoin: %v", err)
		}

		self := p.Join[joinPerson]("o", "o.hosp = p.hosp AND o.id > p.id")
		same("a table with itself", names(self.All(ctx)), []string{"ก"})
		if db.Dialect() != orm.D1 {
			check(db.Tx(ctx, func(tx *orm.DB) error {
				same("in a transaction", names(q.WithDB(tx).Eq("s.days", 7).All(ctx)), []string{"b"})
				return nil
			}))
		}
	})
}

var joinKinds = []string{"Join", "LeftJoin", "RightJoin", "CrossJoin", "nothing"}

func joinAs[J, T any](q orm.Table[T], kind int, alias, on string, args ...any) orm.Table[T] {
	switch kind {
	case 0:
		return q.Join[J](orm.Unsafe(alias), orm.Unsafe(on), args...)
	case 1:
		return q.LeftJoin[J](orm.Unsafe(alias), orm.Unsafe(on), args...)
	case 2:
		return q.RightJoin[J](orm.Unsafe(alias), orm.Unsafe(on), args...)
	}
	return q.CrossJoin[J](orm.Unsafe(alias))
}

func joinRows[P, J any](rows []P, others []J, kind int, meet func(P, *J) bool, put func(P, *J) P) []P {
	var out []P
	met := make([]bool, len(others))
	for _, a := range rows {
		found := false
		for i := range others {
			if kind == 3 || meet(a, &others[i]) {
				found, met[i] = true, true
				out = append(out, put(a, &others[i]))
			}
		}
		if !found && kind == 1 {
			out = append(out, a)
		}
	}
	for i := range others {
		if kind == 2 && !met[i] {
			out = append(out, put(*new(P), &others[i]))
		}
	}
	return out
}

// TestJoinRandom joins small tables in every way there is, with conditions and
// orders at random, and compares the rows with those of loops written in Go.
func TestJoinRandom(t *testing.T) {
	forEachJoin(t, func(t *testing.T, db *orm.DB) {
		t.Parallel()
		ctx := context.Background()
		seed := uint64(time.Now().UnixNano())
		rounds := 200
		if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
			rounds = n
		}
		r := rand.New(rand.NewPCG(seed, 2))
		var people []joinPerson
		var stays []joinStay
		var wards []joinWard
		for i := range 12 {
			p := joinPerson{ID: int64(i + 1), Name: string(rune('a' + r.IntN(4))), Hosp: int32(1 + r.IntN(4))}
			if r.IntN(2) == 0 {
				p.Age = new(int32(r.IntN(5)))
			}
			people = append(people, p)
			for h := 1; h < 5; h++ {
				if r.IntN(3) == 0 {
					stays = append(stays, joinStay{PersonID: p.ID, Hosp: int32(h), Ward: "w" + strconv.Itoa(r.IntN(4)), Days: int32(r.IntN(6))})
				}
			}
		}
		for i := range 5 {
			wards = append(wards, joinWard{ID: int64(i + 1), Ward: "w" + strconv.Itoa(r.IntN(5)), Floor: int32(r.IntN(3))})
		}
		stays = append(stays, joinStay{PersonID: 1, Hosp: 9, Ward: "w0"})
		for _, err := range []error{db.InsertAll(ctx, people), db.InsertAll(ctx, stays), db.InsertAll(ctx, wards)} {
			if err != nil {
				t.Fatal(err)
			}
		}
		for n := range rounds {
			type pair struct {
				p *joinPerson
				s *joinStay
				w *joinWard
			}
			v, wantHosp, minDays := int32(r.IntN(5)), int32(1+r.IntN(4)), int32(r.IntN(6))
			q := db.From[joinPerson]().As("p")
			before, useHosp, useDays := r.IntN(2) == 0, r.IntN(2) == 0, r.IntN(2) == 0
			if before {
				q = q.WhereIf(useHosp, "p.hosp = ?", wantHosp)
			}
			var pairs []pair
			for i := range people {
				pairs = append(pairs, pair{p: &people[i]})
			}
			first, on, second := r.IntN(4), r.IntN(3), r.IntN(5)
			said := fmt.Sprintf("%s on %d with %d, then %s, hosp %v %d, days %v %d", joinKinds[first], on, v, joinKinds[second], useHosp, wantHosp, useDays, minDays)
			var args []any
			if on == 1 {
				args = []any{v}
			}
			q = joinAs[joinStay](q, first, "s", []string{"s.person_id = p.id", "s.person_id = p.id AND s.days >= ?", "s.hosp = p.hosp OR p.age = s.days"}[on], args...)
			pairs = joinRows(pairs, stays, first, func(a pair, s *joinStay) bool {
				switch {
				case a.p == nil:
					return false
				case on == 2:
					return s.Hosp == a.p.Hosp || a.p.Age != nil && *a.p.Age == s.Days
				}
				return s.PersonID == a.p.ID && (on == 0 || s.Days >= v)
			}, func(a pair, s *joinStay) pair { a.s = s; return a })
			columns := "p.id, p.name, s.hosp, s.ward, NULL AS floor"
			if second < len(joinKinds)-1 {
				columns = "p.id, p.name, s.hosp, s.ward, w.floor"
				q = joinAs[joinWard](q, second, "w", "w.ward = s.ward AND w.floor <> ?", v)
				pairs = joinRows(pairs, wards, second, func(a pair, w *joinWard) bool {
					return a.s != nil && w.Ward == a.s.Ward && w.Floor != v
				}, func(a pair, w *joinWard) pair { a.w = w; return a })
			}
			if !before {
				q = q.WhereIf(useHosp, "p.hosp = ?", wantHosp)
			}
			if useDays {
				q = q.Gte("days", minDays)
			}
			pairs = slices.DeleteFunc(pairs, func(a pair) bool {
				return useHosp && (a.p == nil || a.p.Hosp != wantHosp) || useDays && (a.s == nil || a.s.Days < minDays)
			})
			var want []string
			var ids []int64
			for _, a := range pairs {
				var row joinRow
				if a.p != nil {
					row.ID, row.Name = &a.p.ID, &a.p.Name
					ids = append(ids, a.p.ID)
				}
				if a.s != nil {
					row.Hosp, row.Ward = &a.s.Hosp, &a.s.Ward
				}
				if a.w != nil {
					row.Floor = &a.w.Floor
				}
				want = append(want, row.String())
			}
			slices.Sort(want)
			slices.Sort(ids)
			fail := func(what string, got, want any) {
				t.Helper()
				t.Fatalf("round %d, seed %d: %s: %s: got %v, want %v", n, seed, said, what, got, want)
			}
			rows, err := q.Select[joinRow](ctx, orm.Unsafe(columns))
			if err != nil {
				fail("Select", err, nil)
			}
			var got []string
			for _, row := range rows {
				got = append(got, row.String())
			}
			slices.Sort(got)
			if !slices.Equal(got, want) {
				fail("Select", got, want)
			}
			if c, err := q.Count(ctx); err != nil || c != int64(len(want)) {
				fail("Count", fmt.Sprint(c, err), len(want))
			}
			if yes, err := q.Exists(ctx); err != nil || yes != (len(want) > 0) {
				fail("Exists", fmt.Sprint(yes, err), len(want) > 0)
			}
			if first == 2 || second == 2 {
				if _, err := q.All(ctx); err == nil {
					fail("All", "no error", "one")
				}
				continue
			}
			var read []int64
			size := 1 + r.IntN(7)
			for page := 1; ; page++ {
				list, total, err := q.OrderBy("p.id").Page(ctx, page, size)
				if err != nil || total != int64(len(want)) {
					fail("Page", fmt.Sprint(total, err), len(want))
				}
				for _, p := range list {
					read = append(read, p.ID)
				}
				if len(list) < size {
					break
				}
			}
			if !slices.Equal(read, ids) {
				fail("Page", read, ids)
			}
		}
	})
}
