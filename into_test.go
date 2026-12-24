package orm

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestIntoSQL(t *testing.T) {
	const from = ` FROM "app"."list_rows"`
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	db.inTx = false
	q := db.From[listRow]().Eq("name", "a")
	into := func(q Table[listRow], columns constSQL, args ...any) func() error {
		return func() error { _, err := q.Into[map[string]any](ctx, columns, args...); return err }
	}
	one := func(q Table[listRow], columns constSQL, args ...any) func() error {
		return func() error { _, err := q.IntoOne[map[string]any](ctx, columns, args...); return err }
	}
	by := GroupBy("phone,ok", "name", "phone", "ok")
	for _, tt := range []struct {
		what string
		run  func() error
		want string
		args []any
	}{
		{"columns", into(q, "name, COALESCE(phone, ?) AS phone", "-"), `SELECT name, COALESCE(phone, $1) AS phone` + from + ` WHERE (("name" = $2))`, []any{"-", "a"}},
		{"Limit", into(q.OrderBy("name DESC").Limit(5).Offset(10), "name"), `SELECT name` + from + ` WHERE (("name" = $1)) ORDER BY "name" DESC, "id" DESC LIMIT $2 OFFSET $3`, []any{"a", 5, 10}},
		{"by a name given", into(q.OrderBy("twice DESC, NAME"), "name, score * 2 AS Twice"), `SELECT name, score * 2 AS Twice` + from + ` WHERE (("name" = $1)) ORDER BY "twice" DESC, "name"`, []any{"a"}},
		{"another column as the key", into(q.Limit(1), "code AS id"), `SELECT code AS id` + from + ` WHERE (("name" = $1)) ORDER BY "app"."list_rows"."id" LIMIT $2`, []any{"a", 1}},
		{"DISTINCT", into(q.OrderBy("name").Limit(2), "DISTINCT name, UPPER(phone)"), `SELECT DISTINCT name, UPPER(phone)` + from + ` WHERE (("name" = $1)) ORDER BY "name", 1, 2 LIMIT $2`, []any{"a", 2}},
		{"a total", one(q, "SUM(score) AS s, COUNT(*)"), `SELECT SUM(score) AS s, COUNT(*)` + from + ` WHERE (("name" = $1)) LIMIT 2`, []any{"a"}},
		{"a total of everything", one(db.From[listRow](), "COUNT(*)"), `SELECT COUNT(*)` + from + ` LIMIT 2`, []any{}},
		{"a total that is not known", one(q, "ST_AsGeoJSON(ST_Union(hash))"), `SELECT ST_AsGeoJSON(ST_Union(hash))` + from + ` WHERE (("name" = $1)) LIMIT 2`, []any{"a"}},
		{"GroupBy", into(q.GroupBy("phone, OK").Having("COUNT(*) >= ?", 3).OrderBy("n DESC").Limit(9), "SUM(score * ?) AS n", 2), `SELECT "phone", "ok", SUM(score * $1) AS n` + from + ` WHERE (("name" = $2)) GROUP BY "phone", "ok" HAVING ((COUNT(*) >= $3)) ORDER BY "n" DESC, "phone" DESC, "ok" DESC LIMIT $4`, []any{2, "a", 3, 9}},
		{"GroupBy alone", into(q.GroupBy("phone").GroupBy("phone"), ""), `SELECT "phone"` + from + ` WHERE (("name" = $1)) GROUP BY "phone"`, []any{"a"}},
		{"Group", into(q.Group(by).Sort(by.Sort("-n", "n")), "COUNT(*) AS n"), `SELECT "phone", "ok", COUNT(*) AS n` + from + ` WHERE (("name" = $1)) GROUP BY "phone", "ok" ORDER BY "n" DESC`, []any{"a"}},
		{"grouped by the key", into(q.GroupBy("id"), "name"), `SELECT "id", name` + from + ` WHERE (("name" = $1)) GROUP BY "id"`, []any{"a"}},
		{"a Filter in a total", into(q.GroupBy("ok"), "COUNT(CASE WHEN ? THEN 1 END) AS n", Where("score > ?", 1)), `SELECT "ok", COUNT(CASE WHEN ((score > $1)) THEN 1 END) AS n` + from + ` WHERE (("name" = $2)) GROUP BY "ok"`, []any{1, "a"}},
		{"ForUpdate", func() error { _, err := q.ForUpdate().Limit(1).All(ctx); return err }, "", nil},
	} {
		*c = captured{}
		err := tt.run()
		if tt.want == "" {
			if !errors.Is(err, errLockNoTx) || c.query != "" {
				t.Errorf("%s: %v %s", tt.what, err, c.query)
			}
			continue
		}
		if err == nil || err.Error() != "captured" {
			t.Errorf("%s: %v", tt.what, err)
		}
		if c.query != tt.want || !(len(c.args) == 0 && len(tt.args) == 0) && !reflect.DeepEqual(c.args, tt.args) {
			t.Errorf("%s:\n got %s %v\nwant %s %v", tt.what, c.query, c.args, tt.want, tt.args)
		}
	}
}

func TestIntoRefused(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, MariaDB)
	db.inTx = false
	q := db.From[listRow]().Eq("name", "a")
	g := q.GroupBy("name")
	eqScore := Filter{}
	eqScore.Eq("score", 1)
	into := func(q Table[listRow], columns constSQL, args ...any) error {
		_, err := q.Into[map[string]any](ctx, columns, args...)
		return err
	}
	for what, tt := range map[string]struct {
		err  error
		want string
	}{
		"nothing":                       {into(q, " "), "needs the columns"},
		"a column next to a total":      {into(q, "phone, COUNT(*)"), "column phone has many"},
		"in quotes":                     {into(q, "`phone`, COUNT(*)"), "column phone has many"},
		"with its table":                {into(q, "list_rows.phone, COUNT(*)"), "column phone has many"},
		"in a function":                 {into(q, "COALESCE(phone, '') AS p, SUM(score)"), "column phone has many"},
		"next to a total in a function": {into(q, "phone, COALESCE(ROUND(SUM(score), 2), 0)"), "column phone has many"},
		"in a CASE":                     {into(g, "CASE WHEN COUNT(*) > 1 THEN phone END AS p"), "column phone has many"},
		"not in the group":              {into(g, "phone, COUNT(*)"), "add it to GroupBy"},
		"* in a group":                  {into(g, "*"), "* has many"},
		"* with a total":                {into(q, "list_rows.*, COUNT(*)"), "* has many"},
		"a total in an order":           {into(q.OrderBy("name"), "COUNT(*)"), "one row"},
		"a total with Limit":            {into(q.Limit(1), "COUNT(*)"), "one row"},
		"order not in the group":        {into(g.OrderBy("phone"), "COUNT(*) AS n"), `sort by "phone"`},
		"order by a typo":               {into(g.OrderBy("m"), "COUNT(*) AS n"), `sort by "m"`},
		"order by a typo, no group":     {into(q.OrderBy("m"), "name AS n"), `sort by "m"`},
		"order by a name without AS":    {into(g.OrderBy("n"), "COUNT(*) n"), "with AS"},
		"order of DISTINCT":             {into(q.OrderBy("phone"), "DISTINCT name"), `sort by "phone"`},
		"DISTINCT * with Limit":         {into(q.Limit(1), "DISTINCT *"), "name the columns"},
		"DISTINCT ON":                   {into(q, "DISTINCT ON (name) name, phone"), "write the query"},
		"DISTINCT in a group":           {into(g, "DISTINCT COUNT(*)"), "DISTINCT with GroupBy"},
		"an order by another list":      {into(g.Sort(Sort("phone", "phone")), "COUNT(*) AS n"), `sort by "phone"`},
		"a query":                       {into(q, "SELECT name"), "SELECT does not go"},
		"another FROM":                  {into(q, "name FROM other"), "FROM does not go"},
		"a UNION":                       {into(q, "1 union all"), "UNION does not go"},
		"two statements":                {into(q, "1; DROP TABLE x"), "a ; ends"},
		"a comment":                     {into(q, "1 -- "), "comment"},
		"a comment with #":              {into(q, "1 #"), "comment"},
		"parentheses":                   {into(q, "COUNT(*"), "parentheses"},
		"parentheses closed":            {into(q, "1) FROM (x"), "parentheses"},
		"a comma too many":              {into(q, "name,"), "column is missing"},
		"an empty name":                 {into(q, "name AS ``"), "empty name"},
		"values":                        {into(q, "name, ? AS x"), "0 values given for 1"},
		"values too many":               {into(q, "name", 1), "1 values given for 0"},
		"values for nothing":            {into(g, "", 1), "for no columns"},
		"a named value":                 {into(q, "?", map[string]any{"a": 1}), "not @name"},
		"Having alone":                  {into(q.Having("COUNT(*) > 1"), "COUNT(*)"), "needs GroupBy"},
		"Having with an empty list":     {into(g.Having("COUNT(*) IN (?)", []int{}), "COUNT(*)"), ErrEmptyList.Error()},
		"GroupBy a typo":                {into(q.GroupBy("nope"), "COUNT(*)"), "not a column"},
		"GroupBy an expression":         {into(q.GroupBy("LOWER(name)"), "COUNT(*)"), "for Select"},
		"GroupBy nothing":               {into(q.GroupBy(""), "COUNT(*)"), "not a column"},
		"Group of nothing":              {into(q.Group(Group{}), "COUNT(*)"), "orm.GroupBy"},
		"Group by another":              {into(q.Group(GroupBy("hash", "name")), "COUNT(*)"), ErrGroup.Error()},
		"Offset alone":                  {into(q.Offset(1), "name"), "needs a Limit"},
		"IntoOne with Limit":            {second(q.Limit(1).IntoOne[string](ctx, "name")), "takes no Limit"},
		"an earlier mistake":            {into(q.Limit(0), "name"), "leave Limit out"},
		"no From":                       {into(Table[listRow]{}, "name"), "comes from DB.From"},
		"soft delete":                   {second(db.From[softRow]().Into[int](ctx, "id")), "soft delete"},
		"All of a group":                {second(g.All(ctx)), "are for Into"},
		"Count of a group":              {second(g.Count(ctx)), "are for Into"},
		"Delete of a group":             {second(g.Delete(ctx)), "are for Into"},
		"Having a column":               {into(g.Having("score > 5"), "COUNT(*)"), "many values in a group"},
		"Having one next to a total":    {into(g.Having("COUNT(*) > 1 AND score > 5"), "SUM(score) AS score"), "many values in a group"},
		"Having Filter.Eq":              {into(g.Having("?", eqScore), "COUNT(*)"), "many values in a group"},
		"a rank by a column":            {into(g, "RANK() OVER (ORDER BY score), COUNT(*)"), "many values"},
		"All with Having":               {second(q.Having("1 = 1").All(ctx)), "are for Into"},
		"a total with ForUpdate":        {into(q.ForUpdate(), "COUNT(*)"), "no row that ForUpdate"},
		"a group with ForUpdate":        {into(g.ForUpdate(), "COUNT(*)"), "no row that ForUpdate"},
		"Count with ForUpdate":          {second(q.ForUpdate().Count(ctx)), "does not lock"},
		"Exists with ForUpdate":         {second(q.ForUpdate().Exists(ctx)), "does not lock"},
		"Delete with ForUpdate":         {second(q.ForUpdate().Delete(ctx)), "does not lock"},
		"Update with SkipLocked":        {second(q.SkipLocked().Update(ctx, map[string]any{"ok": true})), "does not lock"},
		"SkipLocked alone":              {second(q.SkipLocked().All(ctx)), "add one of them"},
		"NoWait alone":                  {second(q.NoWait().One(ctx)), "add one of them"},
		"One of all, locked":            {second(db.From[listRow]().ForUpdate().One(ctx)), ErrNoCondition.Error()},
		"One outside a transaction":     {second(q.ForUpdate().One(ctx)), errLockNoTx.Error()},
		"Into outside a transaction":    {into(q.ForShare(), "name"), errLockNoTx.Error()},
		"SQLite":                        {second(New(c, SQLite).From[listRow]().Eq("id", 1).ForUpdate().One(ctx)), errNoLock.Error()},
		"D1":                            {second(New(c, D1).From[listRow]().ForShare().All(ctx)), errNoLock.Error()},
	} {
		if tt.err == nil || !strings.Contains(tt.err.Error(), tt.want) {
			t.Errorf("%s: %v", what, tt.err)
		}
	}
	if c.query != "" {
		t.Errorf("sent %s", c.query)
	}
	if err := second(q.OrderBy("nope").Into[string](ctx, "name")); err == nil || !strings.Contains(err.Error(), "nope") {
		t.Error(err)
	}
	if err := second(q.OrderBy("n").All(ctx)); err == nil || !strings.Contains(err.Error(), "not a column") {
		t.Error(err)
	}
}

// TestIntoColumns says of lists of columns whether they hold a total, and which
// columns stand outside it.
func TestIntoColumns(t *testing.T) {
	m, err := modelOf(reflect.TypeFor[listRow]())
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		d     Dialect
		text  string
		total bool
		cols  string
		names string
	}{
		{Postgres, `Name, "CODE", score AS "Big", ok AS Low`, false, "name CODE score ok", "name CODE Big low"},
		{MySQL, "Name, `CODE`, r.score, 'a, b' AS x, \"it's, \\\" name\"", false, "name CODE score", "Name CODE score x -"},
		{SQLite, "[name], max(id, score), max(score) AS m", true, "name id score", "name - m"},
		{Postgres, "MAX(id, score)", true, "", "-"},
		{Postgres, "SUM(score) OVER (PARTITION BY name) AS s, phone", false, "score name phone", "s phone"},
		{Postgres, "SUM(SUM(score)) OVER (ORDER BY name)", true, "name", "-"},
		{SQLite, "LAG(score) OVER (ORDER BY ok) AS s", false, "score ok", "s"},
		{Postgres, "SUM(score) FILTER (WHERE ok) AS s", true, "", "s"},
		{Postgres, "SUM(score) FILTER (WHERE ok) OVER () AS s", false, "score", "s"},
		{Postgres, "(SELECT COUNT(*) FROM b WHERE b.id = list_rows.id) AS n, name", false, "name", "n name"},
		{Postgres, "PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY score) AS half", true, "", "half"},
		{Postgres, "age::code, CAST(age AS code) AS c, DATE '2020-01-01' AS d", false, "age age", "- c d"},
		{Postgres, "name IS DISTINCT FROM phone AS other", false, "name phone", "other"},
		{Postgres, `E'\', name' || name AS x`, false, "name", "x"},
		{Postgres, "$a$ , name ( $a$ AS x", false, "", "x"},
		{Postgres, "ST_Union(hash), EXTRACT(YEAR FROM born)", false, "", "- -"},
		{Postgres, "count, sum", false, "", "count sum"},
		{Postgres, "ROUND(100.0 * COUNT(*) / NULLIF(SUM(id), 0), 2) AS pct", true, "", "pct"},
		{MariaDB, "GROUP_CONCAT(DISTINCT name ORDER BY name SEPARATOR ', ') AS names", true, "", "names"},
	} {
		r, err := m.readColumns(tt.d, tt.text, nil, false)
		if err != nil {
			t.Errorf("%s: %v", tt.text, err)
			continue
		}
		var cols, names []string
		for _, ci := range r.cols {
			cols = append(cols, m.cols[ci].name)
		}
		for _, n := range r.names {
			if n == "" {
				n = "-"
			}
			names = append(names, n)
		}
		if r.totals != tt.total || strings.Join(cols, " ") != tt.cols || strings.Join(names, " ") != tt.names {
			t.Errorf("%s: total %t, columns %v, names %v", tt.text, r.totals, cols, names)
		}
	}
}

func TestLockSQL(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		d    Dialect
		add  func(Table[listRow]) Table[listRow]
		want string
	}{
		{Postgres, func(q Table[listRow]) Table[listRow] { return q.ForUpdate() }, " FOR UPDATE"},
		{MySQL, func(q Table[listRow]) Table[listRow] { return q.ForShare().NoWait() }, " FOR SHARE NOWAIT"},
		{MariaDB, func(q Table[listRow]) Table[listRow] { return q.ForShare() }, " LOCK IN SHARE MODE"},
		{MariaDB, func(q Table[listRow]) Table[listRow] { return q.SkipLocked().ForUpdate() }, " FOR UPDATE SKIP LOCKED"},
	} {
		c := &captured{}
		db := New(c, tt.d)
		db.inTx = true
		q := tt.add(db.From[listRow]().Eq("id", 1))
		for what, run := range map[string]func() error{
			"All":   func() error { return second(q.All(ctx)) },
			"Limit": func() error { return second(q.Limit(3).All(ctx)) },
			"First": func() error { return second(q.First(ctx)) },
			"One":   func() error { return second(q.One(ctx)) },
			"Into":  func() error { return second(q.Into[string](ctx, "name")) },
			"Each": func() error {
				for _, err := range q.Each(ctx) {
					return err
				}
				return nil
			},
		} {
			c.query = ""
			if err := run(); err == nil || err.Error() != "captured" || !strings.HasSuffix(c.query, tt.want) || strings.Count(c.query, "FOR ")+strings.Count(c.query, "LOCK IN") != 1 {
				t.Errorf("%s: %v %s", what, err, c.query)
			}
		}
	}
}

// FuzzIntoColumns reads any list of columns: it ends, and one that is taken has no
// statement in it but the one it was put in.
func FuzzIntoColumns(f *testing.F) {
	for _, s := range []string{"name, COUNT(*)", `"a""b", E'\'' AS x`, "`a`, [b], max(a, b)", "((SELECT 1), $a$)$a$", "DISTINCT name", "CASE WHEN ? THEN 1 END", "'", "a)(b", ",", "x::y", `a AS ""`, "1.$$($$"} {
		f.Add(s, uint8(0))
		f.Add(s, uint8(3))
	}
	m, err := modelOf(reflect.TypeFor[listRow]())
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, text string, dialect uint8) {
		d := []Dialect{Postgres, MySQL, MariaDB, SQLite}[dialect%4]
		p, err := parse(d, text, false)
		if err != nil {
			return
		}
		r, err := m.readColumns(d, text, make([]any, len(p.params)), false)
		if err != nil {
			return
		}
		if len(r.names) == 0 || slices.Contains(r.renamed, "") {
			t.Fatal("a column without a name it was given")
		}
		more, err := m.readColumns(d, text+", COUNT(*) AS zq", make([]any, len(p.params)), false)
		if err != nil || !more.totals || more.names[len(more.names)-1] != "zq" || len(more.names) != len(r.names)+1 {
			t.Fatalf("a total after the list is not seen: %v", err)
		}
	})
}
