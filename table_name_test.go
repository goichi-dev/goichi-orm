package orm

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestTablePicked(t *testing.T) {
	ctx := context.Background()
	c := &captured{}
	for _, d := range []Dialect{Postgres, MySQL, SQLite} {
		db := New(c, d)
		db.inTx = true
		q := db.From[listRow]().UseTable("log.b", "a", "log.b").Eq("name", "x")
		name := quoteIdent(d, "log.b")
		own := quoteIdent(d, listRow{}.TableName())
		for what, run := range map[string]func(q Table[listRow]) error{
			"All":   func(q Table[listRow]) error { _, err := q.All(ctx); return err },
			"Limit": func(q Table[listRow]) error { _, err := q.Limit(1).All(ctx); return err },
			"Each": func(q Table[listRow]) error {
				for _, err := range q.Each(ctx) {
					return err
				}
				return nil
			},
			"First":  func(q Table[listRow]) error { _, err := q.First(ctx); return err },
			"One":    func(q Table[listRow]) error { _, err := q.One(ctx); return err },
			"Page":   func(q Table[listRow]) error { _, _, err := q.Page(ctx, 1, 5); return err },
			"Count":  func(q Table[listRow]) error { _, err := q.Count(ctx); return err },
			"Exists": func(q Table[listRow]) error { _, err := q.Exists(ctx); return err },
			"Into": func(q Table[listRow]) error {
				_, err := q.Limit(2).Select[string](ctx, "UPPER(name) AS id")
				return err
			},
			"Group":  func(q Table[listRow]) error { _, err := q.GroupBy("name").Select[string](ctx, ""); return err },
			"Update": func(q Table[listRow]) error { _, err := q.Update(ctx, map[string]any{"name": "y"}); return err },
			"Delete": func(q Table[listRow]) error { _, err := q.Delete(ctx); return err },
			"WithDB": func(q Table[listRow]) error { _, err := q.WithDB(db).Delete(ctx); return err },
		} {
			*c = captured{}
			_ = run(q)
			if !strings.Contains(c.query, name) || strings.Contains(c.query, own) {
				t.Errorf("%s on %s: %s", what, d, c.query)
			}
			*c = captured{}
			_ = run(db.From[listRow]().Eq("name", "x"))
			if !strings.Contains(c.query, own) {
				t.Errorf("%s on %s without Table: %s", what, d, c.query)
			}
			for _, bad := range []string{"", "c", "A", "a ", "log", `a"; DROP TABLE x --`, listRow{}.TableName()} {
				*c = captured{}
				if err := run(db.From[listRow]().UseTable(bad, "a", "log.b").Eq("name", "x")); !errors.Is(err, ErrTable) || c.query != "" {
					t.Errorf("%s on table %q: %v, ran %q", what, bad, err, c.query)
				}
			}
		}
		if d != SQLite {
			*c = captured{}
			_, _ = q.ForUpdate().One(ctx)
			if !strings.Contains(c.query, name) || !strings.HasSuffix(c.query, "FOR UPDATE") {
				t.Errorf("ForUpdate: %s", c.query)
			}
		}
		type row struct{ Top, N int64 }
		q = db.From[listRow]().UseTable("log.b", "a", "log.b")
		*c = captured{}
		if _, err := q.Select[row](ctx, "(SELECT MAX(n) FROM beds WHERE beds.name = b.name) AS top, COUNT(*) AS n"); err == nil || c.query != "" || !strings.Contains(err.Error(), "name has many values") {
			t.Errorf("a column of the picked table outside the total on %s: %v, ran %q", d, err, c.query)
		}
		*c = captured{}
		if _, _ = q.GroupBy("name").Select[row](ctx, "(SELECT MAX(n) FROM beds WHERE beds.name = b.name) AS top, COUNT(*) AS n"); !strings.Contains(c.query, "GROUP BY") {
			t.Errorf("a column of the picked table in the group on %s: ran %q", d, c.query)
		}
		if err := db.From[listRow]().UseTable("a"); !errors.Is(err.err, ErrTable) {
			t.Errorf("no list: %v", err.err)
		}
	}
	m, _ := modelOf(reflect.TypeFor[listRow]())
	first, again := m.withTable("a"), m.withTable("a")
	if first != again || m.table != (listRow{}).TableName() || m.withTable(m.table) != m {
		t.Error("the model of another table")
	}
}
