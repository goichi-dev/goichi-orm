package orm

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestFirstPerSQL(t *testing.T) {
	const (
		cols = `SELECT "person_id", "hosp", "ward", "days", "left_at" FROM "stays" WHERE ("person_id", "hosp") IN (SELECT "person_id", "hosp" FROM (SELECT "person_id", "hosp", ROW_NUMBER() OVER (PARTITION BY "person_id" ORDER BY `
		from = `) AS orm_rank FROM "stays"`
		end  = `) AS orm_first WHERE orm_rank = 1)`
	)
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	stays := db.From[joinStay]()
	last := stays.FirstPer("person_id").OrderBy("left_at DESC")
	all := func(q Table[joinStay]) func() error {
		return func() error { _, err := q.All(ctx); return err }
	}
	into := func(q Table[joinPerson], columns constSQL, args ...any) func() error {
		return func() error { _, err := q.Select[map[string]any](ctx, columns, args...); return err }
	}
	joined := db.From[joinPerson]().As("p").Join[joinStay]("s", "s.person_id = p.id AND s.hosp = ?", "h").Where("p.active")
	for _, tt := range []struct {
		what string
		run  func() error
		want string
		args []any
	}{
		{"All", all(last), cols + `("left_at") DESC NULLS LAST, "hosp" DESC` + from + end + ` ORDER BY "left_at" DESC`, nil},
		{"OrderBy first", all(stays.OrderBy("left_at DESC").FirstPer("person_id")), cols + `("left_at") DESC NULLS LAST, "hosp" DESC` + from + end + ` ORDER BY "left_at" DESC`, nil},
		{"ascending", all(stays.FirstPer("person_id").OrderBy("left_at")), cols + `"left_at", "hosp"` + from + end + ` ORDER BY "left_at"`, nil},
		{"conditions", all(last.Eq("ward", "w").Where("days > ?", 2).Limit(20).Offset(40)), cols + `("left_at") DESC NULLS LAST, "hosp" DESC` + from + ` WHERE (("ward" = $1) AND (days > $2))` + end + ` ORDER BY "left_at" DESC, "person_id" DESC, "hosp" DESC LIMIT $3 OFFSET $4`, []any{"w", 2, 20, 40}},
		{"its own column in OrderBy", all(stays.FirstPer("person_id").OrderBy("person_id, days")), cols + `"days", "hosp"` + from + end + ` ORDER BY "person_id", "days"`, nil},
		{"OrderExpr", all(stays.FirstPer("person_id").OrderExpr("days = ? DESC", 3).OrderExpr("left_at DESC NULLS FIRST")), cols + `((days = $1) IS NULL), (days = $2) DESC, (left_at) DESC NULLS FIRST, "hosp" DESC` + from + end + ` ORDER BY (days = $3) DESC, (left_at) DESC NULLS FIRST`, []any{3, 3, 3}},
		{"First", func() error { _, err := last.First(ctx); return err }, cols + `("left_at") DESC NULLS LAST, "hosp" DESC` + from + end + ` ORDER BY "left_at" DESC, "person_id" DESC, "hosp" DESC LIMIT $1`, []any{1}},
		{"One", func() error { _, err := last.Eq("person_id", 7).One(ctx); return err }, cols + `("left_at") DESC NULLS LAST, "hosp" DESC` + from + ` WHERE (("person_id" = $1))` + end + ` ORDER BY "left_at" DESC, "person_id" DESC, "hosp" DESC LIMIT $2`, []any{7, 2}},
		{"Count", func() error { _, err := last.Eq("ward", "w").Count(ctx); return err }, `SELECT COUNT(*) FROM (SELECT 1 AS n FROM "stays" WHERE (("ward" = $1)) GROUP BY "person_id") AS orm_first`, []any{"w"}},
		{"Exists", func() error { _, err := last.Eq("ward", "w").Exists(ctx); return err }, `SELECT EXISTS (SELECT 1 FROM "stays" WHERE (("ward" = $1)))`, []any{"w"}},
		{"several", all(stays.FirstPer("ward, Hosp, ward").OrderBy("days DESC")), strings.Replace(cols, `PARTITION BY "person_id"`, `PARTITION BY "ward", "hosp"`, 1) + `("days") DESC NULLS LAST, "person_id" DESC` + from + end + ` ORDER BY "days" DESC`, nil},
		{"Select", func() error {
			_, err := last.Eq("ward", "w").Select[map[string]any](ctx, "person_id, COALESCE(ward, ?) AS w", "-")
			return err
		}, `SELECT person_id, COALESCE(ward, $1) AS w` + strings.TrimPrefix(cols, `SELECT "person_id", "hosp", "ward", "days", "left_at"`) + `("left_at") DESC NULLS LAST, "hosp" DESC` + from + ` WHERE (("ward" = $2))` + end + ` ORDER BY "left_at" DESC`, []any{"-", "w"}},
		{"a total", func() error { _, err := last.Get[int64](ctx, "COALESCE(SUM(days), ?)", 0); return err }, `SELECT COALESCE(SUM(days), $1)` + strings.TrimPrefix(cols, `SELECT "person_id", "hosp", "ward", "days", "left_at"`) + `("left_at") DESC NULLS LAST, "hosp" DESC` + from + end + ` LIMIT 2`, []any{0}},
		{"As", func() error {
			_, err := db.From[joinPerson]().As("p").Where("p.active").FirstPer("p.hosp").OrderBy("p.id DESC").All(ctx)
			return err
		}, `SELECT "p"."id", "p"."name", "p"."hosp", "p"."active", "p"."born" FROM "app"."persons" AS "p" WHERE "p"."id" IN (SELECT "id" FROM (SELECT "p"."id", ROW_NUMBER() OVER (PARTITION BY "p"."hosp" ORDER BY "p"."id" DESC) AS orm_rank FROM "app"."persons" AS "p" WHERE ((p.active))) AS orm_first WHERE orm_rank = 1) ORDER BY "p"."id" DESC`, nil},
		{"a join", into(joined.FirstPer("p.id").OrderBy("s.left_at DESC").OrderExpr("s.days = ? NULLS FIRST", 3).Limit(5), "p.name, COALESCE(s.ward, ?) AS ward", "-"),
			`SELECT "name", "ward" FROM (SELECT p.name, COALESCE(s.ward, $1) AS ward, "s"."left_at" AS orm_1, (s.days = $2) AS orm_2, "p"."id" AS orm_3, "s"."person_id" AS orm_4, "s"."hosp" AS orm_5, ROW_NUMBER() OVER (PARTITION BY "p"."id" ORDER BY ("s"."left_at") DESC NULLS LAST, (s.days = $3) NULLS FIRST, "s"."person_id", "s"."hosp") AS orm_rank FROM "app"."persons" AS "p" JOIN "stays" AS "s" ON ((s.person_id = p.id AND s.hosp = $4)) WHERE ((p.active))) AS orm_first WHERE orm_rank = 1 ORDER BY "orm_1" DESC, (orm_2) NULLS FIRST, "orm_3", "orm_4", "orm_5" LIMIT $5`, []any{"-", 3, 3, "h", 5}},
		{"All of a join", func() error { _, err := joined.FirstPer("p.hosp").OrderBy("s.days").All(ctx); return err },
			`SELECT "id", "name", "hosp", "active", "born" FROM (SELECT "p"."id", "p"."name", "p"."hosp", "p"."active", "p"."born", "s"."days" AS orm_1, ROW_NUMBER() OVER (PARTITION BY "p"."hosp" ORDER BY "s"."days", "p"."id", "s"."person_id", "s"."hosp") AS orm_rank FROM "app"."persons" AS "p" JOIN "stays" AS "s" ON ((s.person_id = p.id AND s.hosp = $1)) WHERE ((p.active))) AS orm_first WHERE orm_rank = 1 ORDER BY "orm_1"`, []any{"h"}},
		{"the key of a LeftJoin that is missing", func() error {
			_, err := db.From[joinPerson]().As("p").LeftJoin[joinStay]("s", "s.person_id = p.id").FirstPer("p.id").OrderBy("s.hosp DESC").Select[map[string]any](ctx, "s.hosp")
			return err
		}, `SELECT "hosp" FROM (SELECT s.hosp, "s"."hosp" AS orm_1, ROW_NUMBER() OVER (PARTITION BY "p"."id" ORDER BY ("s"."hosp") DESC NULLS LAST, ("s"."person_id") DESC NULLS LAST) AS orm_rank FROM "app"."persons" AS "p" LEFT JOIN "stays" AS "s" ON ((s.person_id = p.id))) AS orm_first WHERE orm_rank = 1 ORDER BY "orm_1" DESC`, nil},
		{"the key of a LeftJoin", func() error {
			_, err := db.From[joinPerson]().As("p").LeftJoin[joinStay]("s", "s.person_id = p.id").FirstPer("p.id").OrderBy("s.hosp DESC").Count(ctx)
			return err
		}, `SELECT COUNT(*) FROM (SELECT 1 AS n FROM "app"."persons" AS "p" LEFT JOIN "stays" AS "s" ON ((s.person_id = p.id)) GROUP BY "p"."id") AS orm_first`, nil},
	} {
		c.query = ""
		if err := tt.run(); err != nil && err.Error() != "captured" {
			t.Errorf("%s: %v", tt.what, err)
			continue
		}
		if c.query != tt.want || !reflect.DeepEqual(append([]any{}, c.args...), append([]any{}, tt.args...)) {
			t.Errorf("%s:\n got %s %v\nwant %s %v", tt.what, c.query, c.args, tt.want, tt.args)
		}
	}
}

func TestFirstPerNulls(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		d         Dialect
		asc, desc string
	}{
		{Postgres, `"left_at"`, `("left_at") DESC NULLS LAST`},
		{SQLite, "(`left_at`) NULLS LAST", "`left_at` DESC"},
		{MySQL, "((`left_at`) IS NULL), `left_at`", "`left_at` DESC"},
		{MariaDB, "((`left_at`) IS NULL), `left_at`", "`left_at` DESC"},
	} {
		for desc, want := range map[bool]string{false: tt.asc, true: tt.desc} {
			c := &captured{}
			q := New(c, tt.d).From[joinStay]().FirstPer("person_id")
			if desc {
				q = q.OrderBy("left_at DESC")
			} else {
				q = q.OrderBy("left_at")
			}
			_, _ = q.All(ctx)
			if !strings.Contains(c.query, "ORDER BY "+want+", ") {
				t.Errorf("%s, descending %v: %s", tt.d, desc, c.query)
			}
		}
	}
	c := &captured{}
	_, _ = New(c, MariaDB).From[joinStay]().FirstPer("person_id").Sort(Sort("", "ward").Thai("ward")).All(ctx)
	if !strings.Contains(c.query, "ORDER BY ((`ward`) IS NULL), CONVERT(`ward`") {
		t.Error(c.query)
	}
}

func TestFirstPerRefused(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	stays := db.From[joinStay]()
	last := stays.FirstPer("person_id").OrderBy("left_at DESC")
	joined := db.From[joinPerson]().As("p").LeftJoin[joinStay]("s", "s.person_id = p.id")
	first := joined.FirstPer("p.id").OrderBy("s.left_at DESC")
	all := func(q Table[joinStay]) error { _, err := q.All(ctx); return err }
	into := func(q Table[joinPerson], columns constSQL) error {
		_, err := q.Select[map[string]any](ctx, columns)
		return err
	}
	k := CursorPage[joinStay](Sort("", "days"), "")
	for what, tt := range map[string]struct {
		err  error
		want string
	}{
		"no OrderBy":              {all(stays.FirstPer("person_id")), "needs an OrderBy"},
		"no OrderBy, Count":       {func() error { _, err := stays.FirstPer("person_id").Count(ctx); return err }(), "needs an OrderBy"},
		"no OrderBy, Exists":      {func() error { _, err := stays.FirstPer("person_id").Exists(ctx); return err }(), "needs an OrderBy"},
		"no OrderBy, Page":        {func() error { _, _, err := stays.FirstPer("person_id").Page(ctx, 1, 5); return err }(), "needs an OrderBy"},
		"only its own column":     {all(stays.FirstPer("person_id").OrderBy("person_id")), "a column besides its own"},
		"its own and a limit":     {all(stays.FirstPer("person_id").OrderBy("person_id").Limit(3)), "a column besides its own"},
		"a misspelt column":       {all(stays.FirstPer("persn_id").OrderBy("days")), "not a column"},
		"an expression":           {all(stays.FirstPer("LEFT(ward, 1)").OrderBy("days")), "not a column"},
		"nothing":                 {all(stays.FirstPer("").OrderBy("days")), "not a column"},
		"a misspelt order":        {all(stays.FirstPer("person_id").OrderBy("dys")), "not a column"},
		"an expression to sort":   {all(stays.FirstPer("person_id").OrderBy("days + 0")), "OrderExpr"},
		"twice":                   {all(last.FirstPer("ward")), "already"},
		"after GroupBy":           {all(stays.GroupBy("ward").FirstPer("person_id")), "GroupBy"},
		"after GroupBy of a name": {all(stays.GroupBy("year").FirstPer("person_id")), "GroupBy"},
		"before GroupBy":          {all(last.GroupBy("ward")), "does not go with FirstPer"},
		"Having":                  {all(last.Having("COUNT(*) > 1")), "Having"},
		"ForUpdate":               {all(last.ForUpdate()), "ForUpdate"},
		"CursorPage":              {all(stays.FirstPer("person_id").Sort(k.Order())), "CursorPage"},
		"Offset":                  {all(last.Offset(3)), "Offset needs a Limit"},
		"Offset and Select":       {func() error { _, err := last.Offset(3).Select[string](ctx, "ward"); return err }(), "Offset needs a Limit"},
		"Limit and Count":         {func() error { _, err := last.Limit(3).Count(ctx); return err }(), "takes no Limit"},
		"Limit and Page":          {func() error { _, _, err := last.Limit(3).Page(ctx, 1, 5); return err }(), "takes no Limit"},
		"page 0":                  {func() error { _, _, err := last.Page(ctx, 0, 5); return err }(), "counts pages from 1"},
		"Limit and One":           {func() error { _, err := last.Limit(3).One(ctx); return err }(), "takes no Limit"},
		"One without a condition": {func() error { _, err := last.One(ctx); return err }(), ErrNoCondition.Error()},
		"Limit and Get":           {func() error { _, err := last.Limit(3).Get[int64](ctx, "days"); return err }(), "takes no other Limit"},
		"Update":                  {func() error { _, err := last.Eq("ward", "w").Update(ctx, map[string]any{"days": 1}); return err }(), "FirstPer only reads"},
		"Delete":                  {func() error { _, err := last.Eq("ward", "w").Delete(ctx); return err }(), "FirstPer only reads"},
		"Insert":                  {last.Insert(ctx, &joinStay{PersonID: 1, Hosp: "h"}), "FirstPer only reads"},
		"a condition of no type":  {all(last.Eq("days", "x")), "convert the value"},
		"Join after it":           {into(db.From[joinPerson]().As("p").FirstPer("p.hosp").Join[joinStay]("s", "s.person_id = p.id").OrderBy("p.id"), "p.id"), "goes before"},
		"a column of two tables":  {into(joined.FirstPer("hosp").OrderBy("days"), "p.id"), "more than one table"},
		"no name":                 {into(first, "p.id, COALESCE(s.ward, '-')"), "needs a name"},
		"*":                       {into(first, "p.*"), "needs a name"},
		"one name twice":          {into(first, "p.id, s.hosp, p.hosp"), "name of its own"},
		"a name of ours":          {into(first, "p.id AS orm_1"), "name of its own"},
		"a total of a join":       {into(first, "COUNT(*) AS n"), "whole query"},
		"DISTINCT of a join":      {into(first, "DISTINCT p.id"), "whole query"},
		"a window of a join":      {into(first, "p.id, COUNT(*) OVER (PARTITION BY p.hosp) AS n"), "whole query"},
		"a NULL of a join":        {func() error { _, err := first.Select[struct{ Ward string }](ctx, "s.ward"); return err }(), "cannot hold"},
		"T missing in a row": {func() error {
			_, err := db.From[joinPerson]().As("p").RightJoin[joinStay]("s", "s.person_id = p.id").FirstPer("p.id").OrderBy("s.days").All(ctx)
			return err
		}(), errJoinRight.Error()},
		"a total and a column": {func() error { _, err := last.Select[map[string]any](ctx, "ward, COUNT(*) AS n"); return err }(), "many values"},
		"soft delete":          {func() error { _, err := db.From[joinGone]().FirstPer("deleted_at").OrderBy("id").All(ctx); return err }(), "soft delete"},
		"no From":              {all(Table[joinStay]{}.FirstPer("ward").OrderBy("days")), errNoFrom.Error()},
	} {
		if tt.err == nil || tt.err.Error() == "captured" || !strings.Contains(tt.err.Error(), tt.want) {
			t.Errorf("%s: %v", what, tt.err)
		}
	}
	if c.query != "" {
		t.Error("sent:", c.query)
	}
	if err := all(stays.FirstPer("person_id").OrderBy("days").Filter(Filter{conds: []cond{{after: &afterRow{}}}})); err == nil || !strings.Contains(err.Error(), "CursorPage") {
		t.Error("After:", err)
	}
}

func TestGroupByName(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	q := db.From[joinStay]()
	into := func(q Table[joinStay], columns constSQL, args ...any) func() error {
		return func() error { _, err := q.Select[map[string]any](ctx, columns, args...); return err }
	}
	for _, tt := range []struct {
		what string
		run  func() error
		want string
		args []any
	}{
		{"an expression", into(q.GroupBy("w").OrderBy("w"), "LEFT(ward, ?) AS w, COUNT(*) AS n", 2), `SELECT LEFT(ward, $1) AS w, COUNT(*) AS n FROM "stays" GROUP BY 1 ORDER BY "w"`, []any{2}},
		{"with a column", into(q.GroupBy("hosp, w").Having("COUNT(*) > ?", 3), "COUNT(*) AS n, LEFT(ward, 1) AS w"), `SELECT "hosp", COUNT(*) AS n, LEFT(ward, 1) AS w FROM "stays" GROUP BY "hosp", 3 HAVING ((COUNT(*) > $1))`, []any{3}},
		{"a column that is written", into(q.GroupBy("w, hosp"), "hosp, LEFT(ward, 1) AS w, SUM(days) AS n"), `SELECT hosp, LEFT(ward, 1) AS w, SUM(days) AS n FROM "stays" GROUP BY "hosp", 2`, nil},
		{"two calls", into(q.GroupBy("y").GroupBy("w"), "LEFT(ward, 1) AS w, days + 1 AS Y"), `SELECT LEFT(ward, 1) AS w, days + 1 AS Y FROM "stays" GROUP BY 1, 2`, nil},
		{"Limit without OrderBy", into(q.GroupBy("w").Limit(9), "LEFT(ward, 1) AS w, COUNT(*) AS n"), `SELECT LEFT(ward, 1) AS w, COUNT(*) AS n FROM "stays" GROUP BY 1 ORDER BY "w" LIMIT $1`, []any{9}},
		{"Limit", into(q.GroupBy("w").OrderBy("n DESC").Limit(9), "LEFT(ward, 1) AS w, COUNT(*) AS n"), `SELECT LEFT(ward, 1) AS w, COUNT(*) AS n FROM "stays" GROUP BY 1 ORDER BY "n" DESC, "w" DESC LIMIT $1`, []any{9}},
		{"Limit and its name", into(q.GroupBy("w").OrderBy("w").Limit(9), "LEFT(ward, 1) AS w, COUNT(*) AS n"), `SELECT LEFT(ward, 1) AS w, COUNT(*) AS n FROM "stays" GROUP BY 1 ORDER BY "w" LIMIT $1`, []any{9}},
		{"Group", into(q.Group(GroupBy("w", "w", "hosp")), "LEFT(ward, 1) AS w, COUNT(*) AS n"), `SELECT LEFT(ward, 1) AS w, COUNT(*) AS n FROM "stays" GROUP BY 1`, nil},
		{"a join", func() error {
			_, err := db.From[joinPerson]().As("p").Join[joinStay]("s", "s.person_id = p.id").GroupBy("w, p.hosp").Select[map[string]any](ctx, "LEFT(s.ward, 1) AS w, COUNT(*) AS n")
			return err
		}, `SELECT "p"."hosp", LEFT(s.ward, 1) AS w, COUNT(*) AS n FROM "app"."persons" AS "p" JOIN "stays" AS "s" ON ((s.person_id = p.id)) GROUP BY "p"."hosp", 2`, nil},
	} {
		c.query = ""
		if err := tt.run(); err != nil && err.Error() != "captured" {
			t.Errorf("%s: %v", tt.what, err)
			continue
		}
		if c.query != tt.want || !reflect.DeepEqual(append([]any{}, c.args...), append([]any{}, tt.args...)) {
			t.Errorf("%s:\n got %s %v\nwant %s %v", tt.what, c.query, c.args, tt.want, tt.args)
		}
	}
	c.query = ""
	for what, tt := range map[string]struct {
		run  func() error
		want string
	}{
		"not given":                 {into(q.GroupBy("year"), "COUNT(*) AS n"), "no expression that name"},
		"no columns":                {into(q.GroupBy("year"), ""), "no expression that name"},
		"misspelt":                  {into(q.GroupBy("wrd"), "ward, COUNT(*) AS n"), "no expression that name"},
		"a total":                   {into(q.GroupBy("n"), "COUNT(*) AS n"), "has a total or OVER"},
		"a window":                  {into(q.GroupBy("w"), "RANK() OVER (ORDER BY hosp) AS w, COUNT(*) AS n"), "has a total or OVER"},
		"twice":                     {into(q.GroupBy("w"), "LEFT(ward, 1) AS w, days AS W, COUNT(*) AS n"), "two columns"},
		"* before it":               {into(q.GroupBy("w"), "*, LEFT(ward, 1) AS w"), "name the columns"},
		"* by the key":              {into(q.GroupBy("person_id, hosp, w"), "*, LEFT(ward, 1) AS w"), "name the columns"},
		"a name with a table":       {into(q.GroupBy("stays.year"), "days AS year"), "not a column of"},
		"its column outside":        {into(q.GroupBy("w"), "LEFT(ward, 1) AS w, ward, COUNT(*) AS n"), "ward has many values"},
		"its column in a total":     {into(q.GroupBy("w").OrderBy("ward"), "LEFT(ward, 1) AS w, MAX(ward) AS m"), "cannot sort by"},
		"a column in Having":        {into(q.GroupBy("w").Having("ward = ?", "x"), "LEFT(ward, 1) AS w"), "many values in a group"},
		"DISTINCT":                  {into(q.GroupBy("w"), "DISTINCT LEFT(ward, 1) AS w"), "DISTINCT"},
		"a lock":                    {into(q.GroupBy("w").ForUpdate(), "LEFT(ward, 1) AS w"), "lock"},
		"All":                       {func() error { _, err := q.GroupBy("w").All(ctx); return err }, errGrouped.Error()},
		"Count":                     {func() error { _, err := q.GroupBy("w").Count(ctx); return err }, errGrouped.Error()},
		"Delete":                    {func() error { _, err := q.Eq("ward", "x").GroupBy("w").Delete(ctx); return err }, errGrouped.Error()},
		"an expression":             {into(q.GroupBy("LEFT(ward, 1)"), "COUNT(*) AS n"), "AS year"},
		"OrderBy a misspelt column": {into(q.GroupBy("w").OrderBy("nn"), "LEFT(ward, 1) AS w, COUNT(*) AS n"), "cannot sort by"},
		"OrderBy an expression":     {into(q.OrderBy("days + 0 DESC"), "ward"), "OrderExpr"},
		"Join after it":             {into(q.GroupBy("w").Join[joinPerson]("p", "p.id = stays.person_id"), "LEFT(ward, 1) AS w"), "goes before"},
	} {
		if err := tt.run(); err == nil || err.Error() == "captured" || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v", what, err)
		}
	}
	if c.query != "" {
		t.Error("sent:", c.query)
	}
}
