package itest

import (
	"cmp"
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type firstStay struct {
	Hosp   int32 `orm:"pk"`
	No     int64 `orm:"pk"`
	Person int64
	Ward   *string `orm:"size=20"`
	Day    *orm.Date
	Days   int32
	Name   string `orm:"size=20"`
}

func (firstStay) TableName() string { return "orm_first_stay" }

type firstPerson struct {
	ID   int64
	Zone string `orm:"size=20"`
}

func (firstPerson) TableName() string { return "orm_first_person" }

type firstJoined struct {
	Person int64
	Zone   string
	No     *int64
	Days   *int32
	More   *bool
}

func (r firstJoined) String() string {
	return fmt.Sprint(r.Person, r.Zone, orDash(r.No), orDash(r.Days), orDash(r.More))
}

func forEachFirst(t *testing.T, fn func(t *testing.T, db *orm.DB)) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		if db.Dialect() != orm.D1 && db.Dialect() != orm.SQLite {
			dropAll(t, db, "orm_first_stay", "orm_first_person")
		}
		makeTables(t, db, firstStay{}, firstPerson{})
		fn(t, db)
	})
}

// nullsAfter compares two values that may be missing, with a missing one after the others.
func nullsAfter[V any](a, b *V, desc bool, compare func(V, V) int) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	case desc:
		return compare(*b, *a)
	}
	return compare(*a, *b)
}

func TestFirstPerRandom(t *testing.T) {
	forEachFirst(t, func(t *testing.T, db *orm.DB) {
		t.Parallel()
		ctx := context.Background()
		seed := uint64(time.Now().UnixNano())
		rounds := 150
		if n, err := strconv.Atoi(os.Getenv("GOICHI_ORM_ROUNDS")); err == nil {
			rounds = n
		}
		r := rand.New(rand.NewPCG(seed, 5))
		var stays []firstStay
		var people []firstPerson
		for i := range 12 {
			people = append(people, firstPerson{ID: int64(i + 1), Zone: "z" + strconv.Itoa(r.IntN(3))})
		}
		for i := range 90 {
			s := firstStay{Hosp: int32(1 + i%3), No: int64(1 + i/3), Person: int64(1 + r.IntN(9)), Days: int32(r.IntN(4)), Name: string(rune('a' + r.IntN(3)))}
			if r.IntN(4) > 0 {
				s.Day = new(orm.DateOf(time.Date(2026, 1, 1+r.IntN(6), 0, 0, 0, 0, time.UTC)))
			}
			if r.IntN(5) > 0 {
				s.Ward = new("w" + strconv.Itoa(r.IntN(3)))
			}
			stays = append(stays, s)
		}
		if err := cmp.Or(db.InsertAll(ctx, stays), db.InsertAll(ctx, people)); err != nil {
			t.Fatal(err)
		}
		dates := func(a, b orm.Date) int { return cmp.Compare(a.String(), b.String()) }
		groups := []string{"person", "ward", "person, ward", "ward, hosp"}
		for n := range rounds {
			group, sort, desc := r.IntN(len(groups)), r.IntN(4), r.IntN(2) == 0
			minDays, size := int32(r.IntN(3)), 1+r.IntN(5)
			fail := func(what string, got, want any) {
				t.Helper()
				t.Fatalf("round %d, seed %d: %s by %d, descending %v, days from %d: %s: got %v, want %v", n, seed, groups[group], sort, desc, minDays, what, got, want)
			}
			key := func(s *firstStay) string {
				return []string{fmt.Sprint(s.Person), orDash(s.Ward), fmt.Sprint(s.Person, orDash(s.Ward)), fmt.Sprint(orDash(s.Ward), s.Hosp)}[group]
			}
			better := func(a, b *firstStay) int {
				c := 0
				switch sort {
				case 0, 3:
					c = nullsAfter(a.Day, b.Day, desc, dates)
				case 1:
					c = nullsAfter(&a.Days, &b.Days, desc, cmp.Compare[int32])
				case 2:
					// name = 'b', and then the day
					c = nullsAfter(new(btoi(a.Name == "b")), new(btoi(b.Name == "b")), true, cmp.Compare[int])
					c = cmp.Or(c, nullsAfter(a.Day, b.Day, desc, dates))
				}
				if sort == 3 {
					c = cmp.Or(c, nullsAfter(&a.Name, &b.Name, desc, cmp.Compare[string]))
				}
				last := cmp.Or(cmp.Compare(a.Hosp, b.Hosp), cmp.Compare(a.No, b.No))
				if desc {
					last = -last
				}
				return cmp.Or(c, last)
			}
			picked := map[string]*firstStay{}
			for i := range stays {
				s := &stays[i]
				if s.Days < minDays {
					continue
				}
				if old := picked[key(s)]; old == nil || better(s, old) < 0 {
					picked[key(s)] = s
				}
			}
			show := func(s firstStay) string {
				return fmt.Sprint(s.Hosp, s.No, s.Person, orDash(s.Ward), orDash(s.Day), s.Days, s.Name)
			}
			var want []string
			total := int64(0)
			for _, s := range picked {
				want = append(want, show(*s))
				total += int64(s.Days)
			}
			slices.Sort(want)
			dir := map[bool]string{true: " DESC", false: ""}[desc]
			q := db.From[firstStay]().Gte("days", minDays).FirstPer(orm.Unsafe(groups[group]))
			switch sort {
			case 0:
				q = q.OrderBy(orm.Unsafe("day" + dir))
			case 1:
				q = q.OrderBy(orm.Unsafe("days" + dir))
			case 2:
				q = q.OrderExpr("name = ? DESC", "b").OrderBy(orm.Unsafe("day" + dir))
			case 3:
				q = q.OrderBy(orm.Unsafe("day" + dir + ", name" + dir))
			}
			list := func(rows []firstStay, err error) []string {
				if err != nil {
					fail("read", err, nil)
				}
				var got []string
				for _, s := range rows {
					got = append(got, show(s))
				}
				slices.Sort(got)
				return got
			}
			if got := list(q.All(ctx)); !slices.Equal(got, want) {
				fail("All", got, want)
			}
			if got := list(q.Select[firstStay](ctx, "*")); !slices.Equal(got, want) {
				fail("Select", got, want)
			}
			if got := list(q.WithDB(db).Limit(1000).All(ctx)); !slices.Equal(got, want) {
				fail("Limit", got, want)
			}
			if c, err := q.Count(ctx); err != nil || c != int64(len(want)) {
				fail("Count", fmt.Sprint(c, err), len(want))
			}
			if s, err := q.Get[int64](ctx, "COALESCE(SUM(days), 0)"); err != nil || s != total {
				fail("Get", fmt.Sprint(s, err), total)
			}
			var pages []firstStay
			for page := 1; ; page++ {
				rows, all, err := q.Page(ctx, page, size)
				if err != nil || all != int64(len(want)) {
					fail("Page", fmt.Sprint(all, err), len(want))
				}
				pages = append(pages, rows...)
				if len(rows) < size {
					break
				}
			}
			if got := list(pages, nil); !slices.Equal(got, want) {
				fail("Page", got, want)
			}

			// The same through a join: the stay of each person, or none.
			left := r.IntN(2) == 0
			best := map[int64]*firstStay{}
			for i := range stays {
				s := &stays[i]
				if s.Days < minDays {
					continue
				}
				if old := best[s.Person]; old == nil || cmp.Or(nullsAfter(s.Day, old.Day, desc, dates), sign(desc)*cmp.Or(cmp.Compare(s.Hosp, old.Hosp), cmp.Compare(s.No, old.No))) < 0 {
					best[s.Person] = s
				}
			}
			want = nil
			for _, p := range people {
				row := firstJoined{Person: p.ID, Zone: p.Zone}
				if s := best[p.ID]; s != nil {
					row.No, row.Days, row.More = &s.No, &s.Days, new(s.Days > 1)
				} else if !left {
					continue
				}
				want = append(want, row.String())
			}
			slices.Sort(want)
			j := db.From[firstPerson]().As("p")
			if left {
				j = j.LeftJoin[firstStay]("s", "s.person = p.id AND s.days >= ?", minDays)
			} else {
				j = j.Join[firstStay]("s", "s.person = p.id AND s.days >= ?", minDays)
			}
			j = j.FirstPer("p.id").OrderBy(orm.Unsafe("s.day" + dir))
			read := func(rows []firstJoined, err error) []string {
				if err != nil {
					fail("read the join", err, nil)
				}
				var got []string
				for _, s := range rows {
					got = append(got, s.String())
				}
				slices.Sort(got)
				return got
			}
			const columns = "p.id AS person, p.zone, s.no, s.days, s.days > ? AS more"
			if got := read(j.Select[firstJoined](ctx, columns, 1)); !slices.Equal(got, want) {
				fail("Select of a join", got, want)
			}
			var parts []firstJoined
			for at := 0; ; at += size {
				rows, err := j.Limit(size).Offset(at).Select[firstJoined](ctx, columns, 1)
				if err != nil {
					fail("Limit of a join", err, nil)
				}
				parts = append(parts, rows...)
				if len(rows) < size {
					break
				}
			}
			if got := read(parts, nil); !slices.Equal(got, want) {
				fail("Limit of a join", got, want)
			}
			rows, all, err := j.Page(ctx, 1, 100)
			if err != nil || all != int64(len(want)) || len(rows) != len(want) {
				fail("Page of a join", fmt.Sprint(len(rows), all, err), len(want))
			}
		}
	})
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func sign(desc bool) int {
	if desc {
		return -1
	}
	return 1
}

func TestFirstPerOrder(t *testing.T) {
	forEachFirst(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		day := func(n int) *orm.Date { return new(orm.DateOf(time.Date(2026, 1, n, 0, 0, 0, 0, time.UTC))) }
		if err := db.InsertAll(ctx, []firstStay{
			{Hosp: 1, No: 1, Person: 1, Day: day(3), Name: "a"},
			{Hosp: 1, No: 2, Person: 1, Name: "b"},
			{Hosp: 1, No: 3, Person: 2, Day: day(5), Name: "c"},
			{Hosp: 1, No: 4, Person: 2, Day: day(4), Name: "d"},
			{Hosp: 1, No: 5, Person: 3, Day: day(1), Name: "e"},
		}); err != nil {
			t.Fatal(err)
		}
		q := db.From[firstStay]().FirstPer("person")
		names := func(q orm.Table[firstStay]) string {
			got, err := q.Select[string](ctx, "name")
			return fmt.Sprint(got, err)
		}
		if got := names(q.OrderBy("day DESC")); got != "[c a e] <nil>" {
			t.Error("the latest, the newest first:", got)
		}
		if got := names(q.OrderBy("day")); got != "[e a d] <nil>" {
			t.Error("the first:", got)
		}
		if got := names(q.OrderBy("day DESC").Limit(1).Offset(1)); got != "[a] <nil>" {
			t.Error("Limit and Offset:", got)
		}
		one, err := q.OrderBy("day DESC").Eq("person", 2).One(ctx)
		if err != nil || one.Name != "c" {
			t.Error("One:", one, err)
		}
		if first, err := q.OrderBy("day DESC").First(ctx); err != nil || first.Name != "c" {
			t.Error("First:", first, err)
		}
		var each []string
		for s, err := range q.OrderBy("day").Each(ctx) {
			if err != nil {
				t.Fatal(err)
			}
			each = append(each, s.Name)
		}
		if fmt.Sprint(each) != "[e a d]" {
			t.Error("Each:", each)
		}
		if yes, err := q.OrderBy("day").Eq("person", 9).Exists(ctx); err != nil || yes {
			t.Error("Exists:", yes, err)
		}
	})
}

func TestGroupByName(t *testing.T) {
	forEachFirst(t, func(t *testing.T, db *orm.DB) {
		ctx := context.Background()
		var stays []firstStay
		want := map[string]int64{}
		for i := range 40 {
			s := firstStay{Hosp: 1, No: int64(i + 1), Person: int64(i % 7), Days: int32(i % 4), Name: string(rune('a'+i%3)) + strconv.Itoa(i%5)}
			stays = append(stays, s)
			want[fmt.Sprint(s.Name[:1], s.Days)]++
		}
		if err := db.InsertAll(ctx, stays); err != nil {
			t.Fatal(err)
		}
		type row struct {
			Letter string
			Days   int32
			N      int64
		}
		q := db.From[firstStay]().GroupBy("letter, days").OrderBy("letter, days")
		rows, err := q.Select[row](ctx, "SUBSTR(name, 1, ?) AS letter, COUNT(*) AS n", 1)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]int64{}
		for _, r := range rows {
			got[fmt.Sprint(r.Letter, r.Days)] = r.N
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("got %v, want %v", got, want)
		}
		if !slices.IsSortedFunc(rows, func(a, b row) int { return cmp.Or(cmp.Compare(a.Letter, b.Letter), cmp.Compare(a.Days, b.Days)) }) {
			t.Error("not in order:", rows)
		}
		var paged []row
		for at := 0; at < len(rows); at += 5 {
			part, err := q.Having("COUNT(*) > ?", 0).Limit(5).Offset(at).Select[row](ctx, "SUBSTR(name, 1, ?) AS letter, COUNT(*) AS n", 1)
			if err != nil {
				t.Fatal(err)
			}
			paged = append(paged, part...)
		}
		if !slices.Equal(paged, rows) {
			t.Errorf("pages %v, want %v", paged, rows)
		}
		seen := map[string]bool{}
		for at := range 3 {
			part, err := db.From[firstStay]().GroupBy("letter").Limit(1).Offset(at).Select[row](ctx, "SUBSTR(name, 1, ?) AS letter, 0 AS days, COUNT(*) AS n", 1)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range part {
				seen[r.Letter] = true
			}
		}
		if len(seen) != 3 {
			t.Errorf("pages without OrderBy: %v", seen)
		}
	})
}
