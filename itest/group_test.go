package itest

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"testing"
	"time"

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

// sameVisit leaves out the id: a cluster counts them in steps of its own.
func sameVisit(a, b groupVisit) bool {
	a.ID, b.ID = 0, 0
	return a == b
}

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
		where.Where("day <= ?", 3)
		having.Where("COUNT(*) >= ?", 2)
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

		latest := []groupVisit{{0, "10001", "1", "ขาว", 3, 20}, {0, "10001", "2", "ไก่", 2, 30}, {0, "10002", "3", "ชุมพร", 2, 100}, {0, "10003", "4", "ฮอด", 1, 5}}
		got, err := orm.Select[groupVisit](ctx, db, `SELECT id, hosp, hn, name, day, price FROM (
			SELECT v.*, ROW_NUMBER() OVER (PARTITION BY hn ORDER BY day DESC, id DESC) AS nth FROM orm_groups v WHERE ?
		) x WHERE nth = 1 ORDER BY hn`, where)
		if err != nil || !slices.EqualFunc(got, latest, sameVisit) {
			t.Errorf("ROW_NUMBER: got %+v %v", got, err)
		}
		if isPostgres(d) {
			got, err = orm.Select[groupVisit](ctx, db, "SELECT DISTINCT ON (hn) * FROM orm_groups WHERE ? ORDER BY hn, ?", where, orm.Sort("-day,-id", "day", "id"))
			if err != nil || !slices.EqualFunc(got, latest, sameVisit) {
				t.Errorf("DISTINCT ON: got %+v %v", got, err)
			}
		}

		hosps, err := orm.Select[string](ctx, db, `WITH big AS (SELECT hosp FROM orm_groups WHERE price >= ?)
			SELECT hosp FROM big UNION SELECT hosp FROM orm_groups WHERE hn IN (?) ORDER BY hosp`, 100, []string{"1", "2"})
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
		where.Where("hosp <> ?", "10003")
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
			{pg: "LTRIM(RTRIM(' a '))", want: "a"},
			{pg: "RPAD('7', 3, '0')", want: "700"},
			{pg: "REVERSE(hosp)", want: "10001"},
			{pg: "REPEAT('ab', 2)", want: "abab"},
			{pg: "POSITION(? IN name)", args: []any{"ชาย"}, want: "3"},
			{pg: "STRPOS(name, ?)", my: "INSTR(name, ?)", args: []any{"ชาย"}, want: "3"},
			{pg: "SPLIT_PART('a/b/c', '/', 2)", my: "SUBSTRING_INDEX(SUBSTRING_INDEX('a/b/c', '/', 2), '/', -1)", want: "b"},
			{pg: "REGEXP_REPLACE(hn, '[0-4]', '', 'g')", my: "REGEXP_REPLACE(hn, '[0-4]', '')", want: "695"},
			{pg: "CASE WHEN hn ~ ? THEN 'yes' ELSE 'no' END", my: "IF(hn REGEXP ?, 'yes', 'no')", args: []any{"^[0-9]{9}$"}, want: "yes"},
			{pg: "TO_CHAR(1234567.5, 'FM9,999,990.00')", my: "FORMAT(1234567.5, 2)", want: "1,234,567.50"},
			{pg: "ENCODE(SHA256('a'), 'hex')", my: "SHA2('a', 256)", want: "ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb"},
			{pg: "CEIL(1.2) + FLOOR(1.8)", want: "3"},
			{pg: "MOD(7, 3)", want: "1"},
			{pg: "TRUNC(2.349, 2)", my: "TRUNCATE(2.349, 2)", want: "2.34"},
			{pg: "SIGN(-5)", want: "-1"},
			{pg: "COUNT(*) FILTER (WHERE day >= ?)", my: "COUNT(IF(day >= ?, 1, NULL))", args: []any{3}, want: "1"},
			{pg: "SUM(CASE WHEN day >= ? THEN 1 ELSE 0 END)", args: []any{3}, want: "1"},
			{pg: "SUM(day) OVER (PARTITION BY hosp ORDER BY id)", want: "3"},
			{pg: "DENSE_RANK() OVER (ORDER BY day)", want: "1"},
			{pg: "COALESCE(LEAD(hn) OVER (ORDER BY id), 'last')", want: "last"},
			{pg: "FIRST_VALUE(hn) OVER (ORDER BY id)", want: "690012345"},
			{pg: "'{\"a\": \"x\"}'::jsonb ->> 'a'", my: "JSON_UNQUOTE(JSON_EXTRACT('{\"a\": \"x\"}', '$.a'))", want: "x"},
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
		where.Where("LEFT(hn, 2) = ?", "69")
		where.Where("SUBSTRING(hosp, 1, 3) IN (?)", []string{"100", "200"})
		if n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_groups WHERE ? GROUP BY LEFT(hn, 2)", where); err != nil || n != 1 {
			t.Errorf("in a Filter: got %d %v", n, err)
		}
	})
}

// TestDateFunctions has the spelling of each database for what reports ask of
// a moment in at: 2026-12-22 20:30 UTC, already the 23rd in Bangkok.
func TestDateFunctions(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		from := "(SELECT TIMESTAMPTZ '2026-12-22 20:30:00+00' AS at) x"
		if !isPostgres(d) {
			from = "(SELECT TIMESTAMP '2026-12-22 20:30:00' AS at) x"
		}
		for _, c := range []struct {
			pg, my string
			args   []any
			want   string
		}{
			{"TO_CHAR(at AT TIME ZONE 'Asia/Bangkok', 'YYYY-MM-DD HH24:MI')", "DATE_FORMAT(CONVERT_TZ(at, '+00:00', '+07:00'), '%Y-%m-%d %H:%i')", nil, "2026-12-23 03:30"},
			{"TO_CHAR(at AT TIME ZONE ?, 'YYYY-MM-DD')", "DATE_FORMAT(CONVERT_TZ(at, '+00:00', ?), '%Y-%m-%d')", nil, "2026-12-23"},
			{"TO_CHAR((at AT TIME ZONE 'Asia/Bangkok')::date, 'YYYY-MM-DD')", "DATE_FORMAT(DATE(CONVERT_TZ(at, '+00:00', '+07:00')), '%Y-%m-%d')", nil, "2026-12-23"},
			{"TO_CHAR(DATE_TRUNC('month', at AT TIME ZONE 'UTC'), 'YYYY-MM-DD')", "DATE_FORMAT(at, '%Y-%m-01')", nil, "2026-12-01"},
			{"TO_CHAR(DATE_TRUNC('month', DATE '2027-02-10') + INTERVAL '1 month - 1 day', 'YYYY-MM-DD')", "DATE_FORMAT(LAST_DAY(DATE '2027-02-10'), '%Y-%m-%d')", nil, "2027-02-28"},
			{"TO_CHAR(DATE '2027-01-31' + INTERVAL '1 month', 'YYYY-MM-DD')", "DATE_FORMAT(DATE '2027-01-31' + INTERVAL 1 MONTH, '%Y-%m-%d')", nil, "2027-02-28"},
			{"TO_CHAR(at AT TIME ZONE 'UTC' + MAKE_INTERVAL(mins => ?::int), 'HH24:MI')", "DATE_FORMAT(at + INTERVAL ? MINUTE, '%H:%i')", []any{45}, "21:15"},
			{"(EXTRACT(EPOCH FROM TIMESTAMPTZ '2026-12-22 22:00:00+00' - at) / 60)::int", "TIMESTAMPDIFF(MINUTE, at, TIMESTAMP '2026-12-22 22:00:00')", nil, "90"},
			{"EXTRACT(ISODOW FROM DATE '2026-12-22')", "WEEKDAY(DATE '2026-12-22') + 1", nil, "2"},
			{"EXTRACT(DOW FROM DATE '2026-12-22') + 1", "DAYOFWEEK(DATE '2026-12-22')", nil, "3"},
			{"EXTRACT(DAY FROM DATE '2026-12-22')", "", nil, "22"},
			{"EXTRACT(DAY FROM DATE '2026-12-22')", "DAYOFMONTH(DATE '2026-12-22')", nil, "22"},
			{"EXTRACT(DOY FROM DATE '2026-12-22')", "DAYOFYEAR(DATE '2026-12-22')", nil, "356"},
			{"EXTRACT(WEEK FROM DATE '2026-12-22')", "WEEKOFYEAR(DATE '2026-12-22')", nil, "52"},
			{"EXTRACT(WEEK FROM DATE '2027-01-01')", "WEEKOFYEAR(DATE '2027-01-01')", nil, "53"},
			{"TO_CHAR(DATE '2027-01-01', 'IYYYIW')", "YEARWEEK(DATE '2027-01-01', 3)", nil, "202653"},
			{"EXTRACT(QUARTER FROM DATE '2026-12-22')", "", nil, "4"},
			{"EXTRACT(YEAR FROM DATE '2026-12-22') * 100 + EXTRACT(MONTH FROM DATE '2026-12-22')", "YEAR(DATE '2026-12-22') * 100 + MONTH(DATE '2026-12-22')", nil, "202612"},
			{"EXTRACT(HOUR FROM at AT TIME ZONE 'UTC') * 100 + EXTRACT(MINUTE FROM at)", "HOUR(at) * 100 + MINUTE(at)", nil, "2030"},
			{"TO_CHAR(DATE '2026-12-22' - ?::int, 'YYYY-MM-DD')", "DATE_FORMAT(DATE_SUB(DATE '2026-12-22', INTERVAL ? DAY), '%Y-%m-%d')", []any{22}, "2026-11-30"},
			{"TO_CHAR(DATE '2026-12-22' + ?::int, 'YYYY-MM-DD')", "DATE_FORMAT(DATE_ADD(DATE '2026-12-22', INTERVAL ? DAY), '%Y-%m-%d')", []any{10}, "2027-01-01"},
			{"TO_CHAR(TO_DATE(?, 'DD/MM/YYYY'), 'YYYY-MM-DD')", "DATE_FORMAT(STR_TO_DATE(?, '%d/%m/%Y'), '%Y-%m-%d')", []any{"22/12/2026"}, "2026-12-22"},
			{"TO_CHAR(DATE '2026-12-22', 'FMDay FMMonth')", "CONCAT(DAYNAME(DATE '2026-12-22'), ' ', MONTHNAME(DATE '2026-12-22'))", nil, "Tuesday December"},
			{"EXTRACT(EPOCH FROM at)::bigint", "TIMESTAMPDIFF(SECOND, TIMESTAMP '1970-01-01 00:00:00', at)", nil, "1797971400"},
			{"EXTRACT(YEAR FROM DATE '2026-12-22') + 543", "", nil, "2569"},
			{"EXTRACT(HOUR FROM at AT TIME ZONE 'UTC')", "EXTRACT(HOUR FROM at)", nil, "20"},
		} {
			expr, args := c.pg, c.args
			if !isPostgres(d) && c.my != "" {
				expr = c.my
			}
			if args == nil && strings.Contains(expr, "?") {
				args = []any{"+07:00"}
				if isPostgres(d) {
					args = []any{"Asia/Bangkok"}
				}
			}
			if got, err := orm.Get[string](ctx, db, orm.Unsafe("SELECT "+expr+" FROM "+from), args...); err != nil || got != c.want {
				t.Errorf("%s: got %q %v, want %q", expr, got, err, c.want)
			}
		}
		if err := db.Tx(ctx, func(tx *orm.DB) error {
			now := func(q string) time.Duration {
				at, err := orm.Get[time.Time](ctx, tx, orm.Unsafe(q))
				if err != nil {
					t.Fatal(err)
				}
				return time.Since(at).Abs()
			}
			if !isPostgres(d) {
				mustExec(t, tx, "SET SESSION time_zone = '+07:00'")
				if off := now("SELECT NOW()"); off < 6*time.Hour {
					t.Errorf("NOW() in a session at +07:00 read with loc=UTC is off by %s, not 7h", off)
				}
				mustExec(t, tx, "SET SESSION time_zone = '+00:00'")
				defer mustExec(t, tx, "SET SESSION time_zone = DEFAULT")
			}
			for _, q := range []string{"SELECT CURRENT_TIMESTAMP", "SELECT NOW()"} {
				if off := now(q); off > 2*time.Minute {
					t.Errorf("%s is off by %s", q, off)
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if !isPostgres(d) {
			if got, err := orm.Get[*string](ctx, db, "SELECT CONVERT_TZ('2026-12-22 20:30:00', '+00:00', 'Asia/Nowhere')"); err != nil || got != nil {
				t.Errorf("an unknown zone: got %v %v", got, err)
			}
		}
		if err := db.Tx(ctx, func(tx *orm.DB) error {
			zones, back := []string{"SET LOCAL TIME ZONE 'Etc/GMT-13'", "SET LOCAL TIME ZONE 'Etc/GMT+12'"}, "SET LOCAL TIME ZONE DEFAULT"
			if !isPostgres(d) {
				zones, back = []string{"SET SESSION time_zone = '+13:00'", "SET SESSION time_zone = '-12:00'"}, "SET SESSION time_zone = DEFAULT"
			}
			var days []orm.Date
			for _, z := range zones {
				mustExec(t, tx, z)
				day, err := orm.Get[orm.Date](ctx, tx, "SELECT CURRENT_DATE")
				if err != nil {
					return err
				}
				days = append(days, day)
			}
			mustExec(t, tx, back)
			if days[0].Compare(days[1]) <= 0 {
				t.Errorf("CURRENT_DATE does not follow the zone of the session: %v", days)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}

		dropAll(t, db, "orm_moments")
		if err := orm.AutoMigrate(ctx, db, reportMoment{}); err != nil {
			t.Fatal(err)
		}
		bangkok := time.FixedZone("+07", 7*3600)
		day := orm.NewDate(2026, time.December, 31)
		for _, at := range []time.Time{time.Date(2026, 12, 30, 23, 59, 0, 0, bangkok), time.Date(2026, 12, 31, 0, 30, 0, 0, bangkok), time.Date(2026, 12, 31, 23, 59, 59, 999999000, bangkok), time.Date(2027, 1, 1, 0, 0, 0, 0, bangkok)} {
			if err := orm.Insert(ctx, db, &reportMoment{At: at}); err != nil {
				t.Fatal(err)
			}
		}
		n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_moments WHERE at >= ? AND at < ?",
			day.At(orm.TimeOfDay{}, bangkok), day.AddDays(1).At(orm.TimeOfDay{}, bangkok))
		if err != nil || n != 2 {
			t.Errorf("one day in Bangkok: got %d %v, want 2", n, err)
		}
	})
}

type reportMoment struct {
	ID int64 `orm:"pk"`
	At time.Time
}

func (reportMoment) TableName() string { return "orm_moments" }
