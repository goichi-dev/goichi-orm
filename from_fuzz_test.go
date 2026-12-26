package orm

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzTable chains conditions in any order. Every one of them is in the
// statement, a query made from the same start does not change it, no value is
// in the SQL, and nothing is changed without a condition.
func FuzzTable(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8}, "x", uint8(0))
	f.Add([]byte{}, "", uint8(1))
	f.Add([]byte{9, 9, 0}, "name' OR 1=1 --", uint8(2))
	f.Add([]byte{8, 7, 10, 11}, "-name,id", uint8(3))
	f.Add([]byte{2}, "\x00", uint8(3))
	f.Fuzz(func(t *testing.T, steps []byte, input string, dialect uint8) {
		if len(steps) > 12 {
			return
		}
		ctx := context.Background()
		d := []Dialect{Postgres, MySQL, MariaDB, SQLite}[dialect%4]
		c := &captured{}
		q := New(c, d).From[listRow]()
		conds, values := 0, 0
		text := input + fuzzMark
		failed, refused := false, false
		for _, s := range steps {
			before := q
			switch s % 14 {
			case 0:
				q, values = q.Eq("name", text), values+1
			case 1:
				q, values = q.In("name", []string{text, text}), values+2
			case 2:
				q, values = q.Contains("name", text), values+1
				refused = refused || d == SQLite && noSearch(text)
			case 3:
				q, values = q.StartsWith("name", text), values+1
				refused = refused || d == SQLite && noSearch(text)
			case 4:
				q, values = q.Where("name = ? OR phone = ?", text, text), values+2
			case 5:
				q = q.Null("phone")
			case 6:
				q, values = q.Filter(Where("phone <> ?", text)), values+1
			case 7:
				q, values = q.NotIn("name", []string{text}), values+1
			case 8:
				q, values = q.Gt("name", text), values+1
			case 9:
				q, conds = q.Filter(Filter{}), conds-1
			case 10:
				q, conds = q.SortBy(input, "name", "id"), conds-1
				failed = failed || errors.Is(Sort(input, "name", "id").err, ErrSort)
			case 12:
				q, values = q.ContainsFold("name", text), values+1+foldedBy(d, text)
				refused = refused || d == SQLite && (noSearch(text) || tooManyFolded(text))
			case 13:
				q, values = q.StartsWithFold("name", text), values+1+foldedBy(d, text)
				refused = refused || d == SQLite && (noSearch(text) || tooManyFolded(text))
			case 11:
				_ = before.Eq("name", "elsewhere").Where("id > 0")
				conds--
			}
			conds++
		}
		for _, run := range []struct {
			what  string
			extra int
			do    func() error
		}{
			{"Delete", 0, func() error { _, err := q.Delete(ctx); return err }},
			{"Update", 1, func() error { _, err := q.Update(ctx, map[string]any{"phone": new(text)}); return err }},
			{"Count", 0, func() error { _, err := q.Count(ctx); return err }},
			{"All", 0, func() error { _, err := q.All(ctx); return err }},
			{"Limit", 1, func() error { _, err := q.Limit(3).All(ctx); return err }},
		} {
			*c = captured{}
			err := run.do()
			if refused {
				if err == nil || c.query != "" {
					t.Fatalf("%s searched for a zero byte on SQLite: %v", run.what, err)
				}
				continue
			}
			if failed {
				if !errors.Is(err, ErrSort) || c.query != "" {
					t.Fatalf("%s ran with a sort that is not allowed: %v", run.what, err)
				}
				continue
			}
			if conds == 0 && (run.what == "Delete" || run.what == "Update") {
				if !errors.Is(err, ErrNoCondition) || c.query != "" {
					t.Fatalf("%s ran without a condition: %v", run.what, err)
				}
				continue
			}
			if c.query == "" {
				t.Fatalf("%s did not run: %v", run.what, err)
			}
			if len(c.args) != values+run.extra {
				t.Fatalf("%s has %d values, want %d", run.what, len(c.args), values+run.extra)
			}
			if strings.Contains(c.query, "zq") || strings.Contains(c.query, "elsewhere") {
				t.Fatalf("%s has a value in the SQL", run.what)
			}
			if n := strings.Count(c.query, ") AND ("); conds > 0 && n != conds-1 {
				t.Fatalf("%s has %d conditions, want %d", run.what, n+1, conds)
			}
		}
	})
}

func noSearch(text string) bool { return strings.Contains(text, "\x00") || !utf8.ValidString(text) }
