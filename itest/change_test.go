package itest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"

	orm "github.com/goichi-dev/goichi-orm"
)

type changeOrder struct {
	ID    int64  `orm:"pk"`
	Hosp  string `orm:"size=5"`
	Ward  string `orm:"size=10"`
	Code  string `orm:"size=10"`
	Price int64
}

func (changeOrder) TableName() string { return "orm_c_orders" }

type changePrice struct {
	ID    int64  `orm:"pk"`
	Code  string `orm:"size=10"`
	Price int64
}

func (changePrice) TableName() string { return "orm_c_prices" }

func changeRows(t *testing.T, db *orm.DB) {
	t.Helper()
	ctx := context.Background()
	dropAll(t, db, "orm_c_orders", "orm_c_prices")
	if err := orm.AutoMigrate(ctx, db, changeOrder{}, changePrice{}); err != nil {
		t.Fatal(err)
	}
	if err := orm.InsertAll(ctx, db, []changeOrder{
		{Hosp: "10001", Ward: "er", Code: "a", Price: 1}, {Hosp: "10001", Ward: "opd", Code: "b", Price: 2},
		{Hosp: "10002", Ward: "er", Code: "a", Price: 3}, {Hosp: "10001", Ward: "opd", Code: "none", Price: 4},
	}); err != nil {
		t.Fatal(err)
	}
	if err := orm.InsertAll(ctx, db, []changePrice{{Code: "a", Price: 10}, {Code: "b", Price: 20}}); err != nil {
		t.Fatal(err)
	}
}

func TestChangeThroughAnotherTable(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		var where, none orm.Filter
		where.Where("o.hosp = ?", "10001")
		prices := func(what string, want ...int64) {
			t.Helper()
			got, err := orm.Select[int64](ctx, db, "SELECT price FROM orm_c_orders ORDER BY price")
			if err != nil || !slices.Equal(got, want) {
				t.Errorf("%s: got %v %v, want %v", what, got, err, want)
			}
		}
		run := func(what string, want int64, pg, my string, args ...any) {
			t.Helper()
			q := pg
			if !isPostgres(d) && my != "" {
				q = my
			}
			res, err := db.Exec(ctx, orm.Unsafe(q), args...)
			if err != nil {
				t.Fatalf("%s: %v", what, err)
			}
			if n, err := res.RowsAffected(); err != nil || n != want {
				t.Errorf("%s: %d rows %v, want %d", what, n, err, want)
			}
		}

		changeRows(t, db)
		run("update", 2, "UPDATE orm_c_orders o SET price = p.price FROM orm_c_prices p WHERE p.code = o.code AND ?",
			"UPDATE orm_c_orders o JOIN orm_c_prices p ON p.code = o.code SET o.price = p.price WHERE ?", where)
		prices("update", 3, 4, 10, 20)
		run("delete", 2, "DELETE FROM orm_c_orders o USING orm_c_prices p WHERE p.code = o.code AND ?",
			"DELETE o FROM orm_c_orders o JOIN orm_c_prices p ON p.code = o.code WHERE ?", where)
		prices("delete", 3, 4)

		changeRows(t, db)
		const update = `UPDATE orm_c_orders o SET price = (SELECT p.price FROM orm_c_prices p WHERE p.code = o.code)
			WHERE o.code IN (SELECT code FROM orm_c_prices) AND ?`
		run("update by subquery", 2, update, "", where)
		prices("update by subquery", 3, 4, 10, 20)
		if err := orm.Insert(ctx, db, &changePrice{Code: "a", Price: 99}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, update, where); err == nil {
			t.Error("two prices for one order: one was taken without an error")
		}
		prices("two prices", 3, 4, 10, 20)
		run("delete by subquery", 1, "DELETE FROM orm_c_orders WHERE hosp = ? AND code NOT IN (SELECT code FROM orm_c_prices)", "", "10001")
		prices("delete by subquery", 3, 10, 20)

		for _, q := range []string{
			"UPDATE orm_c_orders o SET price = 0 WHERE ?",
			"UPDATE orm_c_orders o JOIN orm_c_prices p ON p.code = o.code SET o.price = 0 WHERE ?",
			"DELETE o FROM orm_c_orders o JOIN orm_c_prices p ON p.code = o.code WHERE ?",
			"DELETE FROM orm_c_orders o USING orm_c_prices p WHERE p.code = o.code AND ?",
		} {
			if _, err := db.Exec(ctx, orm.Unsafe(q), none); !errors.Is(err, orm.ErrNoCondition) {
				t.Errorf("%s with an empty Filter: %v", q, err)
			}
		}
		prices("empty filters", 3, 10, 20)
	})
}

type subtotal struct {
	Hosp, Ward *string
	Total      int64
}

func TestRollup(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		changeRows(t, db)
		group := "GROUP BY hosp, ward WITH ROLLUP"
		if isPostgres(d) {
			group = "GROUP BY ROLLUP (hosp, ward)"
		}
		var where orm.Filter
		where.Where("price > ?", 0)
		rows, err := orm.Select[subtotal](ctx, db, orm.Unsafe("SELECT hosp, ward, total FROM (SELECT hosp, ward, SUM(price) AS total FROM orm_c_orders WHERE ? "+group+
			") x ORDER BY CASE WHEN hosp IS NULL THEN 1 ELSE 0 END, hosp, CASE WHEN ward IS NULL THEN 1 ELSE 0 END, ward"), where)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		text := func(s *string) string {
			if s == nil {
				return "*"
			}
			return *s
		}
		var totals []int64
		for _, r := range rows {
			got = append(got, text(r.Hosp)+"/"+text(r.Ward))
			totals = append(totals, r.Total)
		}
		if !slices.Equal(got, []string{"10001/er", "10001/opd", "10001/*", "10002/er", "10002/*", "*/*"}) || !slices.Equal(totals, []int64{1, 6, 7, 3, 3, 10}) {
			t.Errorf("got %q %v", got, totals)
		}
		if _, err := orm.Select[string](ctx, db, orm.Unsafe("SELECT ward FROM orm_c_orders "+group)); err == nil {
			t.Error("the NULL of a total went into a string")
		}
	})
}

type wardDoc struct {
	Ward string   `json:"ward,omitempty"`
	Age  int      `json:"age"`
	Tags []string `json:"tags"`
}

type changeDoc struct {
	ID   int64  `orm:"pk"`
	Name string `orm:"size=10"`
	Doc  orm.JSON[wardDoc]
}

func (changeDoc) TableName() string { return "orm_c_docs" }

func TestJSONInSQL(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		dropAll(t, db, "orm_c_docs")
		if err := orm.AutoMigrate(ctx, db, changeDoc{}); err != nil {
			t.Fatal(err)
		}
		if err := orm.InsertAll(ctx, db, []changeDoc{
			{Name: "a", Doc: orm.NewJSON(wardDoc{"er", 9, []string{"แพ้ยา", "x"}})},
			{Name: "b", Doc: orm.NewJSON(wardDoc{"opd", 60, []string{"x"}})},
			{Name: "c", Doc: orm.NewJSON(wardDoc{"", 18, []string{}})},
		}); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			what, pg, my string
			arg          any
			want         []string
		}{
			{"holds", "doc @> ?", "JSON_CONTAINS(doc, ?)", `{"ward":"er"}`, []string{"a"}},
			{"holds a NewJSON", "doc @> ?", "JSON_CONTAINS(doc, ?)", orm.NewJSON(map[string]string{"ward": "opd"}), []string{"b"}},
			{"has the key", "doc ?? ?", "JSON_CONTAINS_PATH(doc, 'one', CONCAT('$.', ?))", "ward", []string{"a", "b"}},
			{"value is", "doc ->> 'ward' = ?", "JSON_UNQUOTE(JSON_EXTRACT(doc, '$.ward')) = ?", "er", []string{"a"}},
			{"value is one of", "doc ->> 'ward' IN (?)", "JSON_UNQUOTE(JSON_EXTRACT(doc, '$.ward')) IN (?)", []string{"er", "opd"}, []string{"a", "b"}},
			{"number", "(doc ->> 'age')::int > ?", "CAST(JSON_UNQUOTE(JSON_EXTRACT(doc, '$.age')) AS SIGNED) > ?", 10, []string{"b", "c"}},
			{"list holds", "doc -> 'tags' ?? ?", "JSON_CONTAINS(doc, JSON_QUOTE(?), '$.tags')", "แพ้ยา", []string{"a"}},
		} {
			cond := c.pg
			if !isPostgres(d) {
				cond = c.my
			}
			got, err := orm.Select[string](ctx, db, orm.Unsafe("SELECT name FROM orm_c_docs WHERE "+cond+" ORDER BY name"), c.arg)
			if err != nil || !slices.Equal(got, c.want) {
				t.Errorf("%s: got %q %v, want %q", c.what, got, err, c.want)
			}
		}

		set, remove := "UPDATE orm_c_docs SET doc = JSONB_SET(doc, '{ward}', TO_JSONB(?::text)) WHERE name = ?", "UPDATE orm_c_docs SET doc = doc - 'ward' WHERE name = ?"
		if !isPostgres(d) {
			set, remove = "UPDATE orm_c_docs SET doc = JSON_SET(doc, '$.ward', ?) WHERE name = ?", "UPDATE orm_c_docs SET doc = JSON_REMOVE(doc, '$.ward') WHERE name = ?"
		}
		mustExec(t, db, set, `ไอซียู "2"`, "a")
		mustExec(t, db, set, "new", "c")
		mustExec(t, db, remove, "b")
		rows, err := orm.Select[changeDoc](ctx, db, "SELECT * FROM orm_c_docs ORDER BY name")
		if err != nil || len(rows) != 3 {
			t.Fatalf("got %+v %v", rows, err)
		}
		for i, want := range []wardDoc{{`ไอซียู "2"`, 9, []string{"แพ้ยา", "x"}}, {"", 60, []string{"x"}}, {"new", 18, []string{}}} {
			if got := rows[i].Doc.V; got.Ward != want.Ward || got.Age != want.Age || !slices.Equal(got.Tags, want.Tags) {
				t.Errorf("row %s: got %+v, want %+v", rows[i].Name, got, want)
			}
		}
		if !isPostgres(d) {
			mustExec(t, db, set, nil, "a")
			if n, err := orm.Get[int64](ctx, db, "SELECT COUNT(*) FROM orm_c_docs WHERE name = 'a' AND JSON_CONTAINS_PATH(doc, 'one', '$.age')"); err != nil || n != 1 {
				t.Errorf("JSON_SET to NULL lost the rest of the document: %d %v", n, err)
			}
			return
		}
		none, err := orm.Get[bool](ctx, db, "SELECT JSONB_SET(doc, '{ward}', TO_JSONB(?::text)) IS NULL FROM orm_c_docs WHERE name = 'a'", nil)
		if err != nil || !none {
			t.Errorf("JSONB_SET to NULL is no longer NULL: %v", err)
		}
		kept, err := orm.Get[string](ctx, db, "SELECT JSONB_SET(doc, '{ward}', COALESCE(TO_JSONB(?::text), 'null')) ->> 'age' FROM orm_c_docs WHERE name = 'a'", nil)
		if err != nil || kept != "9" {
			t.Errorf("JSONB_SET to a JSON null: got %q %v", kept, err)
		}
	})
}

type pickedTotal struct {
	Hosp, Ward, Code *string
	Orders           int64
	Income           int64
}

func TestGroupByWhatTheClientPicks(t *testing.T) {
	forEach(t, func(t *testing.T, sqlDB *sql.DB, d orm.Dialect) {
		ctx := context.Background()
		db := orm.New(sqlDB, d)
		changeRows(t, db)
		read := func(pick, sort string) ([]pickedTotal, error) {
			by := orm.GroupBy(pick, "hosp", "ward", "code")
			return orm.Select[pickedTotal](ctx, db, "SELECT ?, COUNT(*) AS orders, SUM(price) AS income FROM orm_c_orders GROUP BY ? ORDER BY ?",
				by, by, by.Sort(sort, "orders", "income"))
		}
		text := func(s *string) string {
			if s == nil {
				return "-"
			}
			return *s
		}
		for _, c := range []struct {
			pick, sort string
			want       []string
		}{
			{"", "", []string{"10001/-/-=7", "10002/-/-=3"}},
			{"ward", "-income", []string{"-/opd/-=6", "-/er/-=4"}},
			{"ward,hosp", "hosp,ward", []string{"10001/er/-=1", "10001/opd/-=6", "10002/er/-=3"}},
			{"hosp, ward, code", "-orders,-income", []string{"10001/opd/none=4", "10002/er/a=3", "10001/opd/b=2", "10001/er/a=1"}},
		} {
			rows, err := read(c.pick, c.sort)
			var got []string
			for _, r := range rows {
				got = append(got, fmt.Sprintf("%s/%s/%s=%d", text(r.Hosp), text(r.Ward), text(r.Code), r.Income))
			}
			if err != nil || !slices.Equal(got, c.want) {
				t.Errorf("%q by %q: got %q %v, want %q", c.pick, c.sort, got, err, c.want)
			}
		}
		if _, err := read("price", ""); !errors.Is(err, orm.ErrGroup) {
			t.Errorf("a column that is not listed: %v", err)
		}
		if _, err := read("ward", "hosp"); !errors.Is(err, orm.ErrSort) {
			t.Errorf("a sort by a column that was not picked: %v", err)
		}
		by := orm.GroupBy("ward", "hosp", "ward")
		maps, err := orm.Select[map[string]any](ctx, db, "SELECT ?, COUNT(*) AS n FROM orm_c_orders GROUP BY ? ORDER BY ?", by, by, by)
		if err != nil || len(maps) != 2 || len(maps[0]) != 2 || maps[0]["ward"] != "er" {
			t.Errorf("into maps: got %v %v", maps, err)
		}
		wards, err := orm.Select[string](ctx, db, "SELECT DISTINCT ? FROM orm_c_orders ORDER BY ?", by, by)
		if err != nil || !slices.Equal(wards, []string{"er", "opd"}) {
			t.Errorf("DISTINCT: got %q %v", wards, err)
		}
	})
}
