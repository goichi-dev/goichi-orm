package itest

import (
	"context"
	"database/sql"
	"slices"
	"strings"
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

type hospNames struct {
	Hosp  string
	Names string
}

type hospList struct {
	Hosp  string
	Names orm.JSON[[]string]
}

func TestGroupConcat(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_groups")
		if err := orm.AutoMigrate(ctx, db, groupVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.InsertAll(ctx, db, []groupVisit{
			{Hosp: "10001", HN: "2", Name: "ไก่, ต้ม"}, {Hosp: "10001", HN: "1", Name: "ขาว"}, {Hosp: "10001", HN: "1", Name: "ขาว"}, {Hosp: "10002", HN: "3", Name: "ฮอด"},
		}); err != nil {
			t.Fatal(err)
		}
		var where orm.Filter
		where.Add("hosp <> ?", "10003")
		var got []hospNames
		var err error
		if isPostgres(d) {
			got, err = orm.Select[hospNames](ctx, db, "SELECT hosp, STRING_AGG(DISTINCT hn, ', ' ORDER BY hn DESC) AS names FROM orm_groups WHERE ? GROUP BY hosp ORDER BY hosp", where)
		} else {
			got, err = orm.Select[hospNames](ctx, db, "SELECT hosp, GROUP_CONCAT(DISTINCT hn ORDER BY hn DESC SEPARATOR ', ') AS names FROM orm_groups WHERE ? GROUP BY hosp ORDER BY hosp", where)
		}
		if want := []hospNames{{"10001", "2, 1"}, {"10002", "3"}}; err != nil || !slices.Equal(got, want) {
			t.Errorf("got %+v %v", got, err)
		}

		var lists []hospList
		if isPostgres(d) {
			lists, err = orm.Select[hospList](ctx, db, "SELECT hosp, JSON_AGG(name) AS names FROM orm_groups WHERE ? GROUP BY hosp ORDER BY hosp", where)
		} else {
			lists, err = orm.Select[hospList](ctx, db, "SELECT hosp, JSON_ARRAYAGG(name) AS names FROM orm_groups WHERE ? GROUP BY hosp ORDER BY hosp", where)
		}
		if err != nil || len(lists) != 2 {
			t.Fatalf("got %+v %v", lists, err)
		}
		slices.Sort(lists[0].Names.V)
		if want := []string{"ขาว", "ขาว", "ไก่, ต้ม"}; !slices.Equal(lists[0].Names.V, want) {
			t.Errorf("got %q", lists[0].Names.V)
		}

		if isPostgres(d) {
			return
		}
		mustExec(t, db, "DELETE FROM orm_groups")
		var long []groupVisit
		for range 100 {
			long = append(long, groupVisit{Hosp: "10001", HN: "1", Name: strings.Repeat("x", 49)})
		}
		if err := orm.InsertAll(ctx, db, long); err != nil {
			t.Fatal(err)
		}
		if err := db.Tx(ctx, func(tx *orm.DB) error {
			const q = "SELECT GROUP_CONCAT(name) FROM orm_groups"
			mustExec(t, tx, "SET SESSION group_concat_max_len = 1024")
			cut, err := orm.Get[string](ctx, tx, q)
			if err != nil || len(cut) != 1024 {
				t.Errorf("cut: got %d bytes %v", len(cut), err)
			}
			list, err := orm.Get[orm.JSON[[]string]](ctx, tx, "SELECT JSON_ARRAYAGG(name) FROM orm_groups")
			if err != nil || (len(list.V) == 100) != (d == orm.MySQL) {
				t.Errorf("JSON_ARRAYAGG, which only MariaDB cuts: got %d values %v", len(list.V), err)
			}
			mustExec(t, tx, "SET SESSION group_concat_max_len = 1000000")
			whole, err := orm.Get[string](ctx, tx, q)
			if err != nil || len(whole) != 100*50-1 {
				t.Errorf("whole: got %d bytes %v", len(whole), err)
			}
			mustExec(t, tx, "SET SESSION group_concat_max_len = DEFAULT")
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	})
}

// TestFunctions runs the usual functions on every database, with the spelling
// each needs; the README lists the ones that differ.
func TestFunctions(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_groups")
		if err := orm.AutoMigrate(ctx, db, groupVisit{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.Insert(ctx, db, &groupVisit{Hosp: "10001", HN: "690012345", Name: "สมชาย", Day: 3}); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			pg, my string
			args   []any
			want   string
			wantMy string
		}{
			{pg: "LEFT(hn, ?)", args: []any{2}, want: "69"},
			{pg: "RIGHT(hn, ?)", args: []any{4}, want: "2345"},
			{pg: "LEFT(name, 3)", want: "สมช"},
			{pg: "LEFT(hn, -2)", want: "6900123", wantMy: "-"},
			{pg: "SUBSTRING(hn, 3, 4)", want: "0012"},
			{pg: "SUBSTRING(hn, ?::int, ?::int)", my: "SUBSTRING(hn, ?, ?)", args: []any{3, 4}, want: "0012"},
			{pg: "SUBSTRING(hn, 0, 3)", want: "69", wantMy: "-"},
			{pg: "hn || ?", my: "CONCAT(hn, ?)", args: []any{"/1"}, want: "690012345/1"},
			{pg: "CONCAT(hosp, '-', hn)", want: "10001-690012345"},
			{pg: "CONCAT_WS('-', hosp, NULL, hn)", want: "10001-690012345"},
			{pg: "REPLACE(name, ?, ?)", args: []any{"ชาย", "หญิง"}, want: "สมหญิง"},
			{pg: "TRIM('  a ')", want: "a"},
			{pg: "UPPER(LOWER('Ab'))", want: "AB"},
			{pg: "LPAD('7', 5, '0')", want: "00007"},
			{pg: "CHAR_LENGTH(name)", want: "5"},
			{pg: "LENGTH(name)", want: "5", wantMy: "15"},
			{pg: "COALESCE(NULLIF(name, ?), 'none')", args: []any{"สมชาย"}, want: "none"},
			{pg: "COALESCE(NULLIF(name, ?), ?)", my: "IFNULL(NULLIF(name, ?), ?)", args: []any{"สมชาย", "ไม่ระบุ"}, want: "ไม่ระบุ"},
			{pg: "CASE WHEN day >= ? THEN 'late' ELSE 'early' END", args: []any{3}, want: "late"},
			{pg: "GREATEST(1, 3) + LEAST(5, 4) + ABS(-2)", want: "9"},
			{pg: "ROUND(2.345, 2)", want: "2.35"},
			{pg: "7 / 2", want: "3", wantMy: "3.5000"},
			{pg: "CAST('12' AS DECIMAL(10,0))", want: "12"},
			{pg: "EXTRACT(YEAR FROM DATE '2026-12-22')", want: "2026"},
			{pg: "TO_CHAR(DATE '2026-12-22', 'YYYY-MM')", my: "DATE_FORMAT(DATE '2026-12-22', '%Y-%m')", want: "2026-12"},
			{pg: "TO_CHAR(DATE '2026-12-22' + ?::int, 'YYYY-MM-DD')", my: "DATE_FORMAT(DATE '2026-12-22' + INTERVAL ? DAY, '%Y-%m-%d')", args: []any{10}, want: "2027-01-01"},
			{pg: "DATE '2026-12-22' - DATE '2026-12-01'", my: "DATEDIFF(DATE '2026-12-22', DATE '2026-12-01')", want: "21"},
			{pg: "EXTRACT(YEAR FROM AGE(DATE '2026-12-22', DATE '1990-12-23'))", my: "TIMESTAMPDIFF(YEAR, DATE '1990-12-23', DATE '2026-12-22')", want: "35"},
			{pg: "RANK() OVER (ORDER BY day)", want: "1"},
			{pg: "COALESCE(LAG(hn) OVER (ORDER BY id), 'first')", want: "first"},
		} {
			expr, want := c.pg, c.want
			if !isPostgres(d) {
				if c.my != "" {
					expr = c.my
				}
				if c.wantMy != "" {
					want = strings.TrimPrefix(c.wantMy, "-")
				}
			}
			if got, err := orm.Get[string](ctx, db, orm.Unsafe("SELECT "+expr+" FROM orm_groups"), c.args...); err != nil || got != want {
				t.Errorf("%s: got %q %v, want %q", expr, got, err, want)
			}
		}
		if isPostgres(d) {
			if got, err := orm.Get[string](ctx, db, "SELECT SUBSTRING(hn, ?, ?) FROM orm_groups", 3, 4); err == nil {
				t.Errorf("SUBSTRING with numbers read as text: got %q", got)
			}
		}
		var where orm.Filter
		where.Add("LEFT(hn, 2) = ?", "69")
		where.Add("SUBSTRING(hosp, 1, 3) IN (?)", []string{"100", "200"})
		if n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_groups WHERE ? GROUP BY LEFT(hn, 2)", where); err != nil || n != 1 {
			t.Errorf("in a Filter: got %d %v", n, err)
		}
	})
}
