package orm

import (
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

type valuer struct{}

func (valuer) Value() (any, error) { return "v", nil }

func TestBind(t *testing.T) {
	ids := []int{1, 2, 3}
	cases := []struct {
		name    string
		d       Dialect
		query   string
		args    []any
		want    string
		wantOut []any
	}{
		{"pg question", Postgres, "SELECT * FROM t WHERE a = ? AND b = ?", []any{1, "x"}, "SELECT * FROM t WHERE a = $1 AND b = $2", []any{1, "x"}},
		{"mysql question", MySQL, "SELECT * FROM t WHERE a = ? AND b = ?", []any{1, "x"}, "SELECT * FROM t WHERE a = ? AND b = ?", []any{1, "x"}},
		{"pg in list", Postgres, "WHERE id IN (?) AND x = ?", []any{ids, 9}, "WHERE id IN ($1, $2, $3) AND x = $4", []any{1, 2, 3, 9}},
		{"mysql in list", MySQL, "WHERE id IN (?)", []any{ids}, "WHERE id IN (?, ?, ?)", []any{1, 2, 3}},
		{"array kept", Postgres, "WHERE id = ANY(?)", []any{Array(ids)}, "WHERE id = ANY($1)", []any{ids}},
		{"bytes kept", Postgres, "WHERE b = ?", []any{[]byte("ab")}, "WHERE b = $1", []any{[]byte("ab")}},
		{"valuer kept", Postgres, "WHERE b = ?", []any{valuer{}}, "WHERE b = $1", []any{valuer{}}},
		{"pg strings", Postgres, "SELECT '?', 'it''s ?', \"col?\", ? ", []any{1}, "SELECT '?', 'it''s ?', \"col?\", $1 ", []any{1}},
		{"pg backslash is plain", Postgres, `SELECT 'a\', ?`, []any{1}, `SELECT 'a\', $1`, []any{1}},
		{"pg E string", Postgres, `SELECT E'a\'?', ?`, []any{1}, `SELECT E'a\'?', $1`, []any{1}},
		{"mysql backslash", MySQL, `SELECT 'a\'?', "b\"?", ` + "`c?`" + `, ?`, []any{1}, `SELECT 'a\'?', "b\"?", ` + "`c?`" + `, ?`, []any{1}},
		{"pg comments", Postgres, "SELECT 1 -- ?\n, /* ? /* ? */ ? */ ?", []any{1}, "SELECT 1 -- ?\n, /* ? /* ? */ ? */ $1", []any{1}},
		{"mysql comments", MySQL, "SELECT 1 # ?\n, -- ?\n /* ? */ ?", []any{1}, "SELECT 1 # ?\n, -- ?\n /* ? */ ?", []any{1}},
		{"mysql double dash needs space", MySQL, "SELECT 1--?", []any{1}, "SELECT 1--?", []any{1}},
		{"pg dollar quote", Postgres, "SELECT $$?$$, $tag$ ? $$ ? $tag$, ?", []any{1}, "SELECT $$?$$, $tag$ ? $$ ? $tag$, $1", []any{1}},
		{"jsonb operators", Postgres, "WHERE data ?? 'k' AND data ??| array['a'] AND x = ?", []any{1}, "WHERE data ? 'k' AND data ?| array['a'] AND x = $1", []any{1}},
		{"literal only", Postgres, "SELECT data ?? 'k'", nil, "SELECT data ? 'k'", nil},
		{"dollar passthrough", Postgres, "WHERE a = $1 AND b = $2 AND c = $1", []any{1, 2}, "WHERE a = $1 AND b = $2 AND c = $1", []any{1, 2}},
		{"dollar in identifier", Postgres, "SELECT a$1 FROM t WHERE x = ?", []any{1}, "SELECT a$1 FROM t WHERE x = $1", []any{1}},
		{"named map pg", Postgres, "WHERE a = @id OR b = @id AND c = @name", []any{map[string]any{"id": 7, "name": "n"}}, "WHERE a = $1 OR b = $1 AND c = $2", []any{7, "n"}},
		{"named map mysql", MySQL, "WHERE a = @id OR b = @id", []any{map[string]any{"id": 7}}, "WHERE a = ? OR b = ?", []any{7, 7}},
		{"sql.Named", Postgres, "WHERE a=@a AND b IN (@b)", []any{sql.Named("a", 1), sql.Named("b", []string{"x", "y"})}, "WHERE a=$1 AND b IN ($2, $3)", []any{1, "x", "y"}},
		{"named skips operators", Postgres, "WHERE tags <@ @t AND tags @> @t AND x @@ q AND y = '@t'", []any{map[string]any{"t": 1}}, "WHERE tags <@ $1 AND tags @> $1 AND x @@ q AND y = '@t'", []any{1}},
		{"at without named values", Postgres, "SELECT @x, ?", []any{1}, "SELECT @x, $1", []any{1}},
		{"no placeholders", Postgres, "SELECT 1", nil, "SELECT 1", nil},
		{"thai text", Postgres, "SELECT 'ทดสอบ ?' AS ชื่อ, ?", []any{1}, "SELECT 'ทดสอบ ?' AS ชื่อ, $1", []any{1}},
		{"pg keeps names apart", Postgres, "SELECT a?, ?1", []any{1, 2}, "SELECT a $1, $2 1", []any{1, 2}},
		{"time value", Postgres, "WHERE t > ?", []any{time.Unix(0, 0)}, "WHERE t > $1", []any{time.Unix(0, 0)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, out, err := bind(c.d, c.query, c.args)
			if err != nil {
				t.Fatalf("bind: %v", err)
			}
			if got != c.want {
				t.Errorf("query\n got %q\nwant %q", got, c.want)
			}
			if !reflect.DeepEqual(out, c.wantOut) {
				t.Errorf("args got %#v, want %#v", out, c.wantOut)
			}
		})
	}
}

func TestBindRefuses(t *testing.T) {
	cases := []struct {
		name  string
		d     Dialect
		query string
		args  []any
		want  string
	}{
		{"too few", Postgres, "WHERE a = ? AND b = ?", []any{1}, "1 values given for 2 placeholders"},
		{"too many", MySQL, "WHERE a = ?", []any{1, 2}, "2 values given for 1 placeholders"},
		{"values without placeholders", Postgres, "SELECT 1", []any{1}, "no placeholders"},
		{"placeholder only in string", Postgres, "SELECT '?'", []any{1}, "no placeholders"},
		{"mixed ? and $1", Postgres, "WHERE a = ? AND b = $1", []any{1}, "one placeholder style"},
		{"dollar count", Postgres, "WHERE a = $2", []any{1}, "up to $2"},
		{"dollar zero", Postgres, "WHERE a = $0", []any{1}, "out of range"},
		{"empty list", Postgres, "WHERE id IN (?)", []any{[]int{}}, "empty list"},
		{"unterminated string", Postgres, "SELECT 'abc ?", nil, "unterminated string"},
		{"unterminated dollar", Postgres, "SELECT $x$abc", nil, "unterminated dollar"},
		{"unterminated comment", MySQL, "SELECT /* ?", nil, "unterminated comment"},
		{"unterminated ident", MySQL, "SELECT `a ?", nil, "unterminated quoted"},
		{"named missing", Postgres, "WHERE a = @a AND b = @b", []any{map[string]any{"a": 1}}, "no value for @b"},
		{"named unused", Postgres, "WHERE a = @a", []any{map[string]any{"a": 1, "b": 2}}, "@b is not used"},
		{"named and question", Postgres, "WHERE a = @a AND b = ?", []any{map[string]any{"a": 1}}, "cannot be used with named"},
		{"named mixed with plain", Postgres, "WHERE a = @a", []any{sql.Named("a", 1), 2}, "cannot be mixed"},
		{"named twice", Postgres, "WHERE a = @a", []any{sql.Named("a", 1), sql.Named("a", 2)}, "given twice"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := bind(c.d, c.query, c.args)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
	if _, _, err := bind(Postgres, "WHERE id IN (?)", []any{[]string{}}); !errors.Is(err, ErrEmptyList) {
		t.Fatalf("empty list error is %v", err)
	}
}

func TestBindDoesNotShowValues(t *testing.T) {
	secret := "1234567890123"
	queries := []string{"WHERE a = ?", "SELECT 1", "WHERE a = @a"}
	for _, q := range queries {
		for _, args := range [][]any{{secret, secret}, {sql.Named("b", secret)}, {map[string]any{"zz": secret}}} {
			if _, _, err := bind(Postgres, q, args); err != nil && strings.Contains(err.Error(), secret) {
				t.Fatalf("error shows a value: %v", err)
			}
		}
	}
}

func TestParseCacheIsBounded(t *testing.T) {
	for i := range maxCachedQueries + 100 {
		if _, _, err := bind(MySQL, "SELECT ? /*"+strings.Repeat("x", i%7)+string(rune('a'+i%26))+"*/ -- "+string(rune(i))+"\n", []any{i}); err != nil {
			t.Fatal(err)
		}
	}
	if n := parsedCount.Load(); n > maxCachedQueries {
		t.Fatalf("cache holds %d queries, limit %d", n, maxCachedQueries)
	}
}

// FuzzBind checks that whatever bind accepts, it turns every placeholder into
// exactly one numbered one, read the same way when the output is parsed again.
func FuzzBind(f *testing.F) {
	seeds := []string{
		"SELECT ?", "SELECT '?' , ?", `SELECT E'\'?', ?`, "SELECT $$?$$, ?", "SELECT $a$ $$ ? $a$, ?",
		"SELECT 1 -- ?\n, ?", "SELECT /* /* ? */ ? */ ?", "SELECT ?? , ?", "WHERE x IN (?)", "SELECT `?`, ?",
		"SELECT \"?\", ?", "SELECT 1 # ?\n, ?", "SELECT @a, @b", "SELECT $1, $2", "SELECT 'ทดสอบ', ?", "SELECT 1--?",
	}
	for _, s := range seeds {
		f.Add(s, true, uint8(1))
		f.Add(s, false, uint8(2))
	}
	f.Fuzz(func(t *testing.T, q string, pg bool, n uint8) {
		d := MySQL
		if pg {
			d = Postgres
		}
		args := make([]any, n%8)
		for i := range args {
			args[i] = i
		}
		out, values, err := bind(d, q, args)
		if err != nil || !strings.ContainsAny(q, "?$@") {
			return
		}
		p, perr := parse(d, q, false)
		if perr != nil {
			t.Fatalf("bind accepted what parse refuses: %v", perr)
		}
		if p.style == styleQuestion && (len(values) != len(p.params) || len(values) != len(args)) {
			t.Fatalf("%d values out for %d placeholders and %d given", len(values), len(p.params), len(args))
		}
		if len(p.quests) != 0 || p.style != styleQuestion {
			return
		}
		again, err := parse(d, out, false)
		if err != nil {
			t.Fatalf("output does not parse again: %v", err)
		}
		if pg && (again.style != styleDollar || again.maxNum != len(values)) {
			t.Fatal("output does not number every placeholder once")
		}
		if !pg && len(again.params) != len(values) {
			t.Fatal("output does not keep every placeholder")
		}
	})
}

func TestBindTextKeptOnlyForSingleValues(t *testing.T) {
	const q = "SELECT * FROM t WHERE id IN (?) AND x = ?"
	ids := []int{1, 2, 3}
	steps := []struct {
		args    []any
		want    string
		wantOut []any
	}{
		{[]any{1, 9}, "SELECT * FROM t WHERE id IN ($1) AND x = $2", []any{1, 9}},
		{[]any{ids, 9}, "SELECT * FROM t WHERE id IN ($1, $2, $3) AND x = $4", []any{1, 2, 3, 9}},
		{[]any{2, 9}, "SELECT * FROM t WHERE id IN ($1) AND x = $2", []any{2, 9}},
		{[]any{Array(ids), nil}, "SELECT * FROM t WHERE id IN ($1) AND x = $2", []any{ids, nil}},
		{[]any{[]string{"a", "b"}, 9}, "SELECT * FROM t WHERE id IN ($1, $2) AND x = $3", []any{"a", "b", 9}},
		{[]any{[]byte("b"), valuer{}}, "SELECT * FROM t WHERE id IN ($1) AND x = $2", []any{[]byte("b"), valuer{}}},
	}
	for round := range 2 {
		for i, s := range steps {
			got, out, err := bind(Postgres, q, s.args)
			if err != nil || got != s.want || !reflect.DeepEqual(out, s.wantOut) {
				t.Fatalf("round %d step %d: got %q %#v %v, want %q %#v", round, i, got, out, err, s.want, s.wantOut)
			}
		}
	}
	for range 2 {
		if _, _, err := bind(Postgres, "SELECT a FROM t ORDER BY ?", []any{"a"}); err == nil {
			t.Fatal("ORDER BY ? with a plain value was accepted")
		}
	}
	if _, _, err := bind(Postgres, q, []any{Array(Filter{}), 1}); err == nil {
		t.Fatal("a Filter inside Array was accepted after the text was kept")
	}
}
