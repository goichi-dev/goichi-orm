package itest

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type groupVisit struct {
	ID    int64  `orm:"pk"`
	Hosp  string `orm:"size=5"`
	HN    string `orm:"hn,size=10"`
	Name  string `orm:"size=50"`
	Day   int
	Price int64
}

func (groupVisit) TableName() string { return "orm_groups" }

type hospTotal struct {
	Hosp     string
	Visits   int64
	Patients int64
	Income   int64
}

func TestGroupAndDistinct(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_groups")
		if err := orm.AutoMigrate(ctx, db, groupVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.InsertAll(ctx, db, []groupVisit{
			{Hosp: "10001", HN: "1", Name: "ขาว", Day: 1, Price: 10},
			{Hosp: "10001", HN: "1", Name: "ขาว", Day: 3, Price: 20},
			{Hosp: "10001", HN: "2", Name: "ไก่", Day: 2, Price: 30},
			{Hosp: "10002", HN: "3", Name: "ชุมพร", Day: 2, Price: 100},
			{Hosp: "10002", HN: "3", Name: "ชุมพร", Day: 1, Price: 200},
			{Hosp: "10003", HN: "4", Name: "ฮอด", Day: 1, Price: 5},
		}); err != nil {
			t.Fatal(err)
		}

		var where, having orm.Filter
		where.Add("day <= ?", 3)
		having.Add("COUNT(*) >= ?", 2)
		for sort, want := range map[string][]hospTotal{
			"-visits": {{"10001", 3, 2, 60}, {"10002", 2, 1, 300}},
			"-income": {{"10002", 2, 1, 300}, {"10001", 3, 2, 60}},
		} {
			got, err := orm.Select[hospTotal](ctx, db, `SELECT hosp, COUNT(*) AS visits, COUNT(DISTINCT hn) AS patients, SUM(price) AS income
				FROM orm_groups WHERE ? GROUP BY hosp HAVING ? ORDER BY ? LIMIT ?`,
				where, having, orm.Sort(sort, "visits", "income"), 20)
			if err != nil || !slices.Equal(got, want) {
				t.Errorf("%s: got %+v %v", sort, got, err)
			}
		}
		var none orm.Filter
		if got, err := orm.Select[hospTotal](ctx, db, `SELECT hosp, COUNT(*) AS visits, COUNT(DISTINCT hn) AS patients, SUM(price) AS income
			FROM orm_groups WHERE ? GROUP BY hosp HAVING ? ORDER BY hosp`, none, none); err != nil || len(got) != 3 {
			t.Errorf("empty filters: got %+v %v", got, err)
		}

		names, err := orm.Select[string](ctx, db, "SELECT DISTINCT hn FROM orm_groups WHERE ? ORDER BY ?", where, orm.Sort("-hn", "hn"))
		if err != nil || !slices.Equal(names, []string{"4", "3", "2", "1"}) {
			t.Errorf("DISTINCT: got %q %v", names, err)
		}
		names, err = orm.Select[string](ctx, db, "SELECT name FROM (SELECT DISTINCT name FROM orm_groups WHERE ?) x ORDER BY ?", where, orm.Sort("name", "name").Thai("name"))
		if err != nil || !slices.Equal(names, []string{"ไก่", "ขาว", "ชุมพร", "ฮอด"}) {
			t.Errorf("DISTINCT in Thai order: got %q %v", names, err)
		}

		latest := []groupVisit{{2, "10001", "1", "ขาว", 3, 20}, {3, "10001", "2", "ไก่", 2, 30}, {4, "10002", "3", "ชุมพร", 2, 100}, {6, "10003", "4", "ฮอด", 1, 5}}
		got, err := orm.Select[groupVisit](ctx, db, `SELECT id, hosp, hn, name, day, price FROM (
			SELECT v.*, ROW_NUMBER() OVER (PARTITION BY hn ORDER BY day DESC, id DESC) AS nth FROM orm_groups v WHERE ?
		) x WHERE nth = 1 ORDER BY hn`, where)
		if err != nil || !slices.Equal(got, latest) {
			t.Errorf("ROW_NUMBER: got %+v %v", got, err)
		}
		if isPostgres(d) {
			got, err = orm.Select[groupVisit](ctx, db, "SELECT DISTINCT ON (hn) * FROM orm_groups WHERE ? ORDER BY hn, ?", where, orm.Sort("-day,-id", "day", "id"))
			if err != nil || !slices.Equal(got, latest) {
				t.Errorf("DISTINCT ON: got %+v %v", got, err)
			}
		}

		hosps, err := orm.Select[string](ctx, db, `WITH big AS (SELECT hosp FROM orm_groups WHERE price >= ?)
			SELECT hosp FROM big UNION SELECT hosp FROM orm_groups WHERE id IN (?) ORDER BY hosp`, 100, []int64{1, 2})
		if err != nil || !slices.Equal(hosps, []string{"10001", "10002"}) {
			t.Errorf("WITH and UNION: got %q %v", hosps, err)
		}

		if _, err := orm.Get[int64](ctx, db, "SELECT SUM(price) FROM orm_groups WHERE day > ?", 9); err == nil {
			t.Error("a SUM of no rows is not an error")
		}
		if n, err := orm.Get[int64](ctx, db, "SELECT COALESCE(SUM(price), 0) FROM orm_groups WHERE day > ?", 9); err != nil || n != 0 {
			t.Errorf("COALESCE: got %d %v", n, err)
		}
	})
}
