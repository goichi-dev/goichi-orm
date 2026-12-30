package orm

import (
	"context"
	"database/sql/driver"
	"math"
	"strings"
	"testing"
)

func TestSelectPageRefused(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	q := New(c, Postgres).From[listRow]()
	page := func(q Table[listRow], no, size int, columns constSQL, args ...any) func() error {
		return func() error { _, _, err := q.SelectPage[string](ctx, no, size, columns, args...); return err }
	}
	for what, tt := range map[string]struct {
		do   func() error
		want string
	}{
		"page 0":       {page(q, 0, 5, "name"), "from 1"},
		"size 0":       {page(q, 1, 0, "name"), "from 1"},
		"a huge page":  {page(q, math.MaxInt, 5, "name"), "from 1"},
		"Limit":        {page(q.Limit(3), 1, 5, "name"), "no Limit"},
		"Offset":       {page(q.Offset(3), 1, 5, "name"), "no Limit"},
		"a lock":       {page(q.ForUpdate(), 1, 5, "name"), "does not lock"},
		"a total":      {page(q, 1, 5, "MAX(name)"), "one row"},
		"no columns":   {page(q, 1, 5, ""), "needs the columns"},
		"a value less": {page(q, 1, 5, "COALESCE(name, ?)"), "0 values"},
		"no From":      {page(Table[listRow]{}, 1, 5, "name"), "From"},
	} {
		*c = captured{}
		if err := tt.do(); err == nil || !strings.Contains(err.Error(), tt.want) || c.query != "" {
			t.Errorf("%s: %v, ran %q", what, err, c.query)
		}
	}
}

func TestTotalOfAPage(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		page, rows int
		total      int64
		ok         bool
	}{
		{1, 0, 0, true}, {1, 3, 3, true}, {3, 3, 13, true}, {1, 5, 5, false}, {3, 5, 15, false}, {2, 0, 5, false},
	} {
		if total, ok := totalOf(tt.page, 5, tt.rows); ok != tt.ok || ok && total != tt.total {
			t.Errorf("page %d with %d rows: %d %v", tt.page, tt.rows, total, ok)
		}
		d := &mapDriver{cols: []string{"id", "name"}, types: []string{"INT8", "TEXT"}}
		for range tt.rows {
			d.rows = append(d.rows, []driver.Value{int64(1), "a"})
		}
		var queries []string
		db := New(mapDB(t, d).q, Postgres, OnQuery(func(q Query) { queries = append(queries, q.SQL) }))
		want := 2
		if tt.ok {
			want = 1
		}
		for what, run := range map[string]func(){
			"SelectPage": func() { _, _, _ = db.From[pagedRow]().SelectPage[pagedRow](ctx, tt.page, 5, "id, name") },
			"ListPage":   func() { _, _, _ = ListPage[pagedRow](ctx, db, Sort("id", "id"), tt.page, 5) },
			"FirstPer":   func() { _, _, _ = db.From[pagedRow]().FirstPer("name").OrderBy("id").Page(ctx, tt.page, 5) },
		} {
			queries = nil
			if run(); len(queries) != want {
				t.Errorf("%s, page %d with %d rows: %d queries, want %d", what, tt.page, tt.rows, len(queries), want)
			}
		}
	}
}

type pagedRow struct {
	ID   int64
	Name string
}

func (pagedRow) TableName() string { return "page_keys" }
