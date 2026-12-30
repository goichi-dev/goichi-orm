package orm

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
)

func TestGroupBy(t *testing.T) {
	by := func(in string) Group { return GroupBy(in, "hosp", "v.ward", "day") }
	g := by("v.ward, hosp")
	for _, c := range []struct {
		d     Dialect
		query string
		args  []any
		want  string
	}{
		{Postgres, "SELECT ?, COUNT(*) AS n FROM v GROUP BY ?", []any{g, g}, `SELECT "v"."ward", "hosp", COUNT(*) AS n FROM v GROUP BY "v"."ward", "hosp"`},
		{MySQL, "SELECT COUNT(*) AS n, ? FROM v GROUP BY ? ORDER BY ?", []any{g, g, g}, "SELECT COUNT(*) AS n, `v`.`ward`, `hosp` FROM v GROUP BY `v`.`ward`, `hosp` ORDER BY `v`.`ward`, `hosp`"},
		{Postgres, "SELECT ?, 1 FROM v GROUP BY ?", []any{by(""), by(" ")}, `SELECT "hosp", 1 FROM v GROUP BY "hosp"`},
		{Postgres, "SELECT ?, 1 FROM v GROUP BY ROLLUP (?)", []any{g, &g}, `SELECT "v"."ward", "hosp", 1 FROM v GROUP BY ROLLUP ("v"."ward", "hosp")`},
		{MySQL, "SELECT ?, 1 FROM v GROUP BY ? WITH ROLLUP", []any{by("day"), by("day")}, "SELECT `day`, 1 FROM v GROUP BY `day` WITH ROLLUP"},
		{Postgres, "SELECT DISTINCT ? FROM v ORDER BY ?", []any{g, g}, `SELECT DISTINCT "v"."ward", "hosp" FROM v ORDER BY "v"."ward", "hosp"`},
		{Postgres, "SELECT x, ? FROM v GROUP BY x, ?", []any{by("day"), by("day")}, `SELECT x, "day" FROM v GROUP BY x, "day"`},
		{Postgres, "SELECT ?, 1 FROM v GROUP BY ? ORDER BY ?", []any{g, g, g.Sort("-n,hosp", "n")}, `SELECT "v"."ward", "hosp", 1 FROM v GROUP BY "v"."ward", "hosp" ORDER BY "n" DESC, "hosp"`},
		{Postgres, "SELECT ?, 1 FROM v GROUP BY ? ORDER BY ?", []any{g, g, g.Sort("", "n")}, `SELECT "v"."ward", "hosp", 1 FROM v GROUP BY "v"."ward", "hosp" ORDER BY "v"."ward"`},
		{Postgres, "SELECT ?, 1 FROM v GROUP BY ? ORDER BY ?", []any{by("day"), by("day"), by("day").Sort("", "n").Thai("hosp")}, `SELECT "day", 1 FROM v GROUP BY "day" ORDER BY "day"`},
		{Postgres, "SELECT @by, 1 FROM v GROUP BY @by", []any{sql.Named("by", g)}, `SELECT "v"."ward", "hosp", 1 FROM v GROUP BY "v"."ward", "hosp"`},
		{Postgres, "SELECT ?, 1 FROM v", []any{"plain"}, `SELECT $1, 1 FROM v`},
		{Postgres, "SELECT DISTINCT a, ? FROM v", []any{"plain"}, `SELECT DISTINCT a, $1 FROM v`},
	} {
		if got, _, err := bind(c.d, c.query, c.args); err != nil || got != c.want {
			t.Errorf("%s\n got %s %v\nwant %s", c.query, got, err, c.want)
		}
	}
}

func TestGroupByMisuse(t *testing.T) {
	g, day := GroupBy("hosp", "hosp", "day"), GroupBy("day", "hosp", "day")
	var f Filter
	f.Where("a = ?", g)
	for _, c := range []struct {
		query string
		args  []any
		want  string
	}{
		{"SELECT ?, COUNT(*) FROM v", []any{g}, "needs the same one"},
		{"SELECT ?, COUNT(*) FROM v GROUP BY hosp", []any{g}, "needs the same one"},
		{"SELECT ?, COUNT(*) FROM v GROUP BY ?", []any{g, day}, "needs the same one"},
		{"SELECT COUNT(*), ? FROM v", []any{g}, "needs the same one"},
		{"SELECT 1 FROM v GROUP BY ?", []any{"hosp"}, "use orm.GroupBy"},
		{"SELECT 1 FROM v GROUP BY ROLLUP (?)", []any{"hosp"}, "use orm.GroupBy"},
		{"SELECT 1 FROM v GROUP BY ?", []any{Sort("hosp", "hosp")}, "a Sort goes after"},
		{"SELECT 1 FROM v WHERE ?", []any{g}, "a GroupBy goes in"},
		{"SELECT 1 FROM v WHERE hosp = ?", []any{g}, "a GroupBy goes in"},
		{"SELECT 1 FROM v WHERE hosp IN (?)", []any{g}, "a GroupBy goes in"},
		{"SELECT 1 FROM v LIMIT 1, ?", []any{g}, "a GroupBy goes in"},
		{"SELECT COUNT(?) FROM v GROUP BY ?", []any{g, g}, "a GroupBy goes in"},
		{"SELECT CONCAT(a, ?) FROM v GROUP BY ?", []any{g, g}, "a GroupBy goes in"},
		{"SELECT ? + 1 FROM v GROUP BY ?", []any{g, g}, "a GroupBy goes in"},
		{"SELECT ? AS x FROM v GROUP BY ?", []any{g, g}, "a GroupBy goes in"},
		{"SELECT 1 FROM v GROUP BY ? + 1", []any{g}, "a GroupBy goes in"},
		{"SELECT 1 FROM v WHERE ?", []any{f}, "inside a Filter"},
		{"SELECT 1 FROM v GROUP BY $1", []any{g}, "not for $1"},
		{"SELECT 1 FROM v GROUP BY ?", []any{Group{}}, "from orm.GroupBy"},
		{"SELECT ?, 1 FROM v GROUP BY ?", []any{Group{}, Group{}}, ""},
		{"SELECT 1 FROM v GROUP BY ?", []any{(*Group)(nil)}, "from orm.GroupBy"},
		{"SELECT 1 FROM v GROUP BY ?", []any{GroupBy("a")}, "needs the columns"},
		{"SELECT 1 FROM v ORDER BY ?", []any{GroupBy("x", "a").Sort("a")}, "cannot group by"},
		{"SELECT 1 FROM v ORDER BY ?", []any{Group{}.Sort("a", "a")}, "from orm.GroupBy"},
		{"SELECT 1 FROM v ORDER BY ?", []any{g.Sort("day", "n")}, "cannot sort by"},
	} {
		if q, _, err := bind(Postgres, c.query, c.args); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %q %v, want %q", c.query, q, err, c.want)
		}
	}
	for _, in := range []string{"x", "hosp,hosp", "hosp,", ",", "-hosp", "HOSP", "hosp asc", `hosp", "x`, "hosp; DROP TABLE v", "1", "hosp\x00", "(SELECT 1)", "*", "hosp--"} {
		q, _, err := bind(Postgres, "SELECT ?, 1 FROM v GROUP BY ?", []any{GroupBy(in, "hosp", "day"), GroupBy(in, "hosp", "day")})
		if !errors.Is(err, ErrGroup) || strings.Contains(err.Error(), "DROP") {
			t.Errorf("%q: %q %v", in, q, err)
		}
	}
}
