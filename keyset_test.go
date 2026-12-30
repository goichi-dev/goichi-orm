package orm

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
)

type pageRow struct {
	ID    int64
	Name  string
	Nick  *string
	Seen  time.Time
	Score float64
	Kind  string `orm:"enum=a b"`
}

func (pageRow) TableName() string { return "page_rows" }

func pageSQL(t *testing.T, d Dialect, p Pages[pageRow]) (string, []any) {
	t.Helper()
	q, out, err := bindIn(d, "SELECT * FROM page_rows WHERE ? ORDER BY ?", []any{p.After(), p.Order()}, false)
	if err != nil {
		t.Fatal(err)
	}
	return q, out
}

func TestKeysetSQL(t *testing.T) {
	nick := "n"
	row := []pageRow{{ID: 7, Name: "สมชาย", Nick: &nick}}
	next := func(o Order, rows []pageRow) string {
		t.Helper()
		c, err := CursorPage[pageRow](o, "").Next(rows, 1)
		if err != nil || c == "" {
			t.Fatalf("got %q %v", c, err)
		}
		return c
	}
	for _, c := range []struct {
		d    Dialect
		sort Order
		row  []pageRow
		want string
		args int
	}{
		{Postgres, Sort("id", "id"), row, `WHERE (("id" > $1)) ORDER BY "id"`, 1},
		{Postgres, Sort("-name", "name"), row, `WHERE (("name" <= $1 AND ("name" < $2 OR ("name" = $3 AND ("id" < $4))))) ORDER BY "name" DESC, "id" DESC`, 4},
		{MySQL, Sort("name", "name"), row, "WHERE ((`name` >= ? AND (`name` > ? OR (`name` = ? AND (`id` > ?))))) ORDER BY `name`, `id`", 4},
		{Postgres, Sort("nick", "nick"), row, `WHERE ((("nick" > $1 OR "nick" IS NULL) OR ("nick" = $2 AND ("id" > $3)))) ORDER BY "nick", "id"`, 3},
		{Postgres, Sort("nick", "nick"), []pageRow{{ID: 7}}, `WHERE (("nick" IS NULL AND ("id" > $1))) ORDER BY "nick", "id"`, 1},
		{MySQL, Sort("nick", "nick"), []pageRow{{ID: 7}}, "WHERE ((`nick` IS NOT NULL OR (`nick` IS NULL AND (`id` > ?)))) ORDER BY `nick`, `id`", 1},
	} {
		q, out := pageSQL(t, c.d, CursorPage[pageRow](c.sort, next(c.sort, c.row)))
		if !strings.HasSuffix(q, c.want) || len(out) != c.args {
			t.Errorf("%s: got\n%s %v\nwant\n%s", c.d, q, out, c.want)
		}
	}
	if q, _ := pageSQL(t, Postgres, CursorPage[pageRow](Sort("", "name"), "")); !strings.HasSuffix(q, `WHERE (1 = 1) ORDER BY "name", "id"`) {
		t.Errorf("first page: %s", q)
	}
	p := CursorPage[pageRow](Sort("", "id"), "")
	if c, err := p.Next(nil, 5); c != "" || err != nil {
		t.Errorf("last page: %q %v", c, err)
	}
	if _, err := p.Next(row, 0); err == nil {
		t.Error("limit 0 passed")
	}
	if _, _, err := bindIn(MySQL, "SELECT * FROM t WHERE ?", []any{CursorPage[pageRow](Sort("", "kind"), next(Sort("", "kind"), row)).After()}, false); err == nil {
		t.Error("an ENUM on MySQL passed")
	}
}

func TestKeysetRefusesCursors(t *testing.T) {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	sort := Sort("name,seen", "name", "seen")
	good := enc(`["name,seen,id","a","2026-12-22T10:00:00Z",7]`)
	if err := CursorPage[pageRow](sort, good).Order().err; err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{
		"x", "%%%", good[:len(good)-4], good + "=", good + "\n", strings.Repeat("A", maxCursor+1),
		enc(`null`), enc(`{}`), enc(`[]`),
		enc(`["name,seen","a","2026-12-22T10:00:00Z"]`),
		enc(`["-name,seen,id","a","2026-12-22T10:00:00Z",7]`),
		enc(`["name,seen,id","a","2026-12-22T10:00:00Z","7 OR 1=1"]`),
		enc(`["name,seen,id","a","2026-12-22T10:00:00Z",7.5]`),
		enc(`["name,seen,id","a","2026-12-22T10:00:00Z",99999999999999999999]`),
		enc(`["name,seen,id","a","2026-12-22T10:00:00Z",null]`),
		enc(`["name,seen,id",null,"2026-12-22T10:00:00Z",7]`),
		enc(`["name,seen,id",["a"],"2026-12-22T10:00:00Z",7]`),
		enc(`["name,seen,id","a\u0000","2026-12-22T10:00:00Z",7]`),
		enc(`["name,seen,id","a","0000-12-22T10:00:00Z",7]`),
		enc(`["name,seen,id","a","2026-12-22T10:00:00Z",7,8]`),
		enc(`["name,seen,id","a","2026-12-22T10:00:00Z",7] `) + "AA",
	} {
		p := CursorPage[pageRow](sort, c)
		_, _, err := bindIn(Postgres, "SELECT 1 WHERE ?", []any{p.After()}, false)
		_, nerr := p.Next(nil, 1)
		if !errors.Is(err, ErrCursor) || !errors.Is(nerr, ErrCursor) {
			t.Errorf("%.60q: got %v %v", c, err, nerr)
		}
	}
	inject := `x' OR '1'='1`
	q, out := pageSQL(t, Postgres, CursorPage[pageRow](sort, enc(`["name,seen,id","`+inject+`","2026-12-22T10:00:00Z",7]`)))
	if strings.Contains(q, "OR '1'") || out[0] != inject {
		t.Errorf("got %s %v", q, out)
	}
}

type pageNoTable struct {
	ID   int64
	Name string
}

func TestKeysetMistakes(t *testing.T) {
	if err := CursorPage[pageRow](Sort("", "score"), "").err; err == nil {
		t.Error("a float passed")
	}
	if err := CursorPage[pageRow](Sort("", "name"), "", "nick").err; err == nil {
		t.Error("a NULL-able key passed")
	}
	if err := CursorPage[pageRow](Sort("", "other"), "").err; err == nil {
		t.Error("a column without a field passed")
	}
	if err := CursorPage[pageRow](Sort("bad", "name"), "").err; !errors.Is(err, ErrSort) {
		t.Errorf("got %v", err)
	}
	if err := CursorPage[pageNoTable](Sort("", "name"), "").err; err == nil {
		t.Error("no key and no table passed")
	}
	if p := CursorPage[pageNoTable](Sort("", "p.name"), "", "p.id"); p.err != nil || p.order.signature() != "p.name,p.id" {
		t.Errorf("got %v %s", p.err, p.order.signature())
	}
	if err := CursorPage[int](Sort("", "name"), "", "id").err; err == nil {
		t.Error("a scalar passed")
	}
	if _, err := bindErr(CursorPage[pageRow](Sort("", "name"), "").After()); !errors.Is(err, ErrNoCondition) {
		t.Errorf("an empty After in a DELETE: %v", err)
	}
}

func bindErr(f Filter) (string, error) {
	return "", checkFilters("DELETE FROM t WHERE ?", []any{f}, true)
}

func FuzzKeysetCursor(f *testing.F) {
	for _, s := range []string{`["name,seen,id","a","2026-12-22T10:00:00Z",7]`, `["nick,id",null,1]`, `[]`} {
		f.Add(base64.RawURLEncoding.EncodeToString([]byte(s)))
	}
	f.Fuzz(func(t *testing.T, cursor string) {
		for _, o := range []Order{Sort("name,seen", "name", "seen"), Sort("nick", "nick")} {
			p := CursorPage[pageRow](o, cursor)
			for _, d := range []Dialect{Postgres, MySQL, MariaDB} {
				q, out, err := bindIn(d, "SELECT 1 WHERE ?", []any{p.After()}, false)
				if err != nil {
					if !errors.Is(err, ErrCursor) {
						t.Fatal(err)
					}
					continue
				}
				if strings.ContainsAny(q, "';-\\#/*") {
					t.Fatalf("%q in %s %v", cursor, q, out)
				}
			}
		}
	})
}

func TestListAfterNeedsItsOrder(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	db := New(c, Postgres)
	cursor, err := CursorPage[listRow](Sort("name", "name"), "").Next([]listRow{{ID: 1, Name: "a"}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	p := CursorPage[listRow](Sort("name", "name"), cursor)
	list := func(o Order, limit int) error {
		_, err := List[listRow](ctx, db, o, limit, Where("ok"), p.After())
		return err
	}
	for what, o := range map[string]Order{"the Sort": Sort("name", "name"), "another": Sort("score", "score"), "descending": Sort("-name,-id", "name", "id"), "Thai": Sort("name,id", "name", "id").Thai("name"), "one before": Sort("score,name,id", "score", "name", "id")} {
		if err := list(o, 5); !errors.Is(err, errAfterOrder) {
			t.Errorf("%s: %v", what, err)
		}
	}
	if _, _, err := ListPage[listRow](ctx, db, Sort("score", "score"), 1, 5, p.After()); !errors.Is(err, errAfterOrder) {
		t.Errorf("ListPage: %v", err)
	}
	for what, err := range map[string]error{"its Order": list(p.Order(), 5), "the same terms": list(Sort("name,id,score", "name", "id", "score"), 5), "no limit": list(Sort("score", "score"), NoLimit)} {
		if err == nil || err.Error() != "captured" {
			t.Errorf("%s: %v", what, err)
		}
	}
}
