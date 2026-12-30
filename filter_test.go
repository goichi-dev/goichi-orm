package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type filterRow struct {
	ID   int64
	Name string
}

func (filterRow) TableName() string { return "t" }

type refuseQuerier struct{ calls int }

func (r *refuseQuerier) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	r.calls++
	return nil, errors.New("reached the database")
}

func (r *refuseQuerier) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	r.calls++
	return nil, errors.New("reached the database")
}

func TestFilterSQL(t *testing.T) {
	var none, f Filter
	f.Where("hosp = ?", "10001")
	f.Where("name LIKE ? OR cid = ?", "a%", "1")
	f.Where("id IN (?)", []int{7, 8})
	f.Where("deleted_at IS NULL")
	const want = "((hosp = %s) AND (name LIKE %s OR cid = %s) AND (id IN (%s, %s)) AND (deleted_at IS NULL))"
	tests := []struct {
		d     Dialect
		query string
		args  []any
		want  string
		vals  []any
	}{
		{Postgres, "SELECT * FROM t WHERE ? LIMIT ?", []any{f, 5}, "SELECT * FROM t WHERE " + fmt.Sprintf(want, "$1", "$2", "$3", "$4", "$5") + " LIMIT $6", []any{"10001", "a%", "1", 7, 8, 5}},
		{MySQL, "SELECT * FROM t WHERE ? LIMIT ?", []any{&f, 5}, "SELECT * FROM t WHERE " + fmt.Sprintf(want, "?", "?", "?", "?", "?") + " LIMIT ?", []any{"10001", "a%", "1", 7, 8, 5}},
		{Postgres, "SELECT * FROM t WHERE a = ? AND ?", []any{1, none}, "SELECT * FROM t WHERE a = $1 AND (1 = 1)", []any{1}},
		{Postgres, "SELECT * FROM t WHERE ?", []any{(*Filter)(nil)}, "SELECT * FROM t WHERE (1 = 1)", []any{}},
		{Postgres, "SELECT * FROM t WHERE @f AND b = @b ORDER BY @s", []any{map[string]any{"f": f, "b": 2, "s": Sort("-id", "name", "id")}}, "SELECT * FROM t WHERE " + fmt.Sprintf(want, "$1", "$2", "$3", "$4", "$5") + ` AND b = $6 ORDER BY "id" DESC`, []any{"10001", "a%", "1", 7, 8, 2}},
		{MariaDB, "SELECT * FROM t order\n by ?", []any{Sort("name,-p.id", "name", "p.id")}, "SELECT * FROM t order\n by `name`, `p`.`id` DESC", []any{}},
		{Postgres, "SELECT * FROM t ORDER BY urgent DESC, ?", []any{Sort("", "name", "id")}, `SELECT * FROM t ORDER BY urgent DESC, "name"`, []any{}},
		{Postgres, "SELECT * FROM t ORDER BY ?", []any{Sort("-p.name,id", "p.name", "id").Thai("p.name")}, `SELECT * FROM t ORDER BY "p"."name" COLLATE "und-x-icu" DESC, "id"`, []any{}},
		{MySQL, "SELECT * FROM t ORDER BY ?", []any{Sort("-name,id", "name", "id").Thai("name")}, "SELECT * FROM t ORDER BY CONVERT(`name` USING tis620) COLLATE tis620_thai_ci DESC, `name` DESC, `id`", []any{}},
		{MariaDB, "SELECT * FROM t ORDER BY ?", []any{Sort("", "name", "id").Thai("name")}, "SELECT * FROM t ORDER BY CONVERT(`name` USING utf8mb4) COLLATE utf8mb4_uca1400_nopad_ai_ci, `name`", []any{}},
		{MySQL, "SELECT * FROM t ORDER BY ?", []any{Sort("id", "name", "id").Thai("name")}, "SELECT * FROM t ORDER BY `id`", []any{}},
	}
	for _, tt := range tests {
		got, vals, err := bind(tt.d, tt.query, tt.args)
		if err != nil || got != tt.want || !reflect.DeepEqual(vals, tt.vals) {
			t.Errorf("%s\n got %s %v %v\nwant %s %v", tt.query, got, vals, err, tt.want, tt.vals)
		}
	}
}

func TestFilterMisuse(t *testing.T) {
	with := func(text constSQL, args ...any) Filter {
		var f Filter
		f.Where(text, args...)
		return f
	}
	ok := with("a = ?", 1)
	var self Filter
	self.Where("?", &self)
	tests := []struct {
		query string
		args  []any
		want  string
	}{
		{"SELECT 1 WHERE ?", []any{with("a = ?")}, "0 values given for 1"},
		{"SELECT 1 WHERE ?", []any{with("a = 1", 2)}, "1 values given for 0"},
		{"SELECT 1 WHERE ?", []any{with(" ")}, "empty condition"},
		{"SELECT 1 WHERE ?", []any{with("a = $1", 1)}, "use ?"},
		{"SELECT 1 WHERE ?", []any{with("a = 1 -- x")}, "comment"},
		{"SELECT 1 WHERE ?", []any{with("a = 1 /* x")}, "comment"},
		{"SELECT 1 WHERE ?", []any{with("a IN (?)", []int{})}, "empty list"},
		{"SELECT 1 WHERE ?", []any{self}, "inside a Filter"},
		{"SELECT 1 WHERE $1", []any{ok}, "not for $1"},
		{"SELECT 1 WHERE ?", []any{Array(ok)}, "not for $1"},
		{"SELECT 1 WHERE a IN (?)", []any{[]any{ok}}, "not for $1"},
		{"SELECT 1 WHERE a = ?", []any{ok}, "goes after WHERE"},
		{"SELECT 1 WHERE a IN (?)", []any{ok}, "goes after WHERE"},
		{"SELECT 1 ORDER BY ?", []any{ok}, "goes after WHERE"},
		{"SELECT 1 WHERE ?", []any{Sort("a", "a")}, "goes after ORDER BY"},
		{"SELECT 1 ORDER BY ?", []any{"name"}, "use orm.Sort"},
		{"SELECT 1 GROUP BY ?", []any{"name"}, "does not group"},
		{"SELECT 1 ORDER BY ?", []any{Order{}}, "comes from orm.Sort"},
		{"SELECT 1 ORDER BY ?", []any{Sort("a")}, "needs the columns"},
		{"SELECT 1 ORDER BY ?", []any{Sort("a", "a").Thai()}, "Thai needs the columns"},
		{"SELECT 1 ORDER BY ?", []any{Sort("a", "a", "b").Thai("nmae")}, "not one of the columns"},
		{"SELECT 1 ORDER BY ?", []any{Sort("x", "a").Thai("a")}, "cannot sort by this"},
		{"SELECT 1 ORDER BY ?", []any{Order{}.Thai("a")}, "not one of the columns"},
	}
	for _, tt := range tests {
		if _, _, err := bind(Postgres, tt.query, tt.args); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s %v: %v, want %q", tt.query, tt.args, err, tt.want)
		}
	}
	if _, _, err := bind(MySQL, "SELECT 1 WHERE ?", []any{with("a = 1 # x")}); err == nil {
		t.Error("# comment accepted on MySQL")
	}
}

func TestThaiLeavesTheOriginal(t *testing.T) {
	plain := Sort("name", "name")
	_ = plain.Thai("name")
	if q, _, err := bind(Postgres, "SELECT 1 ORDER BY ?", []any{plain}); err != nil || q != `SELECT 1 ORDER BY "name"` {
		t.Errorf("Thai changed the Order it was called on: %q %v", q, err)
	}
}

func TestSortInput(t *testing.T) {
	for _, in := range []string{"cid", "name,cid", "name,name", "name,-name", "-", ",", "name,", "--name", "NAME", "desc", " asc", "-name desc", "-name asc", "name desc desc", "name descending", "name desc nulls last", "name desc,name", "name desc; DROP TABLE t", "name\ndesc", "cid desc", "name; DROP TABLE t", `name" DESC, "cid`, "1", "name\x00", "(SELECT 1)"} {
		q, _, err := bind(Postgres, "SELECT 1 ORDER BY ?", []any{Sort(in, "name", "id")})
		if !errors.Is(err, ErrSort) {
			t.Errorf("%q: %q %v", in, q, err)
		}
		if err != nil && strings.Contains(err.Error(), "DROP") {
			t.Errorf("input echoed: %v", err)
		}
	}
	for in, want := range map[string]string{"": `"name"`, " ": `"name"`, "name": `"name"`, "-id": `"id" DESC`, " -id , name ": `"id" DESC, "name"`,
		"name desc": `"name" DESC`, "name ASC": `"name"`, "id  Desc , name asc": `"id" DESC, "name"`, "-id,name desc": `"id" DESC, "name" DESC`} {
		q, _, err := bind(Postgres, "SELECT 1 ORDER BY ?", []any{Sort(in, "name", "id")})
		if err != nil || q != "SELECT 1 ORDER BY "+want {
			t.Errorf("%q: %q %v", in, q, err)
		}
	}
}

func TestEmptyFilterNeverChangesRows(t *testing.T) {
	ctx := context.Background()
	q := &refuseQuerier{}
	db := New(q, Postgres)
	for name, run := range map[string]func(f any) error{
		"DeleteWhere": func(f any) error { _, err := DeleteWhere[filterRow](ctx, db, "?", f); return err },
		"UpdateWhere": func(f any) error {
			_, err := UpdateWhere[filterRow](ctx, db, map[string]any{"name": "x"}, "?", f)
			return err
		},
		"Exec":       func(f any) error { _, err := db.Exec(ctx, "DELETE FROM t WHERE ?", f); return err },
		"Exec named": func(f any) error { _, err := db.Exec(ctx, "DELETE FROM t WHERE @f", sql.Named("f", f)); return err },
		"Exec map": func(f any) error {
			_, err := db.Exec(ctx, "DELETE FROM t WHERE @f", map[string]any{"f": f})
			return err
		},
		"Select": func(f any) error {
			_, err := Select[filterRow](ctx, db, "WITH d AS (delete FROM t WHERE ? RETURNING *) SELECT * FROM d", f)
			return err
		},
		"Get": func(f any) error {
			_, err := Get[filterRow](ctx, db, "UPDATE t SET name = '' WHERE ? RETURNING *", f)
			return err
		},
	} {
		for _, f := range []any{Filter{}, &Filter{}, (*Filter)(nil)} {
			if err := run(f); !errors.Is(err, ErrNoCondition) {
				t.Errorf("%s %T: %v", name, f, err)
			}
		}
		if q.calls != 0 {
			t.Fatalf("%s reached the database", name)
		}
		var f Filter
		f.Where("id = ?", 1)
		if err := run(f); err == nil || !strings.Contains(err.Error(), "reached") {
			t.Errorf("%s with a condition: %v", name, err)
		}
		q.calls = 0
	}
	if _, err := Select[filterRow](ctx, db, "SELECT updated_at, deleted FROM t WHERE ?", Filter{}); err == nil || !strings.Contains(err.Error(), "reached") {
		t.Errorf("reading with an empty filter: %v", err)
	}
}

func TestFilterKeepsItsArguments(t *testing.T) {
	args := []any{1, 2}
	var f Filter
	f.Where("a = ? AND b = ?", args...)
	args[0] = 9
	_, vals, err := bind(MySQL, "SELECT 1 WHERE ?", []any{f})
	if err != nil || !slices.Equal(vals, []any{1, 2}) {
		t.Fatal(vals, err)
	}
}

func TestRequestTextDoesNotCompile(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module x\n\ngo 1.25.0\n\nrequire github.com/goichi-dev/goichi-orm v0.0.0\n\nreplace github.com/goichi-dev/goichi-orm => "+filepath.ToSlash(root)+"\n")
	taking := []string{
		`f.Where(%s)`,
		`_ = orm.Sort("", %s)`,
		`_, _ = orm.Select[row](ctx, db, %s)`,
		`_, _ = orm.Get[row](ctx, db, %s)`,
		`_, _ = db.Exec(ctx, %s)`,
		`_, _ = db.Rows(ctx, %s)`,
		`_, _ = orm.UpdateWhere[row](ctx, db, nil, %s)`,
		`_, _ = orm.DeleteWhere[row](ctx, db, %s)`,
		`_ = orm.UniqueIndex("i").Where(%s)`,
	}
	bodies := map[string]bool{`_ = orm.Sort(input, "name")`: true}
	for _, call := range taking {
		bodies[fmt.Sprintf(call, `"a = 1"`)] = true
		bodies[fmt.Sprintf(call, `text`)] = true
		bodies[fmt.Sprintf(call, `text + " AND b = 2"`)] = true
		bodies[fmt.Sprintf(call, `orm.Unsafe(input)`)] = true
		bodies[fmt.Sprintf(call, `input`)] = false
		bodies[fmt.Sprintf(call, `"a = '" + input + "'"`)] = false
		bodies[fmt.Sprintf(call, `fmt.Sprintf("a = '%s'", input)`)] = false
	}
	var good strings.Builder
	bad := []string{}
	for body, compiles := range bodies {
		if compiles {
			good.WriteString("\t" + body + "\n")
		} else {
			bad = append(bad, body)
		}
	}
	build := func(body string) string {
		t.Helper()
		write("main.go", `package main

import (
	"context"
	"fmt"
	"os"

	orm "github.com/goichi-dev/goichi-orm"
)

const text = "a = 1"

type row struct{ ID int64 }

func main() {
	ctx, db, input := context.Background(), (*orm.DB)(nil), fmt.Sprint(os.Args)
	var f orm.Filter
	_, _, _, _ = ctx, db, f, input
`+body+"\n}\n")
		cmd := exec.Command("go", "build", "-gcflags=-e", "-o", os.DevNull, ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
		out, err := cmd.CombinedOutput()
		if err == nil {
			return ""
		}
		return string(out)
	}
	if out := build(good.String()); out != "" {
		t.Errorf("constants and Unsafe must compile:\n%s", out)
	}
	if out := build(strings.Join(bad, "\n")); strings.Count(out, "as orm.constSQL value") != len(bad) {
		t.Errorf("want each of %d lines refused:\n%s\n%s", len(bad), strings.Join(bad, "\n"), out)
	}
}

func TestFilterParentheses(t *testing.T) {
	for _, d := range []Dialect{Postgres, MySQL, MariaDB, SQLite} {
		for text, ok := range map[constSQL]bool{
			"a = 9) OR (1 = 1":       false,
			"(a = 9":                 false,
			"a = 9)":                 false,
			")(":                     false,
			"(a = 9 OR (b = 1))":     true,
			"a = ')' OR b = '(('":    true,
			`"a)" = 1`:               true,
			"a IN (SELECT 1) OR (b)": true,
		} {
			_, _, err := bind(d, "SELECT 1 WHERE ?", []any{Where(text)})
			if (err == nil) != ok || !ok && !strings.Contains(err.Error(), "parentheses") {
				t.Errorf("%s: %s: %v", d, text, err)
			}
		}
	}
}

type smallState uint8

// A list of a type made from uint8 looks like []byte, which is one value.
func TestListOfSmallNumbers(t *testing.T) {
	ctx := context.Background()
	for _, d := range []Dialect{Postgres, MySQL, SQLite} {
		q := &captured{}
		_, _ = New(q, d).Rows(ctx, "SELECT id FROM t WHERE state NOT IN (?)", []smallState{1, 2})
		if len(q.args) != 2 {
			t.Errorf("%s: sent %q with %v", d, q.query, q.args)
		}
		q = &captured{}
		_, _ = New(q, d).Rows(ctx, "SELECT id FROM t WHERE photo = ?", []byte{1, 2})
		if len(q.args) != 1 {
			t.Errorf("%s: []byte sent as %v", d, q.args)
		}
		if _, err := New(q, d).Rows(ctx, "SELECT id FROM t WHERE state = ?", []smallState{1}); err == nil {
			t.Errorf("%s: a list where one value belongs is taken", d)
		}
	}
}

func TestSearchTheDatabaseCannotTake(t *testing.T) {
	ctx := context.Background()
	send := func(d Dialect, add func(*Filter)) error {
		var f Filter
		add(&f)
		return second(New(&captured{}, d).Rows(ctx, "SELECT id FROM t WHERE ?", f))
	}
	long := strings.Repeat("a", maxPattern)
	for name, add := range map[string]func(*Filter){
		"Contains":             func(f *Filter) { f.Contains("name", long) },
		"StartsWithIgnoreCase": func(f *Filter) { f.StartsWithIgnoreCase("name", long) },
	} {
		if err := send(SQLite, add); !errors.Is(err, ErrValue) {
			t.Errorf("%s on SQLite: %v", name, err)
		}
		if err := send(Postgres, add); errors.Is(err, ErrValue) {
			t.Errorf("%s on Postgres: %v", name, err)
		}
	}
	nan, one := math.NaN(), 1.0
	for name, add := range map[string]func(*Filter){
		"Gt": func(f *Filter) { f.Gt("price", nan) }, "Lte": func(f *Filter) { f.Lte("price", &nan) }, "Lt": func(f *Filter) { f.Lt("price", float32(nan)) },
	} {
		if err := send(Postgres, add); !errors.Is(err, ErrValue) {
			t.Errorf("NaN in %s: %v", name, err)
		}
	}
	if err := send(Postgres, func(f *Filter) { f.Lt("price", &one) }); errors.Is(err, ErrValue) {
		t.Errorf("a number: %v", err)
	}
	if err := d1Error(errors.New(d1ErrorTag + "LIKE or GLOB pattern too complex: SQLITE_ERROR")); !errors.Is(err, ErrValue) {
		t.Errorf("a long search on D1: %v", err)
	}
}
