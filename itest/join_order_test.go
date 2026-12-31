package itest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	orm "github.com/goichi-dev/goichi-orm"
)

type orderUnit struct {
	Code string `orm:"pk,size=10"`
	Hosp int32  `orm:"pk"`
	Name string `orm:"size=10"`
}

func (orderUnit) TableName() string { return "orm_order_unit" }

type orderPlace struct {
	ID   int64
	Name string `orm:"size=10"`
}

func (orderPlace) TableName() string { return "orm_order_place" }

type orderItem struct {
	ID    int64
	Unit  string  `orm:"size=10"`
	Sub   *string `orm:"size=10"`
	Hosp  int32
	Place *int64
	Grade int32
}

func (orderItem) TableName() string { return "orm_order_item" }

// Where the key of a joined table is not in the order, the database must find no two rows that
// are alike in the keys that are, and pages must give every row once and in one order.
func TestJoinOrderRandom(t *testing.T) {
	forEachKeyed(t, func(t *testing.T, db *orm.DB) {
		if db.Dialect() != orm.D1 && db.Dialect() != orm.SQLite {
			dropAll(t, db, "orm_order_unit", "orm_order_place", "orm_order_item")
		}
		makeTables(t, db, orderUnit{}, orderPlace{}, orderItem{})
		ctx := context.Background()
		seed := uint64(time.Now().UnixNano())
		r := rand.New(rand.NewPCG(seed, 3))
		codes := []string{"a", "A", "b", "B", "1", "01", "ก", "ก่"}
		var units []orderUnit
		for _, code := range codes {
			for h := range 3 {
				if r.IntN(4) > 0 {
					units = append(units, orderUnit{Code: code, Hosp: int32(h + 1), Name: codes[r.IntN(3)]})
				}
			}
		}
		var places []orderPlace
		for i := range 6 {
			places = append(places, orderPlace{ID: int64(i + 1), Name: codes[r.IntN(3)]})
		}
		var items []orderItem
		for i := range 40 {
			item := orderItem{ID: int64(i + 1), Unit: codes[r.IntN(len(codes))], Hosp: int32(1 + r.IntN(3)), Grade: int32(r.IntN(3))}
			if r.IntN(3) > 0 {
				item.Sub = new(codes[r.IntN(len(codes))])
			}
			if r.IntN(3) > 0 {
				item.Place = new(int64(1 + r.IntN(8)))
			}
			items = append(items, item)
		}
		for _, err := range []error{db.InsertAll(ctx, units), db.InsertAll(ctx, places), db.InsertAll(ctx, items)} {
			if err != nil {
				t.Fatal(err)
			}
		}
		var sent string
		seen := orm.New(db.Querier(), db.Dialect(), orm.OnQuery(func(q orm.Query) { sent = q.SQL }))
		ons := []struct{ table, on string }{
			{"u", "@.code = i.unit AND @.hosp = i.hosp"},
			{"u", "i.sub = @.code AND i.hosp = @.hosp AND @.name <> 'b'"},
			{"u", "@.code = i.unit"},
			{"u", "@.code = i.unit AND @.hosp = 2"},
			{"u", "@.code = 'a' AND @.hosp = i.hosp"},
			{"u", "@.code = i.unit AND @.hosp = i.hosp OR @.name = i.unit"},
			{"u", "@.code = i.unit AND (@.hosp = i.hosp OR @.name = i.sub)"},
			{"u", "@.code = i.unit AND NOT @.hosp = i.hosp"},
			{"p", "@.id = i.place"},
			{"p", "@.id = i.place AND i.grade > 0"},
			{"p", "@.id > i.place"},
			{"p", "@.name = i.unit"},
		}
		left := 0
		for n := range 120 {
			q := seen.From[orderItem]().As("i")
			list := []string{"i.id"}
			said := ""
			var gone []string
			for j := range 1 + r.IntN(3) {
				on, kind := ons[r.IntN(len(ons))], r.IntN(3)
				name := fmt.Sprintf("%s%d", on.table, j)
				text := orm.Unsafe(strings.ReplaceAll(on.on, "@", name))
				if on.table == "u" {
					q = joinAs[orderUnit](q, kind, name, string(text))
					list = append(list, name+".code", name+".hosp")
				} else {
					q = joinAs[orderPlace](q, kind, name, string(text))
					list = append(list, name+".id")
				}
				gone = append(gone, name)
				said += fmt.Sprintf(" %s %s", joinKinds[kind], text)
			}
			parts := make([]string, len(list))
			for i, name := range list {
				parts[i] = fmt.Sprintf("COALESCE(CAST(%s AS CHAR(10)), '-') AS c%d", name, i)
			}
			columns := orm.Unsafe(strings.Join(parts, ", "))
			q = q.OrderBy("i.grade DESC")
			all, err := q.Select[map[string]any](ctx, columns)
			if err != nil {
				t.Fatal(err)
			}
			var want []string
			for _, row := range all {
				var b strings.Builder
				for i := range list {
					fmt.Fprintf(&b, "%s|", row[fmt.Sprintf("c%d", i)])
				}
				want = append(want, b.String())
			}
			size := 3 + len(want)/(1+r.IntN(6))
			var got []string
			for page := 1; ; page++ {
				rows, _, err := q.SelectPage[map[string]any](ctx, page, size, columns)
				if err != nil {
					t.Fatalf("round %d, seed %d:%s: %v", n, seed, said, err)
				}
				for _, row := range rows {
					var b strings.Builder
					for i := range list {
						fmt.Fprintf(&b, "%s|", row[fmt.Sprintf("c%d", i)])
					}
					got = append(got, b.String())
				}
				if len(rows) < size {
					break
				}
			}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Fatalf("round %d, seed %d:%s: pages gave %v, want %v", n, seed, said, got, want)
			}
			if _, err := q.Limit(1).Select[map[string]any](ctx, columns); err != nil {
				t.Fatal(err)
			}
			_, order, _ := strings.Cut(sent, " ORDER BY ")
			order = strings.NewReplacer("`", "", `"`, "").Replace(order)
			var keep []int
			for i, name := range list {
				if strings.Contains(order, name) {
					keep = append(keep, i)
				}
			}
			if len(keep) == len(list) {
				continue
			}
			left++
			keys := map[string]bool{}
			for _, row := range want {
				cells := strings.Split(row, "|")
				key := ""
				for _, i := range keep {
					key += cells[i] + "|"
				}
				if keys[key] {
					t.Fatalf("round %d, seed %d:%s: ORDER BY %s leaves %s twice, without the keys of %v", n, seed, said, order, key, gone)
				}
				keys[key] = true
			}
		}
		if left == 0 {
			t.Error("no order was without a key of a joined table")
		}
	})
}
