package orm

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

type joinPerson struct {
	ID     int64
	Name   string
	Hosp   string
	Active bool
	Born   *time.Time
}

func (joinPerson) TableName() string { return "app.persons" }

type joinStay struct {
	PersonID int64  `orm:"pk"`
	Hosp     string `orm:"pk"`
	Ward     string
	Days     int
	LeftAt   *time.Time
}

func (joinStay) TableName() string { return "stays" }

type joinGone struct {
	ID        int64
	DeletedAt DeletedAt
}

func (joinGone) TableName() string { return "gone" }

func TestJoinSQL(t *testing.T) {
	const (
		cols = `SELECT "p"."id", "p"."name", "p"."hosp", "p"."active", "p"."born" FROM "app"."persons" AS "p"`
		from = ` FROM "app"."persons" AS "p"`
		join = ` JOIN "stays" AS "s" ON ((s.person_id = p.id AND s.hosp = $1))`
	)
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	p := db.From[joinPerson]().As("p")
	q := p.Join[joinStay]("s", "s.person_id = p.id AND s.hosp = ?", "h")
	left := p.LeftJoin[joinStay]("s", "s.person_id = p.id")
	into := func(q Table[joinPerson], columns constSQL, args ...any) func() error {
		return func() error { _, err := q.Select[map[string]any](ctx, columns, args...); return err }
	}
	all := func(q Table[joinPerson]) func() error {
		return func() error { _, err := q.All(ctx); return err }
	}
	for _, tt := range []struct {
		what string
		run  func() error
		want string
		args []any
	}{
		{"As", all(p.Eq("name", "a").Where("p.active")), cols + ` WHERE (("name" = $1) AND (p.active))`, []any{"a"}},
		{"As with a lock", func() error { _, err := New(c, Postgres).From[joinPerson]().As("p").Limit(1).All(ctx); return err }, cols + ` ORDER BY "p"."id" LIMIT $1`, []any{1}},
		{"All", all(q.Eq("p.hosp", "x").Eq("ward", "w")), cols + join + ` WHERE (("p"."hosp" = $2) AND ("ward" = $3))`, []any{"h", "x", "w"}},
		{"Where before Join", all(p.Where("p.active").Join[joinStay]("s", "s.person_id = p.id AND s.hosp = ?", "h")), cols + join + ` WHERE ((p.active))`, []any{"h"}},
		{"without As", all(db.From[joinPerson]().Join[joinStay]("s", "s.person_id = persons.id")), `SELECT "persons"."id", "persons"."name", "persons"."hosp", "persons"."active", "persons"."born" FROM "app"."persons" JOIN "stays" AS "s" ON ((s.person_id = persons.id))`, nil},
		{"the tables' own names", into(db.From[joinPerson]().Join[joinStay]("", "stays.person_id = persons.id").Eq("stays.ward", "w").OrderBy("persons.name"), "persons.name, stays.ward"), `SELECT persons.name, stays.ward FROM "app"."persons" JOIN "stays" ON ((stays.person_id = persons.id)) WHERE (("stays"."ward" = $1)) ORDER BY "persons"."name"`, []any{"w"}},
		{"a schema in the table's own name", all(p.CrossJoin[joinPerson]("")), cols + ` CROSS JOIN "app"."persons"`, nil},
		{"Table", all(db.From[joinPerson]().UseTable("old", "old").As("p")), strings.Replace(cols, `"app"."persons"`, `"old"`, 1), nil},
		{"LeftJoin", all(left), cols + ` LEFT JOIN "stays" AS "s" ON ((s.person_id = p.id))`, nil},
		{"RightJoin", into(p.RightJoin[joinStay]("s", "s.person_id = p.id").Limit(1), "p.name, s.ward"), `SELECT p.name, s.ward` + from + ` RIGHT JOIN "stays" AS "s" ON ((s.person_id = p.id)) ORDER BY "p"."id", "s"."person_id", "s"."hosp" LIMIT $1`, []any{1}},
		{"CrossJoin", all(p.CrossJoin[joinStay]("x").Join[joinStay]("s", "s.person_id = p.id AND s.hosp = ?", "h").Eq("p.id", 7)), cols + ` CROSS JOIN "stays" AS "x"` + join + ` WHERE (("p"."id" = $2))`, []any{"h", 7}},
		{"two", into(q.LeftJoin[joinStay]("o", "o.person_id = p.id AND o.hosp <> s.hosp AND o.days > ?", 3).Eq("s.ward", "w"), "p.name, COALESCE(o.ward, ?) AS ward", "-"), `SELECT p.name, COALESCE(o.ward, $1) AS ward` + from + ` JOIN "stays" AS "s" ON ((s.person_id = p.id AND s.hosp = $2)) LEFT JOIN "stays" AS "o" ON ((o.person_id = p.id AND o.hosp <> s.hosp AND o.days > $3)) WHERE (("s"."ward" = $4))`, []any{"-", "h", 3, "w"}},
		{"a list in on", all(p.Join[joinStay]("s", "s.person_id = p.id AND s.hosp IN (?)", []string{"a", "b"})), cols + ` JOIN "stays" AS "s" ON ((s.person_id = p.id AND s.hosp IN ($1, $2)))`, []any{"a", "b"}},
		{"a subquery in on", all(p.Join[joinStay]("s", "s.days = (SELECT MAX(x.days) FROM stays x WHERE x.person_id = p.id)")), cols + ` JOIN "stays" AS "s" ON ((s.days = (SELECT MAX(x.days) FROM stays x WHERE x.person_id = p.id)))`, nil},
		{"OrderBy", all(q.OrderBy("p.NAME DESC, ward").Limit(5)), cols + join + ` ORDER BY "p"."name" DESC, "ward", "p"."id" LIMIT $2`, []any{"h", 5}},
		{"First", func() error { _, err := q.First(ctx); return err }, cols + join + ` ORDER BY "p"."id" LIMIT $2`, []any{"h", 1}},
		{"One", func() error { _, err := q.Eq("p.id", 1).One(ctx); return err }, cols + join + ` WHERE (("p"."id" = $2)) LIMIT 2`, []any{"h", 1}},
		{"Page", func() error { _, _, err := q.Page(ctx, 2, 10); return err }, cols + join + ` ORDER BY "p"."id" LIMIT $2 OFFSET $3`, []any{"h", 10, 10}},
		{"Count", func() error { _, err := q.Eq("ward", "w").Count(ctx); return err }, `SELECT COUNT(*)` + from + join + ` WHERE (("ward" = $2))`, []any{"h", "w"}},
		{"Exists", func() error { _, err := q.Exists(ctx); return err }, `SELECT EXISTS (SELECT 1` + from + join + `)`, []any{"h"}},
		{"Select a name of its own", into(q.OrderBy("ward").Limit(2), "p.id, UPPER(s.ward) AS ward"), `SELECT p.id, UPPER(s.ward) AS ward` + from + join + ` ORDER BY "ward", "p"."id" LIMIT $2`, []any{"h", 2}},
		{"DISTINCT", into(q.OrderBy("p.name").Limit(2), "DISTINCT p.name, s.ward"), `SELECT DISTINCT p.name, s.ward` + from + join + ` ORDER BY "p"."name", 1, 2 LIMIT $2`, []any{"h", 2}},
		{"OrderExpr", all(q.OrderExpr("COALESCE(s.left_at, p.born) DESC")), cols + join + ` ORDER BY (COALESCE(s.left_at, p.born)) DESC`, []any{"h"}},
		{"GroupBy", into(q.GroupBy("s.ward, p.hosp").Having("SUM(s.days) > ?", 9).OrderBy("n DESC, hosp"), "COUNT(*) AS n"), `SELECT "s"."ward", "p"."hosp", COUNT(*) AS n` + from + join + ` GROUP BY "s"."ward", "p"."hosp" HAVING ((SUM(s.days) > $2)) ORDER BY "n" DESC, "hosp"`, []any{"h", 9}},
		{"the key of one table", into(left.GroupBy("p.id"), "p.name, COUNT(s.ward) AS n"), `SELECT "p"."id", p.name, COUNT(s.ward) AS n` + from + ` LEFT JOIN "stays" AS "s" ON ((s.person_id = p.id)) GROUP BY "p"."id"`, nil},
		{"WhereIf", all(p.WhereIf(true, "p.name = ?", "a").WhereIf(false, "p.hosp = ?", "b")), cols + ` WHERE ((p.name = $1))`, []any{"a"}},
	} {
		*c = captured{}
		err := tt.run()
		if err == nil || err.Error() != "captured" {
			t.Errorf("%s: %v", tt.what, err)
		}
		if c.query != tt.want || !(len(c.args) == 0 && len(tt.args) == 0) && !reflect.DeepEqual(c.args, tt.args) {
			t.Errorf("%s:\n got %s %v\nwant %s %v", tt.what, c.query, c.args, tt.want, tt.args)
		}
	}

	*c = captured{}
	New(c, MySQL).From[joinPerson]().As("p").Join[joinStay]("s", "s.person_id = p.id").Count(ctx)
	if want := "SELECT COUNT(*) FROM `app`.`persons` AS `p` JOIN `stays` AS `s` ON ((s.person_id = p.id))"; c.query != want {
		t.Errorf("MySQL:\n got %s\nwant %s", c.query, want)
	}
}

func TestJoinRefused(t *testing.T) {
	type name struct{ Name, Ward string }
	ctx := context.Background()
	c := &captured{}
	db := New(c, MariaDB)
	p := db.From[joinPerson]().As("p")
	q := p.Join[joinStay]("s", "s.person_id = p.id")
	left := p.LeftJoin[joinStay]("s", "s.person_id = p.id")
	right := p.RightJoin[joinStay]("s", "s.person_id = p.id")
	all := func(q Table[joinPerson]) error { _, err := q.All(ctx); return err }
	into := func(q Table[joinPerson], columns constSQL) error {
		_, err := q.Select[map[string]any](ctx, columns)
		return err
	}
	text := func(q Table[joinPerson], columns constSQL) error { _, err := q.Select[name](ctx, columns); return err }
	on := func(on constSQL, args ...any) error { return all(p.Join[joinStay]("s", on, args...)) }
	keys := CursorPage[joinPerson](Sort("", "name"), "")
	cursor, err := keys.Next([]joinPerson{{ID: 1, Name: "a"}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	pages := CursorPage[joinPerson](Sort("", "name"), cursor)
	var typed Filter
	typed.Eq("s.days", "12abc")
	for _, tt := range []struct {
		what string
		err  error
		want string
	}{
		{"no From", all(Table[joinPerson]{}.Join[joinStay]("s", "s.person_id = p.id")), "comes from DB.From"},
		{"a column misspelt in on", on("s.persn_id = p.id"), `no field for column s.persn_id`},
		{"a column misspelt in Where", all(q.Where("p.nme = ?", 1)), `no field for column p.nme`},
		{"a column misspelt in a subquery's neighbour", all(q.Where("(p.id > 1 OR (s.wrd = 'a'))")), `no field for column s.wrd`},
		{"a column misspelt in Eq", all(q.Eq("s.wrd", 1)), `no field for column s.wrd`},
		{"a table misspelt in Eq", all(q.Eq("x.ward", 1)), `no table x`},
		{"a column misspelt in Select", into(q, "p.nme"), `no field for column p.nme`},
		{"a column misspelt in OrderExpr", all(q.OrderExpr("COALESCE(s.wrd, p.name)")), `no field for column s.wrd`},
		{"a column misspelt in Having", into(q.GroupBy("ward").Having("MAX(s.dys) > 1"), "COUNT(*) AS n"), `no field for column s.dys`},
		{"a column of both in Eq", all(q.Eq("hosp", "a")), `write the name of its table before it, as in "p.hosp"`},
		{"a column of both in OrderBy", all(q.OrderBy("hosp")), `more than one table`},
		{"a column of both in GroupBy", into(q.GroupBy("hosp"), "COUNT(*) AS n"), `more than one table`},
		{"another kind of value", all(q.Filter(typed)), "is int, not string"},
		{"no condition", on(""), "every row meets every other"},
		{"a condition on one table", on("s.days > 1"), "every row meets every other"},
		{"a condition on the table before", on("p.id > 1"), "every row meets every other"},
		{"a condition without tables", on("person_id = id"), "every row meets every other"},
		{"a condition always true", on("1 = 1"), "every row meets every other"},
		{"a comment", on("s.person_id = p.id -- AND"), "comment"},
		{"parentheses", on("s.person_id = p.id) OR (1 = 1"), "parenthes"},
		{"a parenthesis at the end", on("s.person_id = p.id AND ("), "parenthes"},
		{"a value too few", on("s.person_id = p.id AND s.days = ?"), "0 values given for 1"},
		{"a nil", on("s.person_id = p.id AND s.days = ?", nil), "NULL"},
		{"the name twice", all(q.Join[joinStay]("S", "S.person_id = p.id")), "small letters"},
		{"the name twice in small letters", all(q.Join[joinStay]("s", "s.person_id = p.id")), "a table s already"},
		{"a name with a quote", all(db.From[joinPerson]().As("p`; --")), "no name for a table"},
		{"no name in As", all(db.From[joinPerson]().As("")), "needs a name"},
		{"the table twice by its own name", all(db.From[joinPerson]().Join[joinPerson]("", "persons.id = persons.id")), "a table persons already"},
		{"its own name and as a name", all(p.Join[joinStay]("stays", "stays.person_id = p.id").Join[joinStay]("", "stays.person_id = p.id")), "a table stays already"},
		{"the table's own name after a name was given", all(q.Where("stays.ward = 'a'").Eq("stays.ward", "a")), "no table stays"},
		{"a digit first", all(db.From[joinPerson]().As("1p")), "no name for a table"},
		{"As twice", all(p.As("q")), "goes once"},
		{"As after Join", all(q.As("q")), "goes once"},
		{"As after OrderBy", all(db.From[joinPerson]().OrderBy("name").As("p")), "before OrderBy"},
		{"Join after OrderBy", all(p.OrderBy("name").Join[joinStay]("s", "s.person_id = p.id")), "before OrderBy"},
		{"Join after GroupBy", into(p.GroupBy("name").Join[joinStay]("s", "s.person_id = p.id"), "COUNT(*) AS n"), "before OrderBy"},
		{"Table after As", all(p.UseTable("x", "x")), "goes before them"},
		{"soft delete", all(p.Join[joinGone]("g", "g.id = p.id")), "soft delete"},
		{"no table", all(p.Join[name]("g", "g.id = p.id")), "TableName"},
		{"Update", func() error { _, err := q.Eq("p.id", 1).Update(ctx, map[string]any{"name": "a"}); return err }(), "Update does not go with As or Join"},
		{"Delete", func() error { _, err := p.Eq("id", 1).Delete(ctx); return err }(), "Delete does not go with As or Join"},
		{"Insert", p.Insert(ctx, &joinPerson{}), "Insert does not go with As or Join"},
		{"InsertValues", q.InsertValues(ctx, map[string]any{"name": "a"}), "InsertValues does not go with As or Join"},
		{"ForUpdate", all(q.ForUpdate()), "do not go with Join"},
		{"One without a condition", func() error { _, err := q.One(ctx); return err }(), ErrNoCondition.Error()},
		{"a CursorPage", all(q.Sort(CursorPage[joinPerson](Sort("", "name"), "").Order())), "CursorPage does not go with Join"},
		{"the second page of a CursorPage", all(q.Filter(pages.After())), "CursorPage does not go with Join"},
		{"NULL into text", text(left, "p.name, s.ward"), "column ward of a table that LeftJoin"},
		{"NULL into text with a name", text(left, "p.name, s.hosp AS ward"), "column ward of a table that LeftJoin"},
		{"NULL into text by the group", text(left.GroupBy("s.ward"), "MAX(p.name) AS name"), "column ward of a table that LeftJoin"},
		{"NULL into one value", func() error { _, err := left.Select[string](ctx, "s.ward"); return err }(), "column ward of a table that LeftJoin"},
		{"many values", into(q.GroupBy("p.id"), "s.ward, COUNT(*) AS n"), "column s.ward has many values"},
		{"the column of that name in the other table", into(q.GroupBy("p.hosp"), "s.hosp AS at, COUNT(*) AS n"), "column s.hosp has many values"},
		{"many values with half the key", into(q.GroupBy("s.hosp"), "s.ward, COUNT(*) AS n"), "column s.ward has many values"},
		{"many values in Having", into(q.GroupBy("p.id").Having("s.days > 1"), "COUNT(*) AS n"), "column s.days has many values"},
		{"many values in a subquery", into(q.GroupBy("p.id"), "(SELECT COUNT(*) FROM stays x WHERE x.ward = s.ward) AS n, COUNT(*) AS m"), "column s.ward has many values"},
		{"All after RightJoin", all(right), "after RightJoin"},
		{"First after RightJoin and Join", func() error {
			_, err := right.Join[joinStay]("o", "o.person_id = p.id").First(ctx)
			return err
		}(), "after RightJoin"},
		{"One after RightJoin", func() error { _, err := right.Eq("p.id", 1).One(ctx); return err }(), "after RightJoin"},
		{"Page after RightJoin", func() error { _, _, err := right.Page(ctx, 1, 2); return err }(), "after RightJoin"},
		{"Each after RightJoin", func() (err error) {
			for _, err = range right.Each(ctx) {
			}
			return err
		}(), "after RightJoin"},
		{"NULL of the first table into text", text(right, "p.name, s.ward"), "column name of a table that LeftJoin or RightJoin"},
		{"a column misspelt after CrossJoin", all(p.CrossJoin[joinStay]("s").Where("s.wrd = 'a'")), "no field for column s.wrd"},
		{"the name twice in CrossJoin", all(q.CrossJoin[joinStay]("s")), "a table s already"},
		{"DISTINCT by another", into(q.OrderBy("s.ward"), "DISTINCT p.name"), "cannot sort by"},
	} {
		if tt.err == nil || !strings.Contains(tt.err.Error(), tt.want) {
			t.Errorf("%s: %v, not %q", tt.what, tt.err, tt.want)
		}
	}
	if c.query != "" {
		t.Errorf("a refused query was sent: %s", c.query)
	}

	for what, err := range map[string]error{
		"NULL into a pointer": func() error {
			_, err := left.Select[struct {
				Name string
				Ward *string
			}](ctx, "p.name, s.ward")
			return err
		}(),
		"NULL into a json field": func() error {
			_, err := left.Select[struct {
				Ward struct{ A int } `orm:"json"`
			}](ctx, "s.ward")
			return err
		}(),
		"a name of the subquery": all(q.Where("EXISTS (SELECT 1 FROM wards s WHERE s.floor = p.id)")),
		"COALESCE":               text(left, "p.name, COALESCE(s.ward, '-') AS ward"),
		"Join":                   text(q, "p.name, s.ward"),
		"one pointer":            func() error { _, err := left.Select[*string](ctx, "s.ward"); return err }(),
		"not the left":           text(left, "p.name, p.hosp AS ward"),
	} {
		if err == nil || err.Error() != "captured" {
			t.Errorf("%s: %v", what, err)
		}
	}
}

func TestJoinLeavesTheStart(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	p := New(c, Postgres).From[joinPerson]().As("p")
	a := p.Join[joinStay]("a", "a.person_id = p.id AND a.hosp = ?", 1)
	b := a.Join[joinStay]("b", "b.person_id = p.id AND b.hosp = ?", 2)
	d := a.LeftJoin[joinStay]("d", "d.person_id = p.id AND d.hosp = ?", 3)
	for _, tt := range []struct {
		q    Table[joinPerson]
		has  []string
		args []any
	}{
		{p, nil, nil}, {a, []string{`JOIN "stays" AS "a"`}, []any{1}},
		{b, []string{`"a"`, `) JOIN "stays" AS "b"`}, []any{1, 2}}, {d, []string{`"a"`, `LEFT JOIN "stays" AS "d"`}, []any{1, 3}},
	} {
		*c = captured{}
		tt.q.All(ctx)
		if strings.Count(c.query, "JOIN") != len(tt.args) || len(c.args) != len(tt.args) || len(tt.args) > 0 && !reflect.DeepEqual(c.args, tt.args) {
			t.Errorf("%s %v, not %v", c.query, c.args, tt.args)
		}
		for _, s := range tt.has {
			if !strings.Contains(c.query, s) {
				t.Errorf("%s has no %s", c.query, s)
			}
		}
	}
}

func TestJoinKeepsApart(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	p := New(c, Postgres).From[joinPerson]().As("p")
	q := p
	for i, alias := range []constSQL{"a", "b", "c"} {
		q = q.Join[joinStay](alias, alias+".person_id = p.id AND "+alias+".days = ?", i)
	}
	x := q.Join[joinStay]("x", "x.person_id = p.id AND x.days = ?", 7)
	y := q.Join[joinStay]("y", "y.person_id = p.id AND y.days = ?", 8)
	for q, last := range map[*Table[joinPerson]]int{&x: 7, &y: 8} {
		q.All(ctx)
		if !reflect.DeepEqual(c.args, []any{0, 1, 2, last}) {
			t.Errorf("%v, not %d at the end", c.args, last)
		}
	}
	p.Join[joinStay]("o", "o.person_id = p.id").Count(ctx)
	p.Join[joinPerson]("o", "o.id = p.id").Eq("o.born", time.Unix(0, 0)).Count(ctx)
	if !strings.Contains(c.query, `JOIN "app"."persons" AS "o"`) {
		t.Errorf("another struct by the same name: %s", c.query)
	}
}

func TestWhereIf(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	q := New(c, Postgres).From[joinPerson]().WhereIf(false, "name = ?", "x")
	if _, err := q.Delete(ctx); !errors.Is(err, ErrNoCondition) {
		t.Errorf("Delete: %v", err)
	}
	if _, err := q.Update(ctx, map[string]any{"name": "a"}); !errors.Is(err, ErrNoCondition) {
		t.Errorf("Update: %v", err)
	}
	if _, err := q.One(ctx); !errors.Is(err, ErrNoCondition) || c.query != "" {
		t.Errorf("One: %v %s", err, c.query)
	}
	q.WhereIf(true, "hosp = ? OR active", "h").Delete(ctx)
	if want := `DELETE FROM "app"."persons" WHERE ((hosp = $1 OR active))`; c.query != want || !reflect.DeepEqual(c.args, []any{"h"}) {
		t.Errorf("%s %v", c.query, c.args)
	}
}

type joinUnit struct {
	Code string `orm:"pk"`
	Hosp string `orm:"pk"`
	Name string
}

func (joinUnit) TableName() string { return "units" }

type joinItem struct {
	ID     int64
	Unit   string
	Sub    *string
	Hosp   string
	Owner  *int64
	Number int64
}

func (joinItem) TableName() string { return "items" }

// A table whose row the join settles adds nothing to an order but the time of the database.
func TestJoinOrderKeys(t *testing.T) {
	const own, both = `"i"."id"`, `"i"."id", "u"."code", "u"."hosp"`
	ctx := context.Background()
	c := &captured{}
	order := func(q Table[joinItem]) string {
		t.Helper()
		c.query = ""
		if _, err := q.Limit(5).Select[map[string]any](ctx, "i.id AS item"); err == nil || !strings.Contains(c.query, " ORDER BY ") {
			t.Fatalf("no order in %q, %v", c.query, err)
		}
		_, after, _ := strings.Cut(c.query, " ORDER BY ")
		after, _, _ = strings.Cut(after, " LIMIT ")
		return strings.ReplaceAll(after, "`", `"`)
	}
	for _, tt := range []struct {
		on   constSQL
		args []any
		want string
	}{
		{on: "i.unit = u.code AND u.hosp = i.hosp", want: own},
		{on: "u.code = i.sub AND i.hosp = u.hosp", want: own},
		{on: "U.Code = I.unit and u.hosp = i.hosp", want: own},
		{on: "i.unit = u.code AND u.hosp = i.hosp AND u.name <> ?", args: []any{"x"}, want: own},
		{on: "i.unit = u.code AND u.hosp = i.hosp AND i.owner IS NOT NULL AND (u.name = 'a' OR i.number > 3)", want: own},
		{on: "i.unit = u.code", want: both},
		{on: "i.unit = u.code AND i.unit = u.code", want: both},
		{on: "i.unit = u.code AND i.hosp = i.unit", want: both},
		{on: "i.unit = u.code AND u.hosp = ?", args: []any{"x"}, want: own},
		{on: "i.unit = u.code AND ? = u.hosp", args: []any{new("x")}, want: own},
		{on: "i.unit = u.code AND u.hosp = 'x'", want: own},
		{on: "i.unit = u.code AND i.hosp = ?", args: []any{"x"}, want: both},
		{on: "i.unit = u.code AND i.id = ?", args: []any{1}, want: both},
		{on: "i.unit = u.code AND u.name = ?", args: []any{"x"}, want: both},
		{on: "i.unit = u.code AND u.code = ?", args: []any{"x"}, want: both},
		{on: "i.unit = u.code AND u.hosp = (u.name)", want: both},
		{on: "i.unit = u.code AND u.hosp > ?", args: []any{"x"}, want: both},
		{on: "i.unit = u.code AND ? < u.hosp", args: []any{"x"}, want: both},
		{on: "i.unit = u.code AND u.hosp = ? AND u.name IN (?)", args: []any{"x", []string{"a", "b"}}, want: both},
		{on: "i.unit = u.code AND u.hosp = u.name", want: both},
		{on: "i.unit = u.code AND u.hosp <> i.hosp", want: both},
		{on: "i.unit = u.code AND u.hosp <= i.hosp", want: both},
		{on: "i.unit = u.code AND u.hosp < i.hosp", want: both},
		{on: "i.unit = u.code AND u.name = i.hosp", want: both},
		{on: "i.unit = u.code AND u.name = u.hosp", want: both},
		{on: "i.unit = u.code AND u.hosp = i.number", want: both},
		{on: "i.unit = u.code AND u.hosp = i.hosp OR u.name = i.hosp", want: both},
		{on: "i.unit = u.code AND (u.hosp = i.hosp OR u.name = i.hosp)", want: both},
		{on: "i.unit = u.code AND NOT u.hosp = i.hosp", want: both},
		{on: "i.unit = u.code AND i.number BETWEEN 1 AND u.hosp = i.hosp", want: both},
		{on: "i.unit = u.code AND CASE WHEN i.number = 1 AND u.hosp = i.hosp AND i.id = 2 THEN TRUE ELSE TRUE END", want: both},
		{on: "i.unit = u.code AND u.hosp = i.hosp || u.name = i.hosp", want: both},
		{on: "i.unit = u.code AND LOWER(u.hosp) = i.hosp", want: both},
		{on: "i.unit = u.code AND u.hosp = i.hosp = TRUE", want: both},
	} {
		for _, d := range []Dialect{Postgres, MySQL, MariaDB, SQLite} {
			want := tt.want
			if d != Postgres {
				want = both
			}
			i := New(c, d).From[joinItem]().As("i")
			if got := order(i.LeftJoin[joinUnit]("u", tt.on, tt.args...)); got != want {
				t.Errorf("%v: LeftJoin on %s: ORDER BY %s, want %s", d, tt.on, got, want)
			}
			if got := order(i.Join[joinUnit]("u", tt.on, tt.args...)); got != want {
				t.Errorf("%v: Join on %s: ORDER BY %s, want %s", d, tt.on, got, want)
			}
			if got := order(i.RightJoin[joinUnit]("u", tt.on, tt.args...)); got != both {
				t.Errorf("%v: RightJoin on %s: ORDER BY %s, want %s", d, tt.on, got, both)
			}
		}
	}
	for _, d := range []Dialect{Postgres, MySQL, MariaDB, SQLite} {
		i := New(c, d).From[joinItem]().As("i")
		p := i.LeftJoin[joinPerson]("p", "p.id = i.owner")
		value := `"i"."id", "s"."person_id", "s"."hosp"`
		if d == Postgres {
			value = own
		}
		for _, tt := range []struct{ what, got, want string }{
			{"a key of integers", order(p), own},
			{"a key of integers and a value", order(i.LeftJoin[joinStay]("s", "s.person_id = i.owner AND s.hosp = ?", "h")), value},
			{"with an order", order(p.OrderBy("p.name DESC")), `"p"."name" DESC, "i"."id" DESC`},
			{"through a table before", order(p.LeftJoin[joinPerson]("q", "q.id = p.id")), own},
			{"many after one", order(p.LeftJoin[joinStay]("s", "s.person_id = p.id")), `"i"."id", "s"."person_id", "s"."hosp"`},
			{"one after many", order(i.LeftJoin[joinStay]("s", "s.person_id = i.owner").LeftJoin[joinPerson]("p", "p.id = s.person_id")), `"i"."id", "s"."person_id", "s"."hosp"`},
			{"one after RightJoin", order(i.RightJoin[joinStay]("s", "s.person_id = i.owner").LeftJoin[joinPerson]("p", "p.id = s.person_id")), `"i"."id", "s"."person_id", "s"."hosp"`},
			{"|| is OR on MySQL", order(i.LeftJoin[joinPerson]("p", "i.number = 1 || i.number = 2 AND p.id = i.owner")), `"i"."id", "p"."id"`},
			{"CrossJoin", order(i.CrossJoin[joinPerson]("p")), `"i"."id", "p"."id"`},
		} {
			if tt.got != tt.want {
				t.Errorf("%v: %s: ORDER BY %s, want %s", d, tt.what, tt.got, tt.want)
			}
		}
	}
	if err := New(c, Postgres).From[joinItem]().As("i").Join[joinUnit]("u", "u.code = i.unit AND u.hosp = i.hosp").GroupBy("u.name").err; err != nil {
		t.Error(err)
	}
}
